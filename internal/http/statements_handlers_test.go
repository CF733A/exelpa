package http

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strconv"
	"testing"
	"time"

	"exelpa-v2/internal/application"
	"exelpa-v2/internal/models"
	"exelpa-v2/internal/run"
)

// --- фейковые репозитории операций для HTTP-тестов выписок ---
// фильтр по GroupID/CompanyID здесь не моделируется (это уже покрыто
// тестами internal/storage/postgres); фейк фильтрует только по AccountID
// (если указан) и периоду - этого достаточно, чтобы проверить парсинг
// параметров, форму ответа и делегирование в StatementService.

type fakeStatementTransactionRepo struct {
	rows []models.Transaction
}

func (r *fakeStatementTransactionRepo) Create(_ context.Context, tx *models.Transaction) (bool, error) {
	r.rows = append(r.rows, *tx)
	return true, nil
}

func (r *fakeStatementTransactionRepo) ListByAccountAndDateRange(context.Context, int, time.Time, time.Time, int, int) ([]models.Transaction, int, error) {
	return nil, 0, nil
}

func (r *fakeStatementTransactionRepo) SumByAccountAndDateRange(context.Context, int, time.Time, time.Time) (int64, int64, error) {
	return 0, 0, nil
}

func (r *fakeStatementTransactionRepo) ListByFilter(_ context.Context, filter application.StatementFilter, limit, offset int) ([]models.Transaction, int, error) {
	matched := r.matched(filter)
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

func (r *fakeStatementTransactionRepo) SumByFilter(_ context.Context, filter application.StatementFilter) (int64, int64, error) {
	var debitSum, creditSum int64
	for _, tx := range r.matched(filter) {
		debitSum += tx.DebitAmount
		creditSum += tx.CreditAmount
	}
	return debitSum, creditSum, nil
}

func (r *fakeStatementTransactionRepo) matched(filter application.StatementFilter) []models.Transaction {
	var out []models.Transaction
	for _, tx := range r.rows {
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

type fakeStatementTransitRepo struct {
	rows []models.TransitTransaction
}

func (r *fakeStatementTransitRepo) Create(_ context.Context, tx *models.TransitTransaction) (bool, error) {
	r.rows = append(r.rows, *tx)
	return true, nil
}

func (r *fakeStatementTransitRepo) ListByAccountAndDateRange(context.Context, int, time.Time, time.Time, int, int) ([]models.TransitTransaction, int, error) {
	return nil, 0, nil
}

func (r *fakeStatementTransitRepo) SumByAccountAndDateRange(context.Context, int, time.Time, time.Time) (int64, int64, error) {
	return 0, 0, nil
}

func (r *fakeStatementTransitRepo) ListByFilter(_ context.Context, filter application.StatementFilter, limit, offset int) ([]models.TransitTransaction, int, error) {
	matched := r.matched(filter)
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

func (r *fakeStatementTransitRepo) SumByFilter(_ context.Context, filter application.StatementFilter) (debitSum, creditSum, rurDebitSum, rurCreditSum int64, err error) {
	for _, tx := range r.matched(filter) {
		debitSum += tx.DebitAmount
		creditSum += tx.CreditAmount
		rurDebitSum += tx.RurDebitAmount
		rurCreditSum += tx.RurCreditAmount
	}
	return debitSum, creditSum, rurDebitSum, rurCreditSum, nil
}

func (r *fakeStatementTransitRepo) matched(filter application.StatementFilter) []models.TransitTransaction {
	var out []models.TransitTransaction
	for _, tx := range r.rows {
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

func newStatementsTestRouter(transactions *fakeStatementTransactionRepo, transit *fakeStatementTransitRepo) *chiRouterWrapper {
	app := &run.App{
		Statements: application.NewStatementService(transactions, transit),
	}
	return &chiRouterWrapper{handler: newRouter(app)}
}

func TestHandleStatementsList_MissingGroupID(t *testing.T) {
	router := newStatementsTestRouter(&fakeStatementTransactionRepo{}, &fakeStatementTransitRepo{})

	req := httptest.NewRequest(http.MethodGet, "/api/statements?account_type=regular&date_from=2026-01-01&date_to=2026-01-31", nil)
	rec := router.do(req)

	if rec.Code != http.StatusBadRequest {
		t.Fatalf("status = %d, want %d, body=%s", rec.Code, http.StatusBadRequest, rec.Body.String())
	}
}

func TestHandleStatementsList_InvalidAccountType(t *testing.T) {
	router := newStatementsTestRouter(&fakeStatementTransactionRepo{}, &fakeStatementTransitRepo{})

	req := httptest.NewRequest(http.MethodGet, "/api/statements?group_id=1&account_type=bogus&date_from=2026-01-01&date_to=2026-01-31", nil)
	rec := router.do(req)

	if rec.Code != http.StatusBadRequest {
		t.Fatalf("status = %d, want %d, body=%s", rec.Code, http.StatusBadRequest, rec.Body.String())
	}
}

func TestHandleStatementsList_MissingDates(t *testing.T) {
	router := newStatementsTestRouter(&fakeStatementTransactionRepo{}, &fakeStatementTransitRepo{})

	req := httptest.NewRequest(http.MethodGet, "/api/statements?group_id=1&account_type=regular", nil)
	rec := router.do(req)

	if rec.Code != http.StatusBadRequest {
		t.Fatalf("status = %d, want %d, body=%s", rec.Code, http.StatusBadRequest, rec.Body.String())
	}
}

func TestHandleStatementsList_InvalidDateFormat(t *testing.T) {
	router := newStatementsTestRouter(&fakeStatementTransactionRepo{}, &fakeStatementTransitRepo{})

	req := httptest.NewRequest(http.MethodGet, "/api/statements?group_id=1&account_type=regular&date_from=01-01-2026&date_to=2026-01-31", nil)
	rec := router.do(req)

	if rec.Code != http.StatusBadRequest {
		t.Fatalf("status = %d, want %d, body=%s", rec.Code, http.StatusBadRequest, rec.Body.String())
	}
}

func TestHandleStatementsList_Regular_ReturnsExpectedShape(t *testing.T) {
	transactions := &fakeStatementTransactionRepo{rows: []models.Transaction{
		{IdentityHash: "reg-1", AccountID: 5, Date: time.Date(2026, 1, 10, 0, 0, 0, 0, time.UTC), DocumentNumber: "1", CounterpartyName: "ООО Ромашка", CounterpartyINN: "123", CounterpartyBIK: "044525225", CounterpartyAccount: "4070", DebitAmount: 150000, CreditAmount: 0, Purpose: "Оплата"},
	}}
	router := newStatementsTestRouter(transactions, &fakeStatementTransitRepo{})

	req := httptest.NewRequest(http.MethodGet, "/api/statements?group_id=1&account_type=regular&date_from=2026-01-01&date_to=2026-01-31", nil)
	rec := router.do(req)

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d, body=%s", rec.Code, http.StatusOK, rec.Body.String())
	}
	resp := decodeJSON[statementListResponse](t, rec.Body)
	if len(resp.Items) != 1 {
		t.Fatalf("items = %+v, want 1 item", resp.Items)
	}
	item := resp.Items[0]
	if item.IdentityHash != "reg-1" || item.DebitAmount != 150000 || item.CounterpartyINN != "123" {
		t.Fatalf("unexpected item: %+v", item)
	}
	if item.RurDebitAmount != nil || item.RurCreditAmount != nil || item.Currency != "" {
		t.Fatalf("regular item should not carry transit-only fields: %+v", item)
	}
	if resp.Totals.DebitAmount != 150000 || resp.Totals.Difference != 150000 {
		t.Fatalf("unexpected totals: %+v", resp.Totals)
	}
	if resp.Totals.RurDebitAmount != nil {
		t.Fatalf("regular totals should not carry rur fields: %+v", resp.Totals)
	}
	if resp.Page != 1 || resp.PageSize != 20 || resp.Total != 1 {
		t.Fatalf("unexpected pagination: page=%d page_size=%d total=%d", resp.Page, resp.PageSize, resp.Total)
	}
}

func TestHandleStatementsList_Transit_ReturnsExpectedShape(t *testing.T) {
	transit := &fakeStatementTransitRepo{rows: []models.TransitTransaction{
		{IdentityHash: "tr-1", AccountID: 5, Date: time.Date(2026, 1, 10, 0, 0, 0, 0, time.UTC), Currency: "USD", DebitAmount: 900000, CreditAmount: 0, RurDebitAmount: 9000000, RurCreditAmount: 0},
	}}
	router := newStatementsTestRouter(&fakeStatementTransactionRepo{}, transit)

	req := httptest.NewRequest(http.MethodGet, "/api/statements?group_id=1&account_type=transit&date_from=2026-01-01&date_to=2026-01-31", nil)
	rec := router.do(req)

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d, body=%s", rec.Code, http.StatusOK, rec.Body.String())
	}
	resp := decodeJSON[statementListResponse](t, rec.Body)
	if len(resp.Items) != 1 {
		t.Fatalf("items = %+v, want 1 item", resp.Items)
	}
	item := resp.Items[0]
	if item.Currency != "USD" || item.DebitAmount != 900000 {
		t.Fatalf("unexpected item currency/debit: %+v", item)
	}
	if item.RurDebitAmount == nil || *item.RurDebitAmount != 9000000 {
		t.Fatalf("unexpected item rur_debit_amount: %+v", item)
	}
	if resp.Totals.RurDebitAmount == nil || *resp.Totals.RurDebitAmount != 9000000 {
		t.Fatalf("unexpected totals rur_debit_amount: %+v", resp.Totals)
	}
	if resp.Totals.RurDifference == nil || *resp.Totals.RurDifference != 9000000 {
		t.Fatalf("unexpected totals rur_difference: %+v", resp.Totals)
	}
}

func TestHandleStatementsList_Pagination(t *testing.T) {
	var rows []models.Transaction
	for i := 1; i <= 25; i++ {
		rows = append(rows, models.Transaction{
			IdentityHash: "page-" + strconv.Itoa(i),
			AccountID:    5,
			Date:         time.Date(2026, 1, i, 0, 0, 0, 0, time.UTC),
			DebitAmount:  int64(i),
		})
	}
	transactions := &fakeStatementTransactionRepo{rows: rows}
	router := newStatementsTestRouter(transactions, &fakeStatementTransitRepo{})

	req := httptest.NewRequest(http.MethodGet, "/api/statements?group_id=1&account_type=regular&date_from=2026-01-01&date_to=2026-01-31&page=2&page_size=20", nil)
	rec := router.do(req)

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d, body=%s", rec.Code, http.StatusOK, rec.Body.String())
	}
	resp := decodeJSON[statementListResponse](t, rec.Body)
	if resp.Page != 2 || resp.PageSize != 20 || resp.Total != 25 {
		t.Fatalf("unexpected pagination: page=%d page_size=%d total=%d", resp.Page, resp.PageSize, resp.Total)
	}
	if len(resp.Items) != 5 {
		t.Fatalf("page 2 items = %d, want 5", len(resp.Items))
	}
	// итоги считаются по всей выборке (1..25), а не только по видимой странице
	var want int64
	for i := 1; i <= 25; i++ {
		want += int64(i)
	}
	if resp.Totals.DebitAmount != want {
		t.Fatalf("Totals.DebitAmount = %d, want %d (sum across all pages)", resp.Totals.DebitAmount, want)
	}
}
