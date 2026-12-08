-- 種目（ベンチプレス、スクワットなど）のマスタテーブルと、トレーニングの記録（セット）のテーブル。

-- +goose Up
CREATE TABLE exercise (
    id TEXT NOT NULL PRIMARY KEY,
    name TEXT NOT NULL UNIQUE,
    body_part TEXT NOT NULL,
    created_at TEXT NOT NULL DEFAULT (strftime('%Y-%m-%dT%H:%M:%SZ', 'now'))
);

CREATE TABLE workout_set (
    id TEXT NOT NULL PRIMARY KEY,
    exercise_id TEXT NOT NULL REFERENCES exercise (id),
    performed_at TEXT NOT NULL,
    weight REAL NOT NULL,
    reps INTEGER NOT NULL,
    memo TEXT NOT NULL,
    created_at TEXT NOT NULL DEFAULT (strftime('%Y-%m-%dT%H:%M:%SZ', 'now'))
);

-- +goose Down
DROP TABLE workout_set;
DROP TABLE exercise;
