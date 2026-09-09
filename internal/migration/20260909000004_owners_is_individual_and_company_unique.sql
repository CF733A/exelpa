-- +goose Up
ALTER TABLE owners ADD COLUMN is_individual BOOLEAN NOT NULL DEFAULT false;
UPDATE owners SET is_individual = (first_name <> '' OR last_name <> '');
ALTER TABLE owners ADD CONSTRAINT owners_company_name_key UNIQUE (company_name);

-- +goose Down
ALTER TABLE owners DROP CONSTRAINT owners_company_name_key;
ALTER TABLE owners DROP COLUMN is_individual;
