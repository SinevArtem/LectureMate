package main

import (
	"context"
	"log"
	"net"
	"net/http"
	"os"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/stdlib"
)

func env(key, fallback string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return fallback
}

func main() {
	config, err := pgx.ParseConfig(os.Getenv("DATABASE_URL"))
	if err != nil {
		log.Fatal("Некорректные параметры подключения к PostgreSQL.")
	}
	config.ConnectTimeout = 3 * time.Second
	db := stdlib.OpenDB(*config)
	defer db.Close()
	db.SetMaxOpenConns(5)
	db.SetMaxIdleConns(2)
	ctx, cancel := context.WithTimeout(context.Background(), 12*time.Second)
	err = initProfiles(ctx, db)
	cancel()
	if err != nil {
		log.Fatalf("Не удалось подготовить каталог и таблицы профилей: %v", err)
	}
	profiles := newAccounts(db, env("LECTUREMATE_SECURE_COOKIES", "0") == "1")
	ocr := ocrClient{
		http:  &http.Client{Timeout: 180 * time.Second},
		url:   strings.TrimRight(env("OLLAMA_URL", "http://127.0.0.1:11434"), "/") + "/api/chat",
		model: env("OCR_MODEL", "glm-ocr:bf16"),
	}
	address := net.JoinHostPort(env("LECTUREMATE_HOST", "127.0.0.1"), env("PORT", "8787"))
	server := http.Server{
		Addr: address, Handler: apiHandler(postgresCatalog{db}, ocr, profiles),
		ReadHeaderTimeout: 5 * time.Second, ReadTimeout: 20 * time.Second,
		WriteTimeout: 205 * time.Second, IdleTimeout: 30 * time.Second,
	}
	log.Printf("LectureMate Go API: http://%s", address)
	log.Fatal(server.ListenAndServe())
}
