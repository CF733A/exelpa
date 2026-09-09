-- +goose Up
CREATE TABLE client_groups (
    id   SERIAL PRIMARY KEY,
    name TEXT NOT NULL
);

-- One-time, irreversible cleanup: owners have no historical client-group
-- data, so they (and everything that cascades from them - accounts and
-- their transactions) are cleared before the NOT NULL FK below is added.
-- This statement must run exactly once, only against environments where
-- that data loss is authorized (see docs/new.md); do not re-run this
-- migration path against a database holding real data.
TRUNCATE TABLE owners CASCADE;

ALTER TABLE owners ADD COLUMN client_group_id INT NOT NULL REFERENCES client_groups(id) ON DELETE RESTRICT;

-- +goose Down
ALTER TABLE owners DROP COLUMN client_group_id;
DROP TABLE client_groups;
