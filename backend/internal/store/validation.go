package store

import (
	"fmt"
	"strings"
	"time"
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
	// ReasonOutOfRange は、値が範囲の外にあることを表します。
	ReasonOutOfRange Reason = "out_of_range"
	// ReasonTimeOutOfRange は、日時が範囲の外にあることを表します。
	ReasonTimeOutOfRange Reason = "time_out_of_range"
	// ReasonNotFound は、値が指す参照先のデータが存在しないことを表します。
	ReasonNotFound Reason = "not_found"
)

// Violation は、1つの項目が1つの不変条件に違反したことを表します。
type Violation struct {
	Field  Field
	Reason Reason
	// MaxLength は文字数の上限です。Reason が ReasonTooLong のときだけ値を持ちます。
	MaxLength int
	// Min は範囲の下限です。Reason が ReasonOutOfRange のときだけ値を持ちます。
	Min float64
	// Max は範囲の上限です。Reason が ReasonOutOfRange のときだけ値を持ちます。
	Max float64
	// MinTime は日時の範囲の下限（UTC）です。Reason が ReasonTimeOutOfRange のときだけ値を持ちます。
	MinTime time.Time
	// MaxTime は日時の範囲の上限（UTC）です。Reason が ReasonTimeOutOfRange のときだけ値を持ちます。
	MaxTime time.Time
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

type rule interface {
	violations() []Violation
}

var rules []rule

func register[R rule](r R) R {
	rules = append(rules, r)
	return r
}

// Violations は、store が返しうるすべての Violation を返します。
func Violations() []Violation {
	var violations []Violation
	for _, r := range rules {
		violations = append(violations, r.violations()...)
	}
	return violations
}

type textRule struct {
	field     Field
	maxLength int
	required  bool
}

func newRequiredTextRule(field Field, maxLength int) textRule {
	return newTextRule(field, maxLength, true)
}

func newOptionalTextRule(field Field, maxLength int) textRule {
	return newTextRule(field, maxLength, false)
}

func newTextRule(field Field, maxLength int, required bool) textRule {
	rule := textRule{field: field, maxLength: maxLength, required: required}
	rule.mustHaveMaxLength()
	return register(rule)
}

func (r textRule) mustHaveMaxLength() {
	if r.maxLength <= 0 {
		panic(fmt.Sprintf("store: text rule for %q has no max length; create it with newRequiredTextRule or newOptionalTextRule", r.field))
	}
}

func (r textRule) blank() Violation {
	return Violation{Field: r.field, Reason: ReasonBlank}
}

func (r textRule) tooLong() Violation {
	return Violation{Field: r.field, Reason: ReasonTooLong, MaxLength: r.maxLength}
}

func (r textRule) violations() []Violation {
	if r.required {
		return []Violation{r.blank(), r.tooLong()}
	}
	return []Violation{r.tooLong()}
}

type rangeRule struct {
	field Field
	min   float64
	max   float64
}

func newRangeRule(field Field, minValue, maxValue float64) rangeRule {
	rule := rangeRule{field: field, min: minValue, max: maxValue}
	rule.mustHaveRange()
	return register(rule)
}

func (r rangeRule) mustHaveRange() {
	if !(r.min < r.max) {
		panic(fmt.Sprintf("store: range rule for %q has no range; create it with newRangeRule", r.field))
	}
}

func (r rangeRule) outOfRange() Violation {
	return Violation{Field: r.field, Reason: ReasonOutOfRange, Min: r.min, Max: r.max}
}

func (r rangeRule) violations() []Violation {
	return []Violation{r.outOfRange()}
}

type timeRangeRule struct {
	field Field
	min   time.Time
	max   time.Time
}

func newTimeRangeRule(field Field, minTime, maxTime time.Time) timeRangeRule {
	rule := timeRangeRule{field: field, min: minTime.UTC(), max: maxTime.UTC()}
	rule.mustHaveRange()
	return register(rule)
}

func (r timeRangeRule) mustHaveRange() {
	if !r.min.Before(r.max) {
		panic(fmt.Sprintf("store: time range rule for %q has no range; create it with newTimeRangeRule", r.field))
	}
}

func (r timeRangeRule) outOfRange() Violation {
	return Violation{Field: r.field, Reason: ReasonTimeOutOfRange, MinTime: r.min, MaxTime: r.max}
}

func (r timeRangeRule) violations() []Violation {
	return []Violation{r.outOfRange()}
}

type referenceRule struct {
	field Field
}

func newReferenceRule(field Field) referenceRule {
	return register(referenceRule{field: field})
}

func (r referenceRule) notFound() Violation {
	return Violation{Field: r.field, Reason: ReasonNotFound}
}

func (r referenceRule) violations() []Violation {
	return []Violation{r.notFound()}
}

type validator struct {
	violations []Violation
}

func (v *validator) text(rule textRule, value string) string {
	rule.mustHaveMaxLength()
	value = strings.TrimSpace(value)
	switch {
	case value == "":
		if rule.required {
			v.violations = append(v.violations, rule.blank())
		}
	case utf8.RuneCountInString(value) > rule.maxLength:
		v.violations = append(v.violations, rule.tooLong())
	}
	return value
}

func (v *validator) number(rule rangeRule, value float64) {
	rule.mustHaveRange()
	if !(value >= rule.min && value <= rule.max) {
		v.violations = append(v.violations, rule.outOfRange())
	}
}

func (v *validator) time(rule timeRangeRule, value time.Time) time.Time {
	rule.mustHaveRange()
	value = value.UTC().Truncate(time.Second)
	if value.Before(rule.min) || value.After(rule.max) {
		v.violations = append(v.violations, rule.outOfRange())
	}
	return value
}

func (v *validator) err() error {
	if len(v.violations) == 0 {
		return nil
	}
	return &ValidationError{Violations: v.violations}
}
