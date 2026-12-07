package store

import (
	"math"
	"testing"
)

func mustPanic(t *testing.T, name string, f func()) {
	t.Helper()
	defer func() {
		if recover() == nil {
			t.Errorf("%s did not panic", name)
		}
	}()
	f()
}

func TestValidator_Text_PanicsWithoutMaxLength(t *testing.T) {
	t.Parallel()
	mustPanic(t, "text() with a rule not created by a constructor", func() {
		var v validator
		v.text(textRule{field: "test.field"}, "value")
	})
}

func TestNewTextRule_PanicsWithoutMaxLength(t *testing.T) {
	t.Parallel()
	mustPanic(t, "newRequiredTextRule() with max length 0", func() { newRequiredTextRule("test.field", 0) })
	mustPanic(t, "newOptionalTextRule() with max length 0", func() { newOptionalTextRule("test.field", 0) })
}

func TestValidator_Number_PanicsWithoutRange(t *testing.T) {
	t.Parallel()
	mustPanic(t, "number() with a rule not created by newRangeRule", func() {
		var v validator
		v.number(rangeRule{field: "test.field"}, 1)
	})
}

func TestNewRangeRule_PanicsWithoutRange(t *testing.T) {
	t.Parallel()
	mustPanic(t, "newRangeRule() with min equal to max", func() { newRangeRule("test.field", 1, 1) })
	mustPanic(t, "newRangeRule() with min greater than max", func() { newRangeRule("test.field", 2, 1) })
	mustPanic(t, "newRangeRule() with NaN", func() { newRangeRule("test.field", math.NaN(), 1) })
}

func TestValidator_Number_RejectsNaN(t *testing.T) {
	t.Parallel()
	var v validator
	v.number(rangeRule{field: "test.field", min: 0, max: 1}, math.NaN())
	if v.err() == nil {
		t.Error("number() with NaN reported no violation")
	}
}
