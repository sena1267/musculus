// Package database は DB への接続を担当します。
//
// DATABASE_URL の形式を見て接続先を決めます。現在の対応は次のとおり。
//   - "file:musculus.db" → ローカルの SQLite ファイル (modernc.org/sqlite)
//
// 本番の Turso への接続は、デプロイ時にドライバを決めて Open の switch に case を追加します。
// どのドライバでも *sql.DB を返すので、呼び出し側（store 層）は接続先を意識しなくて済みます。
package database

import (
	"context"
	"database/sql"
	"fmt"
	"strings"
	"time"

	_ "modernc.org/sqlite" // "sqlite" ドライバを database/sql に登録する
)

// Open は dsn の形式を見て適切なドライバで DB を開き、接続できることを確認してから返します。
func Open(ctx context.Context, dsn string) (*sql.DB, error) {
	var (
		db  *sql.DB
		err error
	)

	switch {
	case strings.HasPrefix(dsn, "file:"):
		db, err = openSQLite(dsn)
	default:
		return nil, fmt.Errorf("unsupported DATABASE_URL: %q", dsn)
	}
	if err != nil {
		return nil, err
	}

	ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()
	if err := db.PingContext(ctx); err != nil {
		_ = db.Close()
		return nil, fmt.Errorf("ping database: %w", err)
	}

	return db, nil
}

// openSQLite はローカルの SQLite ファイルを開きます。
func openSQLite(dsn string) (*sql.DB, error) {
	// SQLite は「接続ごと」に設定（PRAGMA）を持つので、DSN に書いておくと
	// database/sql が新しい接続を作るたびに自動で適用されます。
	//   foreign_keys(1)     : 外部キー制約を有効にする（SQLite はデフォルト無効！）
	//   busy_timeout(5000)  : ロック中なら最大 5 秒待つ（すぐ "database is locked" にしない）
	//   journal_mode(WAL)   : 読み込みと書き込みを並行しやすくする
	sep := "?"
	if strings.Contains(dsn, "?") {
		sep = "&"
	}
	dsn += sep + "_pragma=foreign_keys(1)&_pragma=busy_timeout(5000)&_pragma=journal_mode(WAL)"

	// SQLite は同時書き込みが 1 つだけなので、接続を 1 本にして順番待ちさせる
	db, err := sql.Open("sqlite", dsn)
	if err != nil {
		return nil, err
	}
	db.SetMaxOpenConns(1)

	return db, nil
}
