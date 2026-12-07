package database_test

import (
	"bytes"
	"os"
	"os/exec"
	"path/filepath"
	"testing"

	"github.com/sena1267/musculus/backend/internal/database"
)

const childDBDirEnv = "MUSCULUS_TEST_CHILD_DB_DIR"

func TestOpen_ConcurrentProcesses(t *testing.T) {
	if dir := os.Getenv(childDBDirEnv); dir != "" {
		db, err := database.Open(t.Context(), filepath.Join(dir, "test.db"))
		if err != nil {
			t.Fatalf("Open() error = %v", err)
		}
		if err := db.Close(); err != nil {
			t.Fatalf("Close() error = %v", err)
		}
		return
	}
	t.Parallel()

	cacheDir := t.TempDir()
	const processes = 8
	cmds := make([]*exec.Cmd, processes)
	outputs := make([]bytes.Buffer, processes)
	for i := range processes {
		cmd := exec.CommandContext(t.Context(), os.Args[0], "-test.run=^TestOpen_ConcurrentProcesses$")
		cmd.Env = append(os.Environ(), "TURSO_GO_CACHE_DIR="+cacheDir, childDBDirEnv+"="+t.TempDir())
		cmd.Stdout = &outputs[i]
		cmd.Stderr = &outputs[i]
		if err := cmd.Start(); err != nil {
			t.Fatalf("start process %d: %v", i, err)
		}
		cmds[i] = cmd
	}
	for i, cmd := range cmds {
		if err := cmd.Wait(); err != nil {
			t.Errorf("process %d: %v\n%s", i, err, outputs[i].String())
		}
	}
}

func TestOpen_Constraints(t *testing.T) {
	t.Parallel()
	db, err := database.Open(t.Context(), filepath.Join(t.TempDir(), "test.db"))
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
		name       string
		query      string
		unique     bool
		foreignKey bool
	}{
		{"unique", "INSERT INTO parent VALUES ('2', 'a')", true, false},
		{"not null", "INSERT INTO parent VALUES ('2', NULL)", false, false},
		{"foreign key", "INSERT INTO child VALUES ('unknown')", false, true},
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
			if got := database.IsForeignKeyViolation(err); got != tt.foreignKey {
				t.Errorf("IsForeignKeyViolation(%v) = %v, want %v", err, got, tt.foreignKey)
			}
		})
	}
}
