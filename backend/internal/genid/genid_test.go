package genid_test

import (
	"testing"
	"uuid"

	"github.com/sena1267/musculus/backend/internal/genid"
)

func TestNew(t *testing.T) {
	t.Parallel()

	t.Run("returns UUID v7", func(t *testing.T) {
		t.Parallel()

		got := genid.New()
		if _, err := uuid.Parse(got); err != nil {
			t.Fatalf("New() = %q is not a valid UUID: %v", got, err)
		}
		if version := got[14]; version != '7' {
			t.Errorf("version of %q = %q, want %q", got, version, '7')
		}
	})

	t.Run("returns unique values", func(t *testing.T) {
		t.Parallel()

		first, second := genid.New(), genid.New()
		if first == second {
			t.Errorf("New() returned the same value twice: %q", first)
		}
	})
}
