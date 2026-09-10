package importer

import (
	"context"
	"errors"
	"testing"

	"exelpa-v2/internal/application"
	"exelpa-v2/internal/models"
)

// фейковый OwnerUsecase, дедуп по (FirstName, LastName, MiddleName, CompanyName)
type fakeOwnerUsecase struct {
	owners []models.Owner
	nextID int
}

func (f *fakeOwnerUsecase) FindByNameAndCompany(_ context.Context, firstName, lastName, middleName, companyName string) (*models.Owner, error) {
	for _, o := range f.owners {
		mn := ""
		if o.MiddleName != nil {
			mn = *o.MiddleName
		}
		cn := ""
		if o.CompanyName != nil {
			cn = *o.CompanyName
		}
		if o.FirstName == firstName && o.LastName == lastName && mn == middleName && cn == companyName {
			return &o, nil
		}
	}
	return nil, application.ErrNotFound
}

func (f *fakeOwnerUsecase) Create(_ context.Context, firstName, lastName string, middleName, companyName *string, clientGroupID int) (int, error) {
	f.nextID++
	o := models.Owner{ID: f.nextID, FirstName: firstName, LastName: lastName, MiddleName: middleName, CompanyName: companyName, ClientGroupID: clientGroupID}
	f.owners = append(f.owners, o)
	return o.ID, nil
}

func TestResolveOwner_EmptyNameDedup(t *testing.T) {
	owners := &fakeOwnerUsecase{}
	row := &parsedRow{Row: 2, LastName: "", FirstName: "", MiddleName: "", CompanyName: "ООО Ромашка"}
	resolved := map[OwnerKey]int{ownerKeyOf(row): 7}

	id1, isNew1, err := resolveOwner(context.Background(), owners, row, resolved)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !isNew1 {
		t.Fatalf("expected first resolve to create a new owner")
	}

	id2, isNew2, err := resolveOwner(context.Background(), owners, row, resolved)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if isNew2 {
		t.Fatalf("expected second resolve to reuse existing owner")
	}
	if id1 != id2 {
		t.Fatalf("expected same owner id, got %d and %d", id1, id2)
	}
}

func TestResolveOwner_EmptyCompanyDedup(t *testing.T) {
	owners := &fakeOwnerUsecase{}
	row := &parsedRow{Row: 2, LastName: "Ivanov", FirstName: "Ivan", MiddleName: "", CompanyName: ""}
	resolved := map[OwnerKey]int{ownerKeyOf(row): 7}

	id1, isNew1, err := resolveOwner(context.Background(), owners, row, resolved)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !isNew1 {
		t.Fatalf("expected first resolve to create a new owner")
	}

	id2, isNew2, err := resolveOwner(context.Background(), owners, row, resolved)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if isNew2 {
		t.Fatalf("expected second resolve to reuse existing owner")
	}
	if id1 != id2 {
		t.Fatalf("expected same owner id, got %d and %d", id1, id2)
	}
}

func TestResolveOwner_NewOwnerWithoutResolvedGroupIsError(t *testing.T) {
	owners := &fakeOwnerUsecase{}
	row := &parsedRow{Row: 2, LastName: "Ivanov", FirstName: "Ivan"}

	_, _, err := resolveOwner(context.Background(), owners, row, map[OwnerKey]int{})
	if err == nil {
		t.Fatal("expected error when no client group was resolved for a new owner")
	}
}

func TestResolveOwner_NewOwnerUsesResolvedGroup(t *testing.T) {
	owners := &fakeOwnerUsecase{}
	row := &parsedRow{Row: 2, LastName: "Ivanov", FirstName: "Ivan"}
	resolved := map[OwnerKey]int{ownerKeyOf(row): 42}

	id, isNew, err := resolveOwner(context.Background(), owners, row, resolved)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !isNew {
		t.Fatalf("expected new owner")
	}
	if owners.owners[0].ClientGroupID != 42 {
		t.Fatalf("expected client group 42, got %d", owners.owners[0].ClientGroupID)
	}
	if id != owners.owners[0].ID {
		t.Fatalf("unexpected id returned")
	}
}

func TestResolveOwner_ExistingOwnerDoesNotNeedResolvedGroup(t *testing.T) {
	owners := &fakeOwnerUsecase{}
	row := &parsedRow{Row: 2, LastName: "Ivanov", FirstName: "Ivan"}
	if _, err := owners.Create(context.Background(), "Ivan", "Ivanov", nil, nil, 5); err != nil {
		t.Fatalf("setup: unexpected error: %v", err)
	}

	id, isNew, err := resolveOwner(context.Background(), owners, row, map[OwnerKey]int{})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if isNew {
		t.Fatalf("expected existing owner to be reused")
	}
	if id != owners.owners[0].ID {
		t.Fatalf("unexpected id returned")
	}
}

func TestResolveOwner_MultipleRowsOfSameNewOwnerShareResolvedGroup(t *testing.T) {
	owners := &fakeOwnerUsecase{}
	row1 := &parsedRow{Row: 2, LastName: "Ivanov", FirstName: "Ivan"}
	row2 := &parsedRow{Row: 3, LastName: "Ivanov", FirstName: "Ivan"} // тот же владелец, другая строка файла
	resolved := map[OwnerKey]int{ownerKeyOf(row1): 9}

	id1, isNew1, err := resolveOwner(context.Background(), owners, row1, resolved)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !isNew1 {
		t.Fatalf("expected first row to create a new owner")
	}

	id2, isNew2, err := resolveOwner(context.Background(), owners, row2, resolved)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if isNew2 {
		t.Fatalf("expected second row to reuse the owner created by the first")
	}
	if id1 != id2 {
		t.Fatalf("expected same owner id, got %d and %d", id1, id2)
	}
	if owners.owners[0].ClientGroupID != 9 {
		t.Fatalf("expected client group 9, got %d", owners.owners[0].ClientGroupID)
	}
}

// фейковый BankUsecase, отслеживающий, был ли вызван Create (для проверки,
// что resolveBank больше не создаёт банк автоматически)
type fakeBankUsecase struct {
	banks        []models.Bank
	nextID       int
	createCalled bool
}

func (f *fakeBankUsecase) FindByName(_ context.Context, canonicalName string) (*models.Bank, error) {
	for i := range f.banks {
		if f.banks[i].Name == canonicalName {
			return &f.banks[i], nil
		}
	}
	return nil, application.ErrNotFound
}

func (f *fakeBankUsecase) Create(_ context.Context, name string, bik *string) (int, error) {
	f.createCalled = true
	f.nextID++
	f.banks = append(f.banks, models.Bank{ID: f.nextID, Name: name, Bik: bik})
	return f.nextID, nil
}

func TestResolveBank_KnownBankIsReused(t *testing.T) {
	banks := &fakeBankUsecase{banks: []models.Bank{{ID: 1, Name: "Сбербанк"}}, nextID: 1}

	id, err := resolveBank(context.Background(), banks, "сбер")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if id != 1 {
		t.Fatalf("id = %d, want 1 (existing bank)", id)
	}
	if banks.createCalled {
		t.Fatalf("Create must not be called when the bank already exists")
	}
}

func TestResolveBank_UnknownBankIsErrorNotAutoCreated(t *testing.T) {
	banks := &fakeBankUsecase{}

	_, err := resolveBank(context.Background(), banks, "Неизвестный Банк")
	if err == nil {
		t.Fatal("expected error for unknown bank, got nil")
	}
	if !errors.Is(err, application.ErrNotFound) {
		t.Fatalf("expected ErrNotFound, got %v", err)
	}
	if banks.createCalled {
		t.Fatalf("resolveBank must not auto-create an unknown bank")
	}
	if len(banks.banks) != 0 {
		t.Fatalf("expected no bank to be created, got %+v", banks.banks)
	}
}

func TestResolveRow_UnknownBankBecomesRowErrorWithoutSideEffects(t *testing.T) {
	owners := &fakeOwnerUsecase{}
	banks := &fakeBankUsecase{}
	accounts := &integrationAccounts{}
	row := &parsedRow{Row: 5, LastName: "Ivanov", FirstName: "Ivan", BankName: "Неизвестный Банк", Accounts: []string{"1"}}
	resolved := map[OwnerKey]int{ownerKeyOf(row): 1}

	rowErr := resolveRow(context.Background(), &Deps{Owners: owners, Banks: banks, Accounts: accounts}, row, resolved)
	if rowErr == nil {
		t.Fatal("expected a row error for an unknown bank")
	}
	if rowErr.Column != colBank {
		t.Fatalf("Column = %d, want %d (colBank)", rowErr.Column, colBank)
	}
	if banks.createCalled {
		t.Fatalf("resolveRow must not auto-create an unknown bank")
	}
	if len(accounts.accounts) != 0 {
		t.Fatalf("expected no account to be created for an errored row, got %+v", accounts.accounts)
	}
	// владелец мог быть создан до обнаружения ошибки банка (порядок резолвинга:
	// сначала владелец, потом банк) - это ожидаемо согласно "Построчная
	// атомарность обработки" на уровне транзакции вызывающего кода, а не
	// самого resolveRow
}

func TestOwnerKeyOf_CaseInsensitive(t *testing.T) {
	a := ownerKeyOf(&parsedRow{LastName: "Ivanov", FirstName: "Ivan", CompanyName: "ООО Ромашка"})
	b := ownerKeyOf(&parsedRow{LastName: "IVANOV", FirstName: "ivan", CompanyName: "ооо ромашка"})
	if a != b {
		t.Fatalf("expected keys to be equal ignoring case, got %+v and %+v", a, b)
	}
}
