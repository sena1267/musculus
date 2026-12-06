package api_test

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"

	"github.com/sena1267/musculus/backend/internal/api"
	"github.com/sena1267/musculus/backend/internal/database"
	"github.com/sena1267/musculus/backend/internal/openapi"
	"github.com/sena1267/musculus/backend/internal/store"
)

const benchPress = `{"name":"ベンチプレス","bodyPart":"胸"}`

// newServer は空の DB を使うサーバーと、その DB を閉じる関数を返します。
func newServer(t *testing.T) (server http.Handler, closeDB func()) {
	t.Helper()
	db, err := database.Open(t.Context(), filepath.Join(t.TempDir(), "test.db"))
	if err != nil {
		t.Fatalf("open database: %v", err)
	}
	closeDB = func() {
		if err := db.Close(); err != nil {
			t.Errorf("close database: %v", err)
		}
	}
	t.Cleanup(closeDB)
	if err := database.Migrate(t.Context(), db); err != nil {
		t.Fatalf("migrate database: %v", err)
	}
	server, err = openapi.NewServer(api.NewHandler(store.NewExerciseStore(db)))
	if err != nil {
		t.Fatalf("create server: %v", err)
	}
	return server, closeDB
}

// request はリクエストを送り、ステータスコードが wantStatus であることを確かめてから、レスポンスの JSON を T に変換します。
func request[T any](t *testing.T, server http.Handler, method, path, body string, wantStatus int) T {
	t.Helper()
	req := httptest.NewRequestWithContext(t.Context(), method, path, strings.NewReader(body))
	if body != "" {
		req.Header.Set("Content-Type", "application/json")
	}
	rec := httptest.NewRecorder()
	server.ServeHTTP(rec, req)
	if rec.Code != wantStatus {
		t.Fatalf("%s %s: status = %d, want %d (body: %s)", method, path, rec.Code, wantStatus, rec.Body)
	}
	var got T
	if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil {
		t.Fatalf("%s %s: decode %s: %v", method, path, rec.Body, err)
	}
	return got
}

func TestExercises(t *testing.T) {
	t.Parallel()
	server, _ := newServer(t)

	created := request[openapi.Exercise](t, server, http.MethodPost, "/api/exercises", benchPress, http.StatusOK)
	if created.Name != "ベンチプレス" || created.BodyPart != "胸" || created.CreatedAt.IsZero() {
		t.Errorf("created = %+v", created)
	}

	got := request[openapi.Exercise](t, server, http.MethodGet, "/api/exercises/"+created.ID.String(), "", http.StatusOK)
	if got != created {
		t.Errorf("got = %+v, want %+v", got, created)
	}

	list := request[openapi.ExerciseList](t, server, http.MethodGet, "/api/exercises", "", http.StatusOK)
	if len(list.Items) != 1 || list.Items[0] != created {
		t.Errorf("list = %+v, want only %+v", list, created)
	}
}

func TestExercises_Errors(t *testing.T) {
	t.Parallel()

	t.Run("duplicate name", func(t *testing.T) {
		t.Parallel()
		server, _ := newServer(t)
		request[openapi.Exercise](t, server, http.MethodPost, "/api/exercises", benchPress, http.StatusOK)
		request[openapi.Error](t, server, http.MethodPost, "/api/exercises", benchPress, http.StatusConflict)
	})

	t.Run("unknown id", func(t *testing.T) {
		t.Parallel()
		server, _ := newServer(t)
		request[openapi.Error](t, server, http.MethodGet, "/api/exercises/01900000-0000-7000-8000-000000000000", "", http.StatusNotFound)
	})

	t.Run("internal error does not expose details", func(t *testing.T) {
		t.Parallel()
		server, closeDB := newServer(t)
		closeDB()
		got := request[openapi.Error](t, server, http.MethodGet, "/api/exercises", "", http.StatusInternalServerError)
		if strings.Contains(got.Message, "sql") {
			t.Errorf("message = %q, want no internal details", got.Message)
		}
	})
}
