package api_test

import (
	"errors"
	"net/http"
	"net/http/httptest"
	"slices"
	"testing"
)

// failingWriter は、Write が必ず失敗する http.ResponseWriter です。WriteHeader と Write の呼び出しを記録します。
type failingWriter struct {
	header   http.Header
	statuses []int
	writes   int
}

func (w *failingWriter) Header() http.Header {
	return w.header
}

func (w *failingWriter) WriteHeader(status int) {
	w.statuses = append(w.statuses, status)
}

func (w *failingWriter) Write([]byte) (int, error) {
	w.writes++
	return 0, errors.New("connection closed")
}

func TestServer_ErrorAfterResponseStarted(t *testing.T) {
	t.Parallel()
	server, _ := newServer(t)
	w := &failingWriter{header: http.Header{}}
	req := httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/api/exercises", nil)

	server.ServeHTTP(w, req)

	if want := []int{http.StatusOK}; !slices.Equal(w.statuses, want) {
		t.Errorf("WriteHeader calls = %v, want %v", w.statuses, want)
	}
	if w.writes != 1 {
		t.Errorf("Write calls = %d, want 1 with no error body added", w.writes)
	}
}
