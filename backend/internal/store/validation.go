package store

import (
	"fmt"
	"strings"
	"unicode/utf8"
)

// Field は、不変条件を持つ項目です。
type Field string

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
	// MaxLength は文字数の上限です。Reason が ReasonTooLong のときだけ値を持ちます。
	MaxLength int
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

type textRule struct {
	field     Field
	maxLength int
}

var textRules []textRule

func newTextRule(field Field, maxLength int) textRule {
	rule := textRule{field: field, maxLength: maxLength}
	rule.mustHaveMaxLength()
	textRules = append(textRules, rule)
	return rule
}

func (r textRule) mustHaveMaxLength() {
	if r.maxLength <= 0 {
		panic(fmt.Sprintf("store: text rule for %q has no max length; create it with newTextRule", r.field))
	}
}

func (r textRule) blank() Violation {
	return Violation{Field: r.field, Reason: ReasonBlank}
}

func (r textRule) tooLong() Violation {
	return Violation{Field: r.field, Reason: ReasonTooLong, MaxLength: r.maxLength}
}

// Violations は、store が返しうるすべての Violation を返します。
func Violations() []Violation {
	violations := make([]Violation, 0, 2*len(textRules))
	for _, rule := range textRules {
		violations = append(violations, rule.blank(), rule.tooLong())
	}
	return violations
}

type validator struct {
	violations []Violation
}

func (v *validator) text(rule textRule, value string) string {
	rule.mustHaveMaxLength()
	value = strings.TrimSpace(value)
	switch {
	case value == "":
		v.violations = append(v.violations, rule.blank())
	case utf8.RuneCountInString(value) > rule.maxLength:
		v.violations = append(v.violations, rule.tooLong())
	}
	return value
}

func (v *validator) err() error {
	if len(v.violations) == 0 {
		return nil
	}
	return &ValidationError{Violations: v.violations}
}
