package httpx

import (
	"encoding/json"
	"log/slog"
	"net/http"

	"classlab/api/internal/platform/logger"
)

type Meta struct {
	Page    int   `json:"page"`
	PerPage int   `json:"per_page"`
	Total   int64 `json:"total"`
}

type ListResponse[T any] struct {
	Data []T  `json:"data"`
	Meta Meta `json:"meta"`
}

type DataResponse[T any] struct {
	Data T `json:"data"`
}

func JSON(w http.ResponseWriter, statusCode int, payload any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(statusCode)
	if payload != nil {
		if err := json.NewEncoder(w).Encode(payload); err != nil {
			slog.Warn("failed to encode response", slog.String("error", err.Error()))
		}
	}
}

func WriteError(w http.ResponseWriter, r *http.Request, err error) {
	reqID := logger.RequestIDFromContext(r.Context())
	statusCode, env := MapError(err, reqID)
	if statusCode >= http.StatusInternalServerError {
		slog.ErrorContext(r.Context(), "unhandled error", slog.String("error", err.Error()))
	}
	JSON(w, statusCode, env)
}

func LogError(r *http.Request, msg string, err error) {
	slog.ErrorContext(r.Context(), msg, slog.String("error", err.Error()))
}
