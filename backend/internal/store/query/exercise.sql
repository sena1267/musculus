-- name: ListExercises :many
SELECT * FROM exercise ORDER BY id;

-- name: GetExercise :one
SELECT * FROM exercise WHERE id =?;

-- name: CreateExercise :one
INSERT INTO exercise (id, name, body_part) VALUES (?, ?, ?) RETURNING *;
