package postgres

import (
	"context"
	"fmt"
	"time"

	"exelpa-v2/internal/models"
)

// хранилище операций по транзитным счетам
type TransitTransactionRepository struct {
	pool Querier
}

func NewTransitTransactionRepository(pool Querier) *TransitTransactionRepository {
	return &TransitTransactionRepository{pool: pool}
}

func (r *TransitTransactionRepository) Create(ctx context.Context, tx *models.TransitTransaction) (bool, error) {
	const query = `
		INSERT INTO transit_transactions (
			identity_hash, account_id, date, document_number,
			counterparty_name, counterparty_inn, counterparty_bik, counterparty_account,
			currency, debit_amount, credit_amount, rur_debit_amount, rur_credit_amount, purpose
		) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14)
		ON CONFLICT (identity_hash) DO NOTHING`

	tag, err := r.pool.Exec(ctx, query,
		tx.IdentityHash, tx.AccountID, tx.Date, tx.DocumentNumber,
		tx.CounterpartyName, tx.CounterpartyINN, tx.CounterpartyBIK, tx.CounterpartyAccount,
		tx.Currency, tx.DebitAmount, tx.CreditAmount, tx.RurDebitAmount, tx.RurCreditAmount, tx.Purpose,
	)
	if err != nil {
		return false, fmt.Errorf("insert transit transaction: %w", err)
	}
	return tag.RowsAffected() > 0, nil
}

func (r *TransitTransactionRepository) ListByAccountAndDateRange(ctx context.Context, accountID int, from, to time.Time, limit, offset int) ([]models.TransitTransaction, int, error) {
	const countQuery = `
		SELECT count(*) FROM transit_transactions
		WHERE account_id = $1 AND date BETWEEN $2 AND $3`

	var total int
	if err := r.pool.QueryRow(ctx, countQuery, accountID, from, to).Scan(&total); err != nil {
		return nil, 0, fmt.Errorf("count transit transactions: %w", err)
	}
	if total == 0 {
		return nil, 0, nil
	}

	const listQuery = `
		SELECT identity_hash, account_id, date, document_number,
		       counterparty_name, counterparty_inn, counterparty_bik, counterparty_account,
		       currency, debit_amount, credit_amount, rur_debit_amount, rur_credit_amount, purpose
		FROM transit_transactions
		WHERE account_id = $1 AND date BETWEEN $2 AND $3
		ORDER BY date, identity_hash
		LIMIT $4 OFFSET $5`

	rows, err := r.pool.Query(ctx, listQuery, accountID, from, to, limit, offset)
	if err != nil {
		return nil, 0, fmt.Errorf("list transit transactions: %w", err)
	}
	defer rows.Close()

	var items []models.TransitTransaction
	for rows.Next() {
		var tx models.TransitTransaction
		if err := rows.Scan(
			&tx.IdentityHash, &tx.AccountID, &tx.Date, &tx.DocumentNumber,
			&tx.CounterpartyName, &tx.CounterpartyINN, &tx.CounterpartyBIK, &tx.CounterpartyAccount,
			&tx.Currency, &tx.DebitAmount, &tx.CreditAmount, &tx.RurDebitAmount, &tx.RurCreditAmount, &tx.Purpose,
		); err != nil {
			return nil, 0, fmt.Errorf("scan transit transaction: %w", err)
		}
		items = append(items, tx)
	}
	if err := rows.Err(); err != nil {
		return nil, 0, fmt.Errorf("list transit transactions: %w", err)
	}
	return items, total, nil
}

func (r *TransitTransactionRepository) SumByAccountAndDateRange(ctx context.Context, accountID int, from, to time.Time) (int64, int64, error) {
	const query = `
		SELECT coalesce(sum(rur_debit_amount), 0), coalesce(sum(rur_credit_amount), 0)
		FROM transit_transactions
		WHERE account_id = $1 AND date BETWEEN $2 AND $3`

	var debitSum, creditSum int64
	if err := r.pool.QueryRow(ctx, query, accountID, from, to).Scan(&debitSum, &creditSum); err != nil {
		return 0, 0, fmt.Errorf("sum transit transactions: %w", err)
	}
	return debitSum, creditSum, nil
}
