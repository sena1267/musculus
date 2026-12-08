package api

import (
	"context"
	"fmt"

	"github.com/sena1267/musculus/backend/internal/openapi"
	"github.com/sena1267/musculus/backend/internal/store"
)

// CreateWorkoutSet はセットを登録します。
func (h *Handler) CreateWorkoutSet(ctx context.Context, req *openapi.CreateWorkoutSet) (*openapi.WorkoutSet, error) {
	set, err := h.workoutSets.Create(ctx, store.NewWorkoutSet{
		ExerciseID:  req.ExerciseId.String(),
		PerformedAt: req.PerformedAt,
		Weight:      req.Weight,
		Reps:        int(req.Reps),
		Memo:        req.Memo.Or(""),
	})
	if err != nil {
		return nil, fmt.Errorf("create workout set handler: %w", err)
	}

	return toWorkoutSetResponse(set)
}

// GetWorkoutSet はセットを1件返します。
func (h *Handler) GetWorkoutSet(ctx context.Context, params openapi.GetWorkoutSetParams) (*openapi.WorkoutSet, error) {
	set, err := h.workoutSets.Get(ctx, params.ID.String())
	if err != nil {
		return nil, fmt.Errorf("get workout set handler: %w", err)
	}

	return toWorkoutSetResponse(set)
}

// ListWorkoutSets はすべてのセットを、日時の新しい順に返します。
func (h *Handler) ListWorkoutSets(ctx context.Context) (*openapi.WorkoutSetList, error) {
	sets, err := h.workoutSets.List(ctx)
	if err != nil {
		return nil, fmt.Errorf("list workout set handler: %w", err)
	}

	items := make([]openapi.WorkoutSet, 0, len(sets))
	for _, s := range sets {
		item, err := toWorkoutSetResponse(s)
		if err != nil {
			return nil, fmt.Errorf("list workout set handler: %w", err)
		}
		items = append(items, *item)
	}

	return &openapi.WorkoutSetList{Items: items}, nil
}

func toWorkoutSetResponse(s store.WorkoutSet) (*openapi.WorkoutSet, error) {
	res := &openapi.WorkoutSet{
		PerformedAt: s.PerformedAt,
		Weight:      s.Weight,
		Reps:        int32(s.Reps),
		Memo:        s.Memo,
		CreatedAt:   s.CreatedAt,
	}
	if err := res.ID.UnmarshalText([]byte(s.ID)); err != nil {
		return nil, fmt.Errorf("parse workout set id: %w", err)
	}
	if err := res.ExerciseId.UnmarshalText([]byte(s.ExerciseID)); err != nil {
		return nil, fmt.Errorf("parse workout set exercise id: %w", err)
	}

	return res, nil
}
