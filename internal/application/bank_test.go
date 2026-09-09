package application

import (
	"context"
	"errors"
	"fmt"
	"testing"

	"exelpa-v2/internal/models"
)

// фейковый репозиторий банков для тестов сервиса
type fakeBankRepository struct {
	banks  map[int]*models.Bank
	nextID int
}

func newFakeBankRepository() *fakeBankRepository {
	return &fakeBankRepository{banks: make(map[int]*models.Bank)}
}

func (r *fakeBankRepository) Create(_ context.Context, bank *models.Bank) (int, error) {
	for _, existing := range r.banks {
		if existing.Name == bank.Name {
			return 0, fmt.Errorf("%w: bank name already exists", ErrConflict)
		}
		if bank.Bik != nil && existing.Bik != nil && *existing.Bik == *bank.Bik {
			return 0, fmt.Errorf("%w: bank bik already exists", ErrConflict)
		}
	}
	r.nextID++
	b := *bank
	b.ID = r.nextID
	r.banks[b.ID] = &b
	return b.ID, nil
}

func (r *fakeBankRepository) Update(_ context.Context, bank *models.Bank) error {
	if _, ok := r.banks[bank.ID]; !ok {
		return ErrNotFound
	}
	for _, existing := range r.banks {
		if existing.ID == bank.ID {
			continue
		}
		if existing.Name == bank.Name {
			return fmt.Errorf("%w: bank name already exists", ErrConflict)
		}
		if bank.Bik != nil && existing.Bik != nil && *existing.Bik == *bank.Bik {
			return fmt.Errorf("%w: bank bik already exists", ErrConflict)
		}
	}
	b := *bank
	r.banks[b.ID] = &b
	return nil
}

func (r *fakeBankRepository) List(_ context.Context) ([]models.Bank, error) {
	out := make([]models.Bank, 0, len(r.banks))
	for _, b := range r.banks {
		out = append(out, *b)
	}
	return out, nil
}

func (r *fakeBankRepository) GetByID(_ context.Context, id int) (*models.Bank, error) {
	b, ok := r.banks[id]
	if !ok {
		return nil, ErrNotFound
	}
	cp := *b
	return &cp, nil
}

func (r *fakeBankRepository) Delete(_ context.Context, id int) error {
	if _, ok := r.banks[id]; !ok {
		return fmt.Errorf("%w: bank %d", ErrNotFound, id)
	}
	delete(r.banks, id)
	return nil
}

func (r *fakeBankRepository) FindByName(_ context.Context, canonicalName string) (*models.Bank, error) {
	for _, b := range r.banks {
		if b.Name == canonicalName {
			cp := *b
			return &cp, nil
		}
	}
	return nil, ErrNotFound
}

func newTestBankService(repo *fakeBankRepository) *BankService {
	return NewBankService(repo)
}

func strPtr(s string) *string { return &s }

func TestBankService_Create_ValidWithoutBik(t *testing.T) {
	svc := newTestBankService(newFakeBankRepository())

	id, err := svc.Create(context.Background(), "Сбербанк", nil)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if id == 0 {
		t.Fatalf("expected non-zero id")
	}
}

func TestBankService_Create_ValidWithDigitsBik(t *testing.T) {
	svc := newTestBankService(newFakeBankRepository())

	id, err := svc.Create(context.Background(), "Сбербанк", strPtr("044525225"))
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if id == 0 {
		t.Fatalf("expected non-zero id")
	}
}

func TestBankService_Create_EmptyName(t *testing.T) {
	svc := newTestBankService(newFakeBankRepository())

	if _, err := svc.Create(context.Background(), "   ", nil); !errors.Is(err, ErrValidation) {
		t.Fatalf("expected ErrValidation, got %v", err)
	}
}

func TestBankService_Create_NonDigitBik(t *testing.T) {
	svc := newTestBankService(newFakeBankRepository())

	if _, err := svc.Create(context.Background(), "Сбербанк", strPtr("04452-225")); !errors.Is(err, ErrValidation) {
		t.Fatalf("expected ErrValidation, got %v", err)
	}
}

func TestBankService_Create_DuplicateName(t *testing.T) {
	repo := newFakeBankRepository()
	svc := newTestBankService(repo)

	if _, err := svc.Create(context.Background(), "Сбербанк", nil); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if _, err := svc.Create(context.Background(), "Сбербанк", nil); !errors.Is(err, ErrConflict) {
		t.Fatalf("expected ErrConflict, got %v", err)
	}
}

func TestBankService_Create_DuplicateBik(t *testing.T) {
	repo := newFakeBankRepository()
	svc := newTestBankService(repo)

	if _, err := svc.Create(context.Background(), "Сбербанк", strPtr("044525225")); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if _, err := svc.Create(context.Background(), "ВТБ", strPtr("044525225")); !errors.Is(err, ErrConflict) {
		t.Fatalf("expected ErrConflict, got %v", err)
	}
}

func TestBankService_Create_MultipleBanksWithoutBikDoNotConflict(t *testing.T) {
	repo := newFakeBankRepository()
	svc := newTestBankService(repo)

	if _, err := svc.Create(context.Background(), "Сбербанк", nil); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if _, err := svc.Create(context.Background(), "ВТБ", nil); err != nil {
		t.Fatalf("unexpected error creating second bank without bik: %v", err)
	}
}

func TestBankService_Update_NonDigitBik(t *testing.T) {
	repo := newFakeBankRepository()
	svc := newTestBankService(repo)

	id, err := svc.Create(context.Background(), "Сбербанк", nil)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if err := svc.Update(context.Background(), id, "Сбербанк", strPtr("abc")); !errors.Is(err, ErrValidation) {
		t.Fatalf("expected ErrValidation, got %v", err)
	}
}
