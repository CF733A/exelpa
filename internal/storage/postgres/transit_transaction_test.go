package postgres

import (
	"context"
	"testing"
	"time"

	"exelpa-v2/internal/application"
	"exelpa-v2/internal/models"
)

func mustInsertTransitTransaction(t *testing.T, repo *TransitTransactionRepository, accountID int, hash string, date time.Time, rurDebit, rurCredit int64) {
	t.Helper()
	inserted, err := repo.Create(context.Background(), &models.TransitTransaction{
		IdentityHash:        hash,
		AccountID:           accountID,
		Date:                date,
		DocumentNumber:      hash,
		CounterpartyName:    "Counterparty",
		CounterpartyINN:     "1234567890",
		CounterpartyBIK:     "044525225",
		CounterpartyAccount: "40702810900000000002",
		Currency:            "CNY",
		DebitAmount:         rurDebit * 10, // валюта контракта — не должна попадать в рублёвую сумму
		CreditAmount:        rurCredit * 10,
		RurDebitAmount:      rurDebit,
		RurCreditAmount:     rurCredit,
		Purpose:             "test",
	})
	if err != nil {
		t.Fatalf("create transit transaction: %v", err)
	}
	if !inserted {
		t.Fatalf("expected transit transaction %q to be inserted", hash)
	}
}

func TestTransitTransactionRepository_SumUsesRurAmounts(t *testing.T) {
	tx := openTestTx(t)
	accountID := createTestAccount(t, tx, true)
	repo := NewTransitTransactionRepository(tx)

	day := func(d int) time.Time { return time.Date(2026, 1, d, 0, 0, 0, 0, time.UTC) }
	mustInsertTransitTransaction(t, repo, accountID, "transit-1", day(1), 100, 0)
	mustInsertTransitTransaction(t, repo, accountID, "transit-2", day(2), 0, 200)

	debitSum, creditSum, err := repo.SumByAccountAndDateRange(context.Background(), accountID, day(1), day(2))
	if err != nil {
		t.Fatalf("sum: %v", err)
	}
	if debitSum != 100 {
		t.Errorf("debitSum = %d, want 100 (rur amount, not contract-currency amount)", debitSum)
	}
	if creditSum != 200 {
		t.Errorf("creditSum = %d, want 200 (rur amount, not contract-currency amount)", creditSum)
	}
}

func TestTransitTransactionRepository_ListByAccountAndDateRange_Pagination(t *testing.T) {
	tx := openTestTx(t)
	accountID := createTestAccount(t, tx, true)
	repo := NewTransitTransactionRepository(tx)

	day := func(d int) time.Time { return time.Date(2026, 1, d, 0, 0, 0, 0, time.UTC) }
	mustInsertTransitTransaction(t, repo, accountID, "page-1", day(1), 10, 0)
	mustInsertTransitTransaction(t, repo, accountID, "page-2", day(2), 20, 0)
	mustInsertTransitTransaction(t, repo, accountID, "page-3", day(3), 30, 0)

	rows, total, err := repo.ListByAccountAndDateRange(context.Background(), accountID, day(1), day(3), 2, 0)
	if err != nil {
		t.Fatalf("list page 1: %v", err)
	}
	if total != 3 {
		t.Fatalf("total = %d, want 3", total)
	}
	if len(rows) != 2 {
		t.Fatalf("page 1 rows = %d, want 2", len(rows))
	}

	rows, total, err = repo.ListByAccountAndDateRange(context.Background(), accountID, day(1), day(3), 2, 2)
	if err != nil {
		t.Fatalf("list page 2: %v", err)
	}
	if total != 3 {
		t.Fatalf("total = %d, want 3", total)
	}
	if len(rows) != 1 {
		t.Fatalf("page 2 rows = %d, want 1", len(rows))
	}
}

func TestTransitTransactionRepository_ListAndSum_EmptySelection(t *testing.T) {
	tx := openTestTx(t)
	accountID := createTestAccount(t, tx, true)
	repo := NewTransitTransactionRepository(tx)

	day := func(d int) time.Time { return time.Date(2026, 1, d, 0, 0, 0, 0, time.UTC) }

	rows, total, err := repo.ListByAccountAndDateRange(context.Background(), accountID, day(1), day(31), 20, 0)
	if err != nil {
		t.Fatalf("list: %v", err)
	}
	if total != 0 || len(rows) != 0 {
		t.Fatalf("total = %d, len(rows) = %d, want 0, 0", total, len(rows))
	}

	debitSum, creditSum, err := repo.SumByAccountAndDateRange(context.Background(), accountID, day(1), day(31))
	if err != nil {
		t.Fatalf("sum: %v", err)
	}
	if debitSum != 0 || creditSum != 0 {
		t.Errorf("debitSum, creditSum = %d, %d, want 0, 0", debitSum, creditSum)
	}
}

func TestTransitTransactionRepository_SingleDayRange(t *testing.T) {
	tx := openTestTx(t)
	accountID := createTestAccount(t, tx, true)
	repo := NewTransitTransactionRepository(tx)

	target := time.Date(2026, 1, 15, 0, 0, 0, 0, time.UTC)
	before := target.AddDate(0, 0, -1)
	after := target.AddDate(0, 0, 1)

	mustInsertTransitTransaction(t, repo, accountID, "before", before, 10, 0)
	mustInsertTransitTransaction(t, repo, accountID, "on-day", target, 20, 0)
	mustInsertTransitTransaction(t, repo, accountID, "after", after, 30, 0)

	rangeFrom := time.Date(2026, 1, 15, 0, 0, 0, 0, time.UTC)
	rangeTo := time.Date(2026, 1, 15, 23, 59, 59, 0, time.UTC)

	rows, total, err := repo.ListByAccountAndDateRange(context.Background(), accountID, rangeFrom, rangeTo, 20, 0)
	if err != nil {
		t.Fatalf("list: %v", err)
	}
	if total != 1 || len(rows) != 1 {
		t.Fatalf("total = %d, len(rows) = %d, want 1, 1", total, len(rows))
	}
	if rows[0].IdentityHash != "on-day" {
		t.Errorf("hash = %q, want %q", rows[0].IdentityHash, "on-day")
	}
}

func TestTransitTransactionRepository_ListAndSumByFilter(t *testing.T) {
	tx := openTestTx(t)
	ctx := context.Background()

	group := createTestGroup(t, tx)
	otherGroup := createTestGroup(t, tx)
	bank := createTestBank(t, tx)

	owner1 := createTestOwnerInGroup(t, tx, group)
	owner2 := createTestOwnerInGroup(t, tx, group)
	otherGroupOwner := createTestOwnerInGroup(t, tx, otherGroup)

	account1 := createTestAccountForOwner(t, tx, owner1, bank, true, "90200000000000000001")
	account2 := createTestAccountForOwner(t, tx, owner2, bank, true, "90200000000000000002")
	otherGroupAccount := createTestAccountForOwner(t, tx, otherGroupOwner, bank, true, "90200000000000000003")

	repo := NewTransitTransactionRepository(tx)
	day := func(d int) time.Time { return time.Date(2026, 2, d, 0, 0, 0, 0, time.UTC) }

	mustInsertTransitTransaction(t, repo, account1, "tfilter-1", day(1), 100, 0)
	mustInsertTransitTransaction(t, repo, account2, "tfilter-2", day(2), 0, 50)
	mustInsertTransitTransaction(t, repo, otherGroupAccount, "tfilter-3", day(3), 999, 0)

	from, to := day(1), day(31)

	rows, total, err := repo.ListByFilter(ctx, application.StatementFilter{GroupID: group, From: from, To: to}, 20, 0)
	if err != nil {
		t.Fatalf("list by group: %v", err)
	}
	if total != 2 || len(rows) != 2 {
		t.Fatalf("group filter: total=%d len(rows)=%d, want 2/2", total, len(rows))
	}

	debitSum, creditSum, rurDebitSum, rurCreditSum, err := repo.SumByFilter(ctx, application.StatementFilter{GroupID: group, From: from, To: to})
	if err != nil {
		t.Fatalf("sum by group: %v", err)
	}
	if rurDebitSum != 100 || rurCreditSum != 50 {
		t.Fatalf("group rur sum = %d/%d, want 100/50", rurDebitSum, rurCreditSum)
	}
	if debitSum != 1000 || creditSum != 500 {
		t.Fatalf("group contract-currency sum = %d/%d, want 1000/500", debitSum, creditSum)
	}

	// сужение компанией
	rows, total, err = repo.ListByFilter(ctx, application.StatementFilter{GroupID: group, CompanyID: &owner1, From: from, To: to}, 20, 0)
	if err != nil {
		t.Fatalf("list by company: %v", err)
	}
	if total != 1 || len(rows) != 1 || rows[0].IdentityHash != "tfilter-1" {
		t.Fatalf("company filter: total=%d rows=%+v, want single tfilter-1", total, rows)
	}

	// сужение счётом
	rows, total, err = repo.ListByFilter(ctx, application.StatementFilter{GroupID: group, AccountID: &account2, From: from, To: to}, 20, 0)
	if err != nil {
		t.Fatalf("list by account: %v", err)
	}
	if total != 1 || len(rows) != 1 || rows[0].IdentityHash != "tfilter-2" {
		t.Fatalf("account filter: total=%d rows=%+v, want single tfilter-2", total, rows)
	}

	// account_id, не принадлежащий группе/компании - пустой результат
	rows, total, err = repo.ListByFilter(ctx, application.StatementFilter{GroupID: group, AccountID: &otherGroupAccount, From: from, To: to}, 20, 0)
	if err != nil {
		t.Fatalf("list by foreign account: %v", err)
	}
	if total != 0 || len(rows) != 0 {
		t.Fatalf("foreign account filter: total=%d len(rows)=%d, want 0/0", total, len(rows))
	}
}
