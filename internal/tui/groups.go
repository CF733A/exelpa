package tui

import (
	"context"
	"fmt"

	"exelpa-v2/internal/application"
	"exelpa-v2/internal/models"
)

func newGroupsTab(svc *application.ClientGroupService) *entityTab {
	t := newEntityTab("Groups", []field{
		{key: "name", label: "Name", required: true, kind: fieldText},
	})

	t.fetch = func(ctx context.Context) ([]record, error) {
		groups, err := svc.List(ctx)
		if err != nil {
			return nil, err
		}
		records := make([]record, len(groups))
		for i, g := range groups {
			records[i] = groupRecord(g)
		}
		return records, nil
	}

	t.create = func(ctx context.Context, values map[string]string) (int, error) {
		return svc.Create(ctx, values["name"])
	}

	t.update = func(ctx context.Context, id int, values map[string]string) error {
		return svc.Update(ctx, id, values["name"])
	}

	t.remove = func(ctx context.Context, id int) error {
		return svc.Delete(ctx, id)
	}

	return t
}

func groupRecord(g models.ClientGroup) record {
	return record{
		id:     g.ID,
		title:  fmt.Sprintf("#%d %s", g.ID, g.Name),
		detail: fmt.Sprintf("ID: %d\nName: %s", g.ID, g.Name),
		values: map[string]string{"name": g.Name},
	}
}

// варианты групп компаний для picker-поля
func groupPickerOptions(svc *application.ClientGroupService) func(ctx context.Context) ([]pickerOption, error) {
	return func(ctx context.Context) ([]pickerOption, error) {
		groups, err := svc.List(ctx)
		if err != nil {
			return nil, err
		}
		opts := make([]pickerOption, len(groups))
		for i, g := range groups {
			opts[i] = pickerOption{id: g.ID, title: fmt.Sprintf("#%d %s", g.ID, g.Name)}
		}
		return opts, nil
	}
}

// создание новой группы прямо из picker-поля формы владельца
func groupCreateOption(svc *application.ClientGroupService) quickCreateFunc {
	return func(ctx context.Context, name string) (int, string, error) {
		id, err := svc.Create(ctx, name)
		if err != nil {
			return 0, "", err
		}
		return id, fmt.Sprintf("#%d %s", id, name), nil
	}
}
