package api

import (
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestHandleServerError(t *testing.T) {
	t.Parallel()

	t.Run("unknown error", func(t *testing.T) {
		t.Parallel()
		rec := httptest.NewRecorder()
		req := httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/api/exercises", nil)

		handleServerError(t.Context(), &responseWriter{ResponseWriter: rec}, req, errors.New("secret detail"))

		if rec.Code != http.StatusInternalServerError {
			t.Errorf("status = %d, want %d", rec.Code, http.StatusInternalServerError)
		}
		if got, want := rec.Body.String(), `{"message":"Internal Server Error"}`; got != want {
			t.Errorf("body = %s, want %s", got, want)
		}
	})

	t.Run("after the response started", func(t *testing.T) {
		t.Parallel()
		rec := httptest.NewRecorder()
		req := httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/api/exercises", nil)
		w := &responseWriter{ResponseWriter: rec}
		w.WriteHeader(http.StatusOK)
		if _, err := w.Write([]byte(`{"items":[`)); err != nil {
			t.Fatalf("write: %v", err)
		}

		handleServerError(t.Context(), w, req, errors.New("encode response"))

		if rec.Code != http.StatusOK {
			t.Errorf("status = %d, want %d", rec.Code, http.StatusOK)
		}
		if got, want := rec.Body.String(), `{"items":[`; got != want {
			t.Errorf("body = %s, want %s with nothing added", got, want)
		}
	})
}
