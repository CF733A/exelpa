package postgres

import (
	"context"
	"fmt"
	"time"

	"exelpa-v2/internal/application"
	"exelpa-v2/internal/models"
)

// хранилище операций по обычным счетам
type TransactionRepository struct {
	pool Querier
}

func NewTransactionRepository(pool Querier) *TransactionRepository {
	return &TransactionRepository{pool: pool}
}

func (r *TransactionRepository) Create(ctx context.Context, tx *models.Transaction) (bool, error) {
	const query = `
		INSERT INTO transactions (
			identity_hash, account_id, date, document_number,
			counterparty_name, counterparty_inn, counterparty_bik, counterparty_account,
			debit_amount, credit_amount, purpose
		) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11)
		ON CONFLICT (identity_hash) DO NOTHING`

	tag, err := r.pool.Exec(ctx, query,
		tx.IdentityHash, tx.AccountID, tx.Date, tx.DocumentNumber,
		tx.CounterpartyName, tx.CounterpartyINN, tx.CounterpartyBIK, tx.CounterpartyAccount,
		tx.DebitAmount, tx.CreditAmount, tx.Purpose,
	)
	if err != nil {
		return false, fmt.Errorf("insert transaction: %w", err)
	}
	return tag.RowsAffected() > 0, nil
}

func (r *TransactionRepository) ListByAccountAndDateRange(ctx context.Context, accountID int, from, to time.Time, limit, offset int) ([]models.Transaction, int, error) {
	const countQuery = `
		SELECT count(*) FROM transactions
		WHERE account_id = $1 AND date BETWEEN $2 AND $3`

	var total int
	if err := r.pool.QueryRow(ctx, countQuery, accountID, from, to).Scan(&total); err != nil {
		return nil, 0, fmt.Errorf("count transactions: %w", err)
	}
	if total == 0 {
		return nil, 0, nil
	}

	const listQuery = `
		SELECT identity_hash, account_id, date, document_number,
		       counterparty_name, counterparty_inn, counterparty_bik, counterparty_account,
		       debit_amount, credit_amount, purpose
		FROM transactions
		WHERE account_id = $1 AND date BETWEEN $2 AND $3
		ORDER BY date, identity_hash
		LIMIT $4 OFFSET $5`

	rows, err := r.pool.Query(ctx, listQuery, accountID, from, to, limit, offset)
	if err != nil {
		return nil, 0, fmt.Errorf("list transactions: %w", err)
	}
	defer rows.Close()

	var items []models.Transaction
	for rows.Next() {
		var tx models.Transaction
		if err := rows.Scan(
			&tx.IdentityHash, &tx.AccountID, &tx.Date, &tx.DocumentNumber,
			&tx.CounterpartyName, &tx.CounterpartyINN, &tx.CounterpartyBIK, &tx.CounterpartyAccount,
			&tx.DebitAmount, &tx.CreditAmount, &tx.Purpose,
		); err != nil {
			return nil, 0, fmt.Errorf("scan transaction: %w", err)
		}
		items = append(items, tx)
	}
	if err := rows.Err(); err != nil {
		return nil, 0, fmt.Errorf("list transactions: %w", err)
	}
	return items, total, nil
}

func (r *TransactionRepository) SumByAccountAndDateRange(ctx context.Context, accountID int, from, to time.Time) (int64, int64, error) {
	const query = `
		SELECT coalesce(sum(debit_amount), 0), coalesce(sum(credit_amount), 0)
		FROM transactions
		WHERE account_id = $1 AND date BETWEEN $2 AND $3`

	var debitSum, creditSum int64
	if err := r.pool.QueryRow(ctx, query, accountID, from, to).Scan(&debitSum, &creditSum); err != nil {
		return 0, 0, fmt.Errorf("sum transactions: %w", err)
	}
	return debitSum, creditSum, nil
}

// statementFilterConditions строит условия WHERE и аргументы для фильтра
// StatementFilter по группе/компании/счёту и периоду; alias - псевдоним
// таблицы операций (t) в JOIN'е t -> accounts a -> owners o
func statementFilterConditions(filter application.StatementFilter) (conditions string, args []any) {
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

func (r *TransactionRepository) ListByFilter(ctx context.Context, filter application.StatementFilter, limit, offset int) ([]models.Transaction, int, error) {
	where, args := statementFilterConditions(filter)

	countQuery := fmt.Sprintf(`
		SELECT count(*)
		FROM transactions t
		JOIN accounts a ON a.id = t.account_id
		JOIN owners o ON o.id = a.owner_id
		WHERE %s`, where)

	var total int
	if err := r.pool.QueryRow(ctx, countQuery, args...).Scan(&total); err != nil {
		return nil, 0, fmt.Errorf("count transactions by filter: %w", err)
	}
	if total == 0 {
		return nil, 0, nil
	}

	listArgs := append(append([]any{}, args...), limit, offset)
	listQuery := fmt.Sprintf(`
		SELECT t.identity_hash, t.account_id, t.date, t.document_number,
		       t.counterparty_name, t.counterparty_inn, t.counterparty_bik, t.counterparty_account,
		       t.debit_amount, t.credit_amount, t.purpose
		FROM transactions t
		JOIN accounts a ON a.id = t.account_id
		JOIN owners o ON o.id = a.owner_id
		WHERE %s
		ORDER BY t.date, t.identity_hash
		LIMIT $%d OFFSET $%d`, where, len(args)+1, len(args)+2)

	rows, err := r.pool.Query(ctx, listQuery, listArgs...)
	if err != nil {
		return nil, 0, fmt.Errorf("list transactions by filter: %w", err)
	}
	defer rows.Close()

	var items []models.Transaction
	for rows.Next() {
		var tx models.Transaction
		if err := rows.Scan(
			&tx.IdentityHash, &tx.AccountID, &tx.Date, &tx.DocumentNumber,
			&tx.CounterpartyName, &tx.CounterpartyINN, &tx.CounterpartyBIK, &tx.CounterpartyAccount,
			&tx.DebitAmount, &tx.CreditAmount, &tx.Purpose,
		); err != nil {
			return nil, 0, fmt.Errorf("scan transaction: %w", err)
		}
		items = append(items, tx)
	}
	if err := rows.Err(); err != nil {
		return nil, 0, fmt.Errorf("list transactions by filter: %w", err)
	}
	return items, total, nil
}

func (r *TransactionRepository) SumByFilter(ctx context.Context, filter application.StatementFilter) (int64, int64, error) {
	where, args := statementFilterConditions(filter)

	query := fmt.Sprintf(`
		SELECT coalesce(sum(t.debit_amount), 0), coalesce(sum(t.credit_amount), 0)
		FROM transactions t
		JOIN accounts a ON a.id = t.account_id
		JOIN owners o ON o.id = a.owner_id
		WHERE %s`, where)

	var debitSum, creditSum int64
	if err := r.pool.QueryRow(ctx, query, args...).Scan(&debitSum, &creditSum); err != nil {
		return 0, 0, fmt.Errorf("sum transactions by filter: %w", err)
	}
	return debitSum, creditSum, nil
}
