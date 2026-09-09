-- +goose Up
ALTER TABLE accounts DROP CONSTRAINT accounts_owner_id_fkey;
ALTER TABLE accounts DROP CONSTRAINT accounts_bank_id_fkey;
ALTER TABLE accounts
    ADD CONSTRAINT accounts_owner_id_fkey FOREIGN KEY (owner_id) REFERENCES owners(id) ON DELETE CASCADE,
    ADD CONSTRAINT accounts_bank_id_fkey FOREIGN KEY (bank_id) REFERENCES banks(id) ON DELETE CASCADE;

-- +goose Down
ALTER TABLE accounts DROP CONSTRAINT accounts_owner_id_fkey;
ALTER TABLE accounts DROP CONSTRAINT accounts_bank_id_fkey;
ALTER TABLE accounts
    ADD CONSTRAINT accounts_owner_id_fkey FOREIGN KEY (owner_id) REFERENCES owners(id),
    ADD CONSTRAINT accounts_bank_id_fkey FOREIGN KEY (bank_id) REFERENCES banks(id);
