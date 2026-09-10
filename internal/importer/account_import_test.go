package importer

import (
	"context"
	"strings"
	"testing"

	"github.com/xuri/excelize/v2"

	"exelpa-v2/internal/application"
	"exelpa-v2/internal/models"
)

// --- фейковые репозитории (application.*Repository), только для тестов движка ---

type importOwnerRepo struct {
	owners map[int]*models.Owner
	nextID int
}

func newImportOwnerRepo() *importOwnerRepo {
	return &importOwnerRepo{owners: make(map[int]*models.Owner)}
}

func (r *importOwnerRepo) Create(_ context.Context, o *models.Owner) (int, error) {
	r.nextID++
	cp := *o
	cp.ID = r.nextID
	r.owners[cp.ID] = &cp
	return cp.ID, nil
}
func (r *importOwnerRepo) Update(_ context.Context, o *models.Owner) error {
	if _, ok := r.owners[o.ID]; !ok {
		return application.ErrNotFound
	}
	cp := *o
	r.owners[cp.ID] = &cp
	return nil
}
func (r *importOwnerRepo) List(_ context.Context) ([]models.Owner, error) { return nil, nil }
func (r *importOwnerRepo) GetByID(_ context.Context, id int) (*models.Owner, error) {
	o, ok := r.owners[id]
	if !ok {
		return nil, application.ErrNotFound
	}
	return o, nil
}
func (r *importOwnerRepo) Delete(_ context.Context, _ int) error { return nil }
func (r *importOwnerRepo) FindByNameAndCompany(_ context.Context, firstName, lastName, middleName, companyName string) (*models.Owner, error) {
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
func (r *importOwnerRepo) ListByClientGroup(_ context.Context, _ int) ([]models.Owner, error) {
	return nil, nil
}
func (r *importOwnerRepo) ListWithGroup(_ context.Context, _ *int) ([]application.OwnerWithGroup, error) {
	return nil, nil
}

type importBankRepo struct {
	banks  map[int]*models.Bank
	nextID int
}

func newImportBankRepo() *importBankRepo { return &importBankRepo{banks: make(map[int]*models.Bank)} }

func (r *importBankRepo) Create(_ context.Context, b *models.Bank) (int, error) {
	r.nextID++
	cp := *b
	cp.ID = r.nextID
	r.banks[cp.ID] = &cp
	return cp.ID, nil
}
func (r *importBankRepo) Update(_ context.Context, b *models.Bank) error {
	if _, ok := r.banks[b.ID]; !ok {
		return application.ErrNotFound
	}
	cp := *b
	r.banks[cp.ID] = &cp
	return nil
}
func (r *importBankRepo) List(_ context.Context) ([]models.Bank, error) { return nil, nil }
func (r *importBankRepo) GetByID(_ context.Context, id int) (*models.Bank, error) {
	b, ok := r.banks[id]
	if !ok {
		return nil, application.ErrNotFound
	}
	return b, nil
}
func (r *importBankRepo) Delete(_ context.Context, _ int) error { return nil }
func (r *importBankRepo) FindByName(_ context.Context, canonicalName string) (*models.Bank, error) {
	for _, b := range r.banks {
		if b.Name == canonicalName {
			return b, nil
		}
	}
	return nil, application.ErrNotFound
}

type importGroupRepo struct {
	groups map[int]*models.ClientGroup
	nextID int
}

func newImportGroupRepo() *importGroupRepo {
	return &importGroupRepo{groups: make(map[int]*models.ClientGroup)}
}

func (r *importGroupRepo) Create(_ context.Context, g *models.ClientGroup) (int, error) {
	r.nextID++
	cp := *g
	cp.ID = r.nextID
	r.groups[cp.ID] = &cp
	return cp.ID, nil
}
func (r *importGroupRepo) Update(_ context.Context, g *models.ClientGroup) error {
	if _, ok := r.groups[g.ID]; !ok {
		return application.ErrNotFound
	}
	cp := *g
	r.groups[cp.ID] = &cp
	return nil
}
func (r *importGroupRepo) List(_ context.Context) ([]models.ClientGroup, error) { return nil, nil }
func (r *importGroupRepo) GetByID(_ context.Context, id int) (*models.ClientGroup, error) {
	g, ok := r.groups[id]
	if !ok {
		return nil, application.ErrNotFound
	}
	return g, nil
}
func (r *importGroupRepo) Delete(_ context.Context, _ int) error { return nil }

type importGroupTxRunner struct{}

func (importGroupTxRunner) WithinTx(_ context.Context, fn func(*application.ClientGroupDeleteDeps) error) error {
	return fn(&application.ClientGroupDeleteDeps{})
}

type importAccountRepo struct {
	accounts map[int]*models.Account
	nextID   int
}

func newImportAccountRepo() *importAccountRepo {
	return &importAccountRepo{accounts: make(map[int]*models.Account)}
}

func (r *importAccountRepo) Create(_ context.Context, a *models.Account) (int, error) {
	r.nextID++
	cp := *a
	cp.ID = r.nextID
	r.accounts[cp.ID] = &cp
	return cp.ID, nil
}
func (r *importAccountRepo) Update(_ context.Context, u application.AccountUpdate) error {
	a, ok := r.accounts[u.ID]
	if !ok {
		return application.ErrNotFound
	}
	if u.Number != nil {
		a.Number = *u.Number
	}
	return nil
}
func (r *importAccountRepo) List(ctx context.Context) ([]application.AccountListItem, error) {
	items, _, err := r.ListPage(ctx, application.AccountFilter{}, 0, 0)
	return items, err
}
func (r *importAccountRepo) ListPage(_ context.Context, _ application.AccountFilter, _, _ int) ([]application.AccountListItem, int, error) {
	return nil, 0, nil
}
func (r *importAccountRepo) GetByNumber(_ context.Context, number string) (*models.Account, error) {
	for _, a := range r.accounts {
		if a.Number == number {
			return a, nil
		}
	}
	return nil, application.ErrNotFound
}
func (r *importAccountRepo) Delete(_ context.Context, id int) error {
	if _, ok := r.accounts[id]; !ok {
		return application.ErrNotFound
	}
	delete(r.accounts, id)
	return nil
}

// --- test setup ---

type importTestDeps struct {
	engine *AccountImportEngine
	owners *importOwnerRepo
	banks  *importBankRepo
	groups *importGroupRepo
	accts  *importAccountRepo
}

func newImportTestEngine(t *testing.T) *importTestDeps {
	t.Helper()
	ownerRepo := newImportOwnerRepo()
	bankRepo := newImportBankRepo()
	groupRepo := newImportGroupRepo()
	acctRepo := newImportAccountRepo()

	ownerSvc := application.NewOwnerService(ownerRepo, groupRepo)
	bankSvc := application.NewBankService(bankRepo)
	groupSvc := application.NewClientGroupService(groupRepo, importGroupTxRunner{})
	acctSvc := application.NewAccountService(acctRepo, ownerRepo, bankRepo)

	return &importTestDeps{
		engine: NewAccountImportEngine(ownerSvc, bankSvc, groupSvc, acctSvc),
		owners: ownerRepo,
		banks:  bankRepo,
		groups: groupRepo,
		accts:  acctRepo,
	}
}

func writeTestXLSXBytes(t *testing.T, rows [][]string) []byte {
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
	buf, err := f.WriteToBuffer()
	if err != nil {
		t.Fatalf("write test xlsx: %v", err)
	}
	return buf.Bytes()
}

func seedGroup(t *testing.T, groups *importGroupRepo, name string) int {
	t.Helper()
	id, err := groups.Create(context.Background(), &models.ClientGroup{Name: name})
	if err != nil {
		t.Fatalf("seed group: %v", err)
	}
	return id
}

func seedBank(t *testing.T, banks *importBankRepo, name string) int {
	t.Helper()
	id, err := banks.Create(context.Background(), &models.Bank{Name: name})
	if err != nil {
		t.Fatalf("seed bank: %v", err)
	}
	return id
}

// --- tests ---

func TestAccountImport_NoPauses_ImmediateReport(t *testing.T) {
	deps := newImportTestEngine(t)
	groupID := seedGroup(t, deps.groups, "Group A")
	bankID := seedBank(t, deps.banks, "Сбербанк")
	if _, err := deps.owners.Create(context.Background(), &models.Owner{FirstName: "Ivan", LastName: "Ivanov", ClientGroupID: groupID}); err != nil {
		t.Fatalf("seed owner: %v", err)
	}
	_ = bankID

	data := writeTestXLSXBytes(t, [][]string{
		{"Ivanov Ivan", "", "Сбер", "", "10000000000000000001,10000000000000000002"},
	})

	outcome, err := deps.engine.StartImport(context.Background(), "test.xlsx", data)
	if err != nil {
		t.Fatalf("StartImport: %v", err)
	}
	if outcome.Pause != nil {
		t.Fatalf("expected immediate report, got pause: %+v", outcome.Pause)
	}
	if outcome.Report == nil {
		t.Fatal("expected report")
	}
	if outcome.Report.CreatedAccounts != 2 || outcome.Report.SkippedExisting != 0 || outcome.Report.CancelledAtRow != nil {
		t.Fatalf("unexpected report: %+v", outcome.Report)
	}
}

func TestAccountImport_NewOwnerPause_CreateAndContinue(t *testing.T) {
	deps := newImportTestEngine(t)
	seedBank(t, deps.banks, "Сбербанк")

	data := writeTestXLSXBytes(t, [][]string{
		{"Ivanov Ivan", "", "Сбер", "", "10000000000000000001"},
	})

	outcome, err := deps.engine.StartImport(context.Background(), "test.xlsx", data)
	if err != nil {
		t.Fatalf("StartImport: %v", err)
	}
	if outcome.Pause == nil || outcome.Pause.Kind != PauseNewOwner {
		t.Fatalf("expected PauseNewOwner, got %+v", outcome)
	}
	if outcome.Pause.OwnerFullName != "Ivanov Ivan" {
		t.Fatalf("unexpected prefill: %+v", outcome.Pause)
	}

	newGroup := "New Group"
	outcome2, err := deps.engine.Resolve(context.Background(), outcome.Pause.SessionID, AccountImportDecision{
		FirstName: "Ivan", LastName: "Ivanov", NewClientGroupName: &newGroup,
	})
	if err != nil {
		t.Fatalf("Resolve: %v", err)
	}
	if outcome2.Report == nil {
		t.Fatalf("expected final report, got %+v", outcome2)
	}
	if outcome2.Report.CreatedAccounts != 1 || outcome2.Report.CancelledAtRow != nil {
		t.Fatalf("unexpected report: %+v", outcome2.Report)
	}
	if len(deps.owners.owners) != 1 {
		t.Fatalf("expected 1 owner created, got %d", len(deps.owners.owners))
	}
}

func TestAccountImport_NewBankPause_CreateAndContinue(t *testing.T) {
	deps := newImportTestEngine(t)
	groupID := seedGroup(t, deps.groups, "Group A")
	if _, err := deps.owners.Create(context.Background(), &models.Owner{FirstName: "Ivan", LastName: "Ivanov", ClientGroupID: groupID}); err != nil {
		t.Fatalf("seed owner: %v", err)
	}

	data := writeTestXLSXBytes(t, [][]string{
		{"Ivanov Ivan", "", "Совершенно Неизвестный Банк", "", "10000000000000000001"},
	})

	outcome, err := deps.engine.StartImport(context.Background(), "test.xlsx", data)
	if err != nil {
		t.Fatalf("StartImport: %v", err)
	}
	if outcome.Pause == nil || outcome.Pause.Kind != PauseNewBank {
		t.Fatalf("expected PauseNewBank, got %+v", outcome)
	}

	outcome2, err := deps.engine.Resolve(context.Background(), outcome.Pause.SessionID, AccountImportDecision{
		BankName: "Совершенно Неизвестный Банк",
	})
	if err != nil {
		t.Fatalf("Resolve: %v", err)
	}
	if outcome2.Report == nil || outcome2.Report.CreatedAccounts != 1 {
		t.Fatalf("unexpected outcome: %+v", outcome2)
	}
	if len(deps.banks.banks) != 1 {
		t.Fatalf("expected 1 bank created, got %d", len(deps.banks.banks))
	}
}

func TestAccountImport_CancelNewOwner_StopsWithCancelledRow(t *testing.T) {
	deps := newImportTestEngine(t)
	seedBank(t, deps.banks, "Сбербанк")

	data := writeTestXLSXBytes(t, [][]string{
		{"Ivanov Ivan", "", "Сбер", "", "10000000000000000001"},
	})

	outcome, err := deps.engine.StartImport(context.Background(), "test.xlsx", data)
	if err != nil {
		t.Fatalf("StartImport: %v", err)
	}
	if outcome.Pause == nil || outcome.Pause.Kind != PauseNewOwner {
		t.Fatalf("expected PauseNewOwner, got %+v", outcome)
	}

	outcome2, err := deps.engine.Resolve(context.Background(), outcome.Pause.SessionID, AccountImportDecision{Cancel: true})
	if err != nil {
		t.Fatalf("Resolve: %v", err)
	}
	if outcome2.Report == nil || outcome2.Report.CancelledAtRow == nil || *outcome2.Report.CancelledAtRow != 2 {
		t.Fatalf("expected cancelled_at_row=2, got %+v", outcome2.Report)
	}
	if outcome2.Report.Error == nil || *outcome2.Report.Error == "" {
		t.Fatalf("expected non-empty error, got %+v", outcome2.Report)
	}
}

func TestAccountImport_AccountConflict_StopsWithRealOwnerAndBank(t *testing.T) {
	deps := newImportTestEngine(t)
	groupID := seedGroup(t, deps.groups, "Group A")
	seedBank(t, deps.banks, "Сбербанк")
	otherBankID := seedBank(t, deps.banks, "Тинькофф")
	otherOwnerID, err := deps.owners.Create(context.Background(), &models.Owner{FirstName: "Petr", LastName: "Petrov", ClientGroupID: groupID})
	if err != nil {
		t.Fatalf("seed other owner: %v", err)
	}
	if _, err := deps.accts.Create(context.Background(), &models.Account{Number: "10000000000000000001", OwnerID: otherOwnerID, BankID: otherBankID}); err != nil {
		t.Fatalf("seed conflicting account: %v", err)
	}
	if _, err := deps.owners.Create(context.Background(), &models.Owner{FirstName: "Ivan", LastName: "Ivanov", ClientGroupID: groupID}); err != nil {
		t.Fatalf("seed owner: %v", err)
	}

	data := writeTestXLSXBytes(t, [][]string{
		{"Ivanov Ivan", "", "Сбер", "", "10000000000000000001"},
	})

	outcome, err := deps.engine.StartImport(context.Background(), "test.xlsx", data)
	if err != nil {
		t.Fatalf("StartImport: %v", err)
	}
	if outcome.Pause == nil || outcome.Pause.Kind != PauseAccountConflict {
		t.Fatalf("expected PauseAccountConflict, got %+v", outcome)
	}
	if !strings.Contains(outcome.Pause.Message, "Petrov Petr") || !strings.Contains(outcome.Pause.Message, "Тинькофф") {
		t.Fatalf("expected message with real owner/bank, got %q", outcome.Pause.Message)
	}

	// закрытие информационного диалога (любой Resolve) завершает импорт
	final, err := deps.engine.Resolve(context.Background(), outcome.Pause.SessionID, AccountImportDecision{})
	if err != nil {
		t.Fatalf("Resolve: %v", err)
	}
	if final.Report == nil || final.Report.CancelledAtRow == nil || *final.Report.CancelledAtRow != 2 {
		t.Fatalf("unexpected final report: %+v", final.Report)
	}
}

func TestAccountImport_FormatErrors(t *testing.T) {
	deps := newImportTestEngine(t)

	t.Run("both name and company filled stops with 1a", func(t *testing.T) {
		data := writeTestXLSXBytes(t, [][]string{
			{"Ivanov Ivan", "ООО Ромашка", "Сбер", "", "1"},
		})
		outcome, err := deps.engine.StartImport(context.Background(), "f.xlsx", data)
		if err != nil {
			t.Fatalf("StartImport: %v", err)
		}
		if outcome.Pause == nil || outcome.Pause.Kind != PauseFormatOwner {
			t.Fatalf("expected PauseFormatOwner, got %+v", outcome)
		}
	})

	t.Run("invalid transit value stops with 1b", func(t *testing.T) {
		data := writeTestXLSXBytes(t, [][]string{
			{"Ivanov Ivan", "", "Сбер", "может быть", "1"},
		})
		outcome, err := deps.engine.StartImport(context.Background(), "f.xlsx", data)
		if err != nil {
			t.Fatalf("StartImport: %v", err)
		}
		if outcome.Pause == nil || outcome.Pause.Kind != PauseFormatTransit {
			t.Fatalf("expected PauseFormatTransit, got %+v", outcome)
		}
	})
}

func TestAccountImport_EmptyAccounts_SilentlySkipped(t *testing.T) {
	deps := newImportTestEngine(t)

	data := writeTestXLSXBytes(t, [][]string{
		{"Ivanov Ivan", "", "Сбер", "", ""},
	})
	outcome, err := deps.engine.StartImport(context.Background(), "f.xlsx", data)
	if err != nil {
		t.Fatalf("StartImport: %v", err)
	}
	if outcome.Pause != nil {
		t.Fatalf("expected no pause (row silently skipped), got %+v", outcome.Pause)
	}
	if outcome.Report == nil || outcome.Report.CreatedAccounts != 0 || outcome.Report.CancelledAtRow != nil {
		t.Fatalf("unexpected report: %+v", outcome.Report)
	}
}

func TestAccountImport_ReuploadSameFileAfterStop_NoDuplicates(t *testing.T) {
	deps := newImportTestEngine(t)
	groupID := seedGroup(t, deps.groups, "Group A")
	seedBank(t, deps.banks, "Сбербанк")
	if _, err := deps.owners.Create(context.Background(), &models.Owner{FirstName: "Ivan", LastName: "Ivanov", ClientGroupID: groupID}); err != nil {
		t.Fatalf("seed owner: %v", err)
	}

	data := writeTestXLSXBytes(t, [][]string{
		{"Ivanov Ivan", "", "Сбер", "", "10000000000000000001,10000000000000000002"},
		{"Ivanov Ivan", "", "Сбер", "может быть", "10000000000000000003"}, // формат-ошибка, останавливает файл
	})

	first, err := deps.engine.StartImport(context.Background(), "f.xlsx", data)
	if err != nil {
		t.Fatalf("StartImport (1st): %v", err)
	}
	if first.Pause == nil || first.Pause.Kind != PauseFormatTransit {
		t.Fatalf("expected stop on row 2 (invalid transit), got %+v", first)
	}
	closed, err := deps.engine.Resolve(context.Background(), first.Pause.SessionID, AccountImportDecision{})
	if err != nil {
		t.Fatalf("Resolve (close dialog 1b): %v", err)
	}
	if closed.Report == nil || closed.Report.CreatedAccounts != 2 {
		t.Fatalf("expected 2 accounts created before the stop, got %+v", closed.Report)
	}
	if len(deps.accts.accounts) != 2 {
		t.Fatalf("expected 2 accounts in storage, got %d", len(deps.accts.accounts))
	}

	// повторная загрузка того же файла: первая строка полностью
	// "уже импортирована" (пропуск, не ошибка), вторая снова останавливает файл
	second, err := deps.engine.StartImport(context.Background(), "f.xlsx", data)
	if err != nil {
		t.Fatalf("StartImport (2nd): %v", err)
	}
	if second.Pause == nil || second.Pause.Kind != PauseFormatTransit {
		t.Fatalf("expected the same stop on re-upload, got %+v", second)
	}
	closed2, err := deps.engine.Resolve(context.Background(), second.Pause.SessionID, AccountImportDecision{})
	if err != nil {
		t.Fatalf("Resolve (close dialog 1b, 2nd run): %v", err)
	}
	if closed2.Report.CreatedAccounts != 0 || closed2.Report.SkippedExisting != 2 {
		t.Fatalf("expected 0 created / 2 skipped on re-upload, got %+v", closed2.Report)
	}
	if len(deps.accts.accounts) != 2 {
		t.Fatalf("expected still only 2 accounts in storage (no duplicates), got %d", len(deps.accts.accounts))
	}
}

func TestAccountImport_ResolveUnknownSession(t *testing.T) {
	deps := newImportTestEngine(t)
	_, err := deps.engine.Resolve(context.Background(), "unknown-session", AccountImportDecision{})
	if err != ErrImportSessionNotFound {
		t.Fatalf("expected ErrImportSessionNotFound, got %v", err)
	}
}
