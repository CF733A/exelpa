package postgres

import (
	"context"
	"fmt"
	"time"

	"exelpa-v2/internal/application"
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

// transitStatementFilterConditions строит условия WHERE и аргументы для
// фильтра StatementFilter по группе/компании/счёту и периоду; alias -
// псевдоним таблицы транзитных операций (t) в JOIN'е t -> accounts a -> owners o
func transitStatementFilterConditions(filter application.StatementFilter) (conditions string, args []any) {
	args = []any{filter.GroupID, filter.From, filter.To}
	conditions = `o.client_group_id = $1 AND t.date BETWEEN $2 AND $3`
	if filter.CompanyID != nil {
		args = append(args, *filter.CompanyID)
		conditions += fmt.Sprintf(" AND o.id = $%d", len(args))
	}
	if filter.AccountID != nil {
		args = append(args, *filter.AccountID)
		conditions += fmt.Sprintf(" AND a.id = $%d", len(args))
	}
	return conditions, args
}

func (r *TransitTransactionRepository) ListByFilter(ctx context.Context, filter application.StatementFilter, limit, offset int) ([]models.TransitTransaction, int, error) {
	where, args := transitStatementFilterConditions(filter)

	countQuery := fmt.Sprintf(`
		SELECT count(*)
		FROM transit_transactions t
		JOIN accounts a ON a.id = t.account_id
		JOIN owners o ON o.id = a.owner_id
		WHERE %s`, where)

	var total int
	if err := r.pool.QueryRow(ctx, countQuery, args...).Scan(&total); err != nil {
		return nil, 0, fmt.Errorf("count transit transactions by filter: %w", err)
	}
	if total == 0 {
		return nil, 0, nil
	}

	listArgs := append(append([]any{}, args...), limit, offset)
	listQuery := fmt.Sprintf(`
		SELECT t.identity_hash, t.account_id, t.date, t.document_number,
		       t.counterparty_name, t.counterparty_inn, t.counterparty_bik, t.counterparty_account,
		       t.currency, t.debit_amount, t.credit_amount, t.rur_debit_amount, t.rur_credit_amount, t.purpose
		FROM transit_transactions t
		JOIN accounts a ON a.id = t.account_id
		JOIN owners o ON o.id = a.owner_id
		WHERE %s
		ORDER BY t.date, t.identity_hash
		LIMIT $%d OFFSET $%d`, where, len(args)+1, len(args)+2)

	rows, err := r.pool.Query(ctx, listQuery, listArgs...)
	if err != nil {
		return nil, 0, fmt.Errorf("list transit transactions by filter: %w", err)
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
		return nil, 0, fmt.Errorf("list transit transactions by filter: %w", err)
	}
	return items, total, nil
}

func (r *TransitTransactionRepository) SumByFilter(ctx context.Context, filter application.StatementFilter) (debitSum, creditSum, rurDebitSum, rurCreditSum int64, err error) {
	where, args := transitStatementFilterConditions(filter)

	query := fmt.Sprintf(`
		SELECT coalesce(sum(t.debit_amount), 0), coalesce(sum(t.credit_amount), 0),
		       coalesce(sum(t.rur_debit_amount), 0), coalesce(sum(t.rur_credit_amount), 0)
		FROM transit_transactions t
		JOIN accounts a ON a.id = t.account_id
		JOIN owners o ON o.id = a.owner_id
		WHERE %s`, where)

	if err := r.pool.QueryRow(ctx, query, args...).Scan(&debitSum, &creditSum, &rurDebitSum, &rurCreditSum); err != nil {
		return 0, 0, 0, 0, fmt.Errorf("sum transit transactions by filter: %w", err)
	}
	return debitSum, creditSum, rurDebitSum, rurCreditSum, nil
}
