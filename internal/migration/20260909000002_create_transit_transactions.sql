-- +goose Up
CREATE TABLE transit_transactions (
    identity_hash        TEXT PRIMARY KEY,
    account_id           INT NOT NULL REFERENCES accounts(id) ON DELETE CASCADE,
    date                  DATE NOT NULL,
    document_number       TEXT NOT NULL,
    counterparty_name     TEXT NOT NULL,
    counterparty_inn      TEXT NOT NULL,
    counterparty_bik      TEXT NOT NULL,
    counterparty_account  TEXT NOT NULL,
    currency               TEXT NOT NULL,
    debit_amount           BIGINT NOT NULL,
    credit_amount          BIGINT NOT NULL,
    rur_debit_amount       BIGINT NOT NULL,
    rur_credit_amount      BIGINT NOT NULL,
    purpose                TEXT NOT NULL
);

CREATE INDEX transit_transactions_account_id_idx ON transit_transactions(account_id);

-- +goose Down
DROP TABLE transit_transactions;
