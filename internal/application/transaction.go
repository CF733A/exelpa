package application

import (
	"context"
	"time"

	"exelpa-v2/internal/models"
)

// вход для сохранения одной строки операции; набор полей — объединение
// Transaction и TransitTransaction, лишние для конкретного случая поля
// (Currency/RurDebitAmount/RurCreditAmount) игнорируются, если счёт не транзитный
type TransactionInput struct {
	IdentityHash        string
	AccountID           int
	Date                time.Time
	DocumentNumber      string
	CounterpartyName    string
	CounterpartyINN     string
	CounterpartyBIK     string
	CounterpartyAccount string
	DebitAmount         int64
	CreditAmount        int64
	Purpose             string

	// только для транзитных счетов
	Currency        string
	RurDebitAmount  int64
	RurCreditAmount int64
}

// сервис сохранения операций по счёту
type TransactionService struct {
	transactions TransactionRepository
	transit      TransitTransactionRepository
}

func NewTransactionService(transactions TransactionRepository, transit TransitTransactionRepository) *TransactionService {
	return &TransactionService{transactions: transactions, transit: transit}
}

// Save сохраняет строку как Transaction или TransitTransaction в зависимости
// от isTransit (признака транзитности счёта, к которому относится строка).
// Повторная вставка той же строки (по IdentityHash) — не ошибка, inserted=false.
func (s *TransactionService) Save(ctx context.Context, isTransit bool, in TransactionInput) (inserted bool, err error) {
	if isTransit {
		return s.transit.Create(ctx, &models.TransitTransaction{
			IdentityHash:        in.IdentityHash,
			AccountID:           in.AccountID,
			Date:                in.Date,
			DocumentNumber:      in.DocumentNumber,
			CounterpartyName:    in.CounterpartyName,
			CounterpartyINN:     in.CounterpartyINN,
			CounterpartyBIK:     in.CounterpartyBIK,
			CounterpartyAccount: in.CounterpartyAccount,
			Currency:            in.Currency,
			DebitAmount:         in.DebitAmount,
			CreditAmount:        in.CreditAmount,
			RurDebitAmount:      in.RurDebitAmount,
			RurCreditAmount:     in.RurCreditAmount,
			Purpose:             in.Purpose,
		})
	}

	return s.transactions.Create(ctx, &models.Transaction{
		IdentityHash:        in.IdentityHash,
		AccountID:           in.AccountID,
		Date:                in.Date,
		DocumentNumber:      in.DocumentNumber,
		CounterpartyName:    in.CounterpartyName,
		CounterpartyINN:     in.CounterpartyINN,
		CounterpartyBIK:     in.CounterpartyBIK,
		CounterpartyAccount: in.CounterpartyAccount,
		DebitAmount:         in.DebitAmount,
		CreditAmount:        in.CreditAmount,
		Purpose:             in.Purpose,
	})
}
