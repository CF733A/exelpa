package importer

import (
	"context"

	"exelpa-v2/internal/models"
)

// нужды импортёра: владельцы
type OwnerUsecase interface {
	FindByNameAndCompany(ctx context.Context, firstName, lastName, middleName, companyName string) (*models.Owner, error)
	Create(ctx context.Context, firstName, lastName string, middleName, companyName *string, clientGroupID int) (int, error)
}

// нужды импортёра: банки
type BankUsecase interface {
	FindByName(ctx context.Context, canonicalName string) (*models.Bank, error)
	Create(ctx context.Context, name string, bik *string) (int, error)
}

// нужды импортёра: счета
type AccountUsecase interface {
	FindByNumber(ctx context.Context, number string) (*models.Account, error)
	Create(ctx context.Context, number string, ownerID, bankID int, isTransit bool) (int, error)
}

// зависимости строки
type Deps struct {
	Owners   OwnerUsecase
	Banks    BankUsecase
	Accounts AccountUsecase
}

// раннер транзакций
type TxRunner interface {
	WithinTx(ctx context.Context, fn func(*Deps) error) error
}
