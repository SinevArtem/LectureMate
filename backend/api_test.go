package main

import (
	"bytes"
	"context"
	"database/sql"
	"encoding/json"
	"image"
	"image/color"
	"image/draw"
	"image/png"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/stdlib"
)

type testCatalog struct {
	err error
}

func (c testCatalog) get(_ context.Context, id string) (task, error) {
	if c.err != nil {
		return task{}, c.err
	}
	switch id {
	case "q_1_-5_6":
		return task{ID: id, Equation: "x² − 5x + 6 = 0", Difficulty: "easy", A: 1, B: -5, C: 6, Discriminant: 1}, nil
	case "q_1_6_9":
		return task{ID: id, Equation: "x² + 6x + 9 = 0", Difficulty: "easy", A: 1, B: 6, C: 9, Discriminant: 0}, nil
	case "oge7_test":
		return task{ID: id, Kind: oge7Kind, Difficulty: "easy", Answer: "2",
			Details: &taskDetails{Prompt: "Выберите верный вариант.", Choices: []string{"3", "5", "7", "9"}}}, nil
	default:
		return task{}, sql.ErrNoRows
	}
}

func (c testCatalog) list(ctx context.Context, _ taskFilter, _ string, _ int) (taskPage, error) {
	item, err := c.get(ctx, "q_1_-5_6")
	return taskPage{Tasks: []task{item}}, err
}

func (c testCatalog) next(ctx context.Context, _ taskFilter, _ string) (task, error) {
	return c.get(ctx, "q_1_6_9")
}

func (c testCatalog) ready(context.Context) error { return c.err }

func boardFixture() *image.RGBA {
	board := image.NewRGBA(image.Rect(0, 0, 400, 260))
	draw.Draw(board, board.Bounds(), image.NewUniform(color.White), image.Point{}, draw.Src)
	return board
}

func ink(board *image.RGBA, rect image.Rectangle) {
	draw.Draw(board, rect, image.NewUniform(color.Black), image.Point{}, draw.Src)
}

func TestBoardRows(t *testing.T) {
	board := boardFixture()
	ink(board, image.Rect(10, 25, 260, 74))
	ink(board, image.Rect(50, 124, 350, 220))
	rows := findRows(board)
	if len(rows) != 2 || rows[0].Min.Y != 25 || rows[1].Min.Y != 124 {
		t.Fatalf("unexpected rows: %v", rows)
	}
	board = boardFixture()
	ink(board, image.Rect(100, 54, 177, 83))
	ink(board, image.Rect(80, 100, 195, 107))
	ink(board, image.Rect(114, 125, 164, 162))
	if rows := findRows(board); len(rows) != 1 {
		t.Fatalf("fraction split into %v", rows)
	}
}

func TestAPI(t *testing.T) {
	ollama := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var payload struct {
			Messages []struct {
				Content string
				Images  [][]byte
			}
		}
		err := json.NewDecoder(r.Body).Decode(&payload)
		if err != nil || len(payload.Messages) != 1 || payload.Messages[0].Content != "Formula Recognition:" ||
			len(payload.Messages[0].Images) != 1 {
			t.Errorf("unexpected OCR request: %v", err)
			w.WriteHeader(400)
			return
		}
		if _, err := decodeBoard(payload.Messages[0].Images[0]); err != nil {
			t.Errorf("invalid cropped image: %v", err)
		}
		_ = json.NewEncoder(w).Encode(map[string]any{
			"message": map[string]string{"content": "\\begin{aligned}D&=25-24\\\\&=1\\\\x_1&=2\\\\x_2&=4\\end{aligned}"},
		})
	}))
	defer ollama.Close()
	app := apiHandler(testCatalog{}, ocrClient{http: ollama.Client(), url: ollama.URL + "/api/chat", model: "test"}, nil)

	for _, path := range []string{"/api/health", "/api/tasks", "/api/tasks/next", "/api/tasks/q_1_-5_6"} {
		w := httptest.NewRecorder()
		app.ServeHTTP(w, httptest.NewRequest("GET", path, nil))
		if w.Code != 200 || strings.Contains(w.Body.String(), "discriminant") {
			t.Fatalf("%s: %d %s", path, w.Code, w.Body)
		}
	}
	for id, status := range map[string]string{"q_1_-5_6": "correct", "q_1_6_9": "incorrect"} {
		req := httptest.NewRequest("POST", "/api/discriminant?task="+id, strings.NewReader("1"))
		req.Header.Set("Content-Type", "text/plain; charset=UTF-8")
		w := httptest.NewRecorder()
		app.ServeHTTP(w, req)
		if w.Code != 200 || !strings.Contains(w.Body.String(), "\"status\":\""+status+"\"") {
			t.Fatalf("%s: %d %s", id, w.Code, w.Body)
		}
	}
	for body, want := range map[string]string{
		`{"value": "2"}`: `"correct":true`,
		`{"value": "1"}`: `"correct":false`,
	} {
		req := httptest.NewRequest("POST", "/api/answer?task=oge7_test", strings.NewReader(body))
		req.Header.Set("Content-Type", "application/json")
		w := httptest.NewRecorder()
		app.ServeHTTP(w, req)
		if w.Code != 200 || !strings.Contains(w.Body.String(), want) {
			t.Fatalf("answer %s: %d %s", body, w.Code, w.Body)
		}
	}
	req := httptest.NewRequest("POST", "/api/answer?task=q_1_-5_6", strings.NewReader(`{"value": "2"}`))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	app.ServeHTTP(w, req)
	if w.Code != 400 {
		t.Fatalf("board-only task answer: %d %s", w.Code, w.Body)
	}
	board := boardFixture()
	ink(board, image.Rect(20, 20, 250, 90))
	var pngData bytes.Buffer
	if err := png.Encode(&pngData, board); err != nil {
		t.Fatal(err)
	}
	req = httptest.NewRequest("POST", "/api/recognize?task=q_1_-5_6", &pngData)
	req.Header.Set("Content-Type", "image/png")
	w = httptest.NewRecorder()
	app.ServeHTTP(w, req)
	var result recognitionResponse
	err := json.Unmarshal(w.Body.Bytes(), &result)
	if w.Code != 200 || err != nil || len(result.Rows) != 4 ||
		result.Rows[0].Status != "correct" || result.Rows[1].Status != "correct" ||
		result.Rows[2].Status != "correct" || result.Rows[3].Status != "incorrect" || result.Rows[3].Line != 4 {
		t.Fatalf("unexpected OCR reply: %d %s", w.Code, w.Body)
	}
}

func TestPostgresCatalog(t *testing.T) {
	dsn := os.Getenv("LECTUREMATE_TEST_DATABASE_URL")
	if dsn == "" {
		t.Skip("set LECTUREMATE_TEST_DATABASE_URL for a catalog seeded with database/init.sql")
	}
	config, err := pgx.ParseConfig(dsn)
	if err != nil {
		t.Fatal("invalid PostgreSQL test configuration")
	}
	db := stdlib.OpenDB(*config)
	defer db.Close()
	c := postgresCatalog{db}
	ctx := t.Context()
	if err := initProfiles(ctx, db); err != nil {
		t.Fatal(err)
	}
	if err := c.ready(ctx); err != nil {
		t.Fatal(err)
	}
	var count int
	if err := db.QueryRowContext(ctx, "SELECT count(*) FROM quadratic_equations").Scan(&count); err != nil || count != 8820 {
		t.Fatalf("catalog: %d rows, %v", count, err)
	}
	entry, err := c.get(ctx, "t21-1")
	if err != nil || entry.ID != "q_1_-5_6" || entry.Discriminant != 1 {
		t.Fatalf("selected task: %#v %v", entry, err)
	}
	page, err := c.list(ctx, taskFilter{kind: quadraticKind, difficulty: "easy"}, "x^2-5x+6=0", 0)
	if err != nil || len(page.Tasks) != 1 || page.Tasks[0].ID != entry.ID {
		t.Fatalf("search: %#v %v", page, err)
	}
	next, err := c.next(ctx, taskFilter{kind: quadraticKind, difficulty: "hard"}, entry.ID)
	if err != nil || next.ID == entry.ID || next.Difficulty != "hard" {
		t.Fatalf("next task: %#v %v", next, err)
	}
	for topic, want := range map[string]int{"common": 8, "decimal": 10, "mixed": 5} {
		page, err := c.list(ctx, taskFilter{kind: oge6Kind, topic: topic}, "", 0)
		if err != nil || len(page.Tasks) != want || page.HasMore {
			t.Fatalf("%s: %d tasks, more=%t, %v", topic, len(page.Tasks), page.HasMore, err)
		}
		for _, item := range page.Tasks {
			if item.Kind != oge6Kind || item.Topic != topic {
				t.Fatalf("wrong section in %s: %#v", topic, item)
			}
			check, err := numericFormula(item.Equation)
			if err != nil {
				t.Fatalf("%s: invalid arithmetic: %v", item.ID, err)
			}
			decimal := check.FloatString(8)
			exact, err := numericFormula(decimal)
			if err != nil || exact.Cmp(check) != 0 {
				t.Fatalf("%s: answer must have a terminating decimal", item.ID)
			}
		}
	}
	next, err = c.next(ctx, taskFilter{kind: oge6Kind, topic: "mixed", difficulty: "hard"}, "oge6_19")
	if err != nil || next.ID != "oge6_23" || next.Kind != oge6Kind || next.Topic != "mixed" {
		t.Fatalf("next OGE task: %#v %v", next, err)
	}

	first, err := c.list(ctx, taskFilter{kind: oge8Kind}, "", 0)
	if err != nil || len(first.Tasks) != 24 || !first.HasMore {
		t.Fatalf("first OGE 8 page: %d tasks, more=%t, %v", len(first.Tasks), first.HasMore, err)
	}
	last, err := c.list(ctx, taskFilter{kind: oge8Kind}, "", 24)
	if err != nil || len(last.Tasks) != 2 || last.HasMore {
		t.Fatalf("last OGE 8 page: %d tasks, more=%t, %v", len(last.Tasks), last.HasMore, err)
	}
	answers := []string{"16", "8", "17/20", "25", "3", "3/8", "7/10", "13", "14", "5", "9", "9", "3",
		"9", "1/5", "-5", "2", "33/2", "18", "16", "1", "2", "54/5", "5/4", "7/2", "5/4"}
	for i, item := range append(first.Tasks, last.Tasks...) {
		value, err := exactArithmetic(item.Equation)
		if err != nil || !value.value.isScalar() || value.value[0].RatString() != answers[i] {
			t.Fatalf("%s: expected %s for %s, got %#v %v", item.ID, answers[i], item.Equation, value, err)
		}
	}
	page, err = c.list(ctx, taskFilter{kind: oge8Kind}, "√81", 0)
	if err != nil || len(page.Tasks) != 1 || page.Tasks[0].ID != "oge8_01" {
		t.Fatalf("radical search: %#v %v", page, err)
	}
}
