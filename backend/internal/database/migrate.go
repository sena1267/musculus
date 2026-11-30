package database

import (
	"context"
	"database/sql"
	"embed"
	"fmt"
	"io/fs"
	"log/slog"

	"github.com/pressly/goose/v3"
)

// migrationsFS には migrations/ 以下の SQL ファイルがビルド時に埋め込まれます。
// そのため、実行ファイル 1 つをデプロイするだけで SQL ファイルも一緒に運べます。
//
// 下の //go:embed は「ディレクティブ」と呼ばれる特別なコメントです。
// "//" と "go:embed" の間にスペースを入れると、ただのコメントになって効かなくなります。
//
//go:embed migrations/*.sql
var migrationsFS embed.FS

// Migrate は、まだ適用されていないマイグレーションを古い順にすべて適用します。
// どこまで適用済みかは、goose が DB 内に作る goose_db_version テーブルに記録されます。
func Migrate(ctx context.Context, db *sql.DB) error {
	fsys, err := fs.Sub(migrationsFS, "migrations")
	if err != nil {
		return fmt.Errorf("sub migrations fs: %w", err)
	}

	provider, err := goose.NewProvider(goose.DialectSQLite3, db, fsys)
	if err != nil {
		return fmt.Errorf("create migration provider: %w", err)
	}

	results, err := provider.Up(ctx)
	if err != nil {
		return fmt.Errorf("apply migrations: %w", err)
	}
	for _, r := range results {
		slog.Info("apply a migration", "version", r.Source.Version, "path", r.Source.Path, "elapsed", r.Duration)
	}

	return nil
}
