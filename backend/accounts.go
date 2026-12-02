package main

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"database/sql"
	_ "embed"
	"encoding/base64"
	"encoding/json"
	"errors"
	"io"
	"log"
	"mime"
	"net/http"
	"regexp"
	"strings"
	"sync"
	"time"
	"unicode/utf8"

	"golang.org/x/crypto/argon2"
)

//go:embed profiles.sql
var profileSchema string

//go:embed oge.sql
var ogeSchema string

const sessionLifetime = 14 * 24 * time.Hour
const passwordSaltSize = 16
const passwordHashSize = passwordSaltSize + 32

type loginWindow struct {
	until    time.Time
	attempts int
}

type accounts struct {
	db          *sql.DB
	secure      bool
	hashSlots   chan struct{}
	avatarSlots chan struct{}
	loginMu     sync.Mutex
	logins      map[string]loginWindow
}

func initProfiles(ctx context.Context, db *sql.DB) error {
	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	if _, err := tx.ExecContext(ctx, "SELECT pg_advisory_xact_lock(47004142)"); err != nil {
		return err
	}
	if _, err := tx.ExecContext(ctx, profileSchema); err != nil {
		return err
	}
	if _, err := tx.ExecContext(ctx, ogeSchema); err != nil {
		return err
	}
	if err := seedOGEPractice(ctx, tx); err != nil {
		return err
	}
	return tx.Commit()
}

func newAccounts(db *sql.DB, secure bool) *accounts {
	return &accounts{
		db: db, secure: secure, hashSlots: make(chan struct{}, 2),
		avatarSlots: make(chan struct{}, 2), logins: make(map[string]loginWindow),
	}
}

var usernamePattern = regexp.MustCompile(`^[\p{L}\p{N}_-]{3,30}$`)

func passwordDigest(password string, salt []byte) []byte {
	return argon2.IDKey([]byte(password), salt, 2, 19*1024, 1, 32)
}

func (a *accounts) allowLogin(name string) bool {
	a.loginMu.Lock()
	defer a.loginMu.Unlock()
	now := time.Now()
	window := a.logins[name]
	if !window.until.After(now) {
		if len(a.logins) >= 4096 {
			for key, existing := range a.logins {
				if !existing.until.After(now) {
					delete(a.logins, key)
				}
			}
			if len(a.logins) >= 4096 {
				return false
			}
		}
		window = loginWindow{until: now.Add(time.Minute)}
	}
	if window.attempts >= 8 {
		return false
	}
	window.attempts++
	a.logins[name] = window
	return true
}

func (a *accounts) cookieName() string {
	if a.secure {
		return "__Host-lecturemate_session"
	}
	return "lecturemate_session"
}

func (a *accounts) sessionHash(r *http.Request) []byte {
	cookie, err := r.Cookie(a.cookieName())
	if err != nil {
		return nil
	}
	b, err := base64.RawURLEncoding.DecodeString(cookie.Value)
	if err != nil || len(b) != 32 {
		return nil
	}
	sum := sha256.Sum256(b)
	return sum[:]
}

func (a *accounts) writeCookie(w http.ResponseWriter, value string, maxAge int) {
	http.SetCookie(w, &http.Cookie{
		Name: a.cookieName(), Value: value, Path: "/", MaxAge: maxAge,
		HttpOnly: true, Secure: a.secure, SameSite: http.SameSiteLaxMode,
	})
}

func allowAccountOrigin(w http.ResponseWriter, r *http.Request) bool {
	site := r.Header.Get("Sec-Fetch-Site")
	if site == "cross-site" || site == "same-site" {
		sendError(w, 403, "Этот запрос разрешён только с сайта LectureMate.")
		return false
	}
	return true
}

func allowAccountRequest(w http.ResponseWriter, r *http.Request) bool {
	if !allowAccountOrigin(w, r) {
		return false
	}
	mediaType, _, _ := mime.ParseMediaType(r.Header.Get("Content-Type"))
	if mediaType != "application/json" {
		sendError(w, 415, "Ожидается запрос в формате JSON.")
		return false
	}
	return true
}

func (a *accounts) identify(w http.ResponseWriter, r *http.Request, ctx context.Context) (int64, bool) {
	hash := a.sessionHash(r)
	var id int64
	if hash != nil {
		err := a.db.QueryRowContext(ctx, `
			SELECT account_id FROM lecturemate_sessions WHERE token_hash = $1 AND expires_at > now()
		`, hash).Scan(&id)
		switch {
		case err == nil:
			return id, true
		case !errors.Is(err, sql.ErrNoRows):
			accountFailure(w, err)
			return 0, false
		}
	}
	sendError(w, 401, "Войдите в профиль.")
	return 0, false
}

func accountFailure(w http.ResponseWriter, err error) {
	log.Printf("LectureMate account: %v", err)
	sendError(w, 503, "Профиль временно недоступен. Попробуйте ещё раз.")
}

func (a *accounts) authenticate(register bool) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if !allowAccountRequest(w, r) {
			return
		}
		var credentials struct {
			Username string `json:"username"`
			Password string `json:"password"`
		}
		decoder := json.NewDecoder(http.MaxBytesReader(w, r.Body, 4096))
		if decoder.Decode(&credentials) != nil || decoder.Decode(new(any)) != io.EOF {
			sendError(w, 400, "Проверьте логин и пароль.")
			return
		}
		user := strings.ToLower(strings.TrimSpace(credentials.Username))
		if !usernamePattern.MatchString(user) || len(credentials.Password) > 256 || credentials.Password == "" {
			sendError(w, 400, "Логин должен содержать от 3 до 30 букв, цифр, дефисов или подчёркиваний.")
			return
		}
		if register && utf8.RuneCountInString(credentials.Password) < 10 {
			sendError(w, 400, "Пароль должен содержать не меньше 10 символов.")
			return
		}
		select {
		case a.hashSlots <- struct{}{}:
			defer func() { <-a.hashSlots }()
		default:
			sendError(w, 429, "Сервис входа занят. Попробуйте через несколько секунд.")
			return
		}
		if !a.allowLogin(user) {
			sendError(w, 429, "Слишком много попыток. Попробуйте через минуту.")
			return
		}
		ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
		defer cancel()
		if err := a.startSession(ctx, w, user, credentials.Password, register); err != nil {
			accountFailure(w, err)
		}
	}
}

func (a *accounts) startSession(ctx context.Context, w http.ResponseWriter, user, password string, register bool) error {
	token := make([]byte, 32)
	if _, err := rand.Read(token); err != nil {
		return err
	}
	hash := sha256.Sum256(token)
	expiry := time.Now().Add(sessionLifetime)
	var id int64
	if register {
		salt := make([]byte, passwordSaltSize, passwordHashSize)
		if _, err := rand.Read(salt); err != nil {
			return err
		}
		hashed := append(salt, passwordDigest(password, salt)...)
		err := a.db.QueryRowContext(ctx, `
			WITH account AS (
				INSERT INTO lecturemate_accounts (username, password_hash) VALUES ($1, $2)
				ON CONFLICT (username) DO NOTHING RETURNING id
			)
			INSERT INTO lecturemate_sessions (token_hash, account_id, expires_at)
			SELECT $3, id, $4 FROM account RETURNING account_id
		`, user, hashed, hash[:], expiry).Scan(&id)
		if errors.Is(err, sql.ErrNoRows) {
			sendError(w, 409, "Такой логин уже занят.")
			return nil
		}
		if err != nil {
			return err
		}
	} else {
		stored := make([]byte, passwordHashSize)
		err := a.db.QueryRowContext(ctx, "SELECT id, password_hash FROM lecturemate_accounts WHERE username = $1", user).
			Scan(&id, &stored)
		if err != nil && !errors.Is(err, sql.ErrNoRows) {
			return err
		}
		match := subtle.ConstantTimeCompare(passwordDigest(password, stored[:passwordSaltSize]), stored[passwordSaltSize:])
		if match != 1 || err != nil {
			sendError(w, 401, "Неверный логин или пароль.")
			return nil
		}
		if _, err := a.db.ExecContext(ctx,
			"INSERT INTO lecturemate_sessions (token_hash, account_id, expires_at) VALUES ($1, $2, $3)",
			hash[:], id, expiry); err != nil {
			return err
		}
	}
	a.loginMu.Lock()
	delete(a.logins, user)
	a.loginMu.Unlock()
	if _, err := a.db.ExecContext(ctx, "DELETE FROM lecturemate_sessions WHERE expires_at <= now()"); err != nil {
		log.Printf("LectureMate session cleanup: %v", err)
	}
	a.writeCookie(w, base64.RawURLEncoding.EncodeToString(token), int(sessionLifetime.Seconds()))
	status := http.StatusOK
	if register {
		status = http.StatusCreated
	}
	send(w, status, map[string]string{"username": user})
	return nil
}

func (a *accounts) logout(w http.ResponseWriter, r *http.Request) {
	if !allowAccountRequest(w, r) {
		return
	}
	if hash := a.sessionHash(r); hash != nil {
		ctx, cancel := context.WithTimeout(r.Context(), 4*time.Second)
		defer cancel()
		if _, err := a.db.ExecContext(ctx, "DELETE FROM lecturemate_sessions WHERE token_hash = $1", hash); err != nil {
			accountFailure(w, err)
			return
		}
	}
	a.writeCookie(w, "", -1)
	w.WriteHeader(http.StatusNoContent)
}
