package application

import (
	"context"
	"fmt"
	"strings"

	"exelpa-v2/internal/models"
)

// сервис банков
type BankService struct {
	repo BankRepository
}

func NewBankService(repo BankRepository) *BankService {
	return &BankService{repo: repo}
}

func (s *BankService) Create(ctx context.Context, name string, bik *string) (int, error) {
	name = strings.TrimSpace(name)
	if name == "" {
		return 0, fmt.Errorf("%w: name is required", ErrValidation)
	}
	normalizedBik, err := normalizeBik(bik)
	if err != nil {
		return 0, err
	}
	return s.repo.Create(ctx, &models.Bank{Name: name, Bik: normalizedBik})
}

func (s *BankService) Update(ctx context.Context, id int, name string, bik *string) error {
	name = strings.TrimSpace(name)
	if name == "" {
		return fmt.Errorf("%w: name is required", ErrValidation)
	}
	normalizedBik, err := normalizeBik(bik)
	if err != nil {
		return err
	}
	if _, err := s.repo.GetByID(ctx, id); err != nil {
		return err
	}
	return s.repo.Update(ctx, &models.Bank{ID: id, Name: name, Bik: normalizedBik})
}

// normalizeBik обрезает пробелы (пусто → nil) и проверяет, что БИК состоит
// только из цифр, без проверки длины/чек-суммы
func normalizeBik(bik *string) (*string, error) {
	normalized := normalizeOptional(bik)
	if normalized != nil {
		for _, r := range *normalized {
			if r < '0' || r > '9' {
				return nil, fmt.Errorf("%w: bik must contain only digits", ErrValidation)
			}
		}
	}
	return normalized, nil
}

func (s *BankService) List(ctx context.Context) ([]models.Bank, error) {
	return s.repo.List(ctx)
}

func (s *BankService) GetByID(ctx context.Context, id int) (*models.Bank, error) {
	return s.repo.GetByID(ctx, id)
}

// поиск по имени
func (s *BankService) FindByName(ctx context.Context, canonicalName string) (*models.Bank, error) {
	return s.repo.FindByName(ctx, canonicalName)
}

// удаление
func (s *BankService) Delete(ctx context.Context, id int) error {
	return s.repo.Delete(ctx, id)
}
