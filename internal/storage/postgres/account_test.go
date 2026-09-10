package postgres

import (
	"context"
	"testing"

	"exelpa-v2/internal/application"
)

func TestAccountRepository_List_OwnerNameFallsBackToCompanyName(t *testing.T) {
	tx := openTestTx(t)
	ctx := context.Background()

	var groupID int
	if err := tx.QueryRow(ctx, `INSERT INTO client_groups (name) VALUES ('test group') RETURNING id`).Scan(&groupID); err != nil {
		t.Fatalf("insert client group: %v", err)
	}

	var ownerID int
	if err := tx.QueryRow(ctx,
		`INSERT INTO owners (first_name, last_name, company_name, client_group_id) VALUES ('', '', 'ООО "Ромашка"', $1) RETURNING id`,
		groupID,
	).Scan(&ownerID); err != nil {
		t.Fatalf("insert owner: %v", err)
	}

	var bankID int
	if err := tx.QueryRow(ctx, `INSERT INTO banks (name) VALUES ('Test Bank') RETURNING id`).Scan(&bankID); err != nil {
		t.Fatalf("insert bank: %v", err)
	}

	var accountID int
	if err := tx.QueryRow(ctx,
		`INSERT INTO accounts (number, owner_id, bank_id, is_transit) VALUES ('40702810000000000099', $1, $2, false) RETURNING id`,
		ownerID, bankID,
	).Scan(&accountID); err != nil {
		t.Fatalf("insert account: %v", err)
	}

	repo := NewAccountRepository(tx)
	items, err := repo.List(ctx)
	if err != nil {
		t.Fatalf("list accounts: %v", err)
	}

	var found bool
	for _, it := range items {
		if it.Account.ID != accountID {
			continue
		}
		found = true
		if it.OwnerName != `ООО "Ромашка"` {
			t.Errorf("OwnerName = %q, want company name fallback %q", it.OwnerName, `ООО "Ромашка"`)
		}
	}
	if !found {
		t.Fatalf("account %d not found in list", accountID)
	}
}

func TestAccountRepository_ListPage_FiltersAndPaginates(t *testing.T) {
	tx := openTestTx(t)
	ctx := context.Background()

	var groupID int
	if err := tx.QueryRow(ctx, `INSERT INTO client_groups (name) VALUES ('test group') RETURNING id`).Scan(&groupID); err != nil {
		t.Fatalf("insert client group: %v", err)
	}

	newOwner := func(name string) int {
		var id int
		if err := tx.QueryRow(ctx,
			`INSERT INTO owners (first_name, last_name, company_name, client_group_id) VALUES ('', '', $1, $2) RETURNING id`,
			name, groupID,
		).Scan(&id); err != nil {
			t.Fatalf("insert owner: %v", err)
		}
		return id
	}
	newBank := func(name string) int {
		var id int
		if err := tx.QueryRow(ctx, `INSERT INTO banks (name) VALUES ($1) RETURNING id`, name).Scan(&id); err != nil {
			t.Fatalf("insert bank: %v", err)
		}
		return id
	}

	owner1 := newOwner("Owner One ListPage")
	owner2 := newOwner("Owner Two ListPage")
	bank1 := newBank("Bank One ListPage")
	bank2 := newBank("Bank Two ListPage")

	newAccount := func(number string, ownerID, bankID int) {
		if _, err := tx.Exec(ctx,
			`INSERT INTO accounts (number, owner_id, bank_id, is_transit) VALUES ($1, $2, $3, false)`,
			number, ownerID, bankID,
		); err != nil {
			t.Fatalf("insert account: %v", err)
		}
	}
	newAccount("90000000000000000001", owner1, bank1)
	newAccount("90000000000000000002", owner1, bank2)
	newAccount("90000000000000000003", owner2, bank1)
	newAccount("90000000000000000004", owner2, bank2)

	repo := NewAccountRepository(tx)

	items, total, err := repo.ListPage(ctx, application.AccountFilter{OwnerID: &owner1}, 0, 0)
	if err != nil {
		t.Fatalf("ListPage by owner: %v", err)
	}
	if total != 2 || len(items) != 2 {
		t.Fatalf("owner filter: total=%d len(items)=%d, want 2/2", total, len(items))
	}

	items, total, err = repo.ListPage(ctx, application.AccountFilter{OwnerID: &owner1, BankID: &bank1}, 0, 0)
	if err != nil {
		t.Fatalf("ListPage combined: %v", err)
	}
	if total != 1 || len(items) != 1 || items[0].Account.Number != "90000000000000000001" {
		t.Fatalf("combined filter = total=%d items=%+v, want single account #1", total, items)
	}

	items, total, err = repo.ListPage(ctx, application.AccountFilter{}, 2, 0)
	if err != nil {
		t.Fatalf("ListPage first page: %v", err)
	}
	if total < 4 {
		t.Fatalf("total = %d, want at least 4", total)
	}
	if len(items) != 2 {
		t.Fatalf("len(items) = %d, want 2 (limit)", len(items))
	}
}
