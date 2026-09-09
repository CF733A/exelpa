package application

import (
	"context"
	"time"

	"exelpa-v2/internal/models"
)

const transactionViewPageSize = 20

// строка списка операций для отображения; для TransitTransaction Debit/Credit
// уже приведены к рублёвому эквиваленту (RurDebitAmount/RurCreditAmount)
type ViewRow struct {
	Date             time.Time
	DocumentNumber   string
	CounterpartyName string
	DebitAmount      int64
	CreditAmount     int64
	Purpose          string
}

// результат постраничного просмотра операций по фильтру
type PagedResult struct {
	Rows      []ViewRow
	Total     int
	DebitSum  int64
	CreditSum int64
}

// сервис просмотра сохранённых операций по счёту за период
type TransactionViewService struct {
	transactions TransactionRepository
	transit      TransitTransactionRepository
}

func NewTransactionViewService(transactions TransactionRepository, transit TransitTransactionRepository) *TransactionViewService {
	return &TransactionViewService{transactions: transactions, transit: transit}
}

// View возвращает страницу операций счёта за период [from, to] и итоги
// Debit/Credit по всей отфильтрованной выборке. Если from и to приходятся на
// один и тот же день, диапазон раскрывается до [00:00:00, 23:59:59] этого дня.
// page нумеруется с 1.
func (s *TransactionViewService) View(ctx context.Context, accountID int, isTransit bool, from, to time.Time, page int) (PagedResult, error) {
	from, to = expandSingleDayRange(from, to)
	offset := pageOffset(page)

	if isTransit {
		rows, total, err := s.transit.ListByAccountAndDateRange(ctx, accountID, from, to, transactionViewPageSize, offset)
		if err != nil {
			return PagedResult{}, err
		}
		debitSum, creditSum, err := s.transit.SumByAccountAndDateRange(ctx, accountID, from, to)
		if err != nil {
			return PagedResult{}, err
		}
		return PagedResult{Rows: transitRowsToViewRows(rows), Total: total, DebitSum: debitSum, CreditSum: creditSum}, nil
	}

	rows, total, err := s.transactions.ListByAccountAndDateRange(ctx, accountID, from, to, transactionViewPageSize, offset)
	if err != nil {
		return PagedResult{}, err
	}
	debitSum, creditSum, err := s.transactions.SumByAccountAndDateRange(ctx, accountID, from, to)
	if err != nil {
		return PagedResult{}, err
	}
	return PagedResult{Rows: transactionRowsToViewRows(rows), Total: total, DebitSum: debitSum, CreditSum: creditSum}, nil
}

// Rows возвращает только строки страницы, без пересчёта итогов Debit/Credit —
// используется при переключении страниц уже открытой выборки, чтобы метрики
// (посчитанные один раз в View) не пересчитывались заново на каждой странице.
func (s *TransactionViewService) Rows(ctx context.Context, accountID int, isTransit bool, from, to time.Time, page int) ([]ViewRow, error) {
	from, to = expandSingleDayRange(from, to)
	offset := pageOffset(page)

	if isTransit {
		rows, _, err := s.transit.ListByAccountAndDateRange(ctx, accountID, from, to, transactionViewPageSize, offset)
		if err != nil {
			return nil, err
		}
		return transitRowsToViewRows(rows), nil
	}

	rows, _, err := s.transactions.ListByAccountAndDateRange(ctx, accountID, from, to, transactionViewPageSize, offset)
	if err != nil {
		return nil, err
	}
	return transactionRowsToViewRows(rows), nil
}

func pageOffset(page int) int {
	if page < 1 {
		page = 1
	}
	return (page - 1) * transactionViewPageSize
}

func transactionRowsToViewRows(rows []models.Transaction) []ViewRow {
	viewRows := make([]ViewRow, len(rows))
	for i, r := range rows {
		viewRows[i] = ViewRow{
			Date:             r.Date,
			DocumentNumber:   r.DocumentNumber,
			CounterpartyName: r.CounterpartyName,
			DebitAmount:      r.DebitAmount,
			CreditAmount:     r.CreditAmount,
			Purpose:          r.Purpose,
		}
	}
	return viewRows
}

func transitRowsToViewRows(rows []models.TransitTransaction) []ViewRow {
	viewRows := make([]ViewRow, len(rows))
	for i, r := range rows {
		viewRows[i] = ViewRow{
			Date:             r.Date,
			DocumentNumber:   r.DocumentNumber,
			CounterpartyName: r.CounterpartyName,
			DebitAmount:      r.RurDebitAmount,
			CreditAmount:     r.RurCreditAmount,
			Purpose:          r.Purpose,
		}
	}
	return viewRows
}

// expandSingleDayRange раскрывает совпадающие from/to (сравнение по дате, без
// времени) в диапазон [00:00:00, 23:59:59] этого дня
func expandSingleDayRange(from, to time.Time) (time.Time, time.Time) {
	fy, fm, fd := from.Date()
	ty, tm, td := to.Date()
	if fy == ty && fm == tm && fd == td {
		start := time.Date(fy, fm, fd, 0, 0, 0, 0, from.Location())
		end := time.Date(fy, fm, fd, 23, 59, 59, 0, from.Location())
		return start, end
	}
	return from, to
}
