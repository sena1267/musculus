package api

import (
	"context"
	"errors"
	"log/slog"
	"net/http"

	"github.com/sena1267/musculus/backend/internal/openapi"
	"github.com/sena1267/musculus/backend/internal/store"
)

// NewError は、各操作が返したエラーを HTTP のレスポンスに変換します。
func (h *Handler) NewError(ctx context.Context, err error) *openapi.ErrorStatusCode {
	switch {
	case errors.Is(err, store.ErrNotFound):
		return &openapi.ErrorStatusCode{
			StatusCode: http.StatusNotFound,
			Response:   openapi.Error{Message: http.StatusText(http.StatusNotFound)},
		}
	case errors.Is(err, store.ErrConflict):
		return &openapi.ErrorStatusCode{
			StatusCode: http.StatusConflict,
			Response:   openapi.Error{Message: http.StatusText(http.StatusConflict)},
		}
	default:
		slog.Error("api error", "error", err)
		return &openapi.ErrorStatusCode{
			StatusCode: http.StatusInternalServerError,
			Response:   openapi.Error{Message: http.StatusText(http.StatusInternalServerError)},
		}
	}
}
