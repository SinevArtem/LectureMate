package main

import (
	"context"
	"database/sql"
	"regexp"
	"strings"
	"unicode"
)

type task struct {
	A            int    `json:"-"`
	B            int    `json:"-"`
	C            int    `json:"-"`
	ID           string `json:"id"`
	Equation     string `json:"equation"`
	Difficulty   string `json:"difficulty"`
	Discriminant int    `json:"-"`
}

type taskPage struct {
	Tasks   []task `json:"tasks"`
	HasMore bool   `json:"hasMore"`
}

type catalog interface {
	get(context.Context, string) (task, error)
	list(context.Context, string, string, int) (taskPage, error)
	next(context.Context, string, string) (task, error)
	ready(context.Context) error
}

type postgresCatalog struct{ db *sql.DB }

const publicTaskFields = "id, equation, difficulty"

var taskID = regexp.MustCompile("^q_-?[0-9]{1,2}_-?[0-9]{1,2}_-?[0-9]{1,2}$")
var oldTaskIDs = map[string]string{
	"t21-1": "q_1_-5_6",
	"t21-2": "q_2_-7_3",
	"t21-3": "q_3_10_-8",
	"t21-4": "q_1_6_9",
}

func canonicalID(id string) string {
	if canonical, ok := oldTaskIDs[id]; ok {
		return canonical
	}
	return id
}

func difficultyFilter(difficulty string) any {
	switch difficulty {
	case "easy", "medium", "hard":
		return difficulty
	default:
		return nil
	}
}

func (c postgresCatalog) get(ctx context.Context, id string) (task, error) {
	id = canonicalID(id)
	if !taskID.MatchString(id) {
		return task{}, sql.ErrNoRows
	}
	var result task
	err := c.db.QueryRowContext(ctx, "SELECT "+publicTaskFields+
		", a, b, c, discriminant FROM quadratic_equations WHERE id = $1", id).
		Scan(&result.ID, &result.Equation, &result.Difficulty, &result.A, &result.B, &result.C, &result.Discriminant)
	return result, err
}

func (c postgresCatalog) list(ctx context.Context, difficulty, search string, offset int) (taskPage, error) {
	const pageSize = 24
	query := strings.Map(func(r rune) rune {
		if unicode.IsSpace(r) {
			return -1
		}
		return unicode.ToLower(r)
	}, search)
	query = strings.NewReplacer("-", "−", "^2", "²", "^{2}", "²").Replace(query)
	rows, err := c.db.QueryContext(ctx, "SELECT "+publicTaskFields+" FROM quadratic_equations "+
		"WHERE ($1::text IS NULL OR difficulty = $1) "+
		"AND strpos(replace(replace(equation, ' ', ''), '-', '−'), $2) > 0 "+
		"ORDER BY (CASE difficulty WHEN 'easy' THEN 1 WHEN 'medium' THEN 2 ELSE 3 END), id "+
		"LIMIT $3 OFFSET $4", difficultyFilter(difficulty), query, pageSize+1, offset)
	if err != nil {
		return taskPage{}, err
	}
	defer rows.Close()
	result := taskPage{Tasks: make([]task, 0, pageSize)}
	for rows.Next() {
		if len(result.Tasks) == pageSize {
			result.HasMore = true
			break
		}
		var entry task
		if err := rows.Scan(&entry.ID, &entry.Equation, &entry.Difficulty); err != nil {
			return taskPage{}, err
		}
		result.Tasks = append(result.Tasks, entry)
	}
	return result, rows.Err()
}

func (c postgresCatalog) next(ctx context.Context, difficulty, exclude string) (task, error) {
	var result task
	err := c.db.QueryRowContext(ctx, "SELECT "+publicTaskFields+" FROM quadratic_equations "+
		"WHERE ($1::text IS NULL OR difficulty = $1) AND id <> $2 ORDER BY random() LIMIT 1",
		difficultyFilter(difficulty), canonicalID(exclude)).
		Scan(&result.ID, &result.Equation, &result.Difficulty)
	return result, err
}

func (c postgresCatalog) ready(ctx context.Context) error {
	var id string
	return c.db.QueryRowContext(ctx, "SELECT id FROM quadratic_equations LIMIT 1").Scan(&id)
}
