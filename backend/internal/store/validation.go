package store

import (
	"fmt"
	"maps"
	"slices"
	"strings"
	"unicode/utf8"
)

// Field は、不変条件を持つ項目です。
type Field string

const (
	// FieldExerciseName は種目の名前です。
	FieldExerciseName Field = "exercise.name"
	// FieldExerciseBodyPart は種目の部位です。
	FieldExerciseBodyPart Field = "exercise.bodyPart"
)

// Reason は、不変条件に違反した理由です。
type Reason string

const (
	// ReasonBlank は、値が空か、空白だけであることを表します。
	ReasonBlank Reason = "blank"
	// ReasonTooLong は、値が文字数の上限を超えていることを表します。
	ReasonTooLong Reason = "too_long"
)

// Violation は、1つの項目が1つの不変条件に違反したことを表します。
type Violation struct {
	Field  Field
	Reason Reason
}

// ValidationError は、保存しようとしたデータが不変条件に違反したことを表します。
type ValidationError struct {
	Violations []Violation
}

// Error は、違反した項目と理由を並べた文字列を返します。
func (e *ValidationError) Error() string {
	parts := make([]string, 0, len(e.Violations))
	for _, v := range e.Violations {
		parts = append(parts, fmt.Sprintf("%s: %s", v.Field, v.Reason))
	}
	return "validation failed: " + strings.Join(parts, ", ")
}

var textMaxLength = map[Field]int{
	FieldExerciseName:     50,
	FieldExerciseBodyPart: 20,
}

// Violations は、store が返しうるすべての Violation を返します。
func Violations() []Violation {
	violations := make([]Violation, 0, 2*len(textMaxLength))
	for _, field := range slices.Sorted(maps.Keys(textMaxLength)) {
		violations = append(violations,
			Violation{Field: field, Reason: ReasonBlank},
			Violation{Field: field, Reason: ReasonTooLong},
		)
	}
	return violations
}

type validator struct {
	violations []Violation
}

func (v *validator) text(field Field, value string) {
	switch {
	case strings.TrimSpace(value) == "":
		v.violations = append(v.violations, Violation{Field: field, Reason: ReasonBlank})
	case utf8.RuneCountInString(value) > textMaxLength[field]:
		v.violations = append(v.violations, Violation{Field: field, Reason: ReasonTooLong})
	}
}

func (v *validator) err() error {
	if len(v.violations) == 0 {
		return nil
	}
	return &ValidationError{Violations: v.violations}
}
