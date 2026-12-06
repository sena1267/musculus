package api

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"strings"

	"github.com/ogen-go/ogen/ogenerrors"

	"github.com/sena1267/musculus/backend/internal/openapi"
	"github.com/sena1267/musculus/backend/internal/store"
)

const malformedRequestMessage = "リクエストの形式が正しくありません"

var violationMessages = map[store.Violation]string{
	{Field: store.FieldExerciseName, Reason: store.ReasonBlank}:       "名前を入力してください",
	{Field: store.FieldExerciseName, Reason: store.ReasonTooLong}:     "名前は50文字以内で入力してください",
	{Field: store.FieldExerciseBodyPart, Reason: store.ReasonBlank}:   "部位を入力してください",
	{Field: store.FieldExerciseBodyPart, Reason: store.ReasonTooLong}: "部位は20文字以内で入力してください",
}

// NewError は、各操作が返したエラーを HTTP のレスポンスに変換します。
func (h *Handler) NewError(ctx context.Context, err error) *openapi.ErrorStatusCode {
	var validationErr *store.ValidationError
	switch {
	case errors.As(err, &validationErr):
		message, err := validationMessage(validationErr)
		if err != nil {
			return internalError(err)
		}
		return &openapi.ErrorStatusCode{
			StatusCode: http.StatusBadRequest,
			Response:   openapi.Error{Message: message},
		}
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
		return internalError(err)
	}
}

func internalError(err error) *openapi.ErrorStatusCode {
	slog.Error("api error", "error", err)
	return &openapi.ErrorStatusCode{
		StatusCode: http.StatusInternalServerError,
		Response:   openapi.Error{Message: http.StatusText(http.StatusInternalServerError)},
	}
}

func validationMessage(e *store.ValidationError) (string, error) {
	messages := make([]string, 0, len(e.Violations))
	for _, v := range e.Violations {
		message, ok := violationMessages[v]
		if !ok {
			return "", fmt.Errorf("no message for violation %+v", v)
		}
		messages = append(messages, message)
	}
	return strings.Join(messages, "、"), nil
}

func handleServerError(_ context.Context, w http.ResponseWriter, _ *http.Request, err error) {
	status := http.StatusInternalServerError
	message := http.StatusText(status)

	var requestErr *ogenerrors.DecodeRequestError
	var paramsErr *ogenerrors.DecodeParamsError
	if errors.As(err, &requestErr) || errors.As(err, &paramsErr) {
		status = http.StatusBadRequest
		message = malformedRequestMessage
	} else {
		slog.Error("api server error", "error", err)
	}

	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)

	body, err := json.Marshal(openapi.Error{Message: message})
	if err != nil {
		slog.Error("encode error response", "error", err)
	}
	if _, err := w.Write(body); err != nil {
		slog.Error("write error response", "error", err)
	}
}
