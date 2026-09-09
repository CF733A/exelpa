-- +goose Up
ALTER TABLE owners ADD COLUMN company_name TEXT;

-- +goose Down
ALTER TABLE owners DROP COLUMN company_name;
