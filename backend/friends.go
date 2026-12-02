package main

import (
	"context"
	"database/sql"
	"errors"
	"net/http"
	"regexp"
	"strings"
	"time"
)

type student struct {
	Username        string     `json:"username"`
	AvatarUpdatedAt *time.Time `json:"avatarUpdatedAt"`
}

type friendEntry struct {
	student
	Relationship string `json:"relationship"`
}

const friendColumns = `
	student.username, avatar.updated_at,
	CASE WHEN f.accepted THEN 'friend'
		WHEN f.requested_by = $1 THEN 'outgoing'
		WHEN f.requested_by IS NOT NULL THEN 'incoming'
		ELSE 'none' END
`

func (a *accounts) friends(w http.ResponseWriter, r *http.Request) {
	a.listFriends(w, r, `
		SELECT `+friendColumns+` FROM lecturemate_friendships f
		JOIN lecturemate_accounts student ON student.id =
			CASE WHEN f.lower_id = $1 THEN f.higher_id ELSE f.lower_id END
		LEFT JOIN lecturemate_avatars avatar ON avatar.account_id = student.id
		WHERE f.lower_id = $1 OR f.higher_id = $1
		ORDER BY student.username
	`)
}

func (a *accounts) friendRequests(w http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
	defer cancel()
	id, ok := a.identify(w, r, ctx)
	if !ok {
		return
	}
	var result struct {
		HasIncoming bool `json:"hasIncoming"`
	}
	err := a.db.QueryRowContext(ctx, `
		SELECT EXISTS (
			SELECT 1 FROM lecturemate_friendships
			WHERE (lower_id = $1 OR higher_id = $1) AND requested_by <> $1 AND NOT accepted
		)
	`, id).Scan(&result.HasIncoming)
	if err != nil {
		accountFailure(w, err)
		return
	}
	send(w, 200, result)
}

var loginPrefix = regexp.MustCompile(`^[\p{L}\p{N}_-]{2,30}$`)

func (a *accounts) searchFriends(w http.ResponseWriter, r *http.Request) {
	prefix := strings.ToLower(strings.TrimSpace(r.URL.Query().Get("q")))
	if !loginPrefix.MatchString(prefix) {
		sendError(w, 400, "Введите от 2 до 30 символов логина.")
		return
	}
	a.listFriends(w, r, `
		SELECT `+friendColumns+` FROM lecturemate_accounts student
		LEFT JOIN lecturemate_friendships f
			ON f.lower_id = least($1, student.id) AND f.higher_id = greatest($1, student.id)
		LEFT JOIN lecturemate_avatars avatar ON avatar.account_id = student.id
		WHERE student.id <> $1 AND student.username LIKE $2
		ORDER BY student.username LIMIT 20
	`, strings.ReplaceAll(prefix, "_", `\_`)+"%")
}

func (a *accounts) listFriends(w http.ResponseWriter, r *http.Request, query string, params ...any) {
	ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
	defer cancel()
	id, ok := a.identify(w, r, ctx)
	if !ok {
		return
	}
	rows, err := a.db.QueryContext(ctx, query, append([]any{id}, params...)...)
	if err != nil {
		accountFailure(w, err)
		return
	}
	defer rows.Close()
	result := make([]friendEntry, 0)
	for rows.Next() {
		var entry friendEntry
		if err := rows.Scan(&entry.Username, &entry.AvatarUpdatedAt, &entry.Relationship); err != nil {
			accountFailure(w, err)
			return
		}
		result = append(result, entry)
	}
	if err := rows.Err(); err != nil {
		accountFailure(w, err)
		return
	}
	send(w, 200, result)
}

const requestFriendship = `
	INSERT INTO lecturemate_friendships (lower_id, higher_id, requested_by)
	VALUES (least($1::bigint, $2::bigint), greatest($1::bigint, $2::bigint), $1)
	ON CONFLICT (lower_id, higher_id) DO NOTHING
`

const acceptFriendship = `
	UPDATE lecturemate_friendships SET accepted = true
	WHERE lower_id = least($1::bigint, $2::bigint) AND higher_id = greatest($1::bigint, $2::bigint)
		AND requested_by = $2 AND NOT accepted
`

const deleteFriendship = `
	DELETE FROM lecturemate_friendships
	WHERE lower_id = least($1::bigint, $2::bigint) AND higher_id = greatest($1::bigint, $2::bigint)
`

func (a *accounts) changeFriendship(query string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if !allowAccountRequest(w, r) {
			return
		}
		ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
		defer cancel()
		id, ok := a.identify(w, r, ctx)
		if !ok {
			return
		}
		username := strings.ToLower(r.PathValue("username"))
		if !usernamePattern.MatchString(username) {
			sendError(w, 404, "Ученик не найден.")
			return
		}
		var other int64
		err := a.db.QueryRowContext(ctx, "SELECT id FROM lecturemate_accounts WHERE username = $1", username).Scan(&other)
		switch {
		case errors.Is(err, sql.ErrNoRows):
			sendError(w, 404, "Ученик не найден.")
			return
		case err != nil:
			accountFailure(w, err)
			return
		case id == other:
			sendError(w, 400, "Нельзя добавить себя в друзья.")
			return
		}
		changed, err := a.db.ExecContext(ctx, query, id, other)
		if err != nil {
			accountFailure(w, err)
			return
		}
		if count, _ := changed.RowsAffected(); count == 0 && query == acceptFriendship {
			sendError(w, 409, "Входящая заявка уже недоступна.")
			return
		}
		w.WriteHeader(204)
	}
}
