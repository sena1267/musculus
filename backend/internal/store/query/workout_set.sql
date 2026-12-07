-- name: ListWorkoutSets :many
SELECT * FROM workout_set ORDER BY performed_at DESC, id DESC;

-- name: GetWorkoutSet :one
SELECT * FROM workout_set WHERE id = ?;

-- name: CreateWorkoutSet :one
INSERT INTO workout_set (id, exercise_id, performed_at, weight, reps, memo) VALUES (?, ?, ?, ?, ?, ?) RETURNING *;
