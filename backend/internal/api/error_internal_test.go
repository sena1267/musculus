package api

import (
	"slices"
	"testing"

	"github.com/sena1267/musculus/backend/internal/store"
)

func TestViolationMessage(t *testing.T) {
	t.Parallel()
	violations := store.Violations()

	for _, v := range violations {
		if _, err := violationMessage(v); err != nil {
			t.Errorf("violationMessage(%+v) error = %v", v, err)
		}
	}
	for field := range fieldLabels {
		if !slices.ContainsFunc(violations, func(v store.Violation) bool { return v.Field == field }) {
			t.Errorf("fieldLabels has a label for %q, which store never returns", field)
		}
	}
}
