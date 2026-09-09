package run

import (
	"context"

	"github.com/jackc/pgx/v5/pgxpool"

	"exelpa-v2/internal/application"
	"exelpa-v2/internal/storage/postgres"
)

// раннер транзакции каскадного удаления группы компаний
type clientGroupTxRunner struct {
	pool *pgxpool.Pool
}

func (r *clientGroupTxRunner) WithinTx(ctx context.Context, fn func(*application.ClientGroupDeleteDeps) error) error {
	return postgres.WithinTx(ctx, r.pool, func(q postgres.Querier) error {
		return fn(&application.ClientGroupDeleteDeps{
			Groups: postgres.NewClientGroupRepository(q),
			Owners: postgres.NewOwnerRepository(q),
		})
	})
}
