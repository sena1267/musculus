// Package store は DB の読み書きを担当します。SQL は query ディレクトリに書き、sqlc で sqlcgen を生成します。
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

var (
	// ErrNotFound は、指定した行が存在しないことを表します。
	ErrNotFound = errors.New("not found")
	// ErrConflict は、一意でなければならない値が既に使われていることを表します。
	ErrConflict = errors.New("conflict")
)

const (
	// FieldExerciseName は種目の名前です。
	FieldExerciseName Field = "exercise.name"
	// FieldExerciseBodyPart は種目の部位です。
	FieldExerciseBodyPart Field = "exercise.bodyPart"
)

var (
	exerciseNameRule     = newRequiredTextRule(FieldExerciseName, 50)
	exerciseBodyPartRule = newRequiredTextRule(FieldExerciseBodyPart, 20)
)

// Exercise は exercise テーブルの1行です。
type Exercise struct {
	ID        string
	Name      string
	BodyPart  string
	CreatedAt time.Time
}

// ExerciseStore は exercise テーブルを読み書きします。
type ExerciseStore struct {
	queries *sqlcgen.Queries
}

// NewExerciseStore は db を使う ExerciseStore を作ります。
func NewExerciseStore(db *sql.DB) *ExerciseStore {
	return &ExerciseStore{queries: sqlcgen.New(db)}
}

// Create は、name と bodyPart の前後の空白を除いて種目を登録し、登録した行を返します。
// 不変条件に違反していれば *ValidationError を、name が登録済みなら ErrConflict を返します。
func (s *ExerciseStore) Create(ctx context.Context, name, bodyPart string) (Exercise, error) {
	var v validator
	name = v.text(exerciseNameRule, name)
	bodyPart = v.text(exerciseBodyPartRule, bodyPart)
	if err := v.err(); err != nil {
		return Exercise{}, err
	}

	exercise, err := s.queries.CreateExercise(ctx, sqlcgen.CreateExerciseParams{
		ID:       genid.New(),
		Name:     name,
		BodyPart: bodyPart,
	})
	if err != nil {
		if database.IsUniqueViolation(err) {
			return Exercise{}, ErrConflict
		}
		return Exercise{}, err
	}
	return toExercise(exercise)
}

// Get は id の種目を返します。存在しなければ ErrNotFound を返します。
func (s *ExerciseStore) Get(ctx context.Context, id string) (Exercise, error) {
	exercise, err := s.queries.GetExercise(ctx, id)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return Exercise{}, ErrNotFound
		}
		return Exercise{}, err
	}
	return toExercise(exercise)
}

// List はすべての種目を登録順に返します。
func (s *ExerciseStore) List(ctx context.Context) ([]Exercise, error) {
	exercises, err := s.queries.ListExercises(ctx)
	if err != nil {
		return nil, err
	}

	result := make([]Exercise, 0, len(exercises))
	for _, row := range exercises {
		e, err := toExercise(row)
		if err != nil {
			return nil, err
		}
		result = append(result, e)
	}
	return result, nil
}

func toExercise(row sqlcgen.Exercise) (Exercise, error) {
	createdAt, err := time.Parse(time.RFC3339, row.CreatedAt)
	if err != nil {
		return Exercise{}, fmt.Errorf("parse created_at: %w", err)
	}
	return Exercise{
		ID:        row.ID,
		Name:      row.Name,
		BodyPart:  row.BodyPart,
		CreatedAt: createdAt,
	}, nil
}
