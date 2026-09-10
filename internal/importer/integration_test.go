package importer

import (
	"context"
	"path/filepath"
	"testing"

	"github.com/xuri/excelize/v2"

	"exelpa-v2/internal/application"
	"exelpa-v2/internal/models"
)

// сквозной фейковый набор зависимостей: владельцы, банки, счета в памяти,
// без реальной транзакционности (для проверки полного цикла Scan -> Run)
type integrationOwners struct {
	owners []models.Owner
	nextID int
}

func (o *integrationOwners) FindByNameAndCompany(_ context.Context, firstName, lastName, middleName, companyName string) (*models.Owner, error) {
	for i := range o.owners {
		ow := o.owners[i]
		mn := ""
		if ow.MiddleName != nil {
			mn = *ow.MiddleName
		}
		cn := ""
		if ow.CompanyName != nil {
			cn = *ow.CompanyName
		}
		if ow.FirstName == firstName && ow.LastName == lastName && mn == middleName && cn == companyName {
			return &ow, nil
		}
	}
	return nil, application.ErrNotFound
}

func (o *integrationOwners) Create(_ context.Context, firstName, lastName string, middleName, companyName *string, clientGroupID int) (int, error) {
	o.nextID++
	ow := models.Owner{ID: o.nextID, FirstName: firstName, LastName: lastName, MiddleName: middleName, CompanyName: companyName, ClientGroupID: clientGroupID}
	o.owners = append(o.owners, ow)
	return ow.ID, nil
}

type integrationBanks struct {
	banks  []models.Bank
	nextID int
}

func (b *integrationBanks) FindByName(_ context.Context, canonicalName string) (*models.Bank, error) {
	for i := range b.banks {
		if b.banks[i].Name == canonicalName {
			return &b.banks[i], nil
		}
	}
	return nil, application.ErrNotFound
}

func (b *integrationBanks) Create(_ context.Context, name string, bik *string) (int, error) {
	b.nextID++
	b.banks = append(b.banks, models.Bank{ID: b.nextID, Name: name, Bik: bik})
	return b.nextID, nil
}

type integrationAccounts struct {
	accounts []models.Account
	nextID   int
}

func (a *integrationAccounts) FindByNumber(_ context.Context, number string) (*models.Account, error) {
	for i := range a.accounts {
		if a.accounts[i].Number == number {
			return &a.accounts[i], nil
		}
	}
	return nil, application.ErrNotFound
}

func (a *integrationAccounts) Create(_ context.Context, number string, ownerID, bankID int, isTransit bool) (int, error) {
	a.nextID++
	a.accounts = append(a.accounts, models.Account{ID: a.nextID, Number: number, OwnerID: ownerID, BankID: bankID, IsTransit: isTransit})
	return a.nextID, nil
}

// фейковый TxRunner без настоящих транзакций - шарит одно и то же состояние
// между вызовами, что достаточно для проверки happy-path сценария
type integrationTxRunner struct {
	owners   *integrationOwners
	banks    *integrationBanks
	accounts *integrationAccounts
}

func (r *integrationTxRunner) WithinTx(_ context.Context, fn func(*Deps) error) error {
	return fn(&Deps{Owners: r.owners, Banks: r.banks, Accounts: r.accounts})
}

func writeTestXLSX(t *testing.T, rows [][]string) string {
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
	path := filepath.Join(t.TempDir(), "owners.xlsx")
	if err := f.SaveAs(path); err != nil {
		t.Fatalf("save test xlsx: %v", err)
	}
	return path
}

// три разных новых владельца (две компании и один человек) в одном файле
// должны запросить (и получить) три РАЗНЫЕ группы компаний, а не одну общую
func TestScanAndRunFile_DistinctNewOwnersGetDistinctGroups(t *testing.T) {
	path := writeTestXLSX(t, [][]string{
		{"", "ООО Ромашка", "Сбер", "", "10000000000000000001"},
		{"", "ООО Одуванчик", "Сбер", "", "10000000000000000002"},
		{"Иванов Иван", "", "Сбер", "", "10000000000000000003"},
	})

	runner := &integrationTxRunner{
		owners: &integrationOwners{},
		// банк должен существовать заранее: resolveBank больше не создаёт
		// банк автоматически (см. capability owner-import, требование
		// "Канонизация и дедуп банка")
		banks:    &integrationBanks{banks: []models.Bank{{ID: 1, Name: "Сбербанк"}}, nextID: 1},
		accounts: &integrationAccounts{},
	}
	svc := NewService(runner)

	pending, err := svc.ScanNewOwners(context.Background(), path)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(pending) != 3 {
		t.Fatalf("expected 3 distinct new owners, got %d: %+v", len(pending), pending)
	}

	resolved := make(map[OwnerKey]int, len(pending))
	for i, key := range pending {
		resolved[key] = 100 + i // разные группы: 100, 101, 102
	}

	result, err := svc.RunFile(context.Background(), path, resolved)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(result.Errors) != 0 {
		t.Fatalf("expected no row errors, got %+v", result.Errors)
	}
	if len(runner.owners.owners) != 3 {
		t.Fatalf("expected 3 owners created, got %d", len(runner.owners.owners))
	}

	seenGroups := make(map[int]bool)
	for _, o := range runner.owners.owners {
		seenGroups[o.ClientGroupID] = true
	}
	if len(seenGroups) != 3 {
		t.Fatalf("expected 3 distinct client groups across owners, got %d: owners=%+v", len(seenGroups), runner.owners.owners)
	}
}
