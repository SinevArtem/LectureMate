package main

import (
	"bytes"
	"context"
	"database/sql"
	"errors"
	"image"
	"image/draw"
	"image/jpeg"
	_ "image/png"
	"io"
	"mime"
	"net/http"
	"strings"
	"time"
)

const avatarUploadLimit = 4 << 20

func (a *accounts) uploadAvatar(w http.ResponseWriter, r *http.Request) {
	if !allowAccountOrigin(w, r) {
		return
	}
	mediaType, _, _ := mime.ParseMediaType(r.Header.Get("Content-Type"))
	if mediaType != "image/jpeg" && mediaType != "image/png" {
		sendError(w, 415, "Выберите изображение JPEG или PNG.")
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), 15*time.Second)
	defer cancel()
	id, ok := a.identify(w, r, ctx)
	if !ok {
		return
	}
	select {
	case a.avatarSlots <- struct{}{}:
		defer func() { <-a.avatarSlots }()
	default:
		sendError(w, 503, "Загрузка изображений занята. Попробуйте ещё раз.")
		return
	}
	data, err := io.ReadAll(http.MaxBytesReader(w, r.Body, avatarUploadLimit))
	if err != nil {
		var tooLarge *http.MaxBytesError
		if errors.As(err, &tooLarge) {
			sendError(w, 413, "Аватарка должна занимать не больше 4 МБ.")
			return
		}
		sendError(w, 400, "Не удалось прочитать файл.")
		return
	}
	config, format, err := image.DecodeConfig(bytes.NewReader(data))
	if err != nil || mediaType != "image/"+format {
		sendError(w, 422, "Не удалось открыть изображение. Выберите JPEG или PNG.")
		return
	}
	if config.Width < 1 || config.Height < 1 || config.Width > 6000 || config.Height > 6000 ||
		config.Width*config.Height > 16_000_000 {
		sendError(w, 422, "Изображение слишком большое. Выберите файл до 16 мегапикселей.")
		return
	}
	source, _, err := image.Decode(bytes.NewReader(data))
	if err != nil {
		sendError(w, 422, "Не удалось открыть изображение.")
		return
	}
	var result bytes.Buffer
	if err := jpeg.Encode(&result, avatarThumbnail(source), &jpeg.Options{Quality: 88}); err != nil {
		accountFailure(w, err)
		return
	}
	_, err = a.db.ExecContext(ctx, `
		INSERT INTO lecturemate_avatars (account_id, image) VALUES ($1, $2)
		ON CONFLICT (account_id) DO UPDATE SET image = EXCLUDED.image, updated_at = clock_timestamp()
	`, id, result.Bytes())
	if err != nil {
		accountFailure(w, err)
		return
	}
	w.WriteHeader(204)
}

func avatarThumbnail(source image.Image) *image.RGBA {
	bounds := source.Bounds()
	side := min(bounds.Dx(), bounds.Dy())
	size := min(side, 256)
	startX := bounds.Min.X + (bounds.Dx()-side)/2
	startY := bounds.Min.Y + (bounds.Dy()-side)/2
	thumbnail := image.NewRGBA(image.Rect(0, 0, size, size))
	draw.Draw(thumbnail, thumbnail.Bounds(), image.White, image.Point{}, draw.Src)
	for y := range size {
		for x := range size {
			sample := image.Pt(startX+(2*x+1)*side/(2*size), startY+(2*y+1)*side/(2*size))
			draw.Draw(thumbnail, image.Rect(x, y, x+1, y+1), source, sample, draw.Over)
		}
	}
	return thumbnail
}

func (a *accounts) deleteAvatar(w http.ResponseWriter, r *http.Request) {
	if !allowAccountRequest(w, r) {
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
	defer cancel()
	id, ok := a.identify(w, r, ctx)
	if !ok {
		return
	}
	if _, err := a.db.ExecContext(ctx, "DELETE FROM lecturemate_avatars WHERE account_id = $1", id); err != nil {
		accountFailure(w, err)
		return
	}
	w.WriteHeader(204)
}

func (a *accounts) avatar(w http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
	defer cancel()
	if _, ok := a.identify(w, r, ctx); !ok {
		return
	}
	var data []byte
	err := a.db.QueryRowContext(ctx, `
		SELECT avatar.image FROM lecturemate_avatars avatar
		JOIN lecturemate_accounts account ON account.id = avatar.account_id WHERE account.username = $1
	`, strings.ToLower(r.PathValue("username"))).Scan(&data)
	switch {
	case errors.Is(err, sql.ErrNoRows):
		sendError(w, 404, "Аватарка не найдена.")
	case err != nil:
		accountFailure(w, err)
	default:
		w.Header().Set("Content-Type", "image/jpeg")
		w.Header().Set("Cache-Control", "private, no-store")
		w.Header().Set("X-Content-Type-Options", "nosniff")
		_, _ = w.Write(data)
	}
}
