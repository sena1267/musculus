package store_test

import (
	"errors"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/sena1267/musculus/backend/internal/store"
)

func TestExerciseStore_Create_Validation(t *testing.T) {
	t.Parallel()

	var (
		nameBlank       = store.Violation{Field: store.FieldExerciseName, Reason: store.ReasonBlank}
		nameTooLong     = store.Violation{Field: store.FieldExerciseName, Reason: store.ReasonTooLong, MaxLength: 50}
		bodyPartBlank   = store.Violation{Field: store.FieldExerciseBodyPart, Reason: store.ReasonBlank}
		bodyPartTooLong = store.Violation{Field: store.FieldExerciseBodyPart, Reason: store.ReasonTooLong, MaxLength: 20}
	)
	tests := []struct {
		name     string
		exercise string
		bodyPart string
		want     []store.Violation
	}{
		{"name of 50 characters", strings.Repeat("あ", 50), "胸", nil},
		{"name of 50 characters with spaces around", " " + strings.Repeat("あ", 50) + "　", "胸", nil},
		{"body part of 20 characters", "ベンチプレス", strings.Repeat("あ", 20), nil},
		{"empty name", "", "胸", []store.Violation{nameBlank}},
		{"name of spaces", " \t　", "胸", []store.Violation{nameBlank}},
		{"name of 51 characters", strings.Repeat("あ", 51), "胸", []store.Violation{nameTooLong}},
		{"name of 51 spaces", strings.Repeat(" ", 51), "胸", []store.Violation{nameBlank}},
		{"empty body part", "ベンチプレス", "", []store.Violation{bodyPartBlank}},
		{"body part of spaces", "ベンチプレス", " \t　", []store.Violation{bodyPartBlank}},
		{"body part of 21 characters", "ベンチプレス", strings.Repeat("あ", 21), []store.Violation{bodyPartTooLong}},
		{"both invalid", "", strings.Repeat("あ", 21), []store.Violation{nameBlank, bodyPartTooLong}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			s := newExerciseStore(t)

			_, err := s.Create(t.Context(), tt.exercise, tt.bodyPart)
			if tt.want == nil {
				if err != nil {
					t.Fatalf("Create() error = %v", err)
				}
				return
			}
			var validationErr *store.ValidationError
			if !errors.As(err, &validationErr) {
				t.Fatalf("Create() error = %v, want *store.ValidationError", err)
			}
			if !slices.Equal(validationErr.Violations, tt.want) {
				t.Errorf("violations = %+v, want %+v", validationErr.Violations, tt.want)
			}

			list, err := s.List(t.Context())
			if err != nil {
				t.Fatalf("List() error = %v", err)
			}
			if len(list) != 0 {
				t.Errorf("List() = %+v, want nothing saved", list)
			}
		})
	}
}

func TestExerciseStore_Create_TrimsSpaces(t *testing.T) {
	t.Parallel()
	s := newExerciseStore(t)

	got, err := s.Create(t.Context(), " ベンチプレス　", "\t胸 ")
	if err != nil {
		t.Fatalf("Create() error = %v", err)
	}
	if got.Name != "ベンチプレス" || got.BodyPart != "胸" {
		t.Errorf("Create() = %+v, want the spaces around the values removed", got)
	}

	if _, err := s.Create(t.Context(), "ベンチプレス　", "胸"); !errors.Is(err, store.ErrConflict) {
		t.Errorf("Create() with the same name followed by a space: error = %v, want ErrConflict", err)
	}
}

func TestWorkoutSetStore_Create_Validation(t *testing.T) {
	t.Parallel()

	var (
		weightOutOfRange = store.Violation{Field: store.FieldWorkoutSetWeight, Reason: store.ReasonOutOfRange, Min: 0, Max: 1000}
		repsOutOfRange   = store.Violation{Field: store.FieldWorkoutSetReps, Reason: store.ReasonOutOfRange, Min: 1, Max: 1000}
		memoTooLong      = store.Violation{Field: store.FieldWorkoutSetMemo, Reason: store.ReasonTooLong, MaxLength: 500}
	)
	tests := []struct {
		name   string
		weight float64
		reps   int
		memo   string
		want   []store.Violation
	}{
		{"weight of 0", 0, 10, "", nil},
		{"weight of 1000", 1000, 10, "", nil},
		{"weight below 0", -0.5, 10, "", []store.Violation{weightOutOfRange}},
		{"weight above 1000", 1000.5, 10, "", []store.Violation{weightOutOfRange}},
		{"reps of 1", 60, 1, "", nil},
		{"reps of 1000", 60, 1000, "", nil},
		{"reps of 0", 60, 0, "", []store.Violation{repsOutOfRange}},
		{"reps of 1001", 60, 1001, "", []store.Violation{repsOutOfRange}},
		{"memo of 500 characters", 60, 10, strings.Repeat("あ", 500), nil},
		{"memo of 500 characters with spaces around", 60, 10, " " + strings.Repeat("あ", 500) + "　", nil},
		{"memo of 501 characters", 60, 10, strings.Repeat("あ", 501), []store.Violation{memoTooLong}},
		{"all invalid", -1, 0, strings.Repeat("あ", 501), []store.Violation{weightOutOfRange, repsOutOfRange, memoTooLong}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			s, exerciseID := newWorkoutSetStore(t)

			_, err := s.Create(t.Context(), store.NewWorkoutSet{
				ExerciseID:  exerciseID,
				PerformedAt: time.Now(),
				Weight:      tt.weight,
				Reps:        tt.reps,
				Memo:        tt.memo,
			})
			if tt.want == nil {
				if err != nil {
					t.Fatalf("Create() error = %v", err)
				}
				return
			}
			var validationErr *store.ValidationError
			if !errors.As(err, &validationErr) {
				t.Fatalf("Create() error = %v, want *store.ValidationError", err)
			}
			if !slices.Equal(validationErr.Violations, tt.want) {
				t.Errorf("violations = %+v, want %+v", validationErr.Violations, tt.want)
			}

			list, err := s.List(t.Context())
			if err != nil {
				t.Fatalf("List() error = %v", err)
			}
			if len(list) != 0 {
				t.Errorf("List() = %+v, want nothing saved", list)
			}
		})
	}
}

func TestWorkoutSetStore_Create_PerformedAtRange(t *testing.T) {
	t.Parallel()

	var (
		earliest   = time.Date(0, 1, 1, 0, 0, 0, 0, time.UTC)
		latest     = time.Date(9999, 12, 31, 23, 59, 59, 0, time.UTC)
		outOfRange = store.Violation{Field: store.FieldWorkoutSetPerformedAt, Reason: store.ReasonTimeOutOfRange, MinTime: earliest, MaxTime: latest}
	)
	tests := []struct {
		name        string
		performedAt time.Time
		want        time.Time
		violation   bool
	}{
		{"earliest", earliest, earliest, false},
		{"latest", latest, latest, false},
		{"latest with fractional seconds", time.Date(9999, 12, 31, 23, 59, 59, 999_999_999, time.UTC), latest, false},
		{"year 10000 in UTC", time.Date(9999, 12, 31, 23, 0, 0, 0, time.FixedZone("", -5*60*60)), time.Time{}, true},
		{"year -1 in UTC", time.Date(0, 1, 1, 0, 0, 0, 0, time.FixedZone("", 9*60*60)), time.Time{}, true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			s, exerciseID := newWorkoutSetStore(t)

			created, err := s.Create(t.Context(), store.NewWorkoutSet{ExerciseID: exerciseID, PerformedAt: tt.performedAt, Weight: 60, Reps: 10})
			list, listErr := s.List(t.Context())
			if listErr != nil {
				t.Fatalf("List() error = %v", listErr)
			}
			if tt.violation {
				var validationErr *store.ValidationError
				if !errors.As(err, &validationErr) {
					t.Fatalf("Create() error = %v, want *store.ValidationError", err)
				}
				if want := []store.Violation{outOfRange}; !slices.Equal(validationErr.Violations, want) {
					t.Errorf("violations = %+v, want %+v", validationErr.Violations, want)
				}
				if len(list) != 0 {
					t.Errorf("List() = %+v, want nothing saved", list)
				}
				return
			}

			if err != nil {
				t.Fatalf("Create() error = %v", err)
			}
			if created.PerformedAt != tt.want {
				t.Errorf("Create() PerformedAt = %v, want %v", created.PerformedAt, tt.want)
			}
			got, err := s.Get(t.Context(), created.ID)
			if err != nil {
				t.Fatalf("Get() error = %v", err)
			}
			if got != created {
				t.Errorf("Get() = %+v, want %+v", got, created)
			}
			if want := []store.WorkoutSet{created}; !slices.Equal(list, want) {
				t.Errorf("List() = %+v, want %+v", list, want)
			}
		})
	}
}

func TestViolations(t *testing.T) {
	t.Parallel()
	want := []store.Violation{
		{Field: store.FieldExerciseName, Reason: store.ReasonBlank},
		{Field: store.FieldExerciseName, Reason: store.ReasonTooLong, MaxLength: 50},
		{Field: store.FieldExerciseBodyPart, Reason: store.ReasonBlank},
		{Field: store.FieldExerciseBodyPart, Reason: store.ReasonTooLong, MaxLength: 20},
		{Field: store.FieldWorkoutSetExerciseID, Reason: store.ReasonNotFound},
		{
			Field:   store.FieldWorkoutSetPerformedAt,
			Reason:  store.ReasonTimeOutOfRange,
			MinTime: time.Date(0, 1, 1, 0, 0, 0, 0, time.UTC),
			MaxTime: time.Date(9999, 12, 31, 23, 59, 59, 0, time.UTC),
		},
		{Field: store.FieldWorkoutSetWeight, Reason: store.ReasonOutOfRange, Min: 0, Max: 1000},
		{Field: store.FieldWorkoutSetReps, Reason: store.ReasonOutOfRange, Min: 1, Max: 1000},
		{Field: store.FieldWorkoutSetMemo, Reason: store.ReasonTooLong, MaxLength: 500},
	}
	if got := store.Violations(); !slices.Equal(got, want) {
		t.Errorf("Violations() = %+v, want %+v", got, want)
	}
}
