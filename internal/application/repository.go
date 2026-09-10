package application

import (
	"context"
	"time"

	"exelpa-v2/internal/models"
)

// хранилище владельцев
type OwnerRepository interface {
	Create(ctx context.Context, owner *models.Owner) (int, error)
	Update(ctx context.Context, owner *models.Owner) error
	List(ctx context.Context) ([]models.Owner, error)
	GetByID(ctx context.Context, id int) (*models.Owner, error)
	Delete(ctx context.Context, id int) error
	FindByNameAndCompany(ctx context.Context, firstName, lastName, middleName, companyName string) (*models.Owner, error)
	ListByClientGroup(ctx context.Context, clientGroupID int) ([]models.Owner, error)
	ListWithGroup(ctx context.Context, clientGroupID *int) ([]OwnerWithGroup, error)
}

// владелец вместе с названием его группы компаний
type OwnerWithGroup struct {
	Owner     models.Owner
	GroupName string
}

// хранилище групп компаний
type ClientGroupRepository interface {
	Create(ctx context.Context, group *models.ClientGroup) (int, error)
	Update(ctx context.Context, group *models.ClientGroup) error
	List(ctx context.Context) ([]models.ClientGroup, error)
	GetByID(ctx context.Context, id int) (*models.ClientGroup, error)
	Delete(ctx context.Context, id int) error
}

// хранилище банков
type BankRepository interface {
	Create(ctx context.Context, bank *models.Bank) (int, error)
	Update(ctx context.Context, bank *models.Bank) error
	List(ctx context.Context) ([]models.Bank, error)
	GetByID(ctx context.Context, id int) (*models.Bank, error)
	Delete(ctx context.Context, id int) error
	FindByName(ctx context.Context, canonicalName string) (*models.Bank, error)
}

// хранилище счетов
type AccountRepository interface {
	Create(ctx context.Context, account *models.Account) (int, error)
	Update(ctx context.Context, update AccountUpdate) error
	List(ctx context.Context) ([]AccountListItem, error)
	// ListPage возвращает страницу счетов, отфильтрованных по owner_id/bank_id
	// (nil - без фильтра, оба условия комбинируются через AND), а также общее
	// число счетов, подходящих под фильтр (без учёта limit/offset).
	// limit <= 0 означает "без ограничения" (используется для List).
	ListPage(ctx context.Context, filter AccountFilter, limit, offset int) (items []AccountListItem, total int, err error)
	GetByNumber(ctx context.Context, number string) (*models.Account, error)
	Delete(ctx context.Context, id int) error
}

// фильтр списка счетов
type AccountFilter struct {
	OwnerID *int
	BankID  *int
}

// хранилище операций по обычным счетам
type TransactionRepository interface {
	// Create вставляет операцию; при конфликте по identity_hash (дубль) ничего
	// не меняет и возвращает inserted=false без ошибки
	Create(ctx context.Context, tx *models.Transaction) (inserted bool, err error)

	// ListByAccountAndDateRange возвращает страницу операций счёта за период
	// [from, to] (включительно), а также общее число подходящих записей
	ListByAccountAndDateRange(ctx context.Context, accountID int, from, to time.Time, limit, offset int) (rows []models.Transaction, total int, err error)

	// SumByAccountAndDateRange возвращает суммарные Debit/Credit по всей
	// выборке операций счёта за период [from, to] (включительно), без LIMIT
	SumByAccountAndDateRange(ctx context.Context, accountID int, from, to time.Time) (debitSum, creditSum int64, err error)

	// ListByFilter возвращает страницу операций всех счетов, подходящих под
	// StatementFilter (группа, опционально компания/счёт), за период
	// [From, To] (включительно), а также общее число подходящих записей
	ListByFilter(ctx context.Context, filter StatementFilter, limit, offset int) (rows []models.Transaction, total int, err error)

	// SumByFilter возвращает суммарные Debit/Credit по всей выборке операций,
	// подходящих под StatementFilter, без LIMIT
	SumByFilter(ctx context.Context, filter StatementFilter) (debitSum, creditSum int64, err error)
}

// хранилище операций по транзитным счетам
type TransitTransactionRepository interface {
	// Create вставляет операцию; при конфликте по identity_hash (дубль) ничего
	// не меняет и возвращает inserted=false без ошибки
	Create(ctx context.Context, tx *models.TransitTransaction) (inserted bool, err error)

	// ListByAccountAndDateRange возвращает страницу операций счёта за период
	// [from, to] (включительно), а также общее число подходящих записей
	ListByAccountAndDateRange(ctx context.Context, accountID int, from, to time.Time, limit, offset int) (rows []models.TransitTransaction, total int, err error)

	// SumByAccountAndDateRange возвращает суммарные рублёвые Debit/Credit
	// (RurDebitAmount/RurCreditAmount) по всей выборке операций счёта за
	// период [from, to] (включительно), без LIMIT
	SumByAccountAndDateRange(ctx context.Context, accountID int, from, to time.Time) (debitSum, creditSum int64, err error)

	// ListByFilter возвращает страницу операций всех счетов, подходящих под
	// StatementFilter (группа, опционально компания/счёт), за период
	// [From, To] (включительно), а также общее число подходящих записей
	ListByFilter(ctx context.Context, filter StatementFilter, limit, offset int) (rows []models.TransitTransaction, total int, err error)

	// SumByFilter возвращает суммарные Debit/Credit (в валюте операции) и
	// рублёвый эквивалент RurDebitAmount/RurCreditAmount по всей выборке
	// операций, подходящих под StatementFilter, без LIMIT
	SumByFilter(ctx context.Context, filter StatementFilter) (debitSum, creditSum, rurDebitSum, rurCreditSum int64, err error)
}

// фильтр выборки выписки по группе/компании/счёту и периоду
type StatementFilter struct {
	GroupID   int
	CompanyID *int
	AccountID *int
	From      time.Time
	To        time.Time
}

// изменения счёта
type AccountUpdate struct {
	ID        int
	Number    *string
	OwnerID   *int
	BankID    *int
	IsTransit *bool
}

// строка списка счетов
type AccountListItem struct {
	Account   models.Account
	OwnerName string
	BankName  string
}
