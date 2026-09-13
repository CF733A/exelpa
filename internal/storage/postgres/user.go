package postgres

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"

	"exelpa-v2/internal/application"
)

// хранилище пользователей веб-интерфейса
type UserRepository struct {
	pool Querier
}

func NewUserRepository(pool Querier) *UserRepository {
	return &UserRepository{pool: pool}
}

// FindByUsername возвращает id и хэш пароля пользователя по логину
func (r *UserRepository) FindByUsername(ctx context.Context, username string) (int, string, error) {
	const query = `SELECT id, password_hash FROM users WHERE username = $1`

	var id int
	var passwordHash string
	err := r.pool.QueryRow(ctx, query, username).Scan(&id, &passwordHash)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return 0, "", fmt.Errorf("%w: user %q", application.ErrNotFound, username)
		}
		return 0, "", fmt.Errorf("find user by username: %w", err)
	}
	return id, passwordHash, nil
}
