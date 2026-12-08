package api

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/sena1267/musculus/backend/internal/openapi"
	"github.com/sena1267/musculus/backend/internal/store"
)

var fieldLabels = map[store.Field]string{
	store.FieldExerciseName:          "名前",
	store.FieldExerciseBodyPart:      "部位",
	store.FieldWorkoutSetExerciseID:  "種目",
	store.FieldWorkoutSetPerformedAt: "日時",
	store.FieldWorkoutSetWeight:      "重量",
	store.FieldWorkoutSetReps:        "回数",
	store.FieldWorkoutSetMemo:        "メモ",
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
		message, err := violationMessage(v)
		if err != nil {
			return "", err
		}
		messages = append(messages, message)
	}
	return strings.Join(messages, "、"), nil
}

func violationMessage(v store.Violation) (string, error) {
	label, ok := fieldLabels[v.Field]
	if !ok {
		return "", fmt.Errorf("no label for field %q", v.Field)
	}
	switch v.Reason {
	case store.ReasonBlank:
		return fmt.Sprintf("%sを入力してください", label), nil
	case store.ReasonTooLong:
		return fmt.Sprintf("%sは%d文字以内で入力してください", label, v.MaxLength), nil
	case store.ReasonOutOfRange:
		return fmt.Sprintf("%sは%s以上%s以下で入力してください", label, formatNumber(v.Min), formatNumber(v.Max)), nil
	case store.ReasonTimeOutOfRange:
		return fmt.Sprintf("%sは%sから%sの間で入力してください", label, v.MinTime.Format(time.RFC3339), v.MaxTime.Format(time.RFC3339)), nil
	case store.ReasonNotFound:
		return fmt.Sprintf("指定した%sがありません", label), nil
	default:
		return "", fmt.Errorf("no message for reason %q", v.Reason)
	}
}

func formatNumber(n float64) string {
	return strconv.FormatFloat(n, 'f', -1, 64)
}
