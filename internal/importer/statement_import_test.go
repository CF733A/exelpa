package importer

import (
	"archive/zip"
	"bytes"
	"context"
	"errors"
	"os"
	"path/filepath"
	"testing"

	"github.com/xuri/excelize/v2"

	"exelpa-v2/internal/application"
	"exelpa-v2/internal/models"
	"exelpa-v2/internal/statement"
)

// --- fakes: один общий "магазин" счетов реализует одновременно
// statement.AccountResolver (нужды statement.Service) и AccountUsecase (нужды
// StatementImportEngine.Resolve/"create") - как и в проде, где оба указывают
// на один и тот же *application.AccountService.

type siOwnerLister struct{ owners []models.Owner }

func (l *siOwnerLister) List(_ context.Context) ([]models.Owner, error) { return l.owners, nil }

type siAccountStore struct {
	accounts map[string]*models.Account
	nextID   int
}

func newSIAccountStore() *siAccountStore {
	return &siAccountStore{accounts: make(map[string]*models.Account)}
}

func (s *siAccountStore) FindByNumber(_ context.Context, number string) (*models.Account, error) {
	if a, ok := s.accounts[number]; ok {
		return a, nil
	}
	return nil, application.ErrNotFound
}

func (s *siAccountStore) Create(_ context.Context, number string, ownerID, bankID int, isTransit bool) (int, error) {
	s.nextID++
	a := &models.Account{ID: s.nextID, Number: number, OwnerID: ownerID, BankID: bankID, IsTransit: isTransit}
	s.accounts[number] = a
	return a.ID, nil
}

type siRowSaver struct{ saved map[string]bool }

func (s *siRowSaver) Save(_ context.Context, _ bool, in application.TransactionInput) (bool, error) {
	if s.saved == nil {
		s.saved = make(map[string]bool)
	}
	if s.saved[in.IdentityHash] {
		return false, nil
	}
	s.saved[in.IdentityHash] = true
	return true, nil
}

// newTestStatementEngine собирает StatementImportEngine поверх реального
// statement.Service (с настоящим VTBParser, как в проде), но с фейковыми
// зависимостями, и возвращает также общий accountStore для проверок в тестах.
func newTestStatementEngine(owners []models.Owner) (*StatementImportEngine, *siAccountStore) {
	accounts := newSIAccountStore()
	svc := statement.NewService(statement.Deps{
		Owners:   &siOwnerLister{owners: owners},
		Accounts: accounts,
		Rows:     &siRowSaver{},
	}, []statement.BankParser{statement.NewVTBParser()})
	return NewStatementImportEngine(svc, accounts), accounts
}

// writeVTBWorkbook строит минимальный xlsx, распознаваемый VTBParser
// (заголовок "ВЫПИСКА" + подпись "Начальная дата:", разметка "Номер
// счета:"/"Владелец счёта:", обычный - не транзитный - набор колонок).
func writeVTBWorkbook(t *testing.T, dir, filename, account, owner string, rows [][]string) string {
	t.Helper()
	f := excelize.NewFile()
	defer f.Close()
	writeVTBSheet(t, f, f.GetSheetName(0), account, owner, rows)

	path := filepath.Join(dir, filename)
	if err := f.SaveAs(path); err != nil {
		t.Fatalf("save workbook %s: %v", path, err)
	}
	return path
}

func vtbDataRow(doc string) []string {
	return []string{"01.01.2026", doc, "ООО Ромашка", "263208246676", "044525411", "40802810724610000517", "0", "100,00", "Оплата"}
}

const testOwnerRaw = "Индивидуальный Предприниматель ЛОГВИНЕНКО АРТЕМ АЛЕКСАНДРОВИЧ"

func testOwners() []models.Owner {
	middleName := "Александрович"
	return []models.Owner{{ID: 7, FirstName: "Артем", LastName: "Логвиненко", MiddleName: &middleName}}
}

func TestStatementImportEngine_NoPauseReturnsReport(t *testing.T) {
	engine, accounts := newTestStatementEngine(testOwners())
	accounts.accounts["555555555555555555"] = &models.Account{ID: 1, Number: "555555555555555555", OwnerID: 7, BankID: 5}

	path := writeVTBWorkbook(t, t.TempDir(), "in.xlsx", "555555555555555555", testOwnerRaw, [][]string{vtbDataRow("D1")})
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read fixture: %v", err)
	}

	outcome, err := engine.StartImport(context.Background(), "statement.xlsx", data)
	if err != nil {
		t.Fatalf("StartImport: %v", err)
	}
	if outcome.Pause != nil {
		t.Fatalf("expected no pause, got %+v", outcome.Pause)
	}
	if outcome.Report == nil {
		t.Fatal("expected report")
	}
	if outcome.Report.Filename != "statement.xlsx" || outcome.Report.RowsInserted != 1 || outcome.Report.Cancelled || outcome.Report.Error != nil {
		t.Fatalf("unexpected report: %+v", outcome.Report)
	}
}

func TestStatementImportEngine_PauseThenCreateContinuesWithoutDuplicates(t *testing.T) {
	owners := testOwners()
	engine, accounts := newTestStatementEngine(owners)
	// уже существующий счёт с 1 строкой + новый (ещё не существующий) счёт на
	// отдельном листе того же файла
	accounts.accounts["111111111111111111"] = &models.Account{ID: 1, Number: "111111111111111111", OwnerID: 7, BankID: 5}

	dir := t.TempDir()

	// один файл с двумя листами: первый - уже существующий счёт, второй - новый
	f := excelize.NewFile()
	sheet1 := f.GetSheetName(0)
	writeVTBSheet(t, f, sheet1, "111111111111111111", testOwnerRaw, [][]string{vtbDataRow("D1"), vtbDataRow("D2")})
	sheet2 := "Sheet2"
	if _, err := f.NewSheet(sheet2); err != nil {
		t.Fatalf("new sheet: %v", err)
	}
	writeVTBSheet(t, f, sheet2, "222222222222222222", testOwnerRaw, [][]string{vtbDataRow("D3")})
	multiPath := filepath.Join(dir, "multi.xlsx")
	if err := f.SaveAs(multiPath); err != nil {
		t.Fatalf("save multi-sheet workbook: %v", err)
	}
	f.Close()

	data, err := os.ReadFile(multiPath)
	if err != nil {
		t.Fatalf("read fixture: %v", err)
	}

	outcome, err := engine.StartImport(context.Background(), "multi.xlsx", data)
	if err != nil {
		t.Fatalf("StartImport: %v", err)
	}
	if outcome.Pause == nil {
		t.Fatalf("expected pause for unresolved account 222222222222222222, got report %+v", outcome.Report)
	}
	if outcome.Pause.AccountNumber != "222222222222222222" {
		t.Fatalf("unexpected pause: %+v", outcome.Pause)
	}
	if outcome.Pause.OwnerHint == "" {
		t.Fatal("expected non-empty owner hint")
	}
	if outcome.Pause.BankHint != "ВТБ" {
		t.Fatalf("expected bank hint 'ВТБ', got %q", outcome.Pause.BankHint)
	}

	ownerID, bankID, isTransit := 7, 5, false
	outcome2, err := engine.Resolve(context.Background(), outcome.Pause.SessionID, StatementImportDecision{
		Action: "create", OwnerID: &ownerID, BankID: &bankID, IsTransit: &isTransit,
	})
	if err != nil {
		t.Fatalf("Resolve: %v", err)
	}
	if outcome2.Report == nil {
		t.Fatalf("expected final report, got pause %+v", outcome2.Pause)
	}
	// 111111111111111111's 2 rows were already saved before the pause and must not
	// be double-counted on retry; only 222222222222222222's 1 row is new
	if outcome2.Report.RowsInserted != 1 {
		t.Fatalf("expected 1 newly inserted row (existing account's rows deduped), got %d", outcome2.Report.RowsInserted)
	}
	if outcome2.Report.Cancelled || outcome2.Report.Error != nil {
		t.Fatalf("unexpected report: %+v", outcome2.Report)
	}
	created, ok := accounts.accounts["222222222222222222"]
	if !ok {
		t.Fatal("expected 222222222222222222 to have been created")
	}
	if created.OwnerID != ownerID || created.BankID != bankID || created.IsTransit != isTransit {
		t.Fatalf("unexpected created account: %+v", created)
	}
}

func TestStatementImportEngine_CancelAtPauseDoesNotCreateAccount(t *testing.T) {
	engine, accounts := newTestStatementEngine(testOwners())

	path := writeVTBWorkbook(t, t.TempDir(), "in.xlsx", "222222222222222222", testOwnerRaw, [][]string{vtbDataRow("D1")})
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read fixture: %v", err)
	}

	outcome, err := engine.StartImport(context.Background(), "in.xlsx", data)
	if err != nil {
		t.Fatalf("StartImport: %v", err)
	}
	if outcome.Pause == nil {
		t.Fatalf("expected pause, got report %+v", outcome.Report)
	}

	outcome2, err := engine.Resolve(context.Background(), outcome.Pause.SessionID, StatementImportDecision{Action: "cancel"})
	if err != nil {
		t.Fatalf("Resolve cancel: %v", err)
	}
	if outcome2.Report == nil || !outcome2.Report.Cancelled {
		t.Fatalf("expected cancelled report, got %+v", outcome2)
	}
	if _, ok := accounts.accounts["222222222222222222"]; ok {
		t.Fatal("account must not be created on cancel")
	}

	if _, err := engine.Resolve(context.Background(), outcome.Pause.SessionID, StatementImportDecision{Action: "cancel"}); !errors.Is(err, ErrStatementImportSessionNotFound) {
		t.Fatalf("expected session to be gone after cancel, got err=%v", err)
	}
}

func TestStatementImportEngine_ZipWithMultipleFilesAccumulatesRowsInserted(t *testing.T) {
	owners := testOwners()
	engine, accounts := newTestStatementEngine(owners)
	accounts.accounts["333333333333333333"] = &models.Account{ID: 1, Number: "333333333333333333", OwnerID: 7, BankID: 5}
	accounts.accounts["444444444444444444"] = &models.Account{ID: 2, Number: "444444444444444444", OwnerID: 7, BankID: 5}

	dir := t.TempDir()
	pathA := writeVTBWorkbook(t, dir, "a.xlsx", "333333333333333333", testOwnerRaw, [][]string{vtbDataRow("A1"), vtbDataRow("A2")})
	pathB := writeVTBWorkbook(t, dir, "b.xlsx", "444444444444444444", testOwnerRaw, [][]string{vtbDataRow("B1")})

	zipBuf := &bytes.Buffer{}
	zw := zip.NewWriter(zipBuf)
	for _, p := range []string{pathA, pathB} {
		content, err := os.ReadFile(p)
		if err != nil {
			t.Fatalf("read %s: %v", p, err)
		}
		w, err := zw.Create(filepath.Base(p))
		if err != nil {
			t.Fatalf("zip create entry: %v", err)
		}
		if _, err := w.Write(content); err != nil {
			t.Fatalf("zip write entry: %v", err)
		}
	}
	if err := zw.Close(); err != nil {
		t.Fatalf("close zip writer: %v", err)
	}

	outcome, err := engine.StartImport(context.Background(), "bundle.zip", zipBuf.Bytes())
	if err != nil {
		t.Fatalf("StartImport: %v", err)
	}
	if outcome.Pause != nil {
		t.Fatalf("expected no pause, got %+v", outcome.Pause)
	}
	if outcome.Report == nil {
		t.Fatal("expected report")
	}
	if outcome.Report.Filename != "bundle.zip" || outcome.Report.RowsInserted != 3 {
		t.Fatalf("expected 3 rows inserted (2+1) for bundle.zip, got %+v", outcome.Report)
	}
}

func TestStatementImportEngine_UnknownSessionOnResolve(t *testing.T) {
	engine, _ := newTestStatementEngine(nil)

	if _, err := engine.Resolve(context.Background(), "does-not-exist", StatementImportDecision{Action: "cancel"}); !errors.Is(err, ErrStatementImportSessionNotFound) {
		t.Fatalf("expected ErrStatementImportSessionNotFound, got %v", err)
	}
}

// writeVTBSheet fills an existing sheet (created via f.NewSheet or the
// workbook's default sheet) with a VTB-detectable single-account layout.
func writeVTBSheet(t *testing.T, f *excelize.File, sheet, account, owner string, rows [][]string) {
	t.Helper()
	set := func(cell, v string) {
		if err := f.SetCellStr(sheet, cell, v); err != nil {
			t.Fatalf("set cell %s!%s: %v", sheet, cell, err)
		}
	}
	set("A1", "ВЫПИСКА")
	set("A2", "Номер счета:")
	set("B2", account)
	set("C2", "Владелец счёта:")
	set("D2", owner)
	set("A3", "Начальная дата:")
	set("B3", "01.01.2026")

	header := []string{"Дата", "Номер", "Контрагент", "ИНН контрагента", "БИК банка контрагента", "Счет контрагента", "Дебет, RUR", "Кредит, RUR", "Назначение"}
	for i, h := range header {
		cell, _ := excelize.CoordinatesToCellName(i+1, 5)
		set(cell, h)
	}
	for r, row := range rows {
		for c, v := range row {
			cell, _ := excelize.CoordinatesToCellName(c+1, 6+r)
			set(cell, v)
		}
	}
}
