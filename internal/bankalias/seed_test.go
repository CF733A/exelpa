package bankalias

import (
	"context"
	"testing"

	"exelpa-v2/internal/application"
	"exelpa-v2/internal/models"
)

// фейковый BankUsecase для проверки идемпотентности сидирования
type fakeBankUsecase struct {
	byName map[string]int
	nextID int
}

func newFakeBankUsecase() *fakeBankUsecase {
	return &fakeBankUsecase{byName: make(map[string]int)}
}

func (f *fakeBankUsecase) FindByName(_ context.Context, canonicalName string) (*models.Bank, error) {
	if id, ok := f.byName[canonicalName]; ok {
		return &models.Bank{ID: id, Name: canonicalName}, nil
	}
	return nil, application.ErrNotFound
}

func (f *fakeBankUsecase) Create(_ context.Context, name string, _ *string) (int, error) {
	f.nextID++
	f.byName[name] = f.nextID
	return f.nextID, nil
}

func TestSeed_CreatesAllCanonicalBanksOnce(t *testing.T) {
	banks := newFakeBankUsecase()

	if err := Seed(context.Background(), banks); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(banks.byName) != len(CanonicalNames()) {
		t.Fatalf("expected %d banks seeded, got %d", len(CanonicalNames()), len(banks.byName))
	}

	// повторный запуск не создаёт дублей
	if err := Seed(context.Background(), banks); err != nil {
		t.Fatalf("unexpected error on re-seed: %v", err)
	}
	if len(banks.byName) != len(CanonicalNames()) {
		t.Fatalf("expected no duplicate banks after re-seed, got %d", len(banks.byName))
	}
}

func TestSeed_ReusesPreexistingBank(t *testing.T) {
	banks := newFakeBankUsecase()
	banks.byName["Сбербанк"] = 42

	if err := Seed(context.Background(), banks); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if banks.byName["Сбербанк"] != 42 {
		t.Fatalf("expected pre-existing bank id to be preserved, got %d", banks.byName["Сбербанк"])
	}
}
