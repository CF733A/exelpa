-- +goose Up
CREATE TABLE accounts (
    id         SERIAL PRIMARY KEY,
    number     TEXT NOT NULL UNIQUE,
    owner_id   INT NOT NULL REFERENCES owners(id),
    bank_id    INT NOT NULL REFERENCES banks(id),
    is_transit BOOLEAN NOT NULL DEFAULT FALSE
);

-- +goose Down
DROP TABLE accounts;
