package application

import (
	"context"
	"sort"
	"testing"

	"exelpa-v2/internal/models"
)

// фейковый репозиторий счетов для тестов сервиса
type fakeAccountRepository struct {
	accounts map[int]*models.Account
	nextID   int
}

func newFakeAccountRepository() *fakeAccountRepository {
	return &fakeAccountRepository{accounts: make(map[int]*models.Account)}
}

func (r *fakeAccountRepository) Create(_ context.Context, account *models.Account) (int, error) {
	r.nextID++
	a := *account
	a.ID = r.nextID
	r.accounts[a.ID] = &a
	return a.ID, nil
}

func (r *fakeAccountRepository) Update(_ context.Context, update AccountUpdate) error {
	a, ok := r.accounts[update.ID]
	if !ok {
		return ErrNotFound
	}
	if update.Number != nil {
		a.Number = *update.Number
	}
	if update.OwnerID != nil {
		a.OwnerID = *update.OwnerID
	}
	if update.BankID != nil {
		a.BankID = *update.BankID
	}
	if update.IsTransit != nil {
		a.IsTransit = *update.IsTransit
	}
	return nil
}

func (r *fakeAccountRepository) List(ctx context.Context) ([]AccountListItem, error) {
	items, _, err := r.ListPage(ctx, AccountFilter{}, 0, 0)
	return items, err
}

func (r *fakeAccountRepository) ListPage(_ context.Context, filter AccountFilter, limit, offset int) ([]AccountListItem, int, error) {
	var matched []models.Account
	for _, a := range r.accounts {
		if filter.OwnerID != nil && a.OwnerID != *filter.OwnerID {
			continue
		}
		if filter.BankID != nil && a.BankID != *filter.BankID {
			continue
		}
		matched = append(matched, *a)
	}
	sort.Slice(matched, func(i, j int) bool { return matched[i].ID < matched[j].ID })

	total := len(matched)
	if limit > 0 {
		start := offset
		if start > len(matched) {
			start = len(matched)
		}
		end := start + limit
		if end > len(matched) {
			end = len(matched)
		}
		matched = matched[start:end]
	}

	items := make([]AccountListItem, 0, len(matched))
	for _, a := range matched {
		items = append(items, AccountListItem{Account: a})
	}
	return items, total, nil
}

func (r *fakeAccountRepository) GetByNumber(_ context.Context, number string) (*models.Account, error) {
	for _, a := range r.accounts {
		if a.Number == number {
			cp := *a
			return &cp, nil
		}
	}
	return nil, ErrNotFound
}

func (r *fakeAccountRepository) Delete(_ context.Context, id int) error {
	if _, ok := r.accounts[id]; !ok {
		return ErrNotFound
	}
	delete(r.accounts, id)
	return nil
}

func newAccountTestService(t *testing.T) (*AccountService, *fakeAccountRepository, *fakeOwnerRepository, *fakeBankRepository) {
	t.Helper()
	accounts := newFakeAccountRepository()
	owners := newFakeOwnerRepository()
	banks := newFakeBankRepository()
	return NewAccountService(accounts, owners, banks), accounts, owners, banks
}

func seedAccount(t *testing.T, repo *fakeAccountRepository, number string, ownerID, bankID int) int {
	t.Helper()
	id, err := repo.Create(context.Background(), &models.Account{Number: number, OwnerID: ownerID, BankID: bankID})
	if err != nil {
		t.Fatalf("seed account: %v", err)
	}
	return id
}

func TestAccountService_ListPage_FiltersByOwnerAndBank(t *testing.T) {
	svc, accounts, _, _ := newAccountTestService(t)
	ctx := context.Background()

	seedAccount(t, accounts, "1", 1, 10)
	seedAccount(t, accounts, "2", 1, 20)
	seedAccount(t, accounts, "3", 2, 10)
	seedAccount(t, accounts, "4", 2, 20)

	owner1 := 1
	page, err := svc.ListPage(ctx, AccountListFilter{OwnerID: &owner1})
	if err != nil {
		t.Fatalf("ListPage: %v", err)
	}
	if page.Total != 2 {
		t.Fatalf("Total = %d, want 2", page.Total)
	}

	bank10 := 10
	page, err = svc.ListPage(ctx, AccountListFilter{BankID: &bank10})
	if err != nil {
		t.Fatalf("ListPage: %v", err)
	}
	if page.Total != 2 {
		t.Fatalf("Total = %d, want 2", page.Total)
	}

	page, err = svc.ListPage(ctx, AccountListFilter{OwnerID: &owner1, BankID: &bank10})
	if err != nil {
		t.Fatalf("ListPage: %v", err)
	}
	if page.Total != 1 || len(page.Items) != 1 || page.Items[0].Account.Number != "1" {
		t.Fatalf("combined filter = %+v, want single account #1", page)
	}
}

func TestAccountService_ListPage_Defaults(t *testing.T) {
	svc, accounts, _, _ := newAccountTestService(t)
	ctx := context.Background()

	for i := 0; i < 3; i++ {
		seedAccount(t, accounts, string(rune('a'+i)), 1, 1)
	}

	page, err := svc.ListPage(ctx, AccountListFilter{})
	if err != nil {
		t.Fatalf("ListPage: %v", err)
	}
	if page.Page != 1 || page.PageSize != defaultAccountPageSize {
		t.Fatalf("defaults = page:%d pageSize:%d, want 1/%d", page.Page, page.PageSize, defaultAccountPageSize)
	}
	if page.Total != 3 || len(page.Items) != 3 {
		t.Fatalf("page = %+v, want all 3 items on one page", page)
	}
}

func TestAccountService_ListPage_Pagination(t *testing.T) {
	svc, accounts, _, _ := newAccountTestService(t)
	ctx := context.Background()

	for i := 0; i < 45; i++ {
		seedAccount(t, accounts, string(rune('a'+i)), 1, 1)
	}

	page, err := svc.ListPage(ctx, AccountListFilter{Page: 2, PageSize: 20})
	if err != nil {
		t.Fatalf("ListPage: %v", err)
	}
	if page.Total != 45 {
		t.Fatalf("Total = %d, want 45", page.Total)
	}
	if len(page.Items) != 20 {
		t.Fatalf("len(Items) = %d, want 20", len(page.Items))
	}
	if page.Items[0].Account.ID != 21 {
		t.Fatalf("first item ID = %d, want 21 (21st account)", page.Items[0].Account.ID)
	}

	page, err = svc.ListPage(ctx, AccountListFilter{Page: 3, PageSize: 20})
	if err != nil {
		t.Fatalf("ListPage: %v", err)
	}
	if len(page.Items) != 5 {
		t.Fatalf("len(Items) on last page = %d, want 5", len(page.Items))
	}
}
