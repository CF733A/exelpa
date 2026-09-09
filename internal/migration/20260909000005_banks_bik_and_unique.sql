-- +goose Up
ALTER TABLE banks ADD COLUMN bik TEXT;
ALTER TABLE banks ADD CONSTRAINT banks_name_key UNIQUE (name);
ALTER TABLE banks ADD CONSTRAINT banks_bik_key UNIQUE (bik);

-- +goose Down
ALTER TABLE banks DROP CONSTRAINT banks_bik_key;
ALTER TABLE banks DROP CONSTRAINT banks_name_key;
ALTER TABLE banks DROP COLUMN bik;
