// Package main は musculus API サーバーのエントリポイントです。
package main

import (
	"cmp"
	"context"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/sena1267/musculus/backend/internal/api"
	"github.com/sena1267/musculus/backend/internal/database"
	"github.com/sena1267/musculus/backend/internal/openapi"
	"github.com/sena1267/musculus/backend/internal/store"
)

// main は run を呼び、エラーなら終了コード 1 で終わるだけにする。
// os.Exit は defer を実行せずに即終了するため、defer を使う処理は run の中に書く。
func main() {
	if err := run(); err != nil {
		slog.Error("server stopped with error", "error", err)
		os.Exit(1)
	}
}

func run() error {
	// Ctrl+C (SIGINT) や SIGTERM を受け取ると ctx が「キャンセル済み」になる
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	port := cmp.Or(os.Getenv("PORT"), "8080")

	dbPath := cmp.Or(os.Getenv("DATABASE_PATH"), "musculus.db")
	db, err := database.Open(ctx, dbPath)
	if err != nil {
		return fmt.Errorf("open database: %w", err)
	}
	defer func() {
		if err := db.Close(); err != nil {
			slog.Error("failed to close database", "error", err)
		}
	}()
	slog.Info("open database")

	if err := database.Migrate(ctx, db); err != nil {
		return fmt.Errorf("migrate database: %w", err)
	}

	handler, err := openapi.NewServer(api.NewHandler(store.NewExerciseStore(db)))
	if err != nil {
		return fmt.Errorf("openapi new server: %w", err)
	}

	srv := &http.Server{
		Addr:              ":" + port,
		Handler:           handler,
		ReadHeaderTimeout: 5 * time.Second,
	}

	errCh := make(chan error, 1)
	go func() {
		slog.Info("server starting", "addr", srv.Addr)
		errCh <- srv.ListenAndServe()
	}()

	select {
	case err := <-errCh:
		return fmt.Errorf("listen: %w", err)
	case <-ctx.Done():
	}

	slog.Info("shutting down")
	// 上の ctx はキャンセル済みのため使用しない
	shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	return srv.Shutdown(shutdownCtx)
}
