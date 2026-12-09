package main

import (
	"context"
	"database/sql"
	"errors"
	"net/http"
	"strconv"
	"strings"
	"time"
	_ "time/tzdata"
)

type completion struct {
	Saved  bool `json:"saved"`
	Points int  `json:"points"`
}

func (a *accounts) recordSolve(ctx context.Context, hash []byte, t task) (completion, error) {
	var result completion
	if hash == nil {
		return result, nil
	}
	table := "lecturemate_solves"
	switch t.Kind {
	case oge6Kind:
		table = "lecturemate_oge6_solves"
	case oge8Kind:
		table = "lecturemate_oge8_solves"
	case oge7Kind, oge9Kind, oge10Kind, oge11Kind, oge12Kind, oge13Kind, oge14Kind:
		table = "lecturemate_oge_practice_solves"
	}
	err := a.db.QueryRowContext(ctx, `
		WITH active AS (
			SELECT account_id FROM lecturemate_sessions WHERE token_hash = $1 AND expires_at > now()
		), awarded AS (
			INSERT INTO `+table+` (account_id, task_id, points)
			SELECT account_id, $2, CASE $3::text WHEN 'easy' THEN 1 WHEN 'medium' THEN 2 ELSE 3 END
			FROM active
			ON CONFLICT (account_id, task_id) DO NOTHING RETURNING points
		)
		SELECT EXISTS(SELECT 1 FROM active), COALESCE((SELECT points FROM awarded), 0)
	`, hash, t.ID, t.Difficulty).Scan(&result.Saved, &result.Points)
	return result, err
}

type profileStats struct {
	Solved int `json:"solved"`
	Points int `json:"points"`
	Easy   int `json:"easy"`
	Medium int `json:"medium"`
	Hard   int `json:"hard"`
}

type solvedTask struct {
	task
	Points   int       `json:"points"`
	SolvedAt time.Time `json:"solvedAt"`
}

type profileResponse struct {
	student
	Stats    profileStats  `json:"stats"`
	Tasks    []solvedTask  `json:"tasks"`
	HasMore  bool          `json:"hasMore"`
	Activity solveActivity `json:"activity"`
}

type solveActivity struct {
	Start string         `json:"start"`
	Today string         `json:"today"`
	Days  map[string]int `json:"days"`
}

type profileQuery struct {
	username string
	offset   int
	location *time.Location
	day      time.Time
}

const profileDateFormat = "2006-01-02"
const activityDays = 365

var errHiddenProfile = errors.New("profile is unavailable to this viewer")

func (a *accounts) profile(w http.ResponseWriter, r *http.Request) {
	hash := a.sessionHash(r)
	if hash == nil {
		sendError(w, 401, "Войдите, чтобы открыть профиль.")
		return
	}
	values := r.URL.Query()
	query := profileQuery{username: strings.ToLower(r.PathValue("username")), location: time.UTC}
	if value := values.Get("offset"); value != "" {
		var err error
		query.offset, err = strconv.Atoi(value)
		if err != nil || query.offset < 0 || query.offset > 10000 {
			sendError(w, 400, "Некорректная страница профиля.")
			return
		}
	}
	if zone := values.Get("timeZone"); zone != "" && zone != "Local" && len(zone) <= 64 {
		if location, err := time.LoadLocation(zone); err == nil {
			query.location = location
		}
	}
	if value := values.Get("day"); value != "" {
		var err error
		query.day, err = time.ParseInLocation(profileDateFormat, value, query.location)
		if err != nil || len(value) != len(profileDateFormat) {
			sendError(w, 400, "Некорректная дата.")
			return
		}
	}
	ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
	defer cancel()
	result, err := a.readProfile(ctx, hash, query)
	if errors.Is(err, sql.ErrNoRows) {
		sendError(w, 401, "Войдите, чтобы открыть профиль.")
		return
	}
	if errors.Is(err, errHiddenProfile) {
		sendError(w, 404, "Профиль доступен владельцу и его друзьям.")
		return
	}
	if err != nil {
		accountFailure(w, err)
		return
	}
	send(w, 200, result)
}

func (a *accounts) readProfile(ctx context.Context, hash []byte, query profileQuery) (profileResponse, error) {
	var result profileResponse
	tx, err := a.db.BeginTx(ctx, &sql.TxOptions{Isolation: sql.LevelRepeatableRead, ReadOnly: true})
	if err != nil {
		return result, err
	}
	defer tx.Rollback()
	var id int64
	err = tx.QueryRowContext(ctx, `
		SELECT account.id, account.username, avatar.updated_at FROM lecturemate_accounts account
		JOIN lecturemate_sessions session ON session.account_id = account.id
		LEFT JOIN lecturemate_avatars avatar ON avatar.account_id = account.id
		WHERE session.token_hash = $1 AND session.expires_at > now()
	`, hash).Scan(&id, &result.Username, &result.AvatarUpdatedAt)
	if err != nil {
		return result, err
	}
	if query.username != "" && query.username != result.Username {
		err := tx.QueryRowContext(ctx, `
			SELECT account.id, account.username, avatar.updated_at FROM lecturemate_accounts account
			JOIN lecturemate_friendships f
				ON f.lower_id = least($1, account.id) AND f.higher_id = greatest($1, account.id) AND f.accepted
			LEFT JOIN lecturemate_avatars avatar ON avatar.account_id = account.id
			WHERE account.username = $2
		`, id, query.username).Scan(&id, &result.Username, &result.AvatarUpdatedAt)
		if errors.Is(err, sql.ErrNoRows) {
			return result, errHiddenProfile
		}
		if err != nil {
			return result, err
		}
	}
	s := &result.Stats
	err = tx.QueryRowContext(ctx, `
		SELECT count(*), COALESCE(sum(points), 0),
			count(*) FILTER (WHERE q.difficulty = 'easy'),
			count(*) FILTER (WHERE q.difficulty = 'medium'),
			count(*) FILTER (WHERE q.difficulty = 'hard')
		FROM lecturemate_all_solves s JOIN lecturemate_catalog q ON q.id = s.task_id WHERE s.account_id = $1
	`, id).Scan(&s.Solved, &s.Points, &s.Easy, &s.Medium, &s.Hard)
	if err != nil {
		return result, err
	}
	result.Tasks, result.HasMore, err = profileTasks(ctx, tx, id, query)
	if err != nil {
		return result, err
	}
	result.Activity, err = profileActivity(ctx, tx, id, query.location)
	if err != nil {
		return result, err
	}
	return result, tx.Commit()
}

func profileTasks(ctx context.Context, tx *sql.Tx, id int64, query profileQuery) ([]solvedTask, bool, error) {
	const pageSize = 20
	statement := `
		SELECT q.id, q.equation, q.difficulty, q.kind, q.topic, q.details, s.points, s.solved_at
		FROM lecturemate_all_solves s JOIN lecturemate_catalog q ON q.id = s.task_id WHERE s.account_id = $1
	`
	args := []any{id, pageSize + 1, query.offset}
	if !query.day.IsZero() {
		statement += " AND s.solved_at >= $4 AND s.solved_at < $5"
		args = append(args, query.day, query.day.AddDate(0, 0, 1))
	}
	rows, err := tx.QueryContext(ctx, statement+" ORDER BY s.solved_at DESC, s.task_id LIMIT $2 OFFSET $3", args...)
	if err != nil {
		return nil, false, err
	}
	defer rows.Close()
	tasks := make([]solvedTask, 0, pageSize)
	for rows.Next() {
		var task solvedTask
		if err := task.scan(rows, &task.Points, &task.SolvedAt); err != nil {
			return nil, false, err
		}
		tasks = append(tasks, task)
	}
	if err := rows.Err(); err != nil {
		return nil, false, err
	}
	return tasks[:min(pageSize, len(tasks))], len(tasks) > pageSize, nil
}

func profileActivity(ctx context.Context, tx *sql.Tx, id int64, location *time.Location) (solveActivity, error) {
	now := time.Now().In(location)
	today := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, location)
	start := today.AddDate(0, 0, 1-activityDays)
	activity := solveActivity{
		Start: start.Format(profileDateFormat), Today: now.Format(profileDateFormat), Days: make(map[string]int),
	}
	rows, err := tx.QueryContext(ctx, `
		SELECT solved_at FROM lecturemate_all_solves
		WHERE account_id = $1 AND solved_at >= $2 AND solved_at < $3
	`, id, start, today.AddDate(0, 0, 1))
	if err != nil {
		return activity, err
	}
	defer rows.Close()
	for rows.Next() {
		var solvedAt time.Time
		if err := rows.Scan(&solvedAt); err != nil {
			return activity, err
		}
		activity.Days[solvedAt.In(location).Format(profileDateFormat)]++
	}
	return activity, rows.Err()
}
