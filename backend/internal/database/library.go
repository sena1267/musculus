package database

import (
	"cmp"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"syscall"

	tursolibs "github.com/tursodatabase/turso-go-platform-libs"
	turso "turso.tech/database/tursogo"
)

func loadLibrary() (err error) {
	userCacheDir, err := os.UserCacheDir()
	if err != nil {
		userCacheDir = os.TempDir()
	}
	cacheDir := cmp.Or(os.Getenv("TURSO_GO_CACHE_DIR"), userCacheDir)
	if err := os.MkdirAll(filepath.Join(cacheDir, "turso-go"), 0o755); err != nil {
		return fmt.Errorf("lock library cache: %w", err)
	}

	f, err := os.OpenFile(filepath.Join(cacheDir, "turso-go", "lock"), os.O_CREATE|os.O_RDWR, 0o644)
	if err != nil {
		return fmt.Errorf("lock library cache: %w", err)
	}
	defer func() {
		err = errors.Join(err, f.Close())
	}()

	if err := syscall.Flock(int(f.Fd()), syscall.LOCK_EX); err != nil {
		return fmt.Errorf("lock library cache: %w", err)
	}

	turso.InitLibrary(tursolibs.LoadTursoLibraryConfig{})

	return nil
}
