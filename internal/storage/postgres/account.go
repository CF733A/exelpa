package postgres

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"github.com/jackc/pgx/v5"

	"exelpa-v2/internal/application"
	"exelpa-v2/internal/models"
)

// хранилище счетов
type AccountRepository struct {
	pool Querier
}

func NewAccountRepository(pool Querier) *AccountRepository {
	return &AccountRepository{pool: pool}
}

func (r *AccountRepository) Create(ctx context.Context, account *models.Account) (int, error) {
	const query = `INSERT INTO accounts (number, owner_id, bank_id, is_transit) VALUES ($1, $2, $3, $4) RETURNING id`

	var id int
	err := r.pool.QueryRow(ctx, query, account.Number, account.OwnerID, account.BankID, account.IsTransit).Scan(&id)
	if err != nil {
		return 0, fmt.Errorf("insert account: %w", err)
	}
	return id, nil
}

// обновление
func (r *AccountRepository) Update(ctx context.Context, update application.AccountUpdate) error {
	const query = `
		UPDATE accounts
		SET number     = COALESCE($1, number),
		    owner_id   = COALESCE($2, owner_id),
		    bank_id    = COALESCE($3, bank_id),
		    is_transit = COALESCE($4, is_transit)
		WHERE id = $5`

	tag, err := r.pool.Exec(ctx, query, update.Number, update.OwnerID, update.BankID, update.IsTransit, update.ID)
	if err != nil {
		return fmt.Errorf("update account: %w", err)
	}
	if tag.RowsAffected() == 0 {
		return fmt.Errorf("%w: account %d", application.ErrNotFound, update.ID)
	}
	return nil
}

func (r *AccountRepository) List(ctx context.Context) ([]application.AccountListItem, error) {
	items, _, err := r.ListPage(ctx, application.AccountFilter{}, 0, 0)
	return items, err
}

func (r *AccountRepository) ListPage(ctx context.Context, filter application.AccountFilter, limit, offset int) ([]application.AccountListItem, int, error) {
	var (
		conditions []string
		args       []any
	)
	if filter.OwnerID != nil {
		args = append(args, *filter.OwnerID)
		conditions = append(conditions, fmt.Sprintf("a.owner_id = $%d", len(args)))
	}
	if filter.BankID != nil {
		args = append(args, *filter.BankID)
		conditions = append(conditions, fmt.Sprintf("a.bank_id = $%d", len(args)))
	}

	where := ""
	if len(conditions) > 0 {
		where = "WHERE " + strings.Join(conditions, " AND ")
	}

	countQuery := fmt.Sprintf(`SELECT COUNT(*) FROM accounts a %s`, where)
	var total int
	if err := r.pool.QueryRow(ctx, countQuery, args...).Scan(&total); err != nil {
		return nil, 0, fmt.Errorf("count accounts: %w", err)
	}

	query := fmt.Sprintf(`
		SELECT a.id, a.number, a.owner_id, a.bank_id, a.is_transit,
		       o.first_name, o.last_name, o.middle_name, o.company_name,
		       b.name
		FROM accounts a
		JOIN owners o ON o.id = a.owner_id
		JOIN banks b ON b.id = a.bank_id
		%s
		ORDER BY a.id`, where)
	if limit > 0 {
		args = append(args, limit)
		query += fmt.Sprintf(" LIMIT $%d", len(args))
		args = append(args, offset)
		query += fmt.Sprintf(" OFFSET $%d", len(args))
	}

	rows, err := r.pool.Query(ctx, query, args...)
	if err != nil {
		return nil, 0, fmt.Errorf("list accounts: %w", err)
	}
	defer rows.Close()

	var items []application.AccountListItem
	for rows.Next() {
		var (
			item        application.AccountListItem
			firstName   string
			lastName    string
			middleName  *string
			companyName *string
			bankName    string
		)
		if err := rows.Scan(
			&item.Account.ID, &item.Account.Number, &item.Account.OwnerID, &item.Account.BankID, &item.Account.IsTransit,
			&firstName, &lastName, &middleName, &companyName,
			&bankName,
		); err != nil {
			return nil, 0, fmt.Errorf("scan account: %w", err)
		}
		item.OwnerName = formatOwnerName(firstName, lastName, middleName, companyName)
		item.BankName = bankName
		items = append(items, item)
	}
	if err := rows.Err(); err != nil {
		return nil, 0, fmt.Errorf("list accounts: %w", err)
	}
	return items, total, nil
}

func (r *AccountRepository) Delete(ctx context.Context, id int) error {
	const query = `DELETE FROM accounts WHERE id = $1`

	tag, err := r.pool.Exec(ctx, query, id)
	if err != nil {
		return fmt.Errorf("delete account: %w", err)
	}
	if tag.RowsAffected() == 0 {
		return fmt.Errorf("%w: account %d", application.ErrNotFound, id)
	}
	return nil
}

func (r *AccountRepository) GetByNumber(ctx context.Context, number string) (*models.Account, error) {
	const query = `SELECT id, number, owner_id, bank_id, is_transit FROM accounts WHERE number = $1`

	var a models.Account
	err := r.pool.QueryRow(ctx, query, number).Scan(&a.ID, &a.Number, &a.OwnerID, &a.BankID, &a.IsTransit)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, fmt.Errorf("%w: account with number %q", application.ErrNotFound, number)
		}
		return nil, fmt.Errorf("get account by number: %w", err)
	}
	return &a, nil
}

// formatOwnerName собирает отображаемое имя владельца: ФИО, либо, если ФИО не
// заполнено (нет ни фамилии, ни имени), название компании
func formatOwnerName(firstName, lastName string, middleName, companyName *string) string {
	name := strings.TrimSpace(fmt.Sprintf("%s %s", lastName, firstName))
	if name == "" {
		if companyName != nil {
			return strings.TrimSpace(*companyName)
		}
		return ""
	}
	if middleName != nil && *middleName != "" {
		return fmt.Sprintf("%s %s %s", lastName, firstName, *middleName)
	}
	return name
}
