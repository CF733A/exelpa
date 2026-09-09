package application

import (
	"context"
	"fmt"
	"strings"

	"exelpa-v2/internal/models"
)

// сервис групп компаний
type ClientGroupService struct {
	repo ClientGroupRepository
	tx   ClientGroupTxRunner
}

func NewClientGroupService(repo ClientGroupRepository, tx ClientGroupTxRunner) *ClientGroupService {
	return &ClientGroupService{repo: repo, tx: tx}
}

// зависимости каскадного удаления группы
type ClientGroupDeleteDeps struct {
	Groups ClientGroupRepository
	Owners OwnerRepository
}

// раннер транзакции удаления группы
type ClientGroupTxRunner interface {
	WithinTx(ctx context.Context, fn func(*ClientGroupDeleteDeps) error) error
}

func (s *ClientGroupService) Create(ctx context.Context, name string) (int, error) {
	name = strings.TrimSpace(name)
	if name == "" {
		return 0, fmt.Errorf("%w: name is required", ErrValidation)
	}
	return s.repo.Create(ctx, &models.ClientGroup{Name: name})
}

func (s *ClientGroupService) Update(ctx context.Context, id int, name string) error {
	name = strings.TrimSpace(name)
	if name == "" {
		return fmt.Errorf("%w: name is required", ErrValidation)
	}
	if _, err := s.repo.GetByID(ctx, id); err != nil {
		return err
	}
	return s.repo.Update(ctx, &models.ClientGroup{ID: id, Name: name})
}

func (s *ClientGroupService) List(ctx context.Context) ([]models.ClientGroup, error) {
	return s.repo.List(ctx)
}

func (s *ClientGroupService) GetByID(ctx context.Context, id int) (*models.ClientGroup, error) {
	return s.repo.GetByID(ctx, id)
}

// каскадное удаление: сначала владельцы группы (и их счета/операции через
// уже существующий ON DELETE CASCADE), затем сама группа — одной транзакцией
func (s *ClientGroupService) Delete(ctx context.Context, id int) error {
	return s.tx.WithinTx(ctx, func(deps *ClientGroupDeleteDeps) error {
		owners, err := deps.Owners.ListByClientGroup(ctx, id)
		if err != nil {
			return err
		}
		for _, o := range owners {
			if err := deps.Owners.Delete(ctx, o.ID); err != nil {
				return err
			}
		}
		return deps.Groups.Delete(ctx, id)
	})
}
