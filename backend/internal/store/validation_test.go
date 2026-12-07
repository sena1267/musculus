package store_test

import (
	"errors"
	"slices"
	"strings"
	"testing"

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

func TestViolations(t *testing.T) {
	t.Parallel()
	want := []store.Violation{
		{Field: store.FieldExerciseName, Reason: store.ReasonBlank},
		{Field: store.FieldExerciseName, Reason: store.ReasonTooLong, MaxLength: 50},
		{Field: store.FieldExerciseBodyPart, Reason: store.ReasonBlank},
		{Field: store.FieldExerciseBodyPart, Reason: store.ReasonTooLong, MaxLength: 20},
	}
	if got := store.Violations(); !slices.Equal(got, want) {
		t.Errorf("Violations() = %+v, want %+v", got, want)
	}
}
