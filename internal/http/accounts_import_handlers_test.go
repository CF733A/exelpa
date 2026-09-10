package http

import (
	"bytes"
	"context"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"strconv"
	"testing"

	"github.com/xuri/excelize/v2"

	"exelpa-v2/internal/application"
	"exelpa-v2/internal/importer"
	"exelpa-v2/internal/models"
	"exelpa-v2/internal/run"
)

// fakeImportOwnerRepo/fakeImportBankRepo - полноценные (не заглушки)
// реализации application.OwnerRepository/BankRepository для тестов импорта:
// в отличие от fakeOwnerRepo/fakeBankRepo (accounts_handlers_test.go, где
// FindByNameAndCompany/FindByName всегда "не найдено", т.к. там это не
// нужно), здесь резолвинг владельца/банка по имени - ядро тестируемой логики

type fakeImportOwnerRepo struct {
	owners map[int]*models.Owner
	nextID int
}

func newFakeImportOwnerRepo() *fakeImportOwnerRepo {
	return &fakeImportOwnerRepo{owners: make(map[int]*models.Owner)}
}

func (r *fakeImportOwnerRepo) Create(_ context.Context, o *models.Owner) (int, error) {
	r.nextID++
	cp := *o
	cp.ID = r.nextID
	r.owners[cp.ID] = &cp
	return cp.ID, nil
}
func (r *fakeImportOwnerRepo) Update(_ context.Context, o *models.Owner) error {
	if _, ok := r.owners[o.ID]; !ok {
		return application.ErrNotFound
	}
	cp := *o
	r.owners[cp.ID] = &cp
	return nil
}
func (r *fakeImportOwnerRepo) List(_ context.Context) ([]models.Owner, error) { return nil, nil }
func (r *fakeImportOwnerRepo) GetByID(_ context.Context, id int) (*models.Owner, error) {
	o, ok := r.owners[id]
	if !ok {
		return nil, application.ErrNotFound
	}
	return o, nil
}
func (r *fakeImportOwnerRepo) Delete(_ context.Context, _ int) error { return nil }
func (r *fakeImportOwnerRepo) FindByNameAndCompany(_ context.Context, firstName, lastName, middleName, companyName string) (*models.Owner, error) {
	for _, o := range r.owners {
		mn := ""
		if o.MiddleName != nil {
			mn = *o.MiddleName
		}
		cn := ""
		if o.CompanyName != nil {
			cn = *o.CompanyName
		}
		if o.FirstName == firstName && o.LastName == lastName && mn == middleName && cn == companyName {
			return o, nil
		}
	}
	return nil, application.ErrNotFound
}
func (r *fakeImportOwnerRepo) ListByClientGroup(_ context.Context, _ int) ([]models.Owner, error) {
	return nil, nil
}
func (r *fakeImportOwnerRepo) ListWithGroup(_ context.Context, _ *int) ([]application.OwnerWithGroup, error) {
	return nil, nil
}

type fakeImportBankRepo struct {
	banks  map[int]*models.Bank
	nextID int
}

func newFakeImportBankRepo() *fakeImportBankRepo {
	return &fakeImportBankRepo{banks: make(map[int]*models.Bank)}
}

func (r *fakeImportBankRepo) Create(_ context.Context, b *models.Bank) (int, error) {
	r.nextID++
	cp := *b
	cp.ID = r.nextID
	r.banks[cp.ID] = &cp
	return cp.ID, nil
}
func (r *fakeImportBankRepo) Update(_ context.Context, b *models.Bank) error {
	if _, ok := r.banks[b.ID]; !ok {
		return application.ErrNotFound
	}
	cp := *b
	r.banks[cp.ID] = &cp
	return nil
}
func (r *fakeImportBankRepo) List(_ context.Context) ([]models.Bank, error) { return nil, nil }
func (r *fakeImportBankRepo) GetByID(_ context.Context, id int) (*models.Bank, error) {
	b, ok := r.banks[id]
	if !ok {
		return nil, application.ErrNotFound
	}
	return b, nil
}
func (r *fakeImportBankRepo) Delete(_ context.Context, _ int) error { return nil }
func (r *fakeImportBankRepo) FindByName(_ context.Context, canonicalName string) (*models.Bank, error) {
	for _, b := range r.banks {
		if b.Name == canonicalName {
			return b, nil
		}
	}
	return nil, application.ErrNotFound
}

// fakeGroupRepo - минимальная реализация application.ClientGroupRepository
type fakeGroupRepo struct {
	groups map[int]*models.ClientGroup
	nextID int
}

func newFakeGroupRepo() *fakeGroupRepo {
	return &fakeGroupRepo{groups: make(map[int]*models.ClientGroup)}
}

func (r *fakeGroupRepo) Create(_ context.Context, g *models.ClientGroup) (int, error) {
	r.nextID++
	cp := *g
	cp.ID = r.nextID
	r.groups[cp.ID] = &cp
	return cp.ID, nil
}
func (r *fakeGroupRepo) Update(_ context.Context, g *models.ClientGroup) error {
	if _, ok := r.groups[g.ID]; !ok {
		return application.ErrNotFound
	}
	cp := *g
	r.groups[cp.ID] = &cp
	return nil
}
func (r *fakeGroupRepo) List(_ context.Context) ([]models.ClientGroup, error) { return nil, nil }
func (r *fakeGroupRepo) GetByID(_ context.Context, id int) (*models.ClientGroup, error) {
	g, ok := r.groups[id]
	if !ok {
		return nil, application.ErrNotFound
	}
	return g, nil
}
func (r *fakeGroupRepo) Delete(_ context.Context, _ int) error { return nil }

type fakeGroupTxRunner struct{}

func (fakeGroupTxRunner) WithinTx(_ context.Context, fn func(*application.ClientGroupDeleteDeps) error) error {
	return fn(&application.ClientGroupDeleteDeps{})
}

func newAccountsImportTestRouter(t *testing.T) (*chiRouterWrapper, *fakeAccountRepo, *fakeImportOwnerRepo, *fakeImportBankRepo, *fakeGroupRepo) {
	t.Helper()
	accountRepo := newFakeAccountRepo()
	ownerRepo := newFakeImportOwnerRepo()
	bankRepo := newFakeImportBankRepo()
	groupRepo := newFakeGroupRepo()

	ownerSvc := application.NewOwnerService(ownerRepo, groupRepo)
	bankSvc := application.NewBankService(bankRepo)
	groupSvc := application.NewClientGroupService(groupRepo, fakeGroupTxRunner{})
	accountSvc := application.NewAccountService(accountRepo, ownerRepo, bankRepo)

	app := &run.App{
		Accounts:      accountSvc,
		AccountImport: importer.NewAccountImportEngine(ownerSvc, bankSvc, groupSvc, accountSvc),
	}
	return &chiRouterWrapper{handler: newRouter(app)}, accountRepo, ownerRepo, bankRepo, groupRepo
}

func writeXLSXMultipart(t *testing.T, filename string, rows [][]string) (*bytes.Buffer, string) {
	t.Helper()
	f := excelize.NewFile()
	sheet := f.GetSheetName(0)
	header := []string{"ФИО", "КОМПАНИЯ", "БАНК", "ТРАНЗИТ", "СЧЕТА"}
	for col, v := range header {
		cell, _ := excelize.CoordinatesToCellName(col+1, 1)
		_ = f.SetCellStr(sheet, cell, v)
	}
	for i, row := range rows {
		for col, v := range row {
			cell, _ := excelize.CoordinatesToCellName(col+1, i+2)
			_ = f.SetCellStr(sheet, cell, v)
		}
	}
	xlsxBuf, err := f.WriteToBuffer()
	if err != nil {
		t.Fatalf("write xlsx: %v", err)
	}

	body := &bytes.Buffer{}
	mw := multipart.NewWriter(body)
	part, err := mw.CreateFormFile("file", filename)
	if err != nil {
		t.Fatalf("create form file: %v", err)
	}
	if _, err := part.Write(xlsxBuf.Bytes()); err != nil {
		t.Fatalf("write form file: %v", err)
	}
	if err := mw.Close(); err != nil {
		t.Fatalf("close multipart writer: %v", err)
	}
	return body, mw.FormDataContentType()
}

func TestHandleAccountsImportStart_NoPauses(t *testing.T) {
	router, _, ownerRepo, bankRepo, _ := newAccountsImportTestRouter(t)
	ownerRepo.owners[1] = &models.Owner{ID: 1, FirstName: "Ivan", LastName: "Ivanov"}
	bankRepo.banks[1] = &models.Bank{ID: 1, Name: "Сбербанк"}

	body, contentType := writeXLSXMultipart(t, "test.xlsx", [][]string{
		{"Ivanov Ivan", "", "Сбер", "", "10000000000000000001"},
	})
	req := httptest.NewRequest(http.MethodPost, "/api/accounts/import", body)
	req.Header.Set("Content-Type", contentType)
	rec := router.do(req)

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, body=%s", rec.Code, rec.Body.String())
	}
	resp := decodeJSON[accountImportReportResponse](t, rec.Body)
	if resp.CreatedAccounts != 1 || resp.CancelledAtRow != nil {
		t.Fatalf("unexpected report: %+v", resp)
	}
}

func TestHandleAccountsImportStart_FormatError1a(t *testing.T) {
	router, _, _, _, _ := newAccountsImportTestRouter(t)

	body, contentType := writeXLSXMultipart(t, "test.xlsx", [][]string{
		{"Ivanov Ivan", "ООО Ромашка", "Сбер", "", "1"},
	})
	req := httptest.NewRequest(http.MethodPost, "/api/accounts/import", body)
	req.Header.Set("Content-Type", contentType)
	rec := router.do(req)

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, body=%s", rec.Code, rec.Body.String())
	}
	resp := decodeJSON[accountImportPauseResponse](t, rec.Body)
	if resp.Dialog != "1a" || resp.SessionID == "" {
		t.Fatalf("unexpected pause: %+v", resp)
	}
}

func TestHandleAccountsImportStart_NewOwnerPause_ThenResolve(t *testing.T) {
	router, _, _, bankRepo, groupRepo := newAccountsImportTestRouter(t)
	bankRepo.banks[1] = &models.Bank{ID: 1, Name: "Сбербанк"}
	groupID, err := groupRepo.Create(context.Background(), &models.ClientGroup{Name: "Group A"})
	if err != nil {
		t.Fatalf("seed group: %v", err)
	}

	body, contentType := writeXLSXMultipart(t, "test.xlsx", [][]string{
		{"Ivanov Ivan", "", "Сбер", "", "10000000000000000001"},
	})
	req := httptest.NewRequest(http.MethodPost, "/api/accounts/import", body)
	req.Header.Set("Content-Type", contentType)
	rec := router.do(req)
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, body=%s", rec.Code, rec.Body.String())
	}
	pause := decodeJSON[accountImportPauseResponse](t, rec.Body)
	if pause.Dialog != "2" {
		t.Fatalf("expected dialog 2, got %+v", pause)
	}

	resolveBody := bytes.NewBufferString(`{"first_name":"Ivan","last_name":"Ivanov","client_group_id":` + strconv.Itoa(groupID) + `}`)
	req2 := httptest.NewRequest(http.MethodPost, "/api/accounts/import/"+pause.SessionID+"/resolve", resolveBody)
	rec2 := router.do(req2)
	if rec2.Code != http.StatusOK {
		t.Fatalf("status = %d, body=%s", rec2.Code, rec2.Body.String())
	}
	report := decodeJSON[accountImportReportResponse](t, rec2.Body)
	if report.CreatedAccounts != 1 || report.CancelledAtRow != nil {
		t.Fatalf("unexpected report: %+v", report)
	}
}

func TestHandleAccountsImportStart_NewBankPause_ThenResolve(t *testing.T) {
	router, _, ownerRepo, _, groupRepo := newAccountsImportTestRouter(t)
	groupID, err := groupRepo.Create(context.Background(), &models.ClientGroup{Name: "Group A"})
	if err != nil {
		t.Fatalf("seed group: %v", err)
	}
	if _, err := ownerRepo.Create(context.Background(), &models.Owner{FirstName: "Ivan", LastName: "Ivanov", ClientGroupID: groupID}); err != nil {
		t.Fatalf("seed owner: %v", err)
	}

	body, contentType := writeXLSXMultipart(t, "test.xlsx", [][]string{
		{"Ivanov Ivan", "", "Совершенно Неизвестный Банк", "", "10000000000000000001"},
	})
	req := httptest.NewRequest(http.MethodPost, "/api/accounts/import", body)
	req.Header.Set("Content-Type", contentType)
	rec := router.do(req)
	pause := decodeJSON[accountImportPauseResponse](t, rec.Body)
	if pause.Dialog != "3" {
		t.Fatalf("expected dialog 3, got %+v", pause)
	}

	resolveBody := bytes.NewBufferString(`{"bank_name":"Совершенно Неизвестный Банк"}`)
	req2 := httptest.NewRequest(http.MethodPost, "/api/accounts/import/"+pause.SessionID+"/resolve", resolveBody)
	rec2 := router.do(req2)
	if rec2.Code != http.StatusOK {
		t.Fatalf("status = %d, body=%s", rec2.Code, rec2.Body.String())
	}
	report := decodeJSON[accountImportReportResponse](t, rec2.Body)
	if report.CreatedAccounts != 1 {
		t.Fatalf("unexpected report: %+v", report)
	}
}

func TestHandleAccountsImportStart_AccountConflict_ThenClose(t *testing.T) {
	router, accountRepo, ownerRepo, bankRepo, groupRepo := newAccountsImportTestRouter(t)
	groupID, err := groupRepo.Create(context.Background(), &models.ClientGroup{Name: "Group A"})
	if err != nil {
		t.Fatalf("seed group: %v", err)
	}
	bankID, err := bankRepo.Create(context.Background(), &models.Bank{Name: "Сбербанк"})
	if err != nil {
		t.Fatalf("seed bank: %v", err)
	}
	ownerID, err := ownerRepo.Create(context.Background(), &models.Owner{FirstName: "Ivan", LastName: "Ivanov", ClientGroupID: groupID})
	if err != nil {
		t.Fatalf("seed owner: %v", err)
	}
	otherOwnerID, err := ownerRepo.Create(context.Background(), &models.Owner{FirstName: "Petr", LastName: "Petrov", ClientGroupID: groupID})
	if err != nil {
		t.Fatalf("seed other owner: %v", err)
	}
	_ = ownerID
	if _, err := accountRepo.Create(context.Background(), &models.Account{Number: "10000000000000000001", OwnerID: otherOwnerID, BankID: bankID}); err != nil {
		t.Fatalf("seed conflicting account: %v", err)
	}

	body, contentType := writeXLSXMultipart(t, "test.xlsx", [][]string{
		{"Ivanov Ivan", "", "Сбер", "", "10000000000000000001"},
	})
	req := httptest.NewRequest(http.MethodPost, "/api/accounts/import", body)
	req.Header.Set("Content-Type", contentType)
	rec := router.do(req)
	pause := decodeJSON[accountImportPauseResponse](t, rec.Body)
	if pause.Dialog != "1c" {
		t.Fatalf("expected dialog 1c, got %+v", pause)
	}

	req2 := httptest.NewRequest(http.MethodPost, "/api/accounts/import/"+pause.SessionID+"/resolve", bytes.NewBufferString(`{}`))
	rec2 := router.do(req2)
	report := decodeJSON[accountImportReportResponse](t, rec2.Body)
	if report.CancelledAtRow == nil || *report.CancelledAtRow != 2 {
		t.Fatalf("unexpected report: %+v", report)
	}
}

func TestHandleAccountsImportResolve_UnknownSession(t *testing.T) {
	router, _, _, _, _ := newAccountsImportTestRouter(t)

	req := httptest.NewRequest(http.MethodPost, "/api/accounts/import/does-not-exist/resolve", bytes.NewBufferString(`{}`))
	rec := router.do(req)

	if rec.Code != http.StatusNotFound {
		t.Fatalf("status = %d, want %d, body=%s", rec.Code, http.StatusNotFound, rec.Body.String())
	}
	assertErrorBody(t, rec.Body, "сессия импорта не найдена или устарела, загрузите файл заново")
}
