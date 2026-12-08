package api_test

import (
	"fmt"
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/sena1267/musculus/backend/internal/openapi"
)

// newServerWithExercise は空の DB を使うサーバーと、そこに登録した種目の ID を返します。
func newServerWithExercise(t *testing.T) (server http.Handler, exerciseID string) {
	t.Helper()
	server, _ = newServer(t)
	exercise := request[openapi.Exercise](t, server, http.MethodPost, "/api/exercises", benchPress, http.StatusOK)
	return server, exercise.ID.String()
}

func TestWorkoutSets(t *testing.T) {
	t.Parallel()
	server, exerciseID := newServerWithExercise(t)

	body := fmt.Sprintf(`{"exerciseId":%q,"performedAt":"2026-12-07T09:30:00+09:00","weight":62.5,"reps":10,"memo":" フォームを意識　"}`, exerciseID)
	created := request[openapi.WorkoutSet](t, server, http.MethodPost, "/api/workout-sets", body, http.StatusOK)
	if created.ExerciseId.String() != exerciseID ||
		!created.PerformedAt.Equal(time.Date(2026, 12, 7, 0, 30, 0, 0, time.UTC)) ||
		created.Weight != 62.5 || created.Reps != 10 || created.Memo != "フォームを意識" || created.CreatedAt.IsZero() {
		t.Errorf("created = %+v", created)
	}

	got := request[openapi.WorkoutSet](t, server, http.MethodGet, "/api/workout-sets/"+created.ID.String(), "", http.StatusOK)
	if got != created {
		t.Errorf("got = %+v, want %+v", got, created)
	}
}

func TestWorkoutSets_WithoutMemo(t *testing.T) {
	t.Parallel()
	server, exerciseID := newServerWithExercise(t)

	body := fmt.Sprintf(`{"exerciseId":%q,"performedAt":"2026-12-07T00:00:00Z","weight":0,"reps":15}`, exerciseID)
	created := request[map[string]any](t, server, http.MethodPost, "/api/workout-sets", body, http.StatusOK)
	if memo, ok := created["memo"]; !ok || memo != "" {
		t.Errorf("created = %v, want memo to be an empty string", created)
	}
}

func TestWorkoutSets_List(t *testing.T) {
	t.Parallel()
	server, exerciseID := newServerWithExercise(t)

	create := func(performedAt string) openapi.WorkoutSet {
		t.Helper()
		body := fmt.Sprintf(`{"exerciseId":%q,"performedAt":%q,"weight":60,"reps":10}`, exerciseID, performedAt)
		return request[openapi.WorkoutSet](t, server, http.MethodPost, "/api/workout-sets", body, http.StatusOK)
	}
	earlierFirst := create("2026-12-06T10:00:00Z")
	later := create("2026-12-07T10:00:00Z")
	earlierSecond := create("2026-12-06T19:00:00+09:00")

	list := request[openapi.WorkoutSetList](t, server, http.MethodGet, "/api/workout-sets", "", http.StatusOK)
	want := []openapi.WorkoutSet{later, earlierSecond, earlierFirst}
	if len(list.Items) != len(want) {
		t.Fatalf("list = %+v, want %+v", list.Items, want)
	}
	for i := range want {
		if list.Items[i] != want[i] {
			t.Errorf("list.Items[%d] = %+v, want %+v", i, list.Items[i], want[i])
		}
	}
}

func TestWorkoutSets_Errors(t *testing.T) {
	t.Parallel()

	t.Run("invalid workout set", func(t *testing.T) {
		t.Parallel()
		server, exerciseID := newServerWithExercise(t)
		body := func(weight, reps, memo string) string {
			return fmt.Sprintf(`{"exerciseId":%q,"performedAt":"2026-12-07T00:00:00Z","weight":%s,"reps":%s,"memo":%q}`, exerciseID, weight, reps, memo)
		}
		tests := []struct {
			name string
			body string
			want string
		}{
			{"weight below 0", body("-0.5", "10", ""), "重量は0以上1000以下で入力してください"},
			{"weight above 1000", body("1000.5", "10", ""), "重量は0以上1000以下で入力してください"},
			{"reps of 0", body("60", "0", ""), "回数は1以上1000以下で入力してください"},
			{"reps of 1001", body("60", "1001", ""), "回数は1以上1000以下で入力してください"},
			{"memo of 501 characters", body("60", "10", strings.Repeat("あ", 501)), "メモは500文字以内で入力してください"},
			{"all invalid", body("-1", "0", strings.Repeat("あ", 501)), "重量は0以上1000以下で入力してください、回数は1以上1000以下で入力してください、メモは500文字以内で入力してください"},
		}
		for _, tt := range tests {
			got := request[openapi.Error](t, server, http.MethodPost, "/api/workout-sets", tt.body, http.StatusBadRequest)
			if got.Message != tt.want {
				t.Errorf("%s: message = %q, want %q", tt.name, got.Message, tt.want)
			}
		}
		list := request[openapi.WorkoutSetList](t, server, http.MethodGet, "/api/workout-sets", "", http.StatusOK)
		if len(list.Items) != 0 {
			t.Errorf("list = %+v, want nothing saved", list.Items)
		}
	})

	t.Run("unknown exercise", func(t *testing.T) {
		t.Parallel()
		server, _ := newServer(t)
		body := `{"exerciseId":"01900000-0000-7000-8000-000000000000","performedAt":"2026-12-07T00:00:00Z","weight":60,"reps":10}`
		got := request[openapi.Error](t, server, http.MethodPost, "/api/workout-sets", body, http.StatusBadRequest)
		if want := "指定した種目がありません"; got.Message != want {
			t.Errorf("message = %q, want %q", got.Message, want)
		}
	})

	t.Run("malformed request", func(t *testing.T) {
		t.Parallel()
		server, exerciseID := newServerWithExercise(t)
		tests := []struct {
			name   string
			method string
			path   string
			body   string
		}{
			{"missing performedAt", http.MethodPost, "/api/workout-sets", fmt.Sprintf(`{"exerciseId":%q,"weight":60,"reps":10}`, exerciseID)},
			{"performedAt is not a date-time", http.MethodPost, "/api/workout-sets", fmt.Sprintf(`{"exerciseId":%q,"performedAt":"2026-12-07","weight":60,"reps":10}`, exerciseID)},
			{"reps is not an integer", http.MethodPost, "/api/workout-sets", fmt.Sprintf(`{"exerciseId":%q,"performedAt":"2026-12-07T00:00:00Z","weight":60,"reps":1.5}`, exerciseID)},
			{"exerciseId is not a UUID", http.MethodPost, "/api/workout-sets", `{"exerciseId":"abc","performedAt":"2026-12-07T00:00:00Z","weight":60,"reps":10}`},
			{"id is not a UUID", http.MethodGet, "/api/workout-sets/abc", ""},
		}
		for _, tt := range tests {
			got := request[openapi.Error](t, server, tt.method, tt.path, tt.body, http.StatusBadRequest)
			if got.Message != "リクエストの形式が正しくありません" {
				t.Errorf("%s: message = %q", tt.name, got.Message)
			}
		}
	})

	t.Run("unknown id", func(t *testing.T) {
		t.Parallel()
		server, _ := newServer(t)
		request[openapi.Error](t, server, http.MethodGet, "/api/workout-sets/01900000-0000-7000-8000-000000000000", "", http.StatusNotFound)
	})
}

func TestWorkoutSets_PerformedAtRange(t *testing.T) {
	t.Parallel()

	t.Run("boundaries are saved and read back", func(t *testing.T) {
		t.Parallel()
		for _, performedAt := range []string{"0000-01-01T00:00:00Z", "9999-12-31T23:59:59Z"} {
			server, exerciseID := newServerWithExercise(t)
			body := fmt.Sprintf(`{"exerciseId":%q,"performedAt":%q,"weight":60,"reps":10}`, exerciseID, performedAt)
			created := request[openapi.WorkoutSet](t, server, http.MethodPost, "/api/workout-sets", body, http.StatusOK)
			if got := created.PerformedAt.Format(time.RFC3339); got != performedAt {
				t.Errorf("created performedAt = %s, want %s", got, performedAt)
			}

			got := request[openapi.WorkoutSet](t, server, http.MethodGet, "/api/workout-sets/"+created.ID.String(), "", http.StatusOK)
			if got != created {
				t.Errorf("got = %+v, want %+v", got, created)
			}
			list := request[openapi.WorkoutSetList](t, server, http.MethodGet, "/api/workout-sets", "", http.StatusOK)
			if len(list.Items) != 1 || list.Items[0] != created {
				t.Errorf("list = %+v, want only %+v", list.Items, created)
			}
		}
	})

	t.Run("out of range in UTC", func(t *testing.T) {
		t.Parallel()
		server, exerciseID := newServerWithExercise(t)
		for _, performedAt := range []string{"9999-12-31T23:00:00-05:00", "0000-01-01T00:00:00+09:00"} {
			body := fmt.Sprintf(`{"exerciseId":%q,"performedAt":%q,"weight":60,"reps":10}`, exerciseID, performedAt)
			got := request[openapi.Error](t, server, http.MethodPost, "/api/workout-sets", body, http.StatusBadRequest)
			if want := "日時は0000-01-01T00:00:00Zから9999-12-31T23:59:59Zの間で入力してください"; got.Message != want {
				t.Errorf("%s: message = %q, want %q", performedAt, got.Message, want)
			}
		}
		list := request[openapi.WorkoutSetList](t, server, http.MethodGet, "/api/workout-sets", "", http.StatusOK)
		if len(list.Items) != 0 {
			t.Errorf("list = %+v, want nothing saved", list.Items)
		}
	})
}
