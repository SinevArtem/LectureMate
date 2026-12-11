package main

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"io"
	"log"
	"mime"
	"net/http"
	"net/url"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"time"
)

const (
	maxImageBytes = 8 << 20
	maxRows       = 16
)

type serverAPI struct {
	catalog  catalog
	ocr      ocrClient
	slots    chan struct{}
	accounts *accounts
}

func apiHandler(c catalog, ocr ocrClient, profiles *accounts) http.Handler {
	api := serverAPI{catalog: c, ocr: ocr, slots: make(chan struct{}, 2), accounts: profiles}
	mux := http.NewServeMux()
	mux.HandleFunc("GET /api/health", api.health)
	mux.HandleFunc("GET /api/tasks", api.list)
	mux.HandleFunc("GET /api/tasks/next", api.next)
	mux.HandleFunc("GET /api/tasks/{id}", api.task)
	mux.HandleFunc("POST /api/discriminant", api.manual)
	mux.HandleFunc("POST /api/recognize", api.recognize)
	mux.HandleFunc("POST /api/answer", api.answer)
	if profiles != nil {
		mux.HandleFunc("POST /api/auth/register", profiles.authenticate(true))
		mux.HandleFunc("POST /api/auth/login", profiles.authenticate(false))
		mux.HandleFunc("POST /api/auth/logout", profiles.logout)
		mux.HandleFunc("GET /api/profile", profiles.profile)
		mux.HandleFunc("GET /api/profile/{username}", profiles.profile)
		mux.HandleFunc("PUT /api/profile/avatar", profiles.uploadAvatar)
		mux.HandleFunc("DELETE /api/profile/avatar", profiles.deleteAvatar)
		mux.HandleFunc("GET /api/avatars/{username}", profiles.avatar)
		mux.HandleFunc("GET /api/friends", profiles.friends)
		mux.HandleFunc("GET /api/friends/requests", profiles.friendRequests)
		mux.HandleFunc("GET /api/friends/search", profiles.searchFriends)
		mux.HandleFunc("POST /api/friends/{username}/request", profiles.changeFriendship(requestFriendship))
		mux.HandleFunc("POST /api/friends/{username}/accept", profiles.changeFriendship(acceptFriendship))
		mux.HandleFunc("DELETE /api/friends/{username}", profiles.changeFriendship(deleteFriendship))
	}
	mux.HandleFunc("/", func(w http.ResponseWriter, _ *http.Request) {
		sendError(w, 404, "Маршрут не найден.")
	})
	return mux
}

func send(w http.ResponseWriter, status int, data any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(data); err != nil {
		log.Printf("write response: %v", err)
	}
}

func sendError(w http.ResponseWriter, status int, message string) {
	send(w, status, map[string]string{"error": message})
}

func catalogFailure(w http.ResponseWriter, err error, missing string) {
	if errors.Is(err, sql.ErrNoRows) {
		sendError(w, 404, missing)
		return
	}
	log.Printf("PostgreSQL: %v", err)
	sendError(w, 503, "Каталог PostgreSQL недоступен. Проверьте подключение к базе и её заполнение.")
}

func (a serverAPI) health(w http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithTimeout(r.Context(), 3*time.Second)
	defer cancel()
	if err := a.catalog.ready(ctx); err != nil {
		send(w, 503, map[string]string{
			"backend": "go", "catalog": "unavailable", "error": "Каталог PostgreSQL недоступен.",
		})
		return
	}
	send(w, 200, map[string]string{"backend": "go", "catalog": "ready"})
}

func (a serverAPI) list(w http.ResponseWriter, r *http.Request) {
	query := r.URL.Query()
	filter, ok := readTaskFilter(w, query)
	if !ok {
		return
	}
	offset := 0
	if raw := query.Get("offset"); raw != "" {
		value, err := strconv.Atoi(raw)
		if err != nil || value < 0 || value > 10000 {
			sendError(w, 400, "Некорректная страница каталога.")
			return
		}
		offset = value
	}
	search := []rune(query.Get("q"))
	ctx, cancel := context.WithTimeout(r.Context(), 4*time.Second)
	defer cancel()
	result, err := a.catalog.list(ctx, filter, string(search[:min(len(search), 100)]), offset)
	if err != nil {
		catalogFailure(w, err, "Задачи не найдены в каталоге.")
		return
	}
	send(w, 200, result)
}

func (a serverAPI) next(w http.ResponseWriter, r *http.Request) {
	query := r.URL.Query()
	filter, ok := readTaskFilter(w, query)
	if !ok {
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), 4*time.Second)
	defer cancel()
	result, err := a.catalog.next(ctx, filter, query.Get("exclude"))
	if err != nil {
		catalogFailure(w, err, "Задача не найдена в каталоге.")
		return
	}
	send(w, 200, map[string]task{"task": result})
}

func readTaskFilter(w http.ResponseWriter, query url.Values) (taskFilter, bool) {
	filter := taskFilter{kind: query.Get("kind"), topic: query.Get("topic"), difficulty: query.Get("difficulty")}
	if filter.kind == "" {
		filter.kind = quadraticKind
	}
	topics, known := topicsByKind[filter.kind]
	if !known {
		sendError(w, 400, "Неизвестный раздел каталога.")
		return filter, false
	}
	if filter.topic != "" && !slices.Contains(topics, filter.topic) {
		sendError(w, 400, "Неизвестная тема задания.")
		return filter, false
	}
	return filter, true
}

func (a serverAPI) task(w http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithTimeout(r.Context(), 4*time.Second)
	defer cancel()
	result, err := a.catalog.get(ctx, r.PathValue("id"))
	if err != nil {
		catalogFailure(w, err, "Задача не найдена в каталоге.")
		return
	}
	send(w, 200, map[string]task{"task": result})
}

func (a serverAPI) selectedTask(w http.ResponseWriter, r *http.Request) (task, bool) {
	ctx, cancel := context.WithTimeout(r.Context(), 4*time.Second)
	defer cancel()
	t, err := a.catalog.get(ctx, r.URL.Query().Get("task"))
	if err != nil {
		catalogFailure(w, err, "Сначала выберите задачу из каталога.")
	}
	return t, err == nil
}

var manualInteger = regexp.MustCompile(`^[+-]?[0-9]{1,8}$`)

func (a serverAPI) manual(w http.ResponseWriter, r *http.Request) {
	mediaType, params, _ := mime.ParseMediaType(r.Header.Get("Content-Type"))
	if mediaType != "text/plain" || (params["charset"] != "" && !strings.EqualFold(params["charset"], "utf-8")) {
		sendError(w, 415, "Отправьте значение D текстом.")
		return
	}
	body, err := io.ReadAll(http.MaxBytesReader(w, r.Body, 128))
	value := strings.ReplaceAll(strings.TrimSpace(string(body)), "−", "-")
	if err != nil || !manualInteger.MatchString(value) {
		sendError(w, 400, "Введите целое число, например 16, 0 или −4.")
		return
	}
	t, ok := a.selectedTask(w, r)
	if !ok {
		return
	}
	if t.isOGE() {
		sendError(w, 400, "В этой задаче нужно вычислить значение выражения.")
		return
	}
	row, _ := checkDiscriminant("D = "+value, t.Discriminant, false)
	row.Line = 1
	send(w, 200, recognitionResponse{Rows: []resultRow{row}})
}

type recognitionResponse struct {
	Rows       []resultRow `json:"rows"`
	Error      string      `json:"error,omitempty"`
	Completion *completion `json:"completion,omitempty"`
}

type answerResponse struct {
	Correct    bool        `json:"correct"`
	Message    string      `json:"message,omitempty"`
	Hint       string      `json:"hint,omitempty"`
	Completion *completion `json:"completion,omitempty"`
}

var singleChoiceAnswer = regexp.MustCompile(`^[1-9][0-9]?$`)

// answer accepts a clicked choice for tasks whose answer is a single option
// number (choice tasks with figure-based or statement-based options).
func (a serverAPI) answer(w http.ResponseWriter, r *http.Request) {
	var payload struct {
		Value string `json:"value"`
	}
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 256)).Decode(&payload); err != nil {
		sendError(w, 400, "Отправьте выбранный вариант в формате JSON.")
		return
	}
	t, ok := a.selectedTask(w, r)
	if !ok {
		return
	}
	choices := 0
	if t.Details != nil {
		choices = len(t.Details.Choices)
	}
	answerNumber := 0
	if singleChoiceAnswer.MatchString(t.Answer) {
		answerNumber, _ = strconv.Atoi(t.Answer)
	}
	if choices == 0 || answerNumber < 1 || answerNumber > choices {
		sendError(w, 400, "Эту задачу нужно решить на доске.")
		return
	}
	if strings.TrimSpace(payload.Value) != t.Answer {
		response := answerResponse{Correct: false, Message: "Не совсем. Подумай ещё!"}
		if t.Details != nil {
			response.Hint = t.Details.Hint
		}
		send(w, 200, response)
		return
	}
	result := answerResponse{Correct: true, Completion: &completion{}}
	if a.accounts != nil {
		ctx, cancel := context.WithTimeout(r.Context(), 4*time.Second)
		credit, err := a.accounts.recordSolve(ctx, a.accounts.sessionHash(r), t)
		cancel()
		if err != nil {
			log.Printf("LectureMate score: %v", err)
			result.Completion = nil
			result.Message = "Ответ верный, но сохранить прогресс не удалось. Повторите проверку."
			send(w, 200, result)
			return
		}
		result.Completion = &credit
	}
	send(w, 200, result)
}

type boardReview interface {
	check(string) resultRow
	breakChain()
	solved() bool
}

func (a serverAPI) recognize(w http.ResponseWriter, r *http.Request) {
	mediaType, _, _ := mime.ParseMediaType(r.Header.Get("Content-Type"))
	if mediaType != "image/png" {
		sendError(w, 415, "Отправьте изображение в формате PNG.")
		return
	}
	select {
	case a.slots <- struct{}{}:
		defer func() { <-a.slots }()
	default:
		sendError(w, 429, "Сервис распознавания занят. Попробуйте через несколько секунд.")
		return
	}
	t, ok := a.selectedTask(w, r)
	if !ok {
		return
	}
	review, err := reviewForTask(t)
	if err != nil {
		log.Printf("Invalid exercise %s: %v", t.ID, err)
		sendError(w, 503, "Проверка этой задачи временно недоступна.")
		return
	}
	data, err := io.ReadAll(http.MaxBytesReader(w, r.Body, maxImageBytes))
	if err != nil {
		var limit *http.MaxBytesError
		if errors.As(err, &limit) {
			sendError(w, 413, "Изображение слишком большое. Выделите часть доски.")
		} else {
			sendError(w, 400, "Не удалось получить изображение доски.")
		}
		return
	}
	board, err := decodeBoard(data)
	if err != nil {
		sendError(w, 400, "Не удалось прочитать изображение доски.")
		return
	}
	crops := findRows(board)
	if len(crops) == 0 {
		sendError(w, 422, "На снимке нет видимых записей. Напишите формулу тёмным цветом.")
		return
	}
	if len(crops) > maxRows {
		sendError(w, 422, "На снимке больше "+strconv.Itoa(maxRows)+" строк. Выделите меньшую часть доски.")
		return
	}

	ctx, cancel := context.WithTimeout(r.Context(), 180*time.Second)
	defer cancel()
	result := recognitionResponse{Rows: make([]resultRow, 0, len(crops))}
	for _, crop := range crops {
		if r.Context().Err() != nil {
			return
		}
		image, err := cropFormula(board, crop)
		var lines []string
		if err == nil {
			lines, err = a.ocr.recognize(ctx, image)
		}
		if err != nil {
			if r.Context().Err() != nil {
				return
			}
			log.Printf("OCR: %v", err)
			failure := classifyOcrError(err)
			status := failure.status
			if len(result.Rows) > 0 {
				status = 200
			}
			result.Error = failure.message
			send(w, status, result)
			return
		}
		if len(lines) == 0 {
			lines = []string{""}
		}
		for _, line := range lines {
			if len(result.Rows) == maxRows {
				result.Error = "На снимке больше " + strconv.Itoa(maxRows) + " строк. Выделите оставшиеся строки отдельно."
				send(w, 200, result)
				return
			}
			var row resultRow
			if line == "" {
				row = resultRow{Status: "unreadable", Message: "Не удалось прочитать строку целиком. Выделите её и попробуйте ещё раз."}
				review.breakChain()
			} else {
				row = review.check(line)
			}
			row.Line = len(result.Rows) + 1
			result.Rows = append(result.Rows, row)
		}
	}
	if review.solved() {
		result.Completion = &completion{}
		if a.accounts != nil {
			scoreContext, cancelScore := context.WithTimeout(r.Context(), 4*time.Second)
			credit, err := a.accounts.recordSolve(scoreContext, a.accounts.sessionHash(r), t)
			cancelScore()
			if err != nil {
				log.Printf("LectureMate score: %v", err)
				result.Completion = nil
				result.Error = "Ответ проверен, но сохранить прогресс не удалось. Повторите проверку."
			} else {
				result.Completion = &credit
			}
		}
	}
	send(w, 200, result)
}
