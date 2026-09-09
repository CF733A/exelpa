package tui

import (
	"context"
	"fmt"

	"exelpa-v2/internal/application"
	"exelpa-v2/internal/models"
)

func newBanksTab(svc *application.BankService) *entityTab {
	t := newEntityTab("Banks", []field{
		{key: "name", label: "Name", required: true, kind: fieldText},
		{key: "bik", label: "BIK", kind: fieldText},
	})

	t.fetch = func(ctx context.Context) ([]record, error) {
		banks, err := svc.List(ctx)
		if err != nil {
			return nil, err
		}
		records := make([]record, len(banks))
		for i, b := range banks {
			records[i] = bankRecord(b)
		}
		return records, nil
	}

	t.create = func(ctx context.Context, values map[string]string) (int, error) {
		var bik *string
		if v := values["bik"]; v != "" {
			bik = &v
		}
		return svc.Create(ctx, values["name"], bik)
	}

	t.update = func(ctx context.Context, id int, values map[string]string) error {
		var bik *string
		if v := values["bik"]; v != "" {
			bik = &v
		}
		return svc.Update(ctx, id, values["name"], bik)
	}

	t.remove = func(ctx context.Context, id int) error {
		return svc.Delete(ctx, id)
	}

	return t
}

func bankRecord(b models.Bank) record {
	bik := ""
	if b.Bik != nil {
		bik = *b.Bik
	}
	return record{
		id:     b.ID,
		title:  fmt.Sprintf("#%d %s", b.ID, b.Name),
		detail: fmt.Sprintf("ID: %d\nName: %s\nBIK: %s", b.ID, b.Name, bik),
		values: map[string]string{"name": b.Name, "bik": bik},
	}
}
