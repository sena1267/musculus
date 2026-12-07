package api

import (
	"context"
	"encoding/json"
	"log/slog"
	"net/http"

	"github.com/ogen-go/ogen/ogenerrors"

	"github.com/sena1267/musculus/backend/internal/openapi"
	"github.com/sena1267/musculus/backend/internal/store"
)

const malformedRequestMessage = "リクエストの形式が正しくありません"

// NewServer は exercises と workoutSets を使う API サーバーを作ります。
func NewServer(exercises *store.ExerciseStore, workoutSets *store.WorkoutSetStore) (http.Handler, error) {
	server, err := openapi.NewServer(
		&Handler{exercises: exercises, workoutSets: workoutSets},
		openapi.WithErrorHandler(handleServerError),
		openapi.WithNotFound(handleNotFound),
		openapi.WithMethodNotAllowed(handleMethodNotAllowed),
	)
	if err != nil {
		return nil, err
	}
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		server.ServeHTTP(&responseWriter{ResponseWriter: w}, r)
	}), nil
}

type responseWriter struct {
	http.ResponseWriter
	started bool
}

func (w *responseWriter) WriteHeader(status int) {
	w.started = true
	w.ResponseWriter.WriteHeader(status)
}

func (w *responseWriter) Write(b []byte) (int, error) {
	w.started = true
	return w.ResponseWriter.Write(b)
}

func (w *responseWriter) Unwrap() http.ResponseWriter {
	return w.ResponseWriter
}

func responseStarted(w http.ResponseWriter) bool {
	for {
		switch t := w.(type) {
		case *responseWriter:
			return t.started
		case interface{ Unwrap() http.ResponseWriter }:
			w = t.Unwrap()
		default:
			return false
		}
	}
}

func handleServerError(_ context.Context, w http.ResponseWriter, _ *http.Request, err error) {
	if responseStarted(w) {
		slog.Error("api server error after the response started", "error", err)
		return
	}

	status := ogenerrors.ErrorCode(err)
	if status >= http.StatusInternalServerError {
		slog.Error("api server error", "error", err)
	}

	message := http.StatusText(status)
	if status == http.StatusBadRequest {
		message = malformedRequestMessage
	}
	writeError(w, status, message)
}

func handleNotFound(w http.ResponseWriter, _ *http.Request) {
	writeError(w, http.StatusNotFound, http.StatusText(http.StatusNotFound))
}

func handleMethodNotAllowed(w http.ResponseWriter, r *http.Request, allowed string) {
	if r.Method == http.MethodOptions {
		w.WriteHeader(http.StatusNoContent)
		return
	}
	w.Header().Set("Allow", allowed)
	writeError(w, http.StatusMethodNotAllowed, http.StatusText(http.StatusMethodNotAllowed))
}

func writeError(w http.ResponseWriter, status int, message string) {
	body, err := json.Marshal(openapi.Error{Message: message})
	if err != nil {
		slog.Error("encode error response", "error", err)
	}
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	if _, err := w.Write(body); err != nil {
		slog.Error("write error response", "error", err)
	}
}
