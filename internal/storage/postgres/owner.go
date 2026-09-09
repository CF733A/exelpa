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

// хранилище владельцев
type OwnerRepository struct {
	pool Querier
}

func NewOwnerRepository(pool Querier) *OwnerRepository {
	return &OwnerRepository{pool: pool}
}

func (r *OwnerRepository) Create(ctx context.Context, owner *models.Owner) (int, error) {
	const query = `INSERT INTO owners (first_name, last_name, middle_name, company_name, client_group_id, is_individual) VALUES ($1, $2, $3, $4, $5, $6) RETURNING id`

	var id int
	err := r.pool.QueryRow(ctx, query,
		owner.FirstName, owner.LastName, owner.MiddleName, owner.CompanyName, owner.ClientGroupID, owner.IsIndividual,
	).Scan(&id)
	if err != nil {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == "23505" {
			return 0, fmt.Errorf("%w: company name already exists", application.ErrConflict)
		}
		return 0, fmt.Errorf("insert owner: %w", err)
	}
	return id, nil
}

func (r *OwnerRepository) Update(ctx context.Context, owner *models.Owner) error {
	const query = `UPDATE owners SET first_name = $1, last_name = $2, middle_name = $3, company_name = $4, client_group_id = $5, is_individual = $6 WHERE id = $7`

	tag, err := r.pool.Exec(ctx, query,
		owner.FirstName, owner.LastName, owner.MiddleName, owner.CompanyName, owner.ClientGroupID, owner.IsIndividual, owner.ID,
	)
	if err != nil {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == "23505" {
			return fmt.Errorf("%w: company name already exists", application.ErrConflict)
		}
		return fmt.Errorf("update owner: %w", err)
	}
	if tag.RowsAffected() == 0 {
		return fmt.Errorf("%w: owner %d", application.ErrNotFound, owner.ID)
	}
	return nil
}

func (r *OwnerRepository) List(ctx context.Context) ([]models.Owner, error) {
	const query = `SELECT id, first_name, last_name, middle_name, company_name, client_group_id, is_individual FROM owners ORDER BY id`

	rows, err := r.pool.Query(ctx, query)
	if err != nil {
		return nil, fmt.Errorf("list owners: %w", err)
	}
	defer rows.Close()

	var owners []models.Owner
	for rows.Next() {
		var o models.Owner
		if err := rows.Scan(&o.ID, &o.FirstName, &o.LastName, &o.MiddleName, &o.CompanyName, &o.ClientGroupID, &o.IsIndividual); err != nil {
			return nil, fmt.Errorf("scan owner: %w", err)
		}
		owners = append(owners, o)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("list owners: %w", err)
	}
	return owners, nil
}

func (r *OwnerRepository) Delete(ctx context.Context, id int) error {
	const query = `DELETE FROM owners WHERE id = $1`

	tag, err := r.pool.Exec(ctx, query, id)
	if err != nil {
		return fmt.Errorf("delete owner: %w", err)
	}
	if tag.RowsAffected() == 0 {
		return fmt.Errorf("%w: owner %d", application.ErrNotFound, id)
	}
	return nil
}

func (r *OwnerRepository) GetByID(ctx context.Context, id int) (*models.Owner, error) {
	const query = `SELECT id, first_name, last_name, middle_name, company_name, client_group_id, is_individual FROM owners WHERE id = $1`

	var o models.Owner
	err := r.pool.QueryRow(ctx, query, id).Scan(&o.ID, &o.FirstName, &o.LastName, &o.MiddleName, &o.CompanyName, &o.ClientGroupID, &o.IsIndividual)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, fmt.Errorf("%w: owner %d", application.ErrNotFound, id)
		}
		return nil, fmt.Errorf("get owner: %w", err)
	}
	return &o, nil
}

// список владельцев группы компаний
func (r *OwnerRepository) ListByClientGroup(ctx context.Context, clientGroupID int) ([]models.Owner, error) {
	const query = `SELECT id, first_name, last_name, middle_name, company_name, client_group_id, is_individual FROM owners WHERE client_group_id = $1`

	rows, err := r.pool.Query(ctx, query, clientGroupID)
	if err != nil {
		return nil, fmt.Errorf("list owners by client group: %w", err)
	}
	defer rows.Close()

	var owners []models.Owner
	for rows.Next() {
		var o models.Owner
		if err := rows.Scan(&o.ID, &o.FirstName, &o.LastName, &o.MiddleName, &o.CompanyName, &o.ClientGroupID, &o.IsIndividual); err != nil {
			return nil, fmt.Errorf("scan owner: %w", err)
		}
		owners = append(owners, o)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("list owners by client group: %w", err)
	}
	return owners, nil
}

// список владельцев с названием группы, опционально отфильтрованный по группе
func (r *OwnerRepository) ListWithGroup(ctx context.Context, clientGroupID *int) ([]application.OwnerWithGroup, error) {
	const query = `
		SELECT o.id, o.first_name, o.last_name, o.middle_name, o.company_name, o.client_group_id, o.is_individual, g.name
		FROM owners o
		JOIN client_groups g ON g.id = o.client_group_id
		WHERE $1::int IS NULL OR o.client_group_id = $1
		ORDER BY COALESCE(o.company_name, o.last_name || ' ' || o.first_name)`

	rows, err := r.pool.Query(ctx, query, clientGroupID)
	if err != nil {
		return nil, fmt.Errorf("list owners with group: %w", err)
	}
	defer rows.Close()

	var items []application.OwnerWithGroup
	for rows.Next() {
		var item application.OwnerWithGroup
		if err := rows.Scan(
			&item.Owner.ID, &item.Owner.FirstName, &item.Owner.LastName, &item.Owner.MiddleName,
			&item.Owner.CompanyName, &item.Owner.ClientGroupID, &item.Owner.IsIndividual, &item.GroupName,
		); err != nil {
			return nil, fmt.Errorf("scan owner with group: %w", err)
		}
		items = append(items, item)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("list owners with group: %w", err)
	}
	return items, nil
}

// поиск по имени и компании
func (r *OwnerRepository) FindByNameAndCompany(ctx context.Context, firstName, lastName, middleName, companyName string) (*models.Owner, error) {
	const query = `
		SELECT id, first_name, last_name, middle_name, company_name, client_group_id, is_individual
		FROM owners
		WHERE lower(first_name) = lower($1)
		  AND lower(last_name) = lower($2)
		  AND lower(coalesce(middle_name, '')) = lower(coalesce($3, ''))
		  AND lower(coalesce(company_name, '')) = lower(coalesce($4, ''))`

	var o models.Owner
	err := r.pool.QueryRow(ctx, query, firstName, lastName, nullIfEmpty(middleName), nullIfEmpty(companyName)).
		Scan(&o.ID, &o.FirstName, &o.LastName, &o.MiddleName, &o.CompanyName, &o.ClientGroupID, &o.IsIndividual)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, fmt.Errorf("%w: owner %q %q (%q)", application.ErrNotFound, lastName, firstName, companyName)
		}
		return nil, fmt.Errorf("find owner by name and company: %w", err)
	}
	return &o, nil
}
