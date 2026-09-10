package application

import (
	"context"
	"testing"
	"time"

	"exelpa-v2/internal/models"
)

// фейковый репозиторий обычных операций для тестов сервиса просмотра
type fakeTransactionRepository struct {
	rows []models.Transaction

	// последний диапазон, с которым был вызван List/Sum — для проверки
	// раскрытия диапазона одного дня
	lastFrom, lastTo time.Time
}

func (r *fakeTransactionRepository) Create(_ context.Context, tx *models.Transaction) (bool, error) {
	r.rows = append(r.rows, *tx)
	return true, nil
}

func (r *fakeTransactionRepository) ListByAccountAndDateRange(_ context.Context, accountID int, from, to time.Time, limit, offset int) ([]models.Transaction, int, error) {
	r.lastFrom, r.lastTo = from, to
	matched := filterTransactions(r.rows, accountID, from, to)
	total := len(matched)
	if offset >= total {
		return nil, total, nil
	}
	end := offset + limit
	if end > total {
		end = total
	}
	return matched[offset:end], total, nil
}

func (r *fakeTransactionRepository) SumByAccountAndDateRange(_ context.Context, accountID int, from, to time.Time) (int64, int64, error) {
	r.lastFrom, r.lastTo = from, to
	var debitSum, creditSum int64
	for _, tx := range filterTransactions(r.rows, accountID, from, to) {
		debitSum += tx.DebitAmount
		creditSum += tx.CreditAmount
	}
	return debitSum, creditSum, nil
}

func (r *fakeTransactionRepository) ListByFilter(_ context.Context, filter StatementFilter, limit, offset int) ([]models.Transaction, int, error) {
	matched := filterTransactionsByStatementFilter(r.rows, filter)
	total := len(matched)
	if offset >= total {
		return nil, total, nil
	}
	end := offset + limit
	if end > total {
		end = total
	}
	return matched[offset:end], total, nil
}

func (r *fakeTransactionRepository) SumByFilter(_ context.Context, filter StatementFilter) (int64, int64, error) {
	var debitSum, creditSum int64
	for _, tx := range filterTransactionsByStatementFilter(r.rows, filter) {
		debitSum += tx.DebitAmount
		creditSum += tx.CreditAmount
	}
	return debitSum, creditSum, nil
}

func filterTransactionsByStatementFilter(rows []models.Transaction, filter StatementFilter) []models.Transaction {
	var out []models.Transaction
	for _, tx := range rows {
		if filter.AccountID != nil && tx.AccountID != *filter.AccountID {
			continue
		}
		if tx.Date.Before(filter.From) || tx.Date.After(filter.To) {
			continue
		}
		out = append(out, tx)
	}
	return out
}

func filterTransactions(rows []models.Transaction, accountID int, from, to time.Time) []models.Transaction {
	var out []models.Transaction
	for _, tx := range rows {
		if tx.AccountID != accountID {
			continue
		}
		if tx.Date.Before(from) || tx.Date.After(to) {
			continue
		}
		out = append(out, tx)
	}
	return out
}

// фейковый репозиторий транзитных операций для тестов сервиса просмотра
type fakeTransitTransactionRepository struct {
	rows []models.TransitTransaction
}

func (r *fakeTransitTransactionRepository) Create(_ context.Context, tx *models.TransitTransaction) (bool, error) {
	r.rows = append(r.rows, *tx)
	return true, nil
}

func (r *fakeTransitTransactionRepository) ListByAccountAndDateRange(_ context.Context, accountID int, from, to time.Time, limit, offset int) ([]models.TransitTransaction, int, error) {
	matched := filterTransitTransactions(r.rows, accountID, from, to)
	total := len(matched)
	if offset >= total {
		return nil, total, nil
	}
	end := offset + limit
	if end > total {
		end = total
	}
	return matched[offset:end], total, nil
}

func (r *fakeTransitTransactionRepository) SumByAccountAndDateRange(_ context.Context, accountID int, from, to time.Time) (int64, int64, error) {
	var debitSum, creditSum int64
	for _, tx := range filterTransitTransactions(r.rows, accountID, from, to) {
		debitSum += tx.RurDebitAmount
		creditSum += tx.RurCreditAmount
	}
	return debitSum, creditSum, nil
}

func (r *fakeTransitTransactionRepository) ListByFilter(_ context.Context, filter StatementFilter, limit, offset int) ([]models.TransitTransaction, int, error) {
	matched := filterTransitTransactionsByStatementFilter(r.rows, filter)
	total := len(matched)
	if offset >= total {
		return nil, total, nil
	}
	end := offset + limit
	if end > total {
		end = total
	}
	return matched[offset:end], total, nil
}

func (r *fakeTransitTransactionRepository) SumByFilter(_ context.Context, filter StatementFilter) (debitSum, creditSum, rurDebitSum, rurCreditSum int64, err error) {
	for _, tx := range filterTransitTransactionsByStatementFilter(r.rows, filter) {
		debitSum += tx.DebitAmount
		creditSum += tx.CreditAmount
		rurDebitSum += tx.RurDebitAmount
		rurCreditSum += tx.RurCreditAmount
	}
	return debitSum, creditSum, rurDebitSum, rurCreditSum, nil
}

func filterTransitTransactionsByStatementFilter(rows []models.TransitTransaction, filter StatementFilter) []models.TransitTransaction {
	var out []models.TransitTransaction
	for _, tx := range rows {
		if filter.AccountID != nil && tx.AccountID != *filter.AccountID {
			continue
		}
		if tx.Date.Before(filter.From) || tx.Date.After(filter.To) {
			continue
		}
		out = append(out, tx)
	}
	return out
}

func filterTransitTransactions(rows []models.TransitTransaction, accountID int, from, to time.Time) []models.TransitTransaction {
	var out []models.TransitTransaction
	for _, tx := range rows {
		if tx.AccountID != accountID {
			continue
		}
		if tx.Date.Before(from) || tx.Date.After(to) {
			continue
		}
		out = append(out, tx)
	}
	return out
}

func day(d int) time.Time { return time.Date(2026, 1, d, 0, 0, 0, 0, time.UTC) }

func TestTransactionViewService_SelectsRepositoryByIsTransit(t *testing.T) {
	transactions := &fakeTransactionRepository{rows: []models.Transaction{
		{AccountID: 1, Date: day(1), DebitAmount: 100, CreditAmount: 0},
	}}
	transit := &fakeTransitTransactionRepository{rows: []models.TransitTransaction{
		{AccountID: 1, Date: day(1), RurDebitAmount: 500, RurCreditAmount: 0},
	}}
	svc := NewTransactionViewService(transactions, transit)

	result, err := svc.View(context.Background(), 1, false, day(1), day(1), 1)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if result.DebitSum != 100 {
		t.Fatalf("isTransit=false: DebitSum = %d, want 100 (from TransactionRepository)", result.DebitSum)
	}

	result, err = svc.View(context.Background(), 1, true, day(1), day(1), 1)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if result.DebitSum != 500 {
		t.Fatalf("isTransit=true: DebitSum = %d, want 500 (from TransitTransactionRepository, rur amount)", result.DebitSum)
	}
}

func TestTransactionViewService_ExpandsSingleDayRange(t *testing.T) {
	transactions := &fakeTransactionRepository{}
	transit := &fakeTransitTransactionRepository{}
	svc := NewTransactionViewService(transactions, transit)

	same := day(15)
	if _, err := svc.View(context.Background(), 1, false, same, same, 1); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	wantFrom := time.Date(2026, 1, 15, 0, 0, 0, 0, time.UTC)
	wantTo := time.Date(2026, 1, 15, 23, 59, 59, 0, time.UTC)
	if !transactions.lastFrom.Equal(wantFrom) || !transactions.lastTo.Equal(wantTo) {
		t.Fatalf("range = [%v, %v], want [%v, %v]", transactions.lastFrom, transactions.lastTo, wantFrom, wantTo)
	}
}

func TestTransactionViewService_TotalsAndPagination(t *testing.T) {
	var rows []models.Transaction
	for i := 1; i <= 25; i++ {
		rows = append(rows, models.Transaction{
			AccountID:    1,
			Date:         day(1),
			DebitAmount:  int64(i),
			CreditAmount: int64(i * 2),
		})
	}
	transactions := &fakeTransactionRepository{rows: rows}
	transit := &fakeTransitTransactionRepository{}
	svc := NewTransactionViewService(transactions, transit)

	page1, err := svc.View(context.Background(), 1, false, day(1), day(1), 1)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if page1.Total != 25 {
		t.Errorf("Total = %d, want 25", page1.Total)
	}
	if len(page1.Rows) != 20 {
		t.Errorf("page 1 rows = %d, want 20", len(page1.Rows))
	}
	var wantDebitSum, wantCreditSum int64
	for i := 1; i <= 25; i++ {
		wantDebitSum += int64(i)
		wantCreditSum += int64(i * 2)
	}
	if page1.DebitSum != wantDebitSum {
		t.Errorf("DebitSum = %d, want %d (sum over full selection, not just page)", page1.DebitSum, wantDebitSum)
	}
	if page1.CreditSum != wantCreditSum {
		t.Errorf("CreditSum = %d, want %d", page1.CreditSum, wantCreditSum)
	}

	page2, err := svc.View(context.Background(), 1, false, day(1), day(1), 2)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(page2.Rows) != 5 {
		t.Errorf("page 2 rows = %d, want 5", len(page2.Rows))
	}
	if page2.Total != 25 || page2.DebitSum != wantDebitSum {
		t.Errorf("page 2 totals differ from page 1: Total=%d DebitSum=%d", page2.Total, page2.DebitSum)
	}
}

func TestTransactionViewService_Rows_MatchesViewPageWithoutRecomputingSums(t *testing.T) {
	var rows []models.Transaction
	for i := 1; i <= 25; i++ {
		rows = append(rows, models.Transaction{
			AccountID:    1,
			Date:         day(1),
			DebitAmount:  int64(i),
			CreditAmount: int64(i * 2),
		})
	}
	transactions := &fakeTransactionRepository{rows: rows}
	transit := &fakeTransitTransactionRepository{}
	svc := NewTransactionViewService(transactions, transit)

	page2, err := svc.Rows(context.Background(), 1, false, day(1), day(1), 2)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(page2) != 5 {
		t.Fatalf("page 2 rows = %d, want 5", len(page2))
	}
	if page2[0].DebitAmount != 21 {
		t.Errorf("first row of page 2 DebitAmount = %d, want 21", page2[0].DebitAmount)
	}
}

func TestTransactionViewService_EmptySelection(t *testing.T) {
	transactions := &fakeTransactionRepository{}
	transit := &fakeTransitTransactionRepository{}
	svc := NewTransactionViewService(transactions, transit)

	result, err := svc.View(context.Background(), 1, false, day(1), day(31), 1)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if result.Total != 0 || len(result.Rows) != 0 || result.DebitSum != 0 || result.CreditSum != 0 {
		t.Errorf("expected empty result, got %+v", result)
	}
}
