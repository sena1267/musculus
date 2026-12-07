package api

import (
	"context"
	"fmt"

	"github.com/sena1267/musculus/backend/internal/openapi"
	"github.com/sena1267/musculus/backend/internal/store"
)

// CreateExercise は種目を登録します。
func (h *Handler) CreateExercise(ctx context.Context, req *openapi.CreateExercise) (*openapi.Exercise, error) {
	exercise, err := h.exercises.Create(ctx, req.Name, req.BodyPart)
	if err != nil {
		return nil, fmt.Errorf("create exercise handler: %w", err)
	}

	return toExerciseResponse(exercise)
}

// GetExercise は種目を1件返します。
func (h *Handler) GetExercise(ctx context.Context, params openapi.GetExerciseParams) (*openapi.Exercise, error) {
	exercise, err := h.exercises.Get(ctx, params.ID.String())
	if err != nil {
		return nil, fmt.Errorf("get exercise handler: %w", err)
	}

	return toExerciseResponse(exercise)
}

// ListExercises はすべての種目を返します。
func (h *Handler) ListExercises(ctx context.Context) (*openapi.ExerciseList, error) {
	exercises, err := h.exercises.List(ctx)
	if err != nil {
		return nil, fmt.Errorf("list exercise handler: %w", err)
	}

	items := make([]openapi.Exercise, 0, len(exercises))
	for _, e := range exercises {
		item, err := toExerciseResponse(e)
		if err != nil {
			return nil, fmt.Errorf("list exercise handler: %w", err)
		}
		items = append(items, *item)
	}

	return &openapi.ExerciseList{Items: items}, nil
}

func toExerciseResponse(e store.Exercise) (*openapi.Exercise, error) {
	res := &openapi.Exercise{Name: e.Name, BodyPart: e.BodyPart, CreatedAt: e.CreatedAt}
	if err := res.ID.UnmarshalText([]byte(e.ID)); err != nil {
		return nil, fmt.Errorf("parse exercise id: %w", err)
	}

	return res, nil
}
