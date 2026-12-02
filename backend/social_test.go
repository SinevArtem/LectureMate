package main

import (
	"bytes"
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"image"
	"image/jpeg"
	"image/png"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/stdlib"
)

func TestFriendsAvatarsAndActivity(t *testing.T) {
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
	var suffix [6]byte
	if _, err := rand.Read(suffix[:]); err != nil {
		t.Fatal(err)
	}
	prefix := "lm_test_" + hex.EncodeToString(suffix[:])
	alice, boris := prefix+"_а", prefix+"_б"
	defer func() {
		_, err := db.ExecContext(context.Background(), "DELETE FROM lecturemate_accounts WHERE username IN ($1, $2)", alice, boris)
		if err != nil {
			t.Errorf("cleanup: %v", err)
		}
	}()

	api := apiHandler(postgresCatalog{db}, ocrClient{}, newAccounts(db, false))
	request := func(method, path, mime string, body []byte, cookie *http.Cookie, status int) *httptest.ResponseRecorder {
		t.Helper()
		r := httptest.NewRequest(method, path, bytes.NewReader(body))
		if mime != "" {
			r.Header.Set("Content-Type", mime)
		}
		if cookie != nil {
			r.AddCookie(cookie)
		}
		w := httptest.NewRecorder()
		api.ServeHTTP(w, r)
		if w.Code != status {
			t.Fatalf("%s %s: got %d, want %d: %s", method, path, w.Code, status, w.Body)
		}
		return w
	}
	register := func(name string) *http.Cookie {
		body, _ := json.Marshal(map[string]string{"username": name, "password": "test-password-783"})
		w := request("POST", "/api/auth/register", "application/json", body, nil, 201)
		return w.Result().Cookies()[0]
	}
	aliceCookie, borisCookie := register(alice), register(boris)
	target := "/api/profile/" + alice
	avatar := "/api/avatars/" + alice
	search := "/api/friends/search?q=" + strings.ToUpper(prefix)
	readFriends := func(path string, cookie *http.Cookie, name, relationship string) friendEntry {
		t.Helper()
		w := request("GET", path, "", nil, cookie, 200)
		var entries []friendEntry
		if err := json.Unmarshal(w.Body.Bytes(), &entries); err != nil || len(entries) != 1 ||
			entries[0].Username != name || entries[0].Relationship != relationship {
			t.Fatalf("unexpected %s response: %s", path, w.Body)
		}
		return entries[0]
	}
	change := func(method, path string, cookie *http.Cookie, status int) {
		t.Helper()
		request(method, "/api/friends/"+path, "application/json", []byte("{}"), cookie, status)
	}
	checkRequests := func(cookie *http.Cookie, want bool) {
		t.Helper()
		w := request("GET", "/api/friends/requests", "", nil, cookie, 200)
		var result struct {
			HasIncoming bool `json:"hasIncoming"`
		}
		if err := json.Unmarshal(w.Body.Bytes(), &result); err != nil || result.HasIncoming != want {
			t.Fatalf("unexpected incoming request status: %s", w.Body)
		}
	}

	request("GET", search, "", nil, nil, 401)
	request("GET", "/api/friends/requests", "", nil, nil, 401)
	checkRequests(aliceCookie, false)
	if entry := readFriends(search, aliceCookie, boris, "none"); entry.AvatarUpdatedAt != nil {
		t.Fatal("new student unexpectedly has an avatar")
	}
	request("GET", target, "", nil, borisCookie, 404)
	change("POST", alice+"/request", aliceCookie, 400)
	change("POST", boris+"/request", aliceCookie, 204)
	change("POST", boris+"/request", aliceCookie, 204)
	readFriends("/api/friends", aliceCookie, boris, "outgoing")
	readFriends("/api/friends", borisCookie, alice, "incoming")
	checkRequests(aliceCookie, false)
	checkRequests(borisCookie, true)
	change("POST", boris+"/accept", aliceCookie, 409)
	request("GET", target, "", nil, borisCookie, 404)
	change("POST", alice+"/accept", borisCookie, 204)
	checkRequests(borisCookie, false)
	readFriends("/api/friends", aliceCookie, boris, "friend")
	readFriends(search, borisCookie, alice, "friend")

	request("PUT", "/api/profile/avatar", "image/png", []byte("not an image"), aliceCookie, 422)
	var data bytes.Buffer
	if err := png.Encode(&data, image.NewRGBA(image.Rect(0, 0, 600, 400))); err != nil {
		t.Fatal(err)
	}
	request("PUT", "/api/profile/avatar", "image/png", data.Bytes(), nil, 401)
	request("PUT", "/api/profile/avatar", "image/png", data.Bytes(), aliceCookie, 204)
	request("GET", avatar, "", nil, nil, 401)
	response := request("GET", avatar, "", nil, borisCookie, 200)
	configImage, err := jpeg.DecodeConfig(bytes.NewReader(response.Body.Bytes()))
	if err != nil || configImage.Width != 256 || configImage.Height != 256 || response.Header().Get("Content-Type") != "image/jpeg" {
		t.Fatal("avatar was not returned as a square JPEG thumbnail")
	}
	if entry := readFriends(search, borisCookie, alice, "friend"); entry.AvatarUpdatedAt == nil {
		t.Fatal("avatar version missing from search results")
	}

	first := time.Now().UTC().Truncate(24 * time.Hour).Add(-2 * time.Hour)
	second := first.Add(-24 * time.Hour)
	if _, err := db.ExecContext(t.Context(), `
		INSERT INTO lecturemate_solves (account_id, task_id, points, solved_at)
		SELECT id, 'q_1_-5_6', 1, $2::timestamptz FROM lecturemate_accounts WHERE username = $1
		UNION ALL
		SELECT id, 'q_2_-7_3', 2, $3::timestamptz FROM lecturemate_accounts WHERE username = $1
	`, alice, first, second); err != nil {
		t.Fatal(err)
	}
	dateMoscow := first.Add(3 * time.Hour).Format(profileDateFormat)
	w := request("GET", target+"?timeZone=Europe%2FMoscow&day="+dateMoscow, "", nil, borisCookie, 200)
	var profile profileResponse
	if err := json.Unmarshal(w.Body.Bytes(), &profile); err != nil || profile.Username != alice ||
		profile.Activity.Days[dateMoscow] != 1 || len(profile.Activity.Days) != 2 || profile.Stats.Points != 3 ||
		len(profile.Tasks) != 1 || !profile.Tasks[0].SolvedAt.Equal(first) || profile.HasMore {
		t.Fatalf("incorrect Moscow date filtering: %s", w.Body)
	}
	w = request("GET", target+"?timeZone=UTC&day="+dateMoscow, "", nil, borisCookie, 200)
	if err := json.Unmarshal(w.Body.Bytes(), &profile); err != nil || len(profile.Tasks) != 0 {
		t.Fatalf("UTC should have no solves on that date: %s", w.Body)
	}
	w = request("GET", "/api/profile", "", nil, borisCookie, 200)
	if err := json.Unmarshal(w.Body.Bytes(), &profile); err != nil || profile.Stats.Solved != 0 || len(profile.Tasks) != 0 {
		t.Fatalf("solves were not isolated by account: %s", w.Body)
	}
	request("DELETE", "/api/profile/avatar", "application/json", []byte("{}"), aliceCookie, 204)
	request("GET", avatar, "", nil, borisCookie, 404)
	change("DELETE", alice, borisCookie, 204)
	request("GET", target, "", nil, borisCookie, 404)
}
