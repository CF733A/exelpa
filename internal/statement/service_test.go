package statement

import (
	"context"
	"testing"

	"exelpa-v2/internal/application"
	"exelpa-v2/internal/models"
)

type fakeOwnerLister struct{ owners []models.Owner }

func (f *fakeOwnerLister) List(_ context.Context) ([]models.Owner, error) { return f.owners, nil }

type fakeAccountResolver struct {
	accounts map[string]*models.Account
	nextID   int
}

func (f *fakeAccountResolver) FindByNumber(_ context.Context, number string) (*models.Account, error) {
	if a, ok := f.accounts[number]; ok {
		return a, nil
	}
	return nil, application.ErrNotFound
}

func (f *fakeAccountResolver) Create(_ context.Context, number string, ownerID, bankID int, isTransit bool) (int, error) {
	f.nextID++
	if f.accounts == nil {
		f.accounts = map[string]*models.Account{}
	}
	a := &models.Account{ID: f.nextID, Number: number, OwnerID: ownerID, BankID: bankID, IsTransit: isTransit}
	f.accounts[number] = a
	return a.ID, nil
}

type fakeRowSaver struct {
	saved map[string]bool
	calls int
}

func (f *fakeRowSaver) Save(_ context.Context, _ bool, in application.TransactionInput) (bool, error) {
	f.calls++
	if f.saved == nil {
		f.saved = map[string]bool{}
	}
	if f.saved[in.IdentityHash] {
		return false, nil
	}
	f.saved[in.IdentityHash] = true
	return true, nil
}

func validRow() Row {
	return Row{
		Date:                "06.07.2026",
		DocumentNumber:      "992732",
		CounterpartyName:    "ООО Ромашка",
		CounterpartyINN:     "263208246676",
		CounterpartyBIK:     "044525411",
		CounterpartyAccount: "40802810724610000517",
		DebitAmount:         "0",
		CreditAmount:        "2590921,68",
		Purpose:             "Оплата",
	}
}

func newTestService(owners []models.Owner, accounts map[string]*models.Account) (*Service, *fakeRowSaver) {
	saver := &fakeRowSaver{}
	deps := Deps{
		Owners:   &fakeOwnerLister{owners: owners},
		Accounts: &fakeAccountResolver{accounts: accounts},
		Rows:     saver,
	}
	return NewService(deps, nil), saver
}

func TestProcessSheets_EmptySheetSkippedEvenWithNoOwners(t *testing.T) {
	s, _ := newTestService(nil, nil)
	sheets := []SheetResult{{AccountNumber: "123", OwnerRaw: "", Rows: nil}}

	outcome, pending := s.processSheets(context.Background(), "VTB", sheets)
	if pending != nil {
		t.Fatal("expected no pending account for empty sheet")
	}
	if !outcome.Success() {
		t.Fatalf("expected success for empty sheet, got reason %q", outcome.Reason)
	}
}

func TestProcessSheets_OwnerBlankIsError(t *testing.T) {
	s, _ := newTestService(nil, nil)
	sheets := []SheetResult{{AccountNumber: "123", OwnerRaw: "  ", Rows: []Row{validRow()}}}

	outcome, pending := s.processSheets(context.Background(), "VTB", sheets)
	if pending != nil {
		t.Fatal("expected no pending account")
	}
	if outcome.Success() {
		t.Fatal("expected failure for blank owner with operations present")
	}
}

func TestProcessSheets_OwnerNotFoundIsError(t *testing.T) {
	owners := []models.Owner{{ID: 1, FirstName: "Иван", LastName: "Иванов"}}
	s, _ := newTestService(owners, nil)
	sheets := []SheetResult{{AccountNumber: "123", OwnerRaw: "Петров Петр", Rows: []Row{validRow()}}}

	outcome, pending := s.processSheets(context.Background(), "VTB", sheets)
	if pending != nil {
		t.Fatal("expected no pending account")
	}
	if outcome.Success() {
		t.Fatal("expected failure for unmatched owner")
	}
}

func TestProcessSheets_NewAccountPauses(t *testing.T) {
	owners := []models.Owner{{ID: 7, FirstName: "Артем", LastName: "Логвиненко"}}
	s, saver := newTestService(owners, nil)
	sheets := []SheetResult{{AccountNumber: "40802810724610000517", OwnerRaw: "Логвиненко Артем", Rows: []Row{validRow()}}}

	outcome, pending := s.processSheets(context.Background(), "VTB", sheets)
	if pending == nil {
		t.Fatal("expected pending account for unresolved account number")
	}
	if pending.OwnerID != 7 || pending.AccountNumber != "40802810724610000517" || pending.BankHint != "VTB" {
		t.Fatalf("unexpected pending: %+v", pending)
	}
	if outcome.RowsInserted != 0 || saver.calls != 0 {
		t.Fatal("expected no rows saved before account is resolved")
	}
}

func TestProcessSheets_ExistingAccountSavesRows(t *testing.T) {
	owners := []models.Owner{{ID: 7, FirstName: "Артем", LastName: "Логвиненко"}}
	accounts := map[string]*models.Account{
		"40802810724610000517": {ID: 3, Number: "40802810724610000517", OwnerID: 7, IsTransit: false},
	}
	s, saver := newTestService(owners, accounts)
	sheets := []SheetResult{{AccountNumber: "40802810724610000517", OwnerRaw: "Логвиненко Артем", Rows: []Row{validRow()}}}

	outcome, pending := s.processSheets(context.Background(), "VTB", sheets)
	if pending != nil {
		t.Fatalf("expected no pending, got %+v", pending)
	}
	if !outcome.Success() {
		t.Fatalf("expected success, got reason %q", outcome.Reason)
	}
	if outcome.RowsInserted != 1 || saver.calls != 1 {
		t.Fatalf("expected 1 row inserted, got %d (calls=%d)", outcome.RowsInserted, saver.calls)
	}
}

func TestProcessSheets_DuplicateRowNotDoubleCounted(t *testing.T) {
	owners := []models.Owner{{ID: 7, FirstName: "Артем", LastName: "Логвиненко"}}
	accounts := map[string]*models.Account{
		"40802810724610000517": {ID: 3, Number: "40802810724610000517", OwnerID: 7, IsTransit: false},
	}
	s, saver := newTestService(owners, accounts)
	sheets := []SheetResult{{AccountNumber: "40802810724610000517", OwnerRaw: "Логвиненко Артем", Rows: []Row{validRow()}}}

	first, _ := s.processSheets(context.Background(), "VTB", sheets)
	second, _ := s.processSheets(context.Background(), "VTB", sheets)

	if first.RowsInserted != 1 {
		t.Fatalf("expected first run to insert 1 row, got %d", first.RowsInserted)
	}
	if second.RowsInserted != 0 {
		t.Fatalf("expected second (duplicate) run to insert 0 rows, got %d", second.RowsInserted)
	}
	if saver.calls != 2 {
		t.Fatalf("expected Save to be attempted both times (idempotent no-op), got %d calls", saver.calls)
	}
}

func TestProcessSheets_ZeroInOnePairedSumIsNotAnError(t *testing.T) {
	owners := []models.Owner{{ID: 7, FirstName: "Артем", LastName: "Логвиненко"}}
	accounts := map[string]*models.Account{
		"40802810724610000517": {ID: 3, Number: "40802810724610000517", OwnerID: 7, IsTransit: false},
	}
	s, _ := newTestService(owners, accounts)
	row := validRow()
	row.DebitAmount = "0"
	row.CreditAmount = "100,00"
	sheets := []SheetResult{{AccountNumber: "40802810724610000517", OwnerRaw: "Логвиненко Артем", Rows: []Row{row}}}

	outcome, pending := s.processSheets(context.Background(), "VTB", sheets)
	if pending != nil {
		t.Fatal("expected no pending")
	}
	if !outcome.Success() {
		t.Fatalf("expected success, got reason %q", outcome.Reason)
	}
}

func TestProcessSheets_BlankAmountCellTreatedAsZero(t *testing.T) {
	owners := []models.Owner{{ID: 7, FirstName: "Артем", LastName: "Логвиненко"}}
	accounts := map[string]*models.Account{
		"A": {ID: 1, Number: "A", OwnerID: 7, IsTransit: false},
	}
	s, _ := newTestService(owners, accounts)
	row := validRow()
	row.DebitAmount = "794000"
	row.CreditAmount = "" // банк не пишет явный 0 - ячейка полностью пуста
	sheets := []SheetResult{{AccountNumber: "A", OwnerRaw: "Логвиненко Артем", Rows: []Row{row}}}

	outcome, pending := s.processSheets(context.Background(), "Точка", sheets)
	if pending != nil {
		t.Fatal("expected no pending account")
	}
	if !outcome.Success() {
		t.Fatalf("expected success (blank side treated as 0), got reason %q", outcome.Reason)
	}
	if outcome.RowsInserted != 1 {
		t.Fatalf("expected 1 row inserted, got %d", outcome.RowsInserted)
	}
}

func TestProcessSheets_BothAmountsBlankIsError(t *testing.T) {
	owners := []models.Owner{{ID: 7, FirstName: "Артем", LastName: "Логвиненко"}}
	accounts := map[string]*models.Account{
		"A": {ID: 1, Number: "A", OwnerID: 7, IsTransit: false},
	}
	s, _ := newTestService(owners, accounts)
	row := validRow()
	row.DebitAmount = ""
	row.CreditAmount = ""
	sheets := []SheetResult{{AccountNumber: "A", OwnerRaw: "Логвиненко Артем", Rows: []Row{row}}}

	outcome, pending := s.processSheets(context.Background(), "Точка", sheets)
	if pending != nil {
		t.Fatal("expected no pending account")
	}
	if outcome.Success() {
		t.Fatal("expected failure: both DebitAmount and CreditAmount blank")
	}
}

func TestProcessSheets_MissingFieldAbortsFileButKeepsPriorInserts(t *testing.T) {
	owners := []models.Owner{{ID: 7, FirstName: "Артем", LastName: "Логвиненко"}}
	accounts := map[string]*models.Account{
		"A": {ID: 1, Number: "A", OwnerID: 7, IsTransit: false},
		"B": {ID: 2, Number: "B", OwnerID: 7, IsTransit: false},
	}
	s, saver := newTestService(owners, accounts)

	goodRow := validRow()
	badRow := validRow()
	badRow.CounterpartyName = "" // незаполненное обязательное поле

	sheets := []SheetResult{
		{AccountNumber: "A", OwnerRaw: "Логвиненко Артем", Rows: []Row{goodRow}},
		{AccountNumber: "B", OwnerRaw: "Логвиненко Артем", Rows: []Row{badRow}},
	}

	outcome, pending := s.processSheets(context.Background(), "VTB", sheets)
	if pending != nil {
		t.Fatal("expected no pending account")
	}
	if outcome.Success() {
		t.Fatal("expected failure due to missing field on second sheet")
	}
	if outcome.RowsInserted != 1 {
		t.Fatalf("expected the first sheet's row to remain counted as inserted, got %d", outcome.RowsInserted)
	}
	if saver.calls != 1 {
		t.Fatalf("expected only the first (valid) row to have been attempted, got %d calls", saver.calls)
	}
}

func TestProcessSheets_TransitAccountRequiresCurrencyFields(t *testing.T) {
	owners := []models.Owner{{ID: 7, FirstName: "Артем", LastName: "Логвиненко"}}
	accounts := map[string]*models.Account{
		"CNY-ACC": {ID: 5, Number: "CNY-ACC", OwnerID: 7, IsTransit: true},
	}
	s, _ := newTestService(owners, accounts)
	row := validRow() // без Currency/RurDebitAmount/RurCreditAmount
	sheets := []SheetResult{{AccountNumber: "CNY-ACC", OwnerRaw: "Логвиненко Артем", Rows: []Row{row}}}

	outcome, pending := s.processSheets(context.Background(), "VTB", sheets)
	if pending != nil {
		t.Fatal("expected no pending account")
	}
	if outcome.Success() {
		t.Fatal("expected failure: transit account row missing Currency/Rur* fields")
	}
}

func TestProcessSheets_TransitAccountSavesWithCurrencyFields(t *testing.T) {
	owners := []models.Owner{{ID: 7, FirstName: "Артем", LastName: "Логвиненко"}}
	accounts := map[string]*models.Account{
		"CNY-ACC": {ID: 5, Number: "CNY-ACC", OwnerID: 7, IsTransit: true},
	}
	s, saver := newTestService(owners, accounts)
	row := validRow()
	row.Currency = "CNY"
	row.RurDebitAmount = "0"
	row.RurCreditAmount = "3319700,87"
	sheets := []SheetResult{{AccountNumber: "CNY-ACC", OwnerRaw: "Логвиненко Артем", Rows: []Row{row}}}

	outcome, pending := s.processSheets(context.Background(), "VTB", sheets)
	if pending != nil {
		t.Fatal("expected no pending account")
	}
	if !outcome.Success() {
		t.Fatalf("expected success, got reason %q", outcome.Reason)
	}
	if outcome.RowsInserted != 1 || saver.calls != 1 {
		t.Fatalf("expected 1 row saved, got %d (calls=%d)", outcome.RowsInserted, saver.calls)
	}
}
