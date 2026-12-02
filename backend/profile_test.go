package main

import (
	"bytes"
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"image"
	"image/png"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/stdlib"
)

func TestSolvedRequiresCompleteAnswer(t *testing.T) {
	s := solutionReview{task: task{A: 1, B: -5, C: 6, Discriminant: 1}}
	for _, line := range []string{"D=1", "x_1=3", "x_2=3", "x_2=4"} {
		s.check(line)
		if s.solved() {
			t.Fatalf("premature completion after %q", line)
		}
	}
	s.check("x_2=2")
	if !s.solved() {
		t.Fatal("two distinct correct roots did not complete the task")
	}
	s.check("x_1=0")
	if s.solved() {
		t.Fatal("an incorrect replacement root still completed the task")
	}
	s.check("x=\\frac{5\\pm1}{2}")
	if !s.solved() {
		t.Fatal("a checked pair with ± did not complete the task")
	}

	s = solutionReview{task: task{A: 1, B: 6, C: 9, Discriminant: 0}}
	s.check("x_1=x_2=-3")
	if !s.solved() {
		t.Fatal("a repeated root did not complete the task")
	}
	s = solutionReview{task: task{A: 1, B: 0, C: 1, Discriminant: -4}}
	s.check("D<0")
	if s.solved() {
		t.Fatal("a negative discriminant is not an explicit answer about the roots")
	}
	s.check("x \\in \\varnothing")
	if !s.solved() {
		t.Fatal("a correct empty solution set did not complete the task")
	}
}

func TestProfileAndScoring(t *testing.T) {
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
	if err := initProfiles(t.Context(), db); err != nil {
		t.Fatal(err)
	}
	if err := initProfiles(t.Context(), db); err != nil {
		t.Fatal("migration should be repeatable:", err)
	}
	nameBytes := make([]byte, 8)
	if _, err := rand.Read(nameBytes); err != nil {
		t.Fatal(err)
	}
	name := "lm_test_" + hex.EncodeToString(nameBytes)
	defer func() {
		if _, err := db.ExecContext(context.Background(), "DELETE FROM lecturemate_accounts WHERE username = $1", name); err != nil {
			t.Errorf("cleanup: %v", err)
		}
	}()
	pass := "test-password-783"
	credentials, _ := json.Marshal(map[string]string{"username": name, "password": pass})

	replies := make(chan string, 1)
	ollama := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		_ = json.NewEncoder(w).Encode(map[string]any{
			"message": map[string]string{"content": <-replies},
		})
	}))
	defer ollama.Close()
	api := apiHandler(postgresCatalog{db}, ocrClient{http: ollama.Client(), url: ollama.URL, model: "test"}, newAccounts(db, true))
	asJSON := func(path string, body []byte, cookie *http.Cookie) *httptest.ResponseRecorder {
		r := httptest.NewRequest("POST", path, bytes.NewReader(body))
		r.Header.Set("Content-Type", "application/json")
		if cookie != nil {
			r.AddCookie(cookie)
		}
		w := httptest.NewRecorder()
		api.ServeHTTP(w, r)
		return w
	}
	created := asJSON("/api/auth/register", credentials, nil)
	if created.Code != 201 || len(created.Result().Cookies()) != 1 {
		t.Fatalf("register: %d %s", created.Code, created.Body)
	}
	cookie := created.Result().Cookies()[0]
	if !cookie.HttpOnly || !cookie.Secure || cookie.SameSite != http.SameSiteLaxMode {
		t.Fatalf("session is missing cookie protections")
	}
	if duplicate := asJSON("/api/auth/register", credentials, nil); duplicate.Code != 409 {
		t.Fatalf("duplicate login register: %d %s", duplicate.Code, duplicate.Body)
	}
	badPassword, _ := json.Marshal(map[string]string{"username": name, "password": "wrong-password-783"})
	if wrong := asJSON("/api/auth/login", badPassword, nil); wrong.Code != 401 {
		t.Fatalf("bad password: %d %s", wrong.Code, wrong.Body)
	}

	board := boardFixture()
	ink(board, image.Rect(20, 20, 250, 90))
	var pngData bytes.Buffer
	if err := png.Encode(&pngData, board); err != nil {
		t.Fatal(err)
	}
	recognize := func(taskID, latex string, cookie *http.Cookie) *completion {
		replies <- latex
		r := httptest.NewRequest("POST", "/api/recognize?task="+taskID, bytes.NewReader(pngData.Bytes()))
		r.Header.Set("Content-Type", "image/png")
		if cookie != nil {
			r.AddCookie(cookie)
		}
		w := httptest.NewRecorder()
		api.ServeHTTP(w, r)
		var result recognitionResponse
		if err := json.Unmarshal(w.Body.Bytes(), &result); w.Code != 200 || err != nil || result.Error != "" {
			t.Fatalf("recognize: %d %s", w.Code, w.Body)
		}
		return result.Completion
	}
	easy := "q_1_-5_6"
	if value := recognize(easy, "D=1", cookie); value != nil {
		t.Fatal("only D must not award points")
	}
	if value := recognize(easy, "x_1=3\\\\x_2=0", cookie); value != nil {
		t.Fatal("an incorrect second root must not award points")
	}
	if value := recognize(easy, "x_1=3\\\\x_2=2", nil); value == nil || value.Saved || value.Points != 0 {
		t.Fatal("guest should get validation but no points", value)
	}
	if value := recognize("oge6_01", `\frac{3}{8}+\frac{5}{16}=\frac{11}{16}`, cookie); value != nil {
		t.Fatal("an ordinary fraction is not a blank-compatible final answer")
	}
	for _, tt := range []struct {
		task, answer string
		points       int
	}{
		{easy, "x_1=3\\\\x_2=2", 1},
		{easy, "x_1=3\\\\x_2=2", 0},
		{"q_2_-7_3", "x_1=3\\\\x_2=1/2", 2},
		{"q_1_0_1", "нет действительных корней", 3},
		{"oge6_01", `\begin{aligned}\frac{3}{8}+\frac{5}{16}&=\frac{6+5}{16}\\&=\frac{11}{16}\\\text{Ответ: } 0{,}6875\end{aligned}`, 1},
		{"oge6_01", "0,6875", 0},
		{"oge8_09", `\sqrt{7}\cdot\sqrt{28}=\sqrt{196}=14`, 2},
		{"oge8_09", "14", 0},
	} {
		value := recognize(tt.task, tt.answer, cookie)
		if value == nil || !value.Saved || value.Points != tt.points {
			t.Fatalf("%s: got %#v, want %d", tt.task, value, tt.points)
		}
	}

	read := func(cookie *http.Cookie) *httptest.ResponseRecorder {
		r := httptest.NewRequest("GET", "/api/profile", nil)
		r.AddCookie(cookie)
		w := httptest.NewRecorder()
		api.ServeHTTP(w, r)
		return w
	}
	if logout := asJSON("/api/auth/logout", []byte("{}"), cookie); logout.Code != 204 {
		t.Fatalf("logout: %d %s", logout.Code, logout.Body)
	}
	if result := read(cookie); result.Code != 401 {
		t.Fatal("revoked session still has access")
	}
	login := asJSON("/api/auth/login", credentials, nil)
	if login.Code != 200 || len(login.Result().Cookies()) != 1 {
		t.Fatalf("login: %d %s", login.Code, login.Body)
	}
	if strings.Contains(login.Body.String(), pass) {
		t.Fatal("password was returned in response")
	}
	w := read(login.Result().Cookies()[0])
	var result profileResponse
	if err := json.Unmarshal(w.Body.Bytes(), &result); w.Code != 200 || err != nil {
		t.Fatalf("profile: %d %s", w.Code, w.Body)
	}
	if result.Username != name || result.Stats != (profileStats{Solved: 5, Points: 9, Easy: 2, Medium: 2, Hard: 1}) ||
		len(result.Tasks) != 5 || result.Tasks[0].Kind != oge8Kind || result.Tasks[0].Topic != "powers-roots" ||
		result.Tasks[1].Kind != oge6Kind {
		t.Fatalf("unexpected profile: %#v", result)
	}
	cookie = login.Result().Cookies()[0]
	if value := recognize("oge7_001", "2", cookie); value != nil {
		t.Fatal("an incorrect choice must not award points")
	}
	if value := recognize("oge9_110", "x_1=-6\\\\x_2=5", cookie); value != nil {
		t.Fatal("exam quadratic requires the blank-compatible answer")
	}
	for _, exercise := range []struct {
		id, work string
		points   int
	}{
		{"oge7_001", `-30<a<-29\\1`, 1},
		{"oge9_001", `6x=-105\\x=-17,5`, 1},
		{"oge9_110", `x_1=-6\\x_2=5\\-65`, 2},
		{"oge10_001", `P(A)=0,14\\P=\frac{29}{100}=0,29`, 1},
		{"oge10_001", "0,29", 0},
	} {
		value := recognize(exercise.id, exercise.work, cookie)
		if value == nil || !value.Saved || value.Points != exercise.points {
			t.Fatalf("%s: got %#v, want %d", exercise.id, value, exercise.points)
		}
	}
	w = read(cookie)
	if err := json.Unmarshal(w.Body.Bytes(), &result); w.Code != 200 || err != nil || result.Stats.Solved != 9 || result.Stats.Points != 14 ||
		result.Tasks[0].Kind != oge10Kind || result.Tasks[0].Details.Figure.Kind != "venn" {
		t.Fatalf("unexpected exam task stats: %s", w.Body)
	}
}
