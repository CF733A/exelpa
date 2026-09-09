package postgres

import (
	"context"
	"testing"
	"time"

	"exelpa-v2/internal/models"
)

func mustInsertTransaction(t *testing.T, repo *TransactionRepository, accountID int, hash string, date time.Time, debit, credit int64) {
	t.Helper()
	inserted, err := repo.Create(context.Background(), &models.Transaction{
		IdentityHash:        hash,
		AccountID:           accountID,
		Date:                date,
		DocumentNumber:      hash,
		CounterpartyName:    "Counterparty",
		CounterpartyINN:     "1234567890",
		CounterpartyBIK:     "044525225",
		CounterpartyAccount: "40702810900000000002",
		DebitAmount:         debit,
		CreditAmount:        credit,
		Purpose:             "test",
	})
	if err != nil {
		t.Fatalf("create transaction: %v", err)
	}
	if !inserted {
		t.Fatalf("expected transaction %q to be inserted", hash)
	}
}

func TestTransactionRepository_ListByAccountAndDateRange_Pagination(t *testing.T) {
	tx := openTestTx(t)
	accountID := createTestAccount(t, tx, false)
	repo := NewTransactionRepository(tx)

	day := func(d int) time.Time { return time.Date(2026, 1, d, 0, 0, 0, 0, time.UTC) }
	mustInsertTransaction(t, repo, accountID, "hash-1", day(1), 100, 0)
	mustInsertTransaction(t, repo, accountID, "hash-2", day(2), 0, 200)
	mustInsertTransaction(t, repo, accountID, "hash-3", day(3), 300, 0)

	from, to := day(1), day(3)

	rows, total, err := repo.ListByAccountAndDateRange(context.Background(), accountID, from, to, 2, 0)
	if err != nil {
		t.Fatalf("list page 1: %v", err)
	}
	if total != 3 {
		t.Fatalf("total = %d, want 3", total)
	}
	if len(rows) != 2 {
		t.Fatalf("page 1 rows = %d, want 2", len(rows))
	}

	rows, total, err = repo.ListByAccountAndDateRange(context.Background(), accountID, from, to, 2, 2)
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

func TestTransactionRepository_SumByAccountAndDateRange(t *testing.T) {
	tx := openTestTx(t)
	accountID := createTestAccount(t, tx, false)
	repo := NewTransactionRepository(tx)

	day := func(d int) time.Time { return time.Date(2026, 1, d, 0, 0, 0, 0, time.UTC) }
	mustInsertTransaction(t, repo, accountID, "sum-1", day(1), 100, 0)
	mustInsertTransaction(t, repo, accountID, "sum-2", day(2), 0, 250)
	mustInsertTransaction(t, repo, accountID, "sum-3", day(3), 50, 25)

	debitSum, creditSum, err := repo.SumByAccountAndDateRange(context.Background(), accountID, day(1), day(3))
	if err != nil {
		t.Fatalf("sum: %v", err)
	}
	if debitSum != 150 {
		t.Errorf("debitSum = %d, want 150", debitSum)
	}
	if creditSum != 275 {
		t.Errorf("creditSum = %d, want 275", creditSum)
	}
}

func TestTransactionRepository_ListAndSum_EmptySelection(t *testing.T) {
	tx := openTestTx(t)
	accountID := createTestAccount(t, tx, false)
	repo := NewTransactionRepository(tx)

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

func TestTransactionRepository_SingleDayRange(t *testing.T) {
	tx := openTestTx(t)
	accountID := createTestAccount(t, tx, false)
	repo := NewTransactionRepository(tx)

	target := time.Date(2026, 1, 15, 0, 0, 0, 0, time.UTC)
	before := target.AddDate(0, 0, -1)
	after := target.AddDate(0, 0, 1)

	mustInsertTransaction(t, repo, accountID, "before", before, 10, 0)
	mustInsertTransaction(t, repo, accountID, "on-day", target, 20, 0)
	mustInsertTransaction(t, repo, accountID, "after", after, 30, 0)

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
