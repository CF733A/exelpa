package http

import (
	"bytes"
	"context"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/xuri/excelize/v2"

	"exelpa-v2/internal/application"
	"exelpa-v2/internal/importer"
	"exelpa-v2/internal/models"
	"exelpa-v2/internal/run"
	"exelpa-v2/internal/statement"
)

// fakeStatementOwnerLister/fakeStatementRowSaver - минимальные зависимости
// statement.Service для HTTP-тестов этой capability (сопоставление банка -
// уже покрыто internal/statement, здесь важен только сквозной HTTP-контракт)
type fakeStatementOwnerLister struct{ owners []models.Owner }

func (l *fakeStatementOwnerLister) List(_ context.Context) ([]models.Owner, error) {
	return l.owners, nil
}

type fakeStatementRowSaver struct{ saved map[string]bool }

func (s *fakeStatementRowSaver) Save(_ context.Context, _ bool, in application.TransactionInput) (bool, error) {
	if s.saved == nil {
		s.saved = make(map[string]bool)
	}
	if s.saved[in.IdentityHash] {
		return false, nil
	}
	s.saved[in.IdentityHash] = true
	return true, nil
}

func newStatementsImportTestRouter(t *testing.T) (*chiRouterWrapper, *fakeAccountRepo) {
	t.Helper()
	accountRepo := newFakeAccountRepo()
	ownerRepo := newFakeOwnerRepo(7)
	bankRepo := newFakeBankRepo(5)
	accountSvc := application.NewAccountService(accountRepo, ownerRepo, bankRepo)

	middleName := "Александрович"
	statementSvc := statement.NewService(statement.Deps{
		Owners:   &fakeStatementOwnerLister{owners: []models.Owner{{ID: 7, FirstName: "Артем", LastName: "Логвиненко", MiddleName: &middleName}}},
		Accounts: accountSvc,
		Rows:     &fakeStatementRowSaver{},
	}, []statement.BankParser{statement.NewVTBParser()})

	app := &run.App{
		Accounts:        accountSvc,
		StatementImport: importer.NewStatementImportEngine(statementSvc, accountSvc),
	}
	return newChiRouterWrapper(app), accountRepo
}

const testStatementOwnerRaw = "Индивидуальный Предприниматель ЛОГВИНЕНКО АРТЕМ АЛЕКСАНДРОВИЧ"

func vtbTestDataRow(doc string) []string {
	return []string{"01.01.2026", doc, "ООО Ромашка", "263208246676", "044525411", "40802810724610000517", "0", "100,00", "Оплата"}
}

// writeVTBWorkbookBytes строит минимальный xlsx, распознаваемый VTBParser, и
// возвращает его содержимое напрямую (без временного файла на диске -
// StartImport принимает файл как []byte).
func writeVTBWorkbookBytes(t *testing.T, account, owner string, rows [][]string) []byte {
	t.Helper()
	f := excelize.NewFile()
	defer f.Close()
	sheet := f.GetSheetName(0)
	set := func(cell, v string) {
		if err := f.SetCellStr(sheet, cell, v); err != nil {
			t.Fatalf("set cell %s: %v", cell, err)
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

	buf, err := f.WriteToBuffer()
	if err != nil {
		t.Fatalf("write workbook to buffer: %v", err)
	}
	return buf.Bytes()
}

func writeStatementMultipart(t *testing.T, filename string, content []byte) (*bytes.Buffer, string) {
	t.Helper()
	body := &bytes.Buffer{}
	mw := multipart.NewWriter(body)
	part, err := mw.CreateFormFile("file", filename)
	if err != nil {
		t.Fatalf("create form file: %v", err)
	}
	if _, err := part.Write(content); err != nil {
		t.Fatalf("write form file: %v", err)
	}
	if err := mw.Close(); err != nil {
		t.Fatalf("close multipart writer: %v", err)
	}
	return body, mw.FormDataContentType()
}

func TestHandleStatementsImportStart_NoPause(t *testing.T) {
	router, accountRepo := newStatementsImportTestRouter(t)
	if _, err := accountRepo.Create(context.Background(), &models.Account{Number: "40000000000000000001", OwnerID: 7, BankID: 5}); err != nil {
		t.Fatalf("seed account: %v", err)
	}

	content := writeVTBWorkbookBytes(t, "40000000000000000001", testStatementOwnerRaw, [][]string{vtbTestDataRow("D1")})
	body, contentType := writeStatementMultipart(t, "statement.xlsx", content)
	req := httptest.NewRequest(http.MethodPost, "/api/statements/import", body)
	req.Header.Set("Content-Type", contentType)
	rec := router.do(req)

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, body=%s", rec.Code, rec.Body.String())
	}
	resp := decodeJSON[statementImportReportResponse](t, rec.Body)
	if resp.Filename != "statement.xlsx" || resp.RowsInserted != 1 || resp.Cancelled || resp.Error != nil {
		t.Fatalf("unexpected report: %+v", resp)
	}
}

func TestHandleStatementsImportStart_PauseThenResolveCreate(t *testing.T) {
	router, accountRepo := newStatementsImportTestRouter(t)

	content := writeVTBWorkbookBytes(t, "40000000000000000002", testStatementOwnerRaw, [][]string{vtbTestDataRow("D1")})
	body, contentType := writeStatementMultipart(t, "statement.xlsx", content)
	req := httptest.NewRequest(http.MethodPost, "/api/statements/import", body)
	req.Header.Set("Content-Type", contentType)
	rec := router.do(req)

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, body=%s", rec.Code, rec.Body.String())
	}
	pause := decodeJSON[statementImportPauseResponse](t, rec.Body)
	if pause.SessionID == "" || pause.AccountNumber != "40000000000000000002" {
		t.Fatalf("unexpected pause: %+v", pause)
	}
	if pause.BankHint != "ВТБ" {
		t.Fatalf("expected bank hint 'ВТБ', got %+v", pause)
	}

	resolveBody := bytes.NewBufferString(`{"action":"create","owner_id":7,"bank_id":5,"is_transit":false}`)
	req2 := httptest.NewRequest(http.MethodPost, "/api/statements/import/"+pause.SessionID+"/resolve", resolveBody)
	rec2 := router.do(req2)
	if rec2.Code != http.StatusOK {
		t.Fatalf("status = %d, body=%s", rec2.Code, rec2.Body.String())
	}
	report := decodeJSON[statementImportReportResponse](t, rec2.Body)
	if report.RowsInserted != 1 || report.Cancelled || report.Error != nil {
		t.Fatalf("unexpected report: %+v", report)
	}

	if _, err := accountRepo.GetByNumber(context.Background(), "40000000000000000002"); err != nil {
		t.Fatalf("expected account to have been created: %v", err)
	}
}

func TestHandleStatementsImportResolve_Cancel(t *testing.T) {
	router, accountRepo := newStatementsImportTestRouter(t)

	content := writeVTBWorkbookBytes(t, "40000000000000000003", testStatementOwnerRaw, [][]string{vtbTestDataRow("D1")})
	body, contentType := writeStatementMultipart(t, "statement.xlsx", content)
	req := httptest.NewRequest(http.MethodPost, "/api/statements/import", body)
	req.Header.Set("Content-Type", contentType)
	rec := router.do(req)
	pause := decodeJSON[statementImportPauseResponse](t, rec.Body)

	req2 := httptest.NewRequest(http.MethodPost, "/api/statements/import/"+pause.SessionID+"/resolve", bytes.NewBufferString(`{"action":"cancel"}`))
	rec2 := router.do(req2)
	if rec2.Code != http.StatusOK {
		t.Fatalf("status = %d, body=%s", rec2.Code, rec2.Body.String())
	}
	report := decodeJSON[statementImportReportResponse](t, rec2.Body)
	if !report.Cancelled {
		t.Fatalf("expected cancelled report, got %+v", report)
	}

	if _, err := accountRepo.GetByNumber(context.Background(), "40000000000000000003"); err == nil {
		t.Fatal("account must not be created after cancel")
	}
}

func TestHandleStatementsImportResolve_UnknownSession(t *testing.T) {
	router, _ := newStatementsImportTestRouter(t)

	req := httptest.NewRequest(http.MethodPost, "/api/statements/import/does-not-exist/resolve", bytes.NewBufferString(`{"action":"cancel"}`))
	rec := router.do(req)

	if rec.Code != http.StatusNotFound {
		t.Fatalf("status = %d, want %d, body=%s", rec.Code, http.StatusNotFound, rec.Body.String())
	}
	assertErrorBody(t, rec.Body, "сессия импорта не найдена или устарела, загрузите файл заново")
}
