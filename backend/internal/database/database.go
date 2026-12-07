// Package database は DB への接続とマイグレーションを担当します。
//
// DB には Turso Database（SQLite 互換）を使います。
package database

import (
	"context"
	"database/sql"
	"database/sql/driver"
	"errors"
	"fmt"
	"strings"
	"time"

	turso "turso.tech/database/tursogo"
)

// Open は path のファイルを DB として開き、接続できることを確認してから返します。外部キー制約は常に有効です。
func Open(ctx context.Context, path string) (*sql.DB, error) {
	if err := loadLibrary(); err != nil {
		return nil, fmt.Errorf("load turso library: %w", err)
	}

	connector, err := turso.NewConnector(path)
	if err != nil {
		return nil, fmt.Errorf("create connector: %w", err)
	}
	db := sql.OpenDB(foreignKeysConnector{connector})
	db.SetMaxOpenConns(1)

	ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()
	if err := db.PingContext(ctx); err != nil {
		_ = db.Close()
		return nil, fmt.Errorf("ping database: %w", err)
	}

	return db, nil
}

// IsUniqueViolation は、err が一意制約の違反かどうかを返します。
func IsUniqueViolation(err error) bool {
	return errors.Is(err, turso.ErrTursoConstraint) && strings.Contains(err.Error(), "UNIQUE constraint failed")
}

// IsForeignKeyViolation は、err が外部キー制約の違反かどうかを返します。
func IsForeignKeyViolation(err error) bool {
	return errors.Is(err, turso.ErrTursoConstraint) && strings.Contains(err.Error(), "FOREIGN KEY constraint failed")
}

type foreignKeysConnector struct {
	driver.Connector
}

func (c foreignKeysConnector) Connect(ctx context.Context) (driver.Conn, error) {
	conn, err := c.Connector.Connect(ctx)
	if err != nil {
		return nil, err
	}
	execer, ok := conn.(driver.ExecerContext)
	if !ok {
		return nil, errors.Join(errors.New("driver does not support ExecContext"), conn.Close())
	}
	if _, err := execer.ExecContext(ctx, "PRAGMA foreign_keys = ON", nil); err != nil {
		return nil, errors.Join(fmt.Errorf("enable foreign keys: %w", err), conn.Close())
	}
	return conn, nil
}
