package application

import (
	"context"
	"errors"
	"fmt"
	"testing"

	"exelpa-v2/internal/models"
)

// фейковый репозиторий групп компаний для тестов сервиса
type fakeClientGroupRepository struct {
	groups map[int]*models.ClientGroup
	nextID int
}

func newFakeClientGroupRepository() *fakeClientGroupRepository {
	return &fakeClientGroupRepository{groups: make(map[int]*models.ClientGroup)}
}

func (r *fakeClientGroupRepository) Create(_ context.Context, group *models.ClientGroup) (int, error) {
	for _, existing := range r.groups {
		if existing.Name == group.Name {
			return 0, fmt.Errorf("%w: client group name %q already exists", ErrConflict, group.Name)
		}
	}
	r.nextID++
	g := *group
	g.ID = r.nextID
	r.groups[g.ID] = &g
	return g.ID, nil
}

func (r *fakeClientGroupRepository) Update(_ context.Context, group *models.ClientGroup) error {
	if _, ok := r.groups[group.ID]; !ok {
		return ErrNotFound
	}
	for _, existing := range r.groups {
		if existing.ID != group.ID && existing.Name == group.Name {
			return fmt.Errorf("%w: client group name %q already exists", ErrConflict, group.Name)
		}
	}
	g := *group
	r.groups[g.ID] = &g
	return nil
}

func (r *fakeClientGroupRepository) List(_ context.Context) ([]models.ClientGroup, error) {
	out := make([]models.ClientGroup, 0, len(r.groups))
	for _, g := range r.groups {
		out = append(out, *g)
	}
	return out, nil
}

func (r *fakeClientGroupRepository) GetByID(_ context.Context, id int) (*models.ClientGroup, error) {
	g, ok := r.groups[id]
	if !ok {
		return nil, ErrNotFound
	}
	cp := *g
	return &cp, nil
}

func (r *fakeClientGroupRepository) Delete(_ context.Context, id int) error {
	if _, ok := r.groups[id]; !ok {
		return fmt.Errorf("%w: client group %d", ErrNotFound, id)
	}
	delete(r.groups, id)
	return nil
}

// фейковый раннер транзакции удаления группы: выполняет fn напрямую
// над переданными фейковыми репозиториями, без реального отката
type fakeClientGroupTxRunner struct {
	groups *fakeClientGroupRepository
	owners *fakeOwnerRepository
}

func (r *fakeClientGroupTxRunner) WithinTx(ctx context.Context, fn func(*ClientGroupDeleteDeps) error) error {
	return fn(&ClientGroupDeleteDeps{Groups: r.groups, Owners: r.owners})
}

func newTestClientGroupService(groups *fakeClientGroupRepository) *ClientGroupService {
	return NewClientGroupService(groups, &fakeClientGroupTxRunner{groups: groups, owners: newFakeOwnerRepository()})
}

func TestClientGroupService_Create(t *testing.T) {
	t.Run("success", func(t *testing.T) {
		svc := newTestClientGroupService(newFakeClientGroupRepository())
		id, err := svc.Create(context.Background(), "Логвиненко Артем — группа")
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if id == 0 {
			t.Fatalf("expected non-zero id")
		}
	})

	t.Run("empty name rejected", func(t *testing.T) {
		svc := newTestClientGroupService(newFakeClientGroupRepository())
		_, err := svc.Create(context.Background(), "   ")
		if !errors.Is(err, ErrValidation) {
			t.Fatalf("expected ErrValidation, got %v", err)
		}
	})

	t.Run("duplicate name rejected", func(t *testing.T) {
		svc := newTestClientGroupService(newFakeClientGroupRepository())
		if _, err := svc.Create(context.Background(), "Group A"); err != nil {
			t.Fatalf("setup: unexpected error: %v", err)
		}
		if _, err := svc.Create(context.Background(), "Group A"); !errors.Is(err, ErrConflict) {
			t.Fatalf("expected ErrConflict, got %v", err)
		}
	})
}

func TestClientGroupService_Update(t *testing.T) {
	t.Run("duplicate name rejected", func(t *testing.T) {
		repo := newFakeClientGroupRepository()
		svc := newTestClientGroupService(repo)
		if _, err := svc.Create(context.Background(), "Group A"); err != nil {
			t.Fatalf("setup: unexpected error: %v", err)
		}
		idB, err := svc.Create(context.Background(), "Group B")
		if err != nil {
			t.Fatalf("setup: unexpected error: %v", err)
		}
		if err := svc.Update(context.Background(), idB, "Group A"); !errors.Is(err, ErrConflict) {
			t.Fatalf("expected ErrConflict, got %v", err)
		}
	})

	t.Run("not found", func(t *testing.T) {
		svc := newTestClientGroupService(newFakeClientGroupRepository())
		err := svc.Update(context.Background(), 999, "Group A")
		if !errors.Is(err, ErrNotFound) {
			t.Fatalf("expected ErrNotFound, got %v", err)
		}
	})
}

func TestClientGroupService_DeleteCascade(t *testing.T) {
	groups := newFakeClientGroupRepository()
	owners := newFakeOwnerRepository()
	svc := NewClientGroupService(groups, &fakeClientGroupTxRunner{groups: groups, owners: owners})

	groupID, err := svc.Create(context.Background(), "Group A")
	if err != nil {
		t.Fatalf("setup: unexpected error: %v", err)
	}
	ownerID, err := owners.Create(context.Background(), &models.Owner{FirstName: "F", LastName: "L", ClientGroupID: groupID})
	if err != nil {
		t.Fatalf("setup: unexpected error: %v", err)
	}

	if err := svc.Delete(context.Background(), groupID); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if _, err := groups.GetByID(context.Background(), groupID); !errors.Is(err, ErrNotFound) {
		t.Fatalf("expected group to be deleted, got err=%v", err)
	}
	if _, err := owners.GetByID(context.Background(), ownerID); !errors.Is(err, ErrNotFound) {
		t.Fatalf("expected owner to be cascade-deleted, got err=%v", err)
	}
}

func TestClientGroupService_DeleteNotFound(t *testing.T) {
	svc := newTestClientGroupService(newFakeClientGroupRepository())
	err := svc.Delete(context.Background(), 999)
	if !errors.Is(err, ErrNotFound) {
		t.Fatalf("expected ErrNotFound, got %v", err)
	}
}

func TestClientGroupService_ListAndDelete(t *testing.T) {
	repo := newFakeClientGroupRepository()
	svc := newTestClientGroupService(repo)

	id, err := svc.Create(context.Background(), "Group A")
	if err != nil {
		t.Fatalf("setup: unexpected error: %v", err)
	}

	groups, err := svc.List(context.Background())
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(groups) != 1 {
		t.Fatalf("expected 1 group, got %d", len(groups))
	}

	if err := svc.Delete(context.Background(), id); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	groups, err = svc.List(context.Background())
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(groups) != 0 {
		t.Fatalf("expected 0 groups after delete, got %d", len(groups))
	}
}
