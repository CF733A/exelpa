-- +goose Up
CREATE TABLE banks (
    id   SERIAL PRIMARY KEY,
    name TEXT NOT NULL
);

-- +goose Down
DROP TABLE banks;
