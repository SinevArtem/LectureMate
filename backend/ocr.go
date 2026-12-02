package main

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
)

type ocrClient struct {
	http  *http.Client
	url   string
	model string
}

type apiError struct {
	status  int
	message string
}

func (err *apiError) Error() string { return err.message }

func (o ocrClient) recognize(ctx context.Context, image []byte) ([]string, error) {
	payload, err := json.Marshal(map[string]any{
		"model": o.model, "stream": false,
		"messages": []any{map[string]any{
			"role": "user", "content": "Formula Recognition:", "images": [][]byte{image},
		}},
		"options": map[string]int{"temperature": 0, "num_ctx": 4096, "num_predict": 512},
	})
	if err != nil {
		return nil, err
	}
	request, err := http.NewRequestWithContext(ctx, http.MethodPost, o.url, bytes.NewReader(payload))
	if err != nil {
		return nil, err
	}
	request.Header.Set("Content-Type", "application/json")
	response, err := o.http.Do(request)
	if err != nil {
		return nil, err
	}
	defer response.Body.Close()
	switch response.StatusCode {
	case http.StatusNotFound:
		return nil, &apiError{503, "Модель распознавания ещё не загружена на сервер."}
	case http.StatusOK:
	default:
		return nil, fmt.Errorf("Ollama HTTP %d: %w", response.StatusCode,
			&apiError{502, "Модель не смогла обработать изображение. Попробуйте ещё раз."})
	}

	var result struct {
		Message struct {
			Content string `json:"content"`
		} `json:"message"`
		DoneReason string `json:"done_reason"`
	}
	if err := json.NewDecoder(io.LimitReader(response.Body, 256<<10)).Decode(&result); err != nil {
		return nil, err
	}
	if result.DoneReason == "length" {
		return nil, nil
	}
	return splitOcrLines(result.Message.Content), nil
}

func classifyOcrError(err error) *apiError {
	var known *apiError
	if errors.As(err, &known) {
		return known
	}
	if errors.Is(err, context.DeadlineExceeded) {
		return &apiError{504, "Распознавание заняло слишком много времени. Выделите меньше строк."}
	}
	return &apiError{503, "Сервис распознавания недоступен. Попробуйте позже."}
}
