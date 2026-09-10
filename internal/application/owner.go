package application

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"exelpa-v2/internal/models"
	"exelpa-v2/internal/ownername"
)

// сервис владельцев
type OwnerService struct {
	repo   OwnerRepository
	groups ClientGroupRepository
}

func NewOwnerService(repo OwnerRepository, groups ClientGroupRepository) *OwnerService {
	return &OwnerService{repo: repo, groups: groups}
}

// взаимоисключающее правило валидности владельца: заполнены либо
// фамилия и имя, либо название компании, но не оба и не ни одного
func IsOwnerDataValid(firstName, lastName, companyName string) bool {
	hasName := strings.TrimSpace(firstName) != "" && strings.TrimSpace(lastName) != ""
	hasCompany := strings.TrimSpace(companyName) != ""
	return hasName != hasCompany
}

func (s *OwnerService) Create(ctx context.Context, firstName, lastName string, middleName, companyName *string, clientGroupID int) (int, error) {
	firstName = strings.TrimSpace(firstName)
	lastName = strings.TrimSpace(lastName)
	company := ""
	if companyName != nil {
		company = strings.TrimSpace(*companyName)
	}
	if !IsOwnerDataValid(firstName, lastName, company) {
		return 0, fmt.Errorf("%w: either first and last name, or company name, must be provided, not both", ErrValidation)
	}
	if err := s.ensureClientGroupExists(ctx, clientGroupID); err != nil {
		return 0, err
	}

	owner := &models.Owner{
		FirstName:     ownername.TitleCase(firstName),
		LastName:      ownername.TitleCase(lastName),
		MiddleName:    normalizeOptionalTitleCase(middleName),
		CompanyName:   normalizeOptional(companyName),
		ClientGroupID: clientGroupID,
		IsIndividual:  firstName != "" && lastName != "",
	}
	return s.repo.Create(ctx, owner)
}

// обновление
func (s *OwnerService) Update(ctx context.Context, id int, firstName, lastName, middleName, companyName *string, clientGroupID *int) error {
	current, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return err
	}

	if firstName != nil {
		current.FirstName = ownername.TitleCase(*firstName)
	}
	if lastName != nil {
		current.LastName = ownername.TitleCase(*lastName)
	}
	if middleName != nil {
		current.MiddleName = normalizeOptionalTitleCase(middleName)
	}
	if companyName != nil {
		current.CompanyName = normalizeOptional(companyName)
	}
	if clientGroupID != nil {
		if err := s.ensureClientGroupExists(ctx, *clientGroupID); err != nil {
			return err
		}
		current.ClientGroupID = *clientGroupID
	}

	company := ""
	if current.CompanyName != nil {
		company = *current.CompanyName
	}
	if !IsOwnerDataValid(current.FirstName, current.LastName, company) {
		return fmt.Errorf("%w: either first and last name, or company name, must be provided, not both", ErrValidation)
	}
	current.IsIndividual = current.FirstName != "" && current.LastName != ""

	return s.repo.Update(ctx, current)
}

func (s *OwnerService) ensureClientGroupExists(ctx context.Context, clientGroupID int) error {
	if clientGroupID == 0 {
		return fmt.Errorf("%w: client group is required", ErrValidation)
	}
	if _, err := s.groups.GetByID(ctx, clientGroupID); err != nil {
		if errors.Is(err, ErrNotFound) {
			return fmt.Errorf("%w: client group %d not found", ErrValidation, clientGroupID)
		}
		return err
	}
	return nil
}

func (s *OwnerService) List(ctx context.Context) ([]models.Owner, error) {
	return s.repo.List(ctx)
}

func (s *OwnerService) GetByID(ctx context.Context, id int) (*models.Owner, error) {
	return s.repo.GetByID(ctx, id)
}

// список владельцев с названием группы, опционально отфильтрованный по группе
func (s *OwnerService) ListWithGroup(ctx context.Context, clientGroupID *int) ([]OwnerWithGroup, error) {
	return s.repo.ListWithGroup(ctx, clientGroupID)
}

// поиск по имени и компании
func (s *OwnerService) FindByNameAndCompany(ctx context.Context, firstName, lastName, middleName, companyName string) (*models.Owner, error) {
	return s.repo.FindByNameAndCompany(ctx, firstName, lastName, middleName, companyName)
}

// удаление
func (s *OwnerService) Delete(ctx context.Context, id int) error {
	return s.repo.Delete(ctx, id)
}

func normalizeOptional(s *string) *string {
	if s == nil {
		return nil
	}
	trimmed := strings.TrimSpace(*s)
	if trimmed == "" {
		return nil
	}
	return &trimmed
}

// normalizeOptionalTitleCase - как normalizeOptional, но дополнительно
// приводит значение к обычному регистру (см. ownername.TitleCase) -
// используется для отчества, часто приходящего из импорта сплошным капсом
func normalizeOptionalTitleCase(s *string) *string {
	if s == nil {
		return nil
	}
	titled := ownername.TitleCase(*s)
	if titled == "" {
		return nil
	}
	return &titled
}
