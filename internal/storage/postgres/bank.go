package postgres

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"

	"exelpa-v2/internal/application"
	"exelpa-v2/internal/models"
)

// хранилище банков
type BankRepository struct {
	pool Querier
}

func NewBankRepository(pool Querier) *BankRepository {
	return &BankRepository{pool: pool}
}

func (r *BankRepository) Create(ctx context.Context, bank *models.Bank) (int, error) {
	const query = `INSERT INTO banks (name, bik) VALUES ($1, $2) RETURNING id`

	var id int
	if err := r.pool.QueryRow(ctx, query, bank.Name, bank.Bik).Scan(&id); err != nil {
		if conflictErr := bankConflictError(err); conflictErr != nil {
			return 0, conflictErr
		}
		return 0, fmt.Errorf("insert bank: %w", err)
	}
	return id, nil
}

func (r *BankRepository) Update(ctx context.Context, bank *models.Bank) error {
	const query = `UPDATE banks SET name = $1, bik = $2 WHERE id = $3`

	tag, err := r.pool.Exec(ctx, query, bank.Name, bank.Bik, bank.ID)
	if err != nil {
		if conflictErr := bankConflictError(err); conflictErr != nil {
			return conflictErr
		}
		return fmt.Errorf("update bank: %w", err)
	}
	if tag.RowsAffected() == 0 {
		return fmt.Errorf("%w: bank %d", application.ErrNotFound, bank.ID)
	}
	return nil
}

// bankConflictError различает unique-violation по name/bik и мэппит в ErrConflict
func bankConflictError(err error) error {
	var pgErr *pgconn.PgError
	if !errors.As(err, &pgErr) || pgErr.Code != "23505" {
		return nil
	}
	switch pgErr.ConstraintName {
	case "banks_name_key":
		return fmt.Errorf("%w: bank name already exists", application.ErrConflict)
	case "banks_bik_key":
		return fmt.Errorf("%w: bank bik already exists", application.ErrConflict)
	default:
		return fmt.Errorf("%w: bank already exists", application.ErrConflict)
	}
}

func (r *BankRepository) List(ctx context.Context) ([]models.Bank, error) {
	const query = `SELECT id, name, bik FROM banks ORDER BY name`

	rows, err := r.pool.Query(ctx, query)
	if err != nil {
		return nil, fmt.Errorf("list banks: %w", err)
	}
	defer rows.Close()

	var banks []models.Bank
	for rows.Next() {
		var b models.Bank
		if err := rows.Scan(&b.ID, &b.Name, &b.Bik); err != nil {
			return nil, fmt.Errorf("scan bank: %w", err)
		}
		banks = append(banks, b)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("list banks: %w", err)
	}
	return banks, nil
}

func (r *BankRepository) Delete(ctx context.Context, id int) error {
	const query = `DELETE FROM banks WHERE id = $1`

	tag, err := r.pool.Exec(ctx, query, id)
	if err != nil {
		return fmt.Errorf("delete bank: %w", err)
	}
	if tag.RowsAffected() == 0 {
		return fmt.Errorf("%w: bank %d", application.ErrNotFound, id)
	}
	return nil
}

func (r *BankRepository) GetByID(ctx context.Context, id int) (*models.Bank, error) {
	const query = `SELECT id, name, bik FROM banks WHERE id = $1`

	var b models.Bank
	err := r.pool.QueryRow(ctx, query, id).Scan(&b.ID, &b.Name, &b.Bik)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, fmt.Errorf("%w: bank %d", application.ErrNotFound, id)
		}
		return nil, fmt.Errorf("get bank: %w", err)
	}
	return &b, nil
}

// поиск по имени
func (r *BankRepository) FindByName(ctx context.Context, canonicalName string) (*models.Bank, error) {
	const query = `SELECT id, name, bik FROM banks WHERE lower(name) = lower($1)`

	var b models.Bank
	err := r.pool.QueryRow(ctx, query, canonicalName).Scan(&b.ID, &b.Name, &b.Bik)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, fmt.Errorf("%w: bank %q", application.ErrNotFound, canonicalName)
		}
		return nil, fmt.Errorf("find bank by name: %w", err)
	}
	return &b, nil
}
