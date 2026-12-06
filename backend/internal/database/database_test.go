package database_test

import (
	"path/filepath"
	"testing"

	"github.com/sena1267/musculus/backend/internal/database"
)

func TestOpen_Constraints(t *testing.T) {
	t.Parallel()
	db, err := database.Open(t.Context(), "file:"+filepath.Join(t.TempDir(), "test.db"))
	if err != nil {
		t.Fatalf("Open() error = %v", err)
	}
	t.Cleanup(func() {
		if err := db.Close(); err != nil {
			t.Errorf("Close() error = %v", err)
		}
	})
	for _, query := range []string{
		"CREATE TABLE parent (id TEXT NOT NULL PRIMARY KEY, name TEXT NOT NULL UNIQUE)",
		"CREATE TABLE child (parent_id TEXT NOT NULL REFERENCES parent (id))",
		"INSERT INTO parent VALUES ('1', 'a')",
	} {
		if _, err := db.ExecContext(t.Context(), query); err != nil {
			t.Fatalf("%s: %v", query, err)
		}
	}

	tests := []struct {
		name   string
		query  string
		unique bool
	}{
		{"unique", "INSERT INTO parent VALUES ('2', 'a')", true},
		{"not null", "INSERT INTO parent VALUES ('2', NULL)", false},
		{"foreign key", "INSERT INTO child VALUES ('unknown')", false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := db.ExecContext(t.Context(), tt.query)
			if err == nil {
				t.Fatal("error = nil, want a constraint violation")
			}
			if got := database.IsUniqueViolation(err); got != tt.unique {
				t.Errorf("IsUniqueViolation(%v) = %v, want %v", err, got, tt.unique)
			}
		})
	}
}
