package application

import (
	"context"
	"errors"
	"testing"

	"exelpa-v2/internal/models"
)

func TestStatementService_RequiresGroupID(t *testing.T) {
	svc := NewStatementService(&fakeTransactionRepository{}, &fakeTransitTransactionRepository{})

	_, err := svc.List(context.Background(), StatementQuery{
		AccountType: StatementAccountTypeRegular,
		From:        day(1), To: day(31),
	})
	if !errors.Is(err, ErrValidation) {
		t.Fatalf("err = %v, want ErrValidation (missing group_id)", err)
	}
}

func TestStatementService_RequiresValidAccountType(t *testing.T) {
	svc := NewStatementService(&fakeTransactionRepository{}, &fakeTransitTransactionRepository{})

	_, err := svc.List(context.Background(), StatementQuery{
		GroupID: 1, AccountType: "bogus",
		From: day(1), To: day(31),
	})
	if !errors.Is(err, ErrValidation) {
		t.Fatalf("err = %v, want ErrValidation (invalid account_type)", err)
	}
}

func TestStatementService_RequiresDateRange(t *testing.T) {
	svc := NewStatementService(&fakeTransactionRepository{}, &fakeTransitTransactionRepository{})

	_, err := svc.List(context.Background(), StatementQuery{GroupID: 1, AccountType: StatementAccountTypeRegular})
	if !errors.Is(err, ErrValidation) {
		t.Fatalf("err = %v, want ErrValidation (missing dates)", err)
	}
}

func TestStatementService_RejectsFromAfterTo(t *testing.T) {
	svc := NewStatementService(&fakeTransactionRepository{}, &fakeTransitTransactionRepository{})

	_, err := svc.List(context.Background(), StatementQuery{
		GroupID: 1, AccountType: StatementAccountTypeRegular,
		From: day(31), To: day(1),
	})
	if !errors.Is(err, ErrValidation) {
		t.Fatalf("err = %v, want ErrValidation (from after to)", err)
	}
}

func TestStatementService_SelectsRepositoryByAccountType(t *testing.T) {
	accountID := 5
	transactions := &fakeTransactionRepository{rows: []models.Transaction{
		{IdentityHash: "reg-1", AccountID: accountID, Date: day(1), DebitAmount: 100, CreditAmount: 40},
	}}
	transit := &fakeTransitTransactionRepository{rows: []models.TransitTransaction{
		{IdentityHash: "tr-1", AccountID: accountID, Date: day(1), Currency: "USD", DebitAmount: 900, CreditAmount: 0, RurDebitAmount: 9000, RurCreditAmount: 0},
	}}
	svc := NewStatementService(transactions, transit)

	regular, err := svc.List(context.Background(), StatementQuery{
		GroupID: 1, AccountType: StatementAccountTypeRegular, From: day(1), To: day(31),
	})
	if err != nil {
		t.Fatalf("regular: unexpected error: %v", err)
	}
	if len(regular.Items) != 1 || regular.Items[0].IdentityHash != "reg-1" {
		t.Fatalf("regular items = %+v, want single reg-1", regular.Items)
	}
	if regular.Totals.DebitAmount != 100 || regular.Totals.CreditAmount != 40 || regular.Totals.Difference != 60 {
		t.Fatalf("regular totals = %+v, want debit=100 credit=40 diff=60", regular.Totals)
	}
	if regular.Totals.RurDebitAmount != 0 || regular.Totals.RurCreditAmount != 0 {
		t.Fatalf("regular totals should not carry rur amounts, got %+v", regular.Totals)
	}

	transitPage, err := svc.List(context.Background(), StatementQuery{
		GroupID: 1, AccountType: StatementAccountTypeTransit, From: day(1), To: day(31),
	})
	if err != nil {
		t.Fatalf("transit: unexpected error: %v", err)
	}
	if len(transitPage.Items) != 1 || transitPage.Items[0].IdentityHash != "tr-1" {
		t.Fatalf("transit items = %+v, want single tr-1", transitPage.Items)
	}
	if transitPage.Items[0].Currency != "USD" || transitPage.Items[0].DebitAmount != 900 || transitPage.Items[0].RurDebitAmount != 9000 {
		t.Fatalf("transit item = %+v, want currency=USD debit=900 rur_debit=9000", transitPage.Items[0])
	}
	if transitPage.Totals.DebitAmount != 900 || transitPage.Totals.RurDebitAmount != 9000 || transitPage.Totals.RurDifference != 9000 {
		t.Fatalf("transit totals = %+v, want debit=900 rur_debit=9000 rur_diff=9000", transitPage.Totals)
	}
}

func TestStatementService_DefaultsPageAndPageSize(t *testing.T) {
	var rows []models.Transaction
	for i := 1; i <= 25; i++ {
		rows = append(rows, models.Transaction{IdentityHash: "d-" + string(rune('a'+i)), AccountID: 1, Date: day(1), DebitAmount: int64(i)})
	}
	svc := NewStatementService(&fakeTransactionRepository{rows: rows}, &fakeTransitTransactionRepository{})

	page, err := svc.List(context.Background(), StatementQuery{
		GroupID: 1, AccountType: StatementAccountTypeRegular, From: day(1), To: day(31),
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if page.Page != 1 || page.PageSize != 20 {
		t.Fatalf("page/pageSize = %d/%d, want 1/20 (defaults)", page.Page, page.PageSize)
	}
	if len(page.Items) != 20 || page.Total != 25 {
		t.Fatalf("items=%d total=%d, want 20/25", len(page.Items), page.Total)
	}
}
