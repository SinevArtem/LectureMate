package main

import (
	"context"
	"database/sql"
	"errors"
	"net/http"
	"strconv"
	"time"
)

type completion struct {
	Saved  bool `json:"saved"`
	Points int  `json:"points"`
}

func (a *accounts) recordSolve(ctx context.Context, hash []byte, taskID string) (completion, error) {
	var result completion
	if hash == nil {
		return result, nil
	}
	err := a.db.QueryRowContext(ctx, `
		WITH active AS (
			SELECT account_id FROM lecturemate_sessions WHERE token_hash = $1 AND expires_at > now()
		), awarded AS (
			INSERT INTO lecturemate_solves (account_id, task_id, points)
			SELECT active.account_id, q.id,
				CASE q.difficulty WHEN 'easy' THEN 1 WHEN 'medium' THEN 2 ELSE 3 END
			FROM active CROSS JOIN quadratic_equations q WHERE q.id = $2
			ON CONFLICT (account_id, task_id) DO NOTHING RETURNING points
		)
		SELECT EXISTS(SELECT 1 FROM active), COALESCE((SELECT points FROM awarded), 0)
	`, hash, taskID).Scan(&result.Saved, &result.Points)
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
	ID         string    `json:"id"`
	Equation   string    `json:"equation"`
	Difficulty string    `json:"difficulty"`
	Points     int       `json:"points"`
	SolvedAt   time.Time `json:"solvedAt"`
}

type profileResponse struct {
	Username string       `json:"username"`
	Stats    profileStats `json:"stats"`
	Tasks    []solvedTask `json:"tasks"`
	HasMore  bool         `json:"hasMore"`
}

func (a *accounts) profile(w http.ResponseWriter, r *http.Request) {
	hash := a.sessionHash(r)
	if hash == nil {
		sendError(w, 401, "Войдите, чтобы открыть профиль.")
		return
	}
	offset := 0
	if value := r.URL.Query().Get("offset"); value != "" {
		var err error
		offset, err = strconv.Atoi(value)
		if err != nil || offset < 0 || offset > 10000 {
			sendError(w, 400, "Некорректная страница профиля.")
			return
		}
	}
	ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
	defer cancel()
	result, err := a.readProfile(ctx, hash, offset)
	if errors.Is(err, sql.ErrNoRows) {
		sendError(w, 401, "Войдите, чтобы открыть профиль.")
		return
	}
	if err != nil {
		accountFailure(w, err)
		return
	}
	send(w, 200, result)
}

func (a *accounts) readProfile(ctx context.Context, hash []byte, offset int) (profileResponse, error) {
	const pageSize = 20
	result := profileResponse{Tasks: make([]solvedTask, 0, pageSize)}
	tx, err := a.db.BeginTx(ctx, &sql.TxOptions{Isolation: sql.LevelRepeatableRead, ReadOnly: true})
	if err != nil {
		return result, err
	}
	defer tx.Rollback()
	var id int64
	err = tx.QueryRowContext(ctx, `
		SELECT account.id, account.username FROM lecturemate_accounts account
		JOIN lecturemate_sessions session ON session.account_id = account.id
		WHERE session.token_hash = $1 AND session.expires_at > now()
	`, hash).Scan(&id, &result.Username)
	if err != nil {
		return result, err
	}
	s := &result.Stats
	err = tx.QueryRowContext(ctx, `
		SELECT count(*), COALESCE(sum(points), 0),
			count(*) FILTER (WHERE q.difficulty = 'easy'),
			count(*) FILTER (WHERE q.difficulty = 'medium'),
			count(*) FILTER (WHERE q.difficulty = 'hard')
		FROM lecturemate_solves s JOIN quadratic_equations q ON q.id = s.task_id WHERE s.account_id = $1
	`, id).Scan(&s.Solved, &s.Points, &s.Easy, &s.Medium, &s.Hard)
	if err != nil {
		return result, err
	}
	rows, err := tx.QueryContext(ctx, `
		SELECT q.id, q.equation, q.difficulty, s.points, s.solved_at
		FROM lecturemate_solves s JOIN quadratic_equations q ON q.id = s.task_id WHERE s.account_id = $1
		ORDER BY s.solved_at DESC, s.task_id LIMIT $2 OFFSET $3
	`, id, pageSize, offset)
	if err != nil {
		return result, err
	}
	defer rows.Close()
	for rows.Next() {
		var task solvedTask
		if err := rows.Scan(&task.ID, &task.Equation, &task.Difficulty, &task.Points, &task.SolvedAt); err != nil {
			return result, err
		}
		result.Tasks = append(result.Tasks, task)
	}
	if err := rows.Err(); err != nil {
		return result, err
	}
	result.HasMore = offset+len(result.Tasks) < s.Solved
	return result, tx.Commit()
}
