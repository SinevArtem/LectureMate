package main

import (
	"context"
	"database/sql"
	"encoding/json"
	"regexp"
	"strings"
	"unicode"
)

type task struct {
	A            int          `json:"-"`
	B            int          `json:"-"`
	C            int          `json:"-"`
	ID           string       `json:"id"`
	Equation     string       `json:"equation"`
	Difficulty   string       `json:"difficulty"`
	Kind         string       `json:"kind"`
	Topic        string       `json:"topic,omitempty"`
	Details      *taskDetails `json:"details,omitempty"`
	Answer       string       `json:"-"`
	Discriminant int          `json:"-"`
}

type taskPage struct {
	Tasks   []task `json:"tasks"`
	HasMore bool   `json:"hasMore"`
}

type catalog interface {
	get(context.Context, string) (task, error)
	list(context.Context, taskFilter, string, int) (taskPage, error)
	next(context.Context, taskFilter, string) (task, error)
	ready(context.Context) error
}

type postgresCatalog struct{ db *sql.DB }

const publicTaskFields = "id, equation, difficulty, kind, topic, details"

const (
	quadraticKind = "quadratic"
	oge6Kind      = "oge6"
	oge7Kind      = "oge7"
	oge8Kind      = "oge8"
	oge9Kind      = "oge9"
	oge10Kind     = "oge10"
	oge11Kind     = "oge11"
	oge12Kind     = "oge12"
	oge13Kind     = "oge13"
	oge14Kind     = "oge14"
)

var topicsByKind = map[string][]string{
	quadraticKind: {},
	oge6Kind:      {"common", "decimal", "mixed"},
	oge7Kind:      {"inequalities", "comparison", "number-line"},
	oge8Kind:      {"powers-roots"},
	oge9Kind:      {"linear", "quadratic"},
	oge10Kind:     {"diagrams", "probability", "theorems"},
	oge11Kind:     {"graphs", "transforms"},
	oge12Kind:     {"formulas"},
	oge13Kind:     {"systems"},
	oge14Kind:     {"progressions"},
}

func (t task) isOGE() bool {
	return t.Kind != "" && t.Kind != quadraticKind
}

func (t *task) scan(row interface{ Scan(...any) error }, extra ...any) error {
	var details []byte
	err := row.Scan(append([]any{&t.ID, &t.Equation, &t.Difficulty, &t.Kind, &t.Topic, &details}, extra...)...)
	if err != nil || len(details) == 0 {
		return err
	}
	return json.Unmarshal(details, &t.Details)
}

type taskFilter struct {
	kind, topic, difficulty string
}

var taskID = regexp.MustCompile("^q_-?[0-9]{1,2}_-?[0-9]{1,2}_-?[0-9]{1,2}$")
var ogeTaskID = regexp.MustCompile("^oge(?:[6-9]|1[0-4])_[0-9]{2,3}$")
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
	if ogeTaskID.MatchString(id) {
		var result task
		row := c.db.QueryRowContext(ctx, "SELECT c.id, c.equation, c.difficulty, c.kind, c.topic, c.details, "+
			"COALESCE(p.answer, '') FROM lecturemate_catalog c LEFT JOIN lecturemate_oge_practice p ON p.id = c.id WHERE c.id = $1", id)
		err := result.scan(row, &result.Answer)
		return result, err
	}
	if !taskID.MatchString(id) {
		return task{}, sql.ErrNoRows
	}
	result := task{Kind: quadraticKind}
	err := c.db.QueryRowContext(ctx, "SELECT id, equation, difficulty, a, b, c, discriminant FROM quadratic_equations WHERE id = $1", id).
		Scan(&result.ID, &result.Equation, &result.Difficulty, &result.A, &result.B, &result.C, &result.Discriminant)
	return result, err
}

func (c postgresCatalog) list(ctx context.Context, filter taskFilter, search string, offset int) (taskPage, error) {
	const pageSize = 24
	query := strings.Map(func(r rune) rune {
		if unicode.IsSpace(r) {
			return -1
		}
		return unicode.ToLower(r)
	}, search)
	if filter.kind == oge7Kind || filter.kind == oge8Kind || filter.kind == oge9Kind {
		query = strings.NewReplacer("√", "\\sqrt", "²", "^{2}", "³", "^{3}", "*", "\\cdot", "×", "\\cdot", "÷", "\\div", ":", "\\div", "{,}", ",", ".", ",", "−", "-").Replace(query)
		query = ogeRootSearch.ReplaceAllString(query, "\\sqrt{$1}")
		query = ogeExponentSearch.ReplaceAllString(query, "^{$1}")
	} else {
		query = strings.NewReplacer("-", "−", "^2", "²", "^{2}", "²", ".", ",", "*", "×", ":", "÷").Replace(query)
	}
	rows, err := c.db.QueryContext(ctx, "SELECT "+publicTaskFields+" FROM lecturemate_catalog "+
		"WHERE kind = $1 AND ($2 = '' OR topic = $2) AND ($3::text IS NULL OR difficulty = $3) "+
		"AND (strpos(replace(replace(equation, ' ', ''), '{,}', ','), $4) > 0 "+
		"OR strpos(replace(lower(details->>'prompt'), ' ', ''), $4) > 0) "+
		"ORDER BY (CASE difficulty WHEN 'easy' THEN 1 WHEN 'medium' THEN 2 ELSE 3 END), id "+
		"LIMIT $5 OFFSET $6", filter.kind, filter.topic, difficultyFilter(filter.difficulty), query, pageSize+1, offset)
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
		if err := entry.scan(rows); err != nil {
			return taskPage{}, err
		}
		result.Tasks = append(result.Tasks, entry)
	}
	return result, rows.Err()
}

var ogeRootSearch = regexp.MustCompile(`\\sqrt([0-9]+(?:[.,][0-9]+)?)`)
var ogeExponentSearch = regexp.MustCompile(`\^(-?[0-9]+)`)

func (c postgresCatalog) next(ctx context.Context, filter taskFilter, exclude string) (task, error) {
	var result task
	row := c.db.QueryRowContext(ctx, "SELECT "+publicTaskFields+" FROM lecturemate_catalog "+
		"WHERE kind = $1 AND ($2 = '' OR topic = $2) AND ($3::text IS NULL OR difficulty = $3) AND id <> $4 "+
		"ORDER BY random() LIMIT 1", filter.kind, filter.topic, difficultyFilter(filter.difficulty), canonicalID(exclude))
	err := result.scan(row)
	return result, err
}

func (c postgresCatalog) ready(ctx context.Context) error {
	var id string
	return c.db.QueryRowContext(ctx, "SELECT id FROM quadratic_equations LIMIT 1").Scan(&id)
}
