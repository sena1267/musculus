package store_test

import (
	"errors"
	"slices"
	"testing"
	"time"

	"github.com/sena1267/musculus/backend/internal/store"
)

// newWorkoutSetStore は、空の DB を使う WorkoutSetStore と、その DB に登録した種目の ID を返します。
func newWorkoutSetStore(t *testing.T) (s *store.WorkoutSetStore, exerciseID string) {
	t.Helper()
	db := openDB(t)
	exercise, err := store.NewExerciseStore(db).Create(t.Context(), "ベンチプレス", "胸")
	if err != nil {
		t.Fatalf("create exercise: %v", err)
	}
	return store.NewWorkoutSetStore(db), exercise.ID
}

func TestWorkoutSetStore_Create(t *testing.T) {
	t.Parallel()
	s, exerciseID := newWorkoutSetStore(t)
	jst := time.FixedZone("JST", 9*60*60)

	got, err := s.Create(t.Context(), store.NewWorkoutSet{
		ExerciseID:  exerciseID,
		PerformedAt: time.Date(2026, 12, 7, 9, 30, 15, 500_000_000, jst),
		Weight:      62.5,
		Reps:        10,
		Memo:        " フォームを意識　",
	})
	if err != nil {
		t.Fatalf("Create() error = %v", err)
	}
	want := store.WorkoutSet{
		ID:          got.ID,
		ExerciseID:  exerciseID,
		PerformedAt: time.Date(2026, 12, 7, 0, 30, 15, 0, time.UTC),
		Weight:      62.5,
		Reps:        10,
		Memo:        "フォームを意識",
		CreatedAt:   got.CreatedAt,
	}
	if got.ID == "" || got != want {
		t.Errorf("Create() = %+v, want %+v (performedAt in UTC to the second, memo without spaces around)", got, want)
	}
	if age := time.Since(got.CreatedAt); age < 0 || age > time.Minute {
		t.Errorf("CreatedAt = %v, want the current time", got.CreatedAt)
	}
}

func TestWorkoutSetStore_Create_WithoutMemo(t *testing.T) {
	t.Parallel()
	s, exerciseID := newWorkoutSetStore(t)

	for _, memo := range []string{"", " \t　"} {
		got, err := s.Create(t.Context(), store.NewWorkoutSet{ExerciseID: exerciseID, PerformedAt: time.Now(), Weight: 0, Reps: 1, Memo: memo})
		if err != nil {
			t.Fatalf("Create() with memo %q: error = %v", memo, err)
		}
		if got.Memo != "" {
			t.Errorf("Create() with memo %q: Memo = %q, want empty", memo, got.Memo)
		}
	}
}

func TestWorkoutSetStore_Create_UnknownExercise(t *testing.T) {
	t.Parallel()
	s, _ := newWorkoutSetStore(t)

	_, err := s.Create(t.Context(), store.NewWorkoutSet{ExerciseID: "unknown", PerformedAt: time.Now(), Weight: 60, Reps: 10})
	var validationErr *store.ValidationError
	if !errors.As(err, &validationErr) {
		t.Fatalf("Create() error = %v, want *store.ValidationError", err)
	}
	want := []store.Violation{{Field: store.FieldWorkoutSetExerciseID, Reason: store.ReasonNotFound}}
	if !slices.Equal(validationErr.Violations, want) {
		t.Errorf("violations = %+v, want %+v", validationErr.Violations, want)
	}

	list, err := s.List(t.Context())
	if err != nil {
		t.Fatalf("List() error = %v", err)
	}
	if len(list) != 0 {
		t.Errorf("List() = %+v, want nothing saved", list)
	}
}

func TestWorkoutSetStore_Get(t *testing.T) {
	t.Parallel()
	s, exerciseID := newWorkoutSetStore(t)

	want, err := s.Create(t.Context(), store.NewWorkoutSet{ExerciseID: exerciseID, PerformedAt: time.Now(), Weight: 60, Reps: 10, Memo: "メモ"})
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

func TestWorkoutSetStore_List(t *testing.T) {
	t.Parallel()
	s, exerciseID := newWorkoutSetStore(t)
	earlier := time.Date(2026, 12, 6, 10, 0, 0, 0, time.UTC)
	later := time.Date(2026, 12, 7, 10, 0, 0, 0, time.UTC)

	create := func(performedAt time.Time) store.WorkoutSet {
		t.Helper()
		set, err := s.Create(t.Context(), store.NewWorkoutSet{ExerciseID: exerciseID, PerformedAt: performedAt, Weight: 60, Reps: 10})
		if err != nil {
			t.Fatalf("Create() error = %v", err)
		}
		return set
	}
	earlierFirst := create(earlier)
	laterSet := create(later)
	earlierSecond := create(earlier)

	got, err := s.List(t.Context())
	if err != nil {
		t.Fatalf("List() error = %v", err)
	}
	if want := []store.WorkoutSet{laterSet, earlierSecond, earlierFirst}; !slices.Equal(got, want) {
		t.Errorf("List() = %+v, want %+v (newest performedAt first, then newest registered first)", got, want)
	}
}
