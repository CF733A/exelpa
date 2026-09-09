package postgres

import (
	"context"
	"testing"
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
