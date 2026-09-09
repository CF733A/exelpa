package run

import (
	"context"

	"github.com/jackc/pgx/v5/pgxpool"

	"exelpa-v2/internal/application"
	"exelpa-v2/internal/importer"
	"exelpa-v2/internal/storage/postgres"
)

// раннер транзакций
type importTxRunner struct {
	pool *pgxpool.Pool
}

func (r *importTxRunner) WithinTx(ctx context.Context, fn func(*importer.Deps) error) error {
	return postgres.WithinTx(ctx, r.pool, func(q postgres.Querier) error {
		ownerRepo := postgres.NewOwnerRepository(q)
		bankRepo := postgres.NewBankRepository(q)
		accountRepo := postgres.NewAccountRepository(q)
		groupRepo := postgres.NewClientGroupRepository(q)

		return fn(&importer.Deps{
			Owners:   application.NewOwnerService(ownerRepo, groupRepo),
			Banks:    application.NewBankService(bankRepo),
			Accounts: application.NewAccountService(accountRepo, ownerRepo, bankRepo),
		})
	})
}
