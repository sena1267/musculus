package store_test

import (
	"database/sql"
	"errors"
	"path/filepath"
	"testing"
	"time"

	"github.com/sena1267/musculus/backend/internal/database"
	"github.com/sena1267/musculus/backend/internal/store"
)

// openDB は、マイグレーションを適用した空の DB を開きます。DB はテストの終わりに閉じます。
func openDB(t *testing.T) *sql.DB {
	t.Helper()
	db, err := database.Open(t.Context(), filepath.Join(t.TempDir(), "test.db"))
	if err != nil {
		t.Fatalf("open database: %v", err)
	}
	t.Cleanup(func() {
		if err := db.Close(); err != nil {
			t.Errorf("close database: %v", err)
		}
	})
	if err := database.Migrate(t.Context(), db); err != nil {
		t.Fatalf("migrate database: %v", err)
	}
	return db
}

func newExerciseStore(t *testing.T) *store.ExerciseStore {
	t.Helper()
	return store.NewExerciseStore(openDB(t))
}

func TestExerciseStore_Create(t *testing.T) {
	t.Parallel()
	s := newExerciseStore(t)

	got, err := s.Create(t.Context(), "ベンチプレス", "胸")
	if err != nil {
		t.Fatalf("Create() error = %v", err)
	}
	if got.ID == "" || got.Name != "ベンチプレス" || got.BodyPart != "胸" {
		t.Errorf("Create() = %+v", got)
	}
	if age := time.Since(got.CreatedAt); age < 0 || age > time.Minute {
		t.Errorf("CreatedAt = %v, want the current time", got.CreatedAt)
	}

	if _, err := s.Create(t.Context(), "ベンチプレス", "胸"); !errors.Is(err, store.ErrConflict) {
		t.Errorf("Create() with a duplicate name: error = %v, want ErrConflict", err)
	}
}

func TestExerciseStore_Get(t *testing.T) {
	t.Parallel()
	s := newExerciseStore(t)

	want, err := s.Create(t.Context(), "スクワット", "脚")
	if err != nil {
		t.Fatalf("Create() error = %v", err)
	}
	got, err := s.Get(t.Context(), want.ID)
	if err != nil {
		t.Fatalf("Get() error = %v", err)
	}
	if got != want {
		t.Errorf("Get() = %+v, want %+v", got, want)
	}

	if _, err := s.Get(t.Context(), "unknown"); !errors.Is(err, store.ErrNotFound) {
		t.Errorf("Get() with an unknown id: error = %v, want ErrNotFound", err)
	}
}

func TestExerciseStore_List(t *testing.T) {
	t.Parallel()
	s := newExerciseStore(t)

	first, err := s.Create(t.Context(), "デッドリフト", "背中")
	if err != nil {
		t.Fatalf("Create() error = %v", err)
	}
	second, err := s.Create(t.Context(), "アームカール", "腕")
	if err != nil {
		t.Fatalf("Create() error = %v", err)
	}

	got, err := s.List(t.Context())
	if err != nil {
		t.Fatalf("List() error = %v", err)
	}
	if len(got) != 2 || got[0] != first || got[1] != second {
		t.Errorf("List() = %+v, want [%+v %+v]", got, first, second)
	}
}
