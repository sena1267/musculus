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
	server, err = api.NewServer(store.NewExerciseStore(db), store.NewWorkoutSetStore(db))
	if err != nil {
		t.Fatalf("create server: %v", err)
	}
	return server, closeDB
}

// request はリクエストを送り、ステータスコードが wantStatus であることを確かめてから、レスポンスの JSON を T に変換します。
// body が空でなければ、Content-Type を application/json にします。
func request[T any](t *testing.T, server http.Handler, method, path, body string, wantStatus int) T {
	t.Helper()
	contentType := ""
	if body != "" {
		contentType = "application/json"
	}
	got, _ := requestAs[T](t, server, method, path, contentType, body, wantStatus)
	return got
}

// requestAs は request と同じことを、Content-Type を contentType にして行い、レスポンスのヘッダーも返します。
func requestAs[T any](t *testing.T, server http.Handler, method, path, contentType, body string, wantStatus int) (T, http.Header) {
	t.Helper()
	req := httptest.NewRequestWithContext(t.Context(), method, path, strings.NewReader(body))
	if contentType != "" {
		req.Header.Set("Content-Type", contentType)
	}
	rec := httptest.NewRecorder()
	server.ServeHTTP(rec, req)
	if rec.Code != wantStatus {
		t.Fatalf("%s %s: status = %d, want %d (body: %s)", method, path, rec.Code, wantStatus, rec.Body)
	}
	if strings.HasSuffix(rec.Body.String(), "\n") {
		t.Errorf("%s %s: body %q ends with a newline", method, path, rec.Body)
	}
	var got T
	if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil {
		t.Fatalf("%s %s: decode %s: %v", method, path, rec.Body, err)
	}
	return got, rec.Header()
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

	t.Run("invalid exercise", func(t *testing.T) {
		t.Parallel()
		server, _ := newServer(t)
		tests := []struct {
			name string
			body string
			want string
		}{
			{"empty name", `{"name":"","bodyPart":"胸"}`, "名前を入力してください"},
			{"long name", `{"name":"` + strings.Repeat("あ", 51) + `","bodyPart":"胸"}`, "名前は50文字以内で入力してください"},
			{"blank body part", `{"name":"ベンチプレス","bodyPart":"　"}`, "部位を入力してください"},
			{"long body part", `{"name":"ベンチプレス","bodyPart":"` + strings.Repeat("あ", 21) + `"}`, "部位は20文字以内で入力してください"},
			{"two violations", `{"name":" ","bodyPart":""}`, "名前を入力してください、部位を入力してください"},
		}
		for _, tt := range tests {
			got := request[openapi.Error](t, server, http.MethodPost, "/api/exercises", tt.body, http.StatusBadRequest)
			if got.Message != tt.want {
				t.Errorf("%s: message = %q, want %q", tt.name, got.Message, tt.want)
			}
		}
	})

	t.Run("malformed request", func(t *testing.T) {
		t.Parallel()
		server, _ := newServer(t)
		tests := []struct {
			name   string
			method string
			path   string
			body   string
		}{
			{"broken JSON", http.MethodPost, "/api/exercises", `{"name":`},
			{"missing field", http.MethodPost, "/api/exercises", `{"name":"ベンチプレス"}`},
			{"wrong type", http.MethodPost, "/api/exercises", `{"name":1,"bodyPart":"胸"}`},
			{"id is not a UUID", http.MethodGet, "/api/exercises/abc", ""},
		}
		for _, tt := range tests {
			got := request[openapi.Error](t, server, tt.method, tt.path, tt.body, http.StatusBadRequest)
			if got.Message != "リクエストの形式が正しくありません" {
				t.Errorf("%s: message = %q", tt.name, got.Message)
			}
		}
	})

	t.Run("spaces around values are removed", func(t *testing.T) {
		t.Parallel()
		server, _ := newServer(t)
		created := request[openapi.Exercise](t, server, http.MethodPost, "/api/exercises", `{"name":" ベンチプレス　","bodyPart":" 胸 "}`, http.StatusOK)
		if created.Name != "ベンチプレス" || created.BodyPart != "胸" {
			t.Errorf("created = %+v, want the spaces around the values removed", created)
		}
		request[openapi.Error](t, server, http.MethodPost, "/api/exercises", `{"name":"ベンチプレス　","bodyPart":"胸"}`, http.StatusConflict)
	})

	t.Run("unsupported content type", func(t *testing.T) {
		t.Parallel()
		server, _ := newServer(t)
		got, _ := requestAs[openapi.Error](t, server, http.MethodPost, "/api/exercises", "text/plain", benchPress, http.StatusUnsupportedMediaType)
		if got.Message != "Unsupported Media Type" {
			t.Errorf("message = %q", got.Message)
		}
	})

	t.Run("unknown URL", func(t *testing.T) {
		t.Parallel()
		server, _ := newServer(t)
		for _, path := range []string{"/", "/api/unknown", "/api/exercises/01900000-0000-7000-8000-000000000000/unknown"} {
			got := request[openapi.Error](t, server, http.MethodGet, path, "", http.StatusNotFound)
			if got.Message != "Not Found" {
				t.Errorf("%s: message = %q", path, got.Message)
			}
		}
	})

	t.Run("method not allowed", func(t *testing.T) {
		t.Parallel()
		server, _ := newServer(t)
		got, header := requestAs[openapi.Error](t, server, http.MethodDelete, "/api/exercises", "", "", http.StatusMethodNotAllowed)
		if got.Message != "Method Not Allowed" {
			t.Errorf("message = %q", got.Message)
		}
		if allow := header.Get("Allow"); allow != "GET,POST" {
			t.Errorf("Allow = %q, want %q", allow, "GET,POST")
		}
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
