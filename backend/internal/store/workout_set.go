package store

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"

	"github.com/sena1267/musculus/backend/internal/database"
	"github.com/sena1267/musculus/backend/internal/genid"
	"github.com/sena1267/musculus/backend/internal/store/sqlcgen"
)

const (
	// FieldWorkoutSetExerciseID はセットの種目の ID です。
	FieldWorkoutSetExerciseID Field = "workoutSet.exerciseId"
	// FieldWorkoutSetPerformedAt はセットをトレーニングした日時です。
	FieldWorkoutSetPerformedAt Field = "workoutSet.performedAt"
	// FieldWorkoutSetWeight はセットの重量（kg）です。
	FieldWorkoutSetWeight Field = "workoutSet.weight"
	// FieldWorkoutSetReps はセットの回数です。
	FieldWorkoutSetReps Field = "workoutSet.reps"
	// FieldWorkoutSetMemo はセットのメモです。
	FieldWorkoutSetMemo Field = "workoutSet.memo"
)

var (
	workoutSetExerciseIDRule  = newReferenceRule(FieldWorkoutSetExerciseID)
	workoutSetPerformedAtRule = newTimeRangeRule(
		FieldWorkoutSetPerformedAt,
		time.Date(0, 1, 1, 0, 0, 0, 0, time.UTC),
		time.Date(9999, 12, 31, 23, 59, 59, 0, time.UTC),
	)
	workoutSetWeightRule = newRangeRule(FieldWorkoutSetWeight, 0, 1000)
	workoutSetRepsRule   = newRangeRule(FieldWorkoutSetReps, 1, 1000)
	workoutSetMemoRule   = newOptionalTextRule(FieldWorkoutSetMemo, 500)
)

// WorkoutSet は workout_set テーブルの1行です。
type WorkoutSet struct {
	ID          string
	ExerciseID  string
	PerformedAt time.Time
	Weight      float64
	Reps        int
	Memo        string
	CreatedAt   time.Time
}

// NewWorkoutSet は、登録するセットの値です。
type NewWorkoutSet struct {
	ExerciseID  string
	PerformedAt time.Time
	Weight      float64
	Reps        int
	Memo        string
}

// WorkoutSetStore は workout_set テーブルを読み書きします。
type WorkoutSetStore struct {
	queries *sqlcgen.Queries
}

// NewWorkoutSetStore は db を使う WorkoutSetStore を作ります。
func NewWorkoutSetStore(db *sql.DB) *WorkoutSetStore {
	return &WorkoutSetStore{queries: sqlcgen.New(db)}
}

// Create は、memo の前後の空白を除き、performedAt を UTC の秒単位にしてセットを登録し、登録した行を返します。
// 不変条件に違反しているか、exerciseID の種目が存在しなければ *ValidationError を返します。
func (s *WorkoutSetStore) Create(ctx context.Context, set NewWorkoutSet) (WorkoutSet, error) {
	var v validator
	set.PerformedAt = v.time(workoutSetPerformedAtRule, set.PerformedAt)
	v.number(workoutSetWeightRule, set.Weight)
	v.number(workoutSetRepsRule, float64(set.Reps))
	set.Memo = v.text(workoutSetMemoRule, set.Memo)
	if err := v.err(); err != nil {
		return WorkoutSet{}, err
	}

	row, err := s.queries.CreateWorkoutSet(ctx, sqlcgen.CreateWorkoutSetParams{
		ID:          genid.New(),
		ExerciseID:  set.ExerciseID,
		PerformedAt: set.PerformedAt.Format(time.RFC3339),
		Weight:      set.Weight,
		Reps:        int64(set.Reps),
		Memo:        set.Memo,
	})
	if err != nil {
		if database.IsForeignKeyViolation(err) {
			return WorkoutSet{}, &ValidationError{Violations: []Violation{workoutSetExerciseIDRule.notFound()}}
		}
		return WorkoutSet{}, err
	}
	return toWorkoutSet(row)
}

// Get は id のセットを返します。存在しなければ ErrNotFound を返します。
func (s *WorkoutSetStore) Get(ctx context.Context, id string) (WorkoutSet, error) {
	row, err := s.queries.GetWorkoutSet(ctx, id)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return WorkoutSet{}, ErrNotFound
		}
		return WorkoutSet{}, err
	}
	return toWorkoutSet(row)
}

// List はすべてのセットを、日時の新しい順に返します。日時が同じなら、登録の新しい順に返します。
func (s *WorkoutSetStore) List(ctx context.Context) ([]WorkoutSet, error) {
	rows, err := s.queries.ListWorkoutSets(ctx)
	if err != nil {
		return nil, err
	}

	result := make([]WorkoutSet, 0, len(rows))
	for _, row := range rows {
		set, err := toWorkoutSet(row)
		if err != nil {
			return nil, err
		}
		result = append(result, set)
	}
	return result, nil
}

func toWorkoutSet(row sqlcgen.WorkoutSet) (WorkoutSet, error) {
	performedAt, err := time.Parse(time.RFC3339, row.PerformedAt)
	if err != nil {
		return WorkoutSet{}, fmt.Errorf("parse performed_at: %w", err)
	}
	createdAt, err := time.Parse(time.RFC3339, row.CreatedAt)
	if err != nil {
		return WorkoutSet{}, fmt.Errorf("parse created_at: %w", err)
	}
	return WorkoutSet{
		ID:          row.ID,
		ExerciseID:  row.ExerciseID,
		PerformedAt: performedAt,
		Weight:      row.Weight,
		Reps:        int(row.Reps),
		Memo:        row.Memo,
		CreatedAt:   createdAt,
	}, nil
}
