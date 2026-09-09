-- +goose Up
CREATE TABLE owners (
    id          SERIAL PRIMARY KEY,
    first_name  TEXT NOT NULL,
    last_name   TEXT NOT NULL,
    middle_name TEXT
);

-- +goose Down
DROP TABLE owners;
