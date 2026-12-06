// Package api は、API 定義（api/main.tsp）から生成したサーバー（internal/openapi）の各操作を実装します。
package api

import (
	"context"
	"net/http"

	"github.com/sena1267/musculus/backend/internal/openapi"
	"github.com/sena1267/musculus/backend/internal/store"
)

var _ openapi.Handler = (*Handler)(nil)

// Handler は API の各操作を処理します。
type Handler struct {
	exercises *store.ExerciseStore
}

// NewServer は exercises を使う API サーバーを作ります。
func NewServer(exercises *store.ExerciseStore) (http.Handler, error) {
	return openapi.NewServer(&Handler{exercises: exercises}, openapi.WithErrorHandler(handleServerError))
}

func (h *Handler) GetHealth(ctx context.Context) (*openapi.Health, error) {
	return &openapi.Health{Status: openapi.HealthStatusOk}, nil
}
