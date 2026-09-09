package application

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"exelpa-v2/internal/models"
)

// сервис счетов
type AccountService struct {
	accounts AccountRepository
	owners   OwnerRepository
	banks    BankRepository
}

func NewAccountService(accounts AccountRepository, owners OwnerRepository, banks BankRepository) *AccountService {
	return &AccountService{accounts: accounts, owners: owners, banks: banks}
}

func (s *AccountService) Create(ctx context.Context, number string, ownerID, bankID int, isTransit bool) (int, error) {
	number = strings.TrimSpace(number)
	if number == "" {
		return 0, fmt.Errorf("%w: number is required", ErrValidation)
	}
	if _, err := s.owners.GetByID(ctx, ownerID); err != nil {
		return 0, err
	}
	if _, err := s.banks.GetByID(ctx, bankID); err != nil {
		return 0, err
	}
	if err := s.ensureNumberFree(ctx, number, 0); err != nil {
		return 0, err
	}

	account := &models.Account{
		Number:    number,
		OwnerID:   ownerID,
		BankID:    bankID,
		IsTransit: isTransit,
	}
	return s.accounts.Create(ctx, account)
}

// обновление
func (s *AccountService) Update(ctx context.Context, id int, number *string, ownerID, bankID *int, isTransit *bool) error {
	if number != nil {
		trimmed := strings.TrimSpace(*number)
		if trimmed == "" {
			return fmt.Errorf("%w: number cannot be empty", ErrValidation)
		}
		*number = trimmed
		if err := s.ensureNumberFree(ctx, trimmed, id); err != nil {
			return err
		}
	}
	if ownerID != nil {
		if _, err := s.owners.GetByID(ctx, *ownerID); err != nil {
			return err
		}
	}
	if bankID != nil {
		if _, err := s.banks.GetByID(ctx, *bankID); err != nil {
			return err
		}
	}

	return s.accounts.Update(ctx, AccountUpdate{
		ID:        id,
		Number:    number,
		OwnerID:   ownerID,
		BankID:    bankID,
		IsTransit: isTransit,
	})
}

func (s *AccountService) List(ctx context.Context) ([]AccountListItem, error) {
	return s.accounts.List(ctx)
}

func (s *AccountService) Delete(ctx context.Context, id int) error {
	return s.accounts.Delete(ctx, id)
}

// поиск по номеру
func (s *AccountService) FindByNumber(ctx context.Context, number string) (*models.Account, error) {
	return s.accounts.GetByNumber(ctx, number)
}

func (s *AccountService) ensureNumberFree(ctx context.Context, number string, excludeID int) error {
	existing, err := s.accounts.GetByNumber(ctx, number)
	if err != nil {
		if errors.Is(err, ErrNotFound) {
			return nil
		}
		return err
	}
	if existing.ID != excludeID {
		return fmt.Errorf("%w: account number %q already exists", ErrConflict, number)
	}
	return nil
}
