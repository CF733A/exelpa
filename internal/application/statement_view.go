package application

import (
	"context"
	"time"

	"exelpa-v2/internal/models"
)

// допустимые значения account_type
const (
	StatementAccountTypeRegular = "regular"
	StatementAccountTypeTransit = "transit"
)

const defaultStatementPageSize = 20

var (
	errStatementGroupRequired      = &sentinelError{sentinel: ErrValidation, message: "не указана группа"}
	errStatementAccountTypeInvalid = &sentinelError{sentinel: ErrValidation, message: `тип счёта должен быть "regular" или "transit"`}
	errStatementDateRequired       = &sentinelError{sentinel: ErrValidation, message: "не указан период (дата начала и дата окончания обязательны)"}
	errStatementDateRangeInvalid   = &sentinelError{sentinel: ErrValidation, message: "дата начала не может быть позже даты окончания"}
)

// параметры запроса выписки
type StatementQuery struct {
	GroupID     int
	CompanyID   *int
	AccountID   *int
	AccountType string
	From        time.Time
	To          time.Time
	Page        int
	PageSize    int
}

// строка выписки; Currency/RurDebitAmount/RurCreditAmount заполнены только
// для account_type=transit, для account_type=regular остаются нулевыми
type StatementRow struct {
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

	Currency        string
	RurDebitAmount  int64
	RurCreditAmount int64
}

// итоги по всей отфильтрованной выборке; RurDebitAmount/RurCreditAmount/
// RurDifference заполнены только для account_type=transit
type StatementTotals struct {
	DebitAmount  int64
	CreditAmount int64
	Difference   int64

	RurDebitAmount  int64
	RurCreditAmount int64
	RurDifference   int64
}

// страница выписки с итогами по всей выборке
type StatementPage struct {
	Items    []StatementRow
	Page     int
	PageSize int
	Total    int
	Totals   StatementTotals
}

// сервис просмотра выписок по счетам группы компаний
type StatementService struct {
	transactions TransactionRepository
	transit      TransitTransactionRepository
}

func NewStatementService(transactions TransactionRepository, transit TransitTransactionRepository) *StatementService {
	return &StatementService{transactions: transactions, transit: transit}
}

// List возвращает страницу операций, подходящих под StatementQuery, и итоги
// по всей отфильтрованной выборке. page < 1 -> 1, pageSize < 1 -> 20.
func (s *StatementService) List(ctx context.Context, q StatementQuery) (StatementPage, error) {
	if q.GroupID <= 0 {
		return StatementPage{}, errStatementGroupRequired
	}
	if q.AccountType != StatementAccountTypeRegular && q.AccountType != StatementAccountTypeTransit {
		return StatementPage{}, errStatementAccountTypeInvalid
	}
	if q.From.IsZero() || q.To.IsZero() {
		return StatementPage{}, errStatementDateRequired
	}
	if q.From.After(q.To) {
		return StatementPage{}, errStatementDateRangeInvalid
	}

	page := q.Page
	if page < 1 {
		page = 1
	}
	pageSize := q.PageSize
	if pageSize < 1 {
		pageSize = defaultStatementPageSize
	}
	offset := (page - 1) * pageSize

	filter := StatementFilter{
		GroupID:   q.GroupID,
		CompanyID: q.CompanyID,
		AccountID: q.AccountID,
		From:      q.From,
		To:        q.To,
	}

	if q.AccountType == StatementAccountTypeTransit {
		rows, total, err := s.transit.ListByFilter(ctx, filter, pageSize, offset)
		if err != nil {
			return StatementPage{}, err
		}
		debitSum, creditSum, rurDebitSum, rurCreditSum, err := s.transit.SumByFilter(ctx, filter)
		if err != nil {
			return StatementPage{}, err
		}
		return StatementPage{
			Items:    transitRowsToStatementRows(rows),
			Page:     page,
			PageSize: pageSize,
			Total:    total,
			Totals: StatementTotals{
				DebitAmount:     debitSum,
				CreditAmount:    creditSum,
				Difference:      debitSum - creditSum,
				RurDebitAmount:  rurDebitSum,
				RurCreditAmount: rurCreditSum,
				RurDifference:   rurDebitSum - rurCreditSum,
			},
		}, nil
	}

	rows, total, err := s.transactions.ListByFilter(ctx, filter, pageSize, offset)
	if err != nil {
		return StatementPage{}, err
	}
	debitSum, creditSum, err := s.transactions.SumByFilter(ctx, filter)
	if err != nil {
		return StatementPage{}, err
	}
	return StatementPage{
		Items:    transactionRowsToStatementRows(rows),
		Page:     page,
		PageSize: pageSize,
		Total:    total,
		Totals: StatementTotals{
			DebitAmount:  debitSum,
			CreditAmount: creditSum,
			Difference:   debitSum - creditSum,
		},
	}, nil
}

func transactionRowsToStatementRows(rows []models.Transaction) []StatementRow {
	out := make([]StatementRow, len(rows))
	for i, r := range rows {
		out[i] = StatementRow{
			IdentityHash:        r.IdentityHash,
			AccountID:           r.AccountID,
			Date:                r.Date,
			DocumentNumber:      r.DocumentNumber,
			CounterpartyName:    r.CounterpartyName,
			CounterpartyINN:     r.CounterpartyINN,
			CounterpartyBIK:     r.CounterpartyBIK,
			CounterpartyAccount: r.CounterpartyAccount,
			DebitAmount:         r.DebitAmount,
			CreditAmount:        r.CreditAmount,
			Purpose:             r.Purpose,
		}
	}
	return out
}

func transitRowsToStatementRows(rows []models.TransitTransaction) []StatementRow {
	out := make([]StatementRow, len(rows))
	for i, r := range rows {
		out[i] = StatementRow{
			IdentityHash:        r.IdentityHash,
			AccountID:           r.AccountID,
			Date:                r.Date,
			DocumentNumber:      r.DocumentNumber,
			CounterpartyName:    r.CounterpartyName,
			CounterpartyINN:     r.CounterpartyINN,
			CounterpartyBIK:     r.CounterpartyBIK,
			CounterpartyAccount: r.CounterpartyAccount,
			DebitAmount:         r.DebitAmount,
			CreditAmount:        r.CreditAmount,
			Purpose:             r.Purpose,
			Currency:            r.Currency,
			RurDebitAmount:      r.RurDebitAmount,
			RurCreditAmount:     r.RurCreditAmount,
		}
	}
	return out
}
