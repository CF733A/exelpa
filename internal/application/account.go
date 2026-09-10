package application

import (
	"context"
	"errors"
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

// sentinelError позволяет вернуть ошибку с точным, независимым от контекста
// вызова текстом (Error()), сохраняя совместимость с errors.Is по sentinel-у
// (ErrNotFound/ErrValidation/ErrConflict) для HTTP-слоя (см. writeServiceError)
type sentinelError struct {
	sentinel error
	message  string
}

func (e *sentinelError) Error() string { return e.message }
func (e *sentinelError) Unwrap() error { return e.sentinel }

// точные сообщения ошибок счетов, зафиксированные в API-контракте
// (см. openspec capability account-management)
var (
	errOwnerNotFound   = &sentinelError{sentinel: ErrNotFound, message: "владелец не найден"}
	errBankNotFound    = &sentinelError{sentinel: ErrNotFound, message: "банк не найден"}
	errAccountNotFound = &sentinelError{sentinel: ErrNotFound, message: "счёт не найден"}
	errNumberNotDigits = &sentinelError{sentinel: ErrValidation, message: "номер счёта должен содержать только цифры"}
	errNumberNotUnique = &sentinelError{sentinel: ErrConflict, message: "счёт с таким номером уже существует"}
)

// validateAccountNumber обрезает пробелы и проверяет, что номер непустой и
// состоит только из цифр
func validateAccountNumber(number string) (string, error) {
	trimmed := strings.TrimSpace(number)
	if trimmed == "" {
		return "", errNumberNotDigits
	}
	for _, r := range trimmed {
		if r < '0' || r > '9' {
			return "", errNumberNotDigits
		}
	}
	return trimmed, nil
}

func (s *AccountService) Create(ctx context.Context, number string, ownerID, bankID int, isTransit bool) (int, error) {
	number, err := validateAccountNumber(number)
	if err != nil {
		return 0, err
	}
	if _, err := s.owners.GetByID(ctx, ownerID); err != nil {
		if errors.Is(err, ErrNotFound) {
			return 0, errOwnerNotFound
		}
		return 0, err
	}
	if _, err := s.banks.GetByID(ctx, bankID); err != nil {
		if errors.Is(err, ErrNotFound) {
			return 0, errBankNotFound
		}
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
		trimmed, err := validateAccountNumber(*number)
		if err != nil {
			return err
		}
		*number = trimmed
		if err := s.ensureNumberFree(ctx, trimmed, id); err != nil {
			return err
		}
	}
	if ownerID != nil {
		if _, err := s.owners.GetByID(ctx, *ownerID); err != nil {
			if errors.Is(err, ErrNotFound) {
				return errOwnerNotFound
			}
			return err
		}
	}
	if bankID != nil {
		if _, err := s.banks.GetByID(ctx, *bankID); err != nil {
			if errors.Is(err, ErrNotFound) {
				return errBankNotFound
			}
			return err
		}
	}

	if err := s.accounts.Update(ctx, AccountUpdate{
		ID:        id,
		Number:    number,
		OwnerID:   ownerID,
		BankID:    bankID,
		IsTransit: isTransit,
	}); err != nil {
		if errors.Is(err, ErrNotFound) {
			return errAccountNotFound
		}
		return err
	}
	return nil
}

func (s *AccountService) List(ctx context.Context) ([]AccountListItem, error) {
	return s.accounts.List(ctx)
}

const defaultAccountPageSize = 20

// фильтр + пагинация для просмотра счетов
type AccountListFilter struct {
	OwnerID  *int
	BankID   *int
	Page     int
	PageSize int
}

// страница списка счетов
type AccountPage struct {
	Items    []AccountListItem
	Page     int
	PageSize int
	Total    int
}

// ListPage возвращает страницу счетов с фильтрами по владельцу/банку
// (комбинируются через "И"); page < 1 -> 1, pageSize < 1 -> 20 (по умолчанию)
func (s *AccountService) ListPage(ctx context.Context, filter AccountListFilter) (AccountPage, error) {
	page := filter.Page
	if page < 1 {
		page = 1
	}
	pageSize := filter.PageSize
	if pageSize < 1 {
		pageSize = defaultAccountPageSize
	}

	items, total, err := s.accounts.ListPage(ctx, AccountFilter{OwnerID: filter.OwnerID, BankID: filter.BankID}, pageSize, (page-1)*pageSize)
	if err != nil {
		return AccountPage{}, err
	}
	return AccountPage{Items: items, Page: page, PageSize: pageSize, Total: total}, nil
}

func (s *AccountService) Delete(ctx context.Context, id int) error {
	if err := s.accounts.Delete(ctx, id); err != nil {
		if errors.Is(err, ErrNotFound) {
			return errAccountNotFound
		}
		return err
	}
	return nil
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
		return errNumberNotUnique
	}
	return nil
}
