package store

import "testing"

func TestValidator_Text_PanicsWithoutMaxLength(t *testing.T) {
	t.Parallel()
	defer func() {
		if recover() == nil {
			t.Error("text() with a rule not created by newTextRule did not panic")
		}
	}()

	var v validator
	v.text(textRule{field: "test.field"}, "value")
}

func TestNewTextRule_PanicsWithoutMaxLength(t *testing.T) {
	t.Parallel()
	defer func() {
		if recover() == nil {
			t.Error("newTextRule() with max length 0 did not panic")
		}
	}()

	newTextRule("test.field", 0)
}
