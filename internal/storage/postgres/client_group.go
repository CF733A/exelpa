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

// хранилище групп компаний
type ClientGroupRepository struct {
	pool Querier
}

func NewClientGroupRepository(pool Querier) *ClientGroupRepository {
	return &ClientGroupRepository{pool: pool}
}

func (r *ClientGroupRepository) Create(ctx context.Context, group *models.ClientGroup) (int, error) {
	const query = `INSERT INTO client_groups (name) VALUES ($1) RETURNING id`

	var id int
	if err := r.pool.QueryRow(ctx, query, group.Name).Scan(&id); err != nil {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == "23505" {
			return 0, fmt.Errorf("%w: client group name %q already exists", application.ErrConflict, group.Name)
		}
		return 0, fmt.Errorf("insert client group: %w", err)
	}
	return id, nil
}

func (r *ClientGroupRepository) Update(ctx context.Context, group *models.ClientGroup) error {
	const query = `UPDATE client_groups SET name = $1 WHERE id = $2`

	tag, err := r.pool.Exec(ctx, query, group.Name, group.ID)
	if err != nil {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == "23505" {
			return fmt.Errorf("%w: client group name %q already exists", application.ErrConflict, group.Name)
		}
		return fmt.Errorf("update client group: %w", err)
	}
	if tag.RowsAffected() == 0 {
		return fmt.Errorf("%w: client group %d", application.ErrNotFound, group.ID)
	}
	return nil
}

func (r *ClientGroupRepository) List(ctx context.Context) ([]models.ClientGroup, error) {
	const query = `SELECT id, name FROM client_groups ORDER BY name`

	rows, err := r.pool.Query(ctx, query)
	if err != nil {
		return nil, fmt.Errorf("list client groups: %w", err)
	}
	defer rows.Close()

	var groups []models.ClientGroup
	for rows.Next() {
		var g models.ClientGroup
		if err := rows.Scan(&g.ID, &g.Name); err != nil {
			return nil, fmt.Errorf("scan client group: %w", err)
		}
		groups = append(groups, g)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("list client groups: %w", err)
	}
	return groups, nil
}

func (r *ClientGroupRepository) GetByID(ctx context.Context, id int) (*models.ClientGroup, error) {
	const query = `SELECT id, name FROM client_groups WHERE id = $1`

	var g models.ClientGroup
	err := r.pool.QueryRow(ctx, query, id).Scan(&g.ID, &g.Name)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, fmt.Errorf("%w: client group %d", application.ErrNotFound, id)
		}
		return nil, fmt.Errorf("get client group: %w", err)
	}
	return &g, nil
}

func (r *ClientGroupRepository) Delete(ctx context.Context, id int) error {
	const query = `DELETE FROM client_groups WHERE id = $1`

	tag, err := r.pool.Exec(ctx, query, id)
	if err != nil {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == "23503" {
			return fmt.Errorf("%w: client group %d is referenced by owners", application.ErrConflict, id)
		}
		return fmt.Errorf("delete client group: %w", err)
	}
	if tag.RowsAffected() == 0 {
		return fmt.Errorf("%w: client group %d", application.ErrNotFound, id)
	}
	return nil
}
