package api

import (
	"slices"
	"testing"

	"github.com/sena1267/musculus/backend/internal/store"
)

func TestViolationMessages(t *testing.T) {
	t.Parallel()
	violations := store.Violations()

	for _, v := range violations {
		if violationMessages[v] == "" {
			t.Errorf("violationMessages has no message for %+v", v)
		}
	}
	for v := range violationMessages {
		if !slices.Contains(violations, v) {
			t.Errorf("violationMessages has a message for %+v, which store never returns", v)
		}
	}
}
