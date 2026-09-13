// сборка приложения
package run

import (
	"context"
	"fmt"

	"exelpa-v2/internal/application"
	"exelpa-v2/internal/bankalias"
	"exelpa-v2/internal/config"
	"exelpa-v2/internal/importer"
	"exelpa-v2/internal/statement"
	"exelpa-v2/internal/storage/postgres"
)

// UserFinder — поиск пользователя веб-интерфейса по логину для входа
type UserFinder interface {
	FindByUsername(ctx context.Context, username string) (id int, passwordHash string, err error)
}

const (
	statementIncomingDir = "storage/incoming/transactions"
	statementArchiveDir  = "storage/archive"
	statementErrDir      = "storage/err"
)

// приложение
type App struct {
	Owners          *application.OwnerService
	Banks           *application.BankService
	Accounts        *application.AccountService
	ClientGroups    *application.ClientGroupService
	Import          *importer.Service
	AccountImport   *importer.AccountImportEngine
	StatementImport *importer.StatementImportEngine
	TransactionView *application.TransactionViewService
	Statements      *application.StatementService

	Statement      *statement.Service
	StatementFiles *statement.Manager

	Users     UserFinder
	JWTSecret string

	ServerAddr string
}

// инициализация
func New(ctx context.Context) (*App, func(), error) {
	cfg, err := config.Load()
	if err != nil {
		return nil, nil, err
	}

	pool, err := postgres.NewPool(ctx, cfg.DSN())
	if err != nil {
		return nil, nil, fmt.Errorf("connect to database: %w", err)
	}

	ownerRepo := postgres.NewOwnerRepository(pool)
	bankRepo := postgres.NewBankRepository(pool)
	accountRepo := postgres.NewAccountRepository(pool)
	groupRepo := postgres.NewClientGroupRepository(pool)
	transactionRepo := postgres.NewTransactionRepository(pool)
	transitTransactionRepo := postgres.NewTransitTransactionRepository(pool)
	userRepo := postgres.NewUserRepository(pool)

	groups := application.NewClientGroupService(groupRepo, &clientGroupTxRunner{pool: pool})
	owners := application.NewOwnerService(ownerRepo, groupRepo)
	banks := application.NewBankService(bankRepo)
	accounts := application.NewAccountService(
		accountRepo,
		ownerRepo,
		bankRepo,
	)
	transactions := application.NewTransactionService(transactionRepo, transitTransactionRepo)
	transactionView := application.NewTransactionViewService(transactionRepo, transitTransactionRepo)
	statements := application.NewStatementService(transactionRepo, transitTransactionRepo)

	if err := bankalias.Seed(ctx, banks); err != nil {
		return nil, nil, fmt.Errorf("seed bank catalog: %w", err)
	}

	app := &App{
		Owners:          owners,
		Banks:           banks,
		Accounts:        accounts,
		ClientGroups:    groups,
		TransactionView: transactionView,
		Statements:      statements,
		Users:           userRepo,
		JWTSecret:       cfg.JWTSecret,
		ServerAddr:      ":" + cfg.ServerPort,
	}

	app.Import = importer.NewService(&importTxRunner{pool: pool})
	app.AccountImport = importer.NewAccountImportEngine(owners, banks, groups, accounts)

	app.Statement = statement.NewService(statement.Deps{
		Owners:   owners,
		Accounts: accounts,
		Rows:     transactions,
	}, []statement.BankParser{
		statement.NewVTBParser(),
		statement.NewTochkaParser(),
	})
	app.StatementFiles = statement.NewManager(statementIncomingDir, statementArchiveDir, statementErrDir)
	app.StatementImport = importer.NewStatementImportEngine(app.Statement, accounts)

	cleanup := func() {
		pool.Close()
	}

	return app, cleanup, nil
}
