// Package api は、API 定義（api/main.tsp）から生成したサーバー（internal/openapi）の各操作を実装します。
package api

import (
	"context"

	"github.com/sena1267/musculus/backend/internal/openapi"
	"github.com/sena1267/musculus/backend/internal/store"
)

var _ openapi.Handler = (*Handler)(nil)

// Handler は API の各操作を処理します。
type Handler struct {
	exercises *store.ExerciseStore
}

// NewHandler は exercises を使う Handler を作ります。
func NewHandler(exercises *store.ExerciseStore) *Handler {
	return &Handler{exercises: exercises}
}

func (h *Handler) GetHealth(ctx context.Context) (*openapi.Health, error) {
	return &openapi.Health{Status: openapi.HealthStatusOk}, nil
}
