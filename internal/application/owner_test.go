package application

import (
	"context"
	"errors"
	"testing"

	"exelpa-v2/internal/models"
)

func TestIsOwnerDataValid(t *testing.T) {
	cases := []struct {
		name                         string
		firstName, lastName, company string
		want                         bool
	}{
		{"only full name", "Ivan", "Ivanov", "", true},
		{"only company", "", "", "ООО Ромашка", true},
		{"both", "Ivan", "Ivanov", "ООО Ромашка", false},
		{"neither", "", "", "", false},
		{"blank after trim", "  ", "  ", "  ", false},
		{"only first name", "Ivan", "", "", false},
		{"only last name", "", "Ivanov", "", false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := IsOwnerDataValid(tc.firstName, tc.lastName, tc.company); got != tc.want {
				t.Errorf("IsOwnerDataValid(%q, %q, %q) = %v, want %v", tc.firstName, tc.lastName, tc.company, got, tc.want)
			}
		})
	}
}

// фейковый репозиторий владельцев для тестов сервиса
type fakeOwnerRepository struct {
	owners map[int]*models.Owner
	nextID int
}

func newFakeOwnerRepository() *fakeOwnerRepository {
	return &fakeOwnerRepository{owners: make(map[int]*models.Owner)}
}

func (r *fakeOwnerRepository) Create(_ context.Context, owner *models.Owner) (int, error) {
	if owner.CompanyName != nil {
		for _, existing := range r.owners {
			if existing.CompanyName != nil && *existing.CompanyName == *owner.CompanyName {
				return 0, ErrConflict
			}
		}
	}
	r.nextID++
	o := *owner
	o.ID = r.nextID
	r.owners[o.ID] = &o
	return o.ID, nil
}

func (r *fakeOwnerRepository) Update(_ context.Context, owner *models.Owner) error {
	if _, ok := r.owners[owner.ID]; !ok {
		return ErrNotFound
	}
	if owner.CompanyName != nil {
		for _, existing := range r.owners {
			if existing.ID != owner.ID && existing.CompanyName != nil && *existing.CompanyName == *owner.CompanyName {
				return ErrConflict
			}
		}
	}
	o := *owner
	r.owners[o.ID] = &o
	return nil
}

func (r *fakeOwnerRepository) List(_ context.Context) ([]models.Owner, error) {
	out := make([]models.Owner, 0, len(r.owners))
	for _, o := range r.owners {
		out = append(out, *o)
	}
	return out, nil
}

func (r *fakeOwnerRepository) GetByID(_ context.Context, id int) (*models.Owner, error) {
	o, ok := r.owners[id]
	if !ok {
		return nil, ErrNotFound
	}
	cp := *o
	return &cp, nil
}

func (r *fakeOwnerRepository) Delete(_ context.Context, id int) error {
	delete(r.owners, id)
	return nil
}

func (r *fakeOwnerRepository) ListByClientGroup(_ context.Context, clientGroupID int) ([]models.Owner, error) {
	var out []models.Owner
	for _, o := range r.owners {
		if o.ClientGroupID == clientGroupID {
			out = append(out, *o)
		}
	}
	return out, nil
}

func (r *fakeOwnerRepository) ListWithGroup(_ context.Context, clientGroupID *int) ([]OwnerWithGroup, error) {
	var out []OwnerWithGroup
	for _, o := range r.owners {
		if clientGroupID != nil && o.ClientGroupID != *clientGroupID {
			continue
		}
		out = append(out, OwnerWithGroup{Owner: *o})
	}
	return out, nil
}

func (r *fakeOwnerRepository) FindByNameAndCompany(_ context.Context, firstName, lastName, middleName, companyName string) (*models.Owner, error) {
	for _, o := range r.owners {
		mn := ""
		if o.MiddleName != nil {
			mn = *o.MiddleName
		}
		cn := ""
		if o.CompanyName != nil {
			cn = *o.CompanyName
		}
		if o.FirstName == firstName && o.LastName == lastName && mn == middleName && cn == companyName {
			cp := *o
			return &cp, nil
		}
	}
	return nil, ErrNotFound
}

func ptr(s string) *string { return &s }
func intPtr(i int) *int    { return &i }

// заводит фейковый репозиторий групп с одной группой и возвращает её id
func newFakeClientGroupRepositoryWithOne() (*fakeClientGroupRepository, int) {
	repo := newFakeClientGroupRepository()
	id, _ := repo.Create(context.Background(), &models.ClientGroup{Name: "Group"})
	return repo, id
}

func TestOwnerService_Create(t *testing.T) {
	t.Run("company only, no name", func(t *testing.T) {
		groups, groupID := newFakeClientGroupRepositoryWithOne()
		repo := newFakeOwnerRepository()
		svc := NewOwnerService(repo, groups)
		id, err := svc.Create(context.Background(), "", "", nil, ptr("ООО Ромашка"), groupID)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if id == 0 {
			t.Fatalf("expected non-zero id")
		}
		owner, err := repo.GetByID(context.Background(), id)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if owner.IsIndividual {
			t.Fatalf("expected IsIndividual=false for a company")
		}
	})

	t.Run("name only, no company", func(t *testing.T) {
		groups, groupID := newFakeClientGroupRepositoryWithOne()
		repo := newFakeOwnerRepository()
		svc := NewOwnerService(repo, groups)
		id, err := svc.Create(context.Background(), "Ivan", "Ivanov", nil, nil, groupID)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if id == 0 {
			t.Fatalf("expected non-zero id")
		}
		owner, err := repo.GetByID(context.Background(), id)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if !owner.IsIndividual {
			t.Fatalf("expected IsIndividual=true for a person")
		}
	})

	t.Run("neither name nor company rejected", func(t *testing.T) {
		groups, groupID := newFakeClientGroupRepositoryWithOne()
		svc := NewOwnerService(newFakeOwnerRepository(), groups)
		_, err := svc.Create(context.Background(), "", "", nil, nil, groupID)
		if !errors.Is(err, ErrValidation) {
			t.Fatalf("expected ErrValidation, got %v", err)
		}
	})

	t.Run("both name and company rejected", func(t *testing.T) {
		groups, groupID := newFakeClientGroupRepositoryWithOne()
		svc := NewOwnerService(newFakeOwnerRepository(), groups)
		_, err := svc.Create(context.Background(), "Ivan", "Ivanov", nil, ptr("ООО Ромашка"), groupID)
		if !errors.Is(err, ErrValidation) {
			t.Fatalf("expected ErrValidation, got %v", err)
		}
	})

	t.Run("duplicate company name rejected", func(t *testing.T) {
		groups, groupID := newFakeClientGroupRepositoryWithOne()
		repo := newFakeOwnerRepository()
		svc := NewOwnerService(repo, groups)
		if _, err := svc.Create(context.Background(), "", "", nil, ptr("ООО Ромашка"), groupID); err != nil {
			t.Fatalf("setup: unexpected error: %v", err)
		}
		_, err := svc.Create(context.Background(), "", "", nil, ptr("ООО Ромашка"), groupID)
		if !errors.Is(err, ErrConflict) {
			t.Fatalf("expected ErrConflict, got %v", err)
		}
	})

	t.Run("missing client group rejected", func(t *testing.T) {
		groups, _ := newFakeClientGroupRepositoryWithOne()
		svc := NewOwnerService(newFakeOwnerRepository(), groups)
		_, err := svc.Create(context.Background(), "Ivan", "Ivanov", nil, nil, 0)
		if !errors.Is(err, ErrValidation) {
			t.Fatalf("expected ErrValidation, got %v", err)
		}
	})

	t.Run("unknown client group rejected", func(t *testing.T) {
		groups, groupID := newFakeClientGroupRepositoryWithOne()
		svc := NewOwnerService(newFakeOwnerRepository(), groups)
		_, err := svc.Create(context.Background(), "Ivan", "Ivanov", nil, nil, groupID+999)
		if !errors.Is(err, ErrValidation) {
			t.Fatalf("expected ErrValidation, got %v", err)
		}
	})
}

func TestOwnerService_Update(t *testing.T) {
	t.Run("clearing name on owner without company is rejected", func(t *testing.T) {
		groups, groupID := newFakeClientGroupRepositoryWithOne()
		repo := newFakeOwnerRepository()
		svc := NewOwnerService(repo, groups)
		id, err := svc.Create(context.Background(), "Ivan", "Ivanov", nil, nil, groupID)
		if err != nil {
			t.Fatalf("setup: unexpected error: %v", err)
		}

		err = svc.Update(context.Background(), id, ptr(""), ptr(""), nil, nil, nil)
		if !errors.Is(err, ErrValidation) {
			t.Fatalf("expected ErrValidation, got %v", err)
		}
	})

	t.Run("switching from company to name is accepted", func(t *testing.T) {
		groups, groupID := newFakeClientGroupRepositoryWithOne()
		repo := newFakeOwnerRepository()
		svc := NewOwnerService(repo, groups)
		id, err := svc.Create(context.Background(), "", "", nil, ptr("ООО Ромашка"), groupID)
		if err != nil {
			t.Fatalf("setup: unexpected error: %v", err)
		}

		if err := svc.Update(context.Background(), id, ptr("Ivan"), ptr("Ivanov"), nil, ptr(""), nil); err != nil {
			t.Fatalf("unexpected error: %v", err)
		}

		owner, err := repo.GetByID(context.Background(), id)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if owner.CompanyName != nil {
			t.Fatalf("expected company name to be cleared, got %v", *owner.CompanyName)
		}
		if !owner.IsIndividual {
			t.Fatalf("expected owner to be individual after switching to name")
		}
	})

	t.Run("setting both name and company is rejected", func(t *testing.T) {
		groups, groupID := newFakeClientGroupRepositoryWithOne()
		repo := newFakeOwnerRepository()
		svc := NewOwnerService(repo, groups)
		id, err := svc.Create(context.Background(), "Ivan", "Ivanov", nil, nil, groupID)
		if err != nil {
			t.Fatalf("setup: unexpected error: %v", err)
		}

		err = svc.Update(context.Background(), id, nil, nil, nil, ptr("ООО Ромашка"), nil)
		if !errors.Is(err, ErrValidation) {
			t.Fatalf("expected ErrValidation, got %v", err)
		}
	})

	t.Run("changing client group updates owner", func(t *testing.T) {
		groups, groupID := newFakeClientGroupRepositoryWithOne()
		otherGroupID, err := groups.Create(context.Background(), &models.ClientGroup{Name: "Other"})
		if err != nil {
			t.Fatalf("setup: unexpected error: %v", err)
		}
		repo := newFakeOwnerRepository()
		svc := NewOwnerService(repo, groups)
		id, err := svc.Create(context.Background(), "Ivan", "Ivanov", nil, nil, groupID)
		if err != nil {
			t.Fatalf("setup: unexpected error: %v", err)
		}

		if err := svc.Update(context.Background(), id, nil, nil, nil, nil, intPtr(otherGroupID)); err != nil {
			t.Fatalf("unexpected error: %v", err)
		}

		owner, err := repo.GetByID(context.Background(), id)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if owner.ClientGroupID != otherGroupID {
			t.Fatalf("expected client group %d, got %d", otherGroupID, owner.ClientGroupID)
		}
	})

	t.Run("updating to unknown client group is rejected", func(t *testing.T) {
		groups, groupID := newFakeClientGroupRepositoryWithOne()
		repo := newFakeOwnerRepository()
		svc := NewOwnerService(repo, groups)
		id, err := svc.Create(context.Background(), "Ivan", "Ivanov", nil, nil, groupID)
		if err != nil {
			t.Fatalf("setup: unexpected error: %v", err)
		}

		err = svc.Update(context.Background(), id, nil, nil, nil, nil, intPtr(groupID+999))
		if !errors.Is(err, ErrValidation) {
			t.Fatalf("expected ErrValidation, got %v", err)
		}
	})
}
