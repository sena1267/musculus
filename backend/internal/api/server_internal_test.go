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
}
