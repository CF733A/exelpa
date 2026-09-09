-- +goose Up
ALTER TABLE client_groups ADD CONSTRAINT client_groups_name_key UNIQUE (name);

-- +goose Down
ALTER TABLE client_groups DROP CONSTRAINT client_groups_name_key;
