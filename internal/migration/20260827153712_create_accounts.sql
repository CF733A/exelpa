-- +goose Up
CREATE TABLE accounts (
    id         TEXT PRIMARY KEY,
    number     TEXT NOT NULL UNIQUE,
    owner_id   TEXT NOT NULL REFERENCES owners(id),
    bank       TEXT NOT NULL,
    is_transit BOOLEAN NOT NULL DEFAULT FALSE
);

-- +goose Down
DROP TABLE accounts;