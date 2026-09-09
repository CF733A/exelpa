package tui

import (
	"context"
	"fmt"
	"strconv"

	"exelpa-v2/internal/application"
)

func newAccountsTab(svc *application.AccountService, ownerSvc *application.OwnerService, bankSvc *application.BankService) *entityTab {
	t := newEntityTab("Accounts", []field{
		{key: "number", label: "Number", required: true, kind: fieldText},
		{key: "owner_id", label: "Owner", required: true, kind: fieldPicker, picker: ownerPickerOptions(ownerSvc)},
		{key: "bank_id", label: "Bank", required: true, kind: fieldPicker, picker: bankPickerOptions(bankSvc)},
		{key: "transit", label: "Transit", kind: fieldBool},
	})

	t.fetch = func(ctx context.Context) ([]record, error) {
		items, err := svc.List(ctx)
		if err != nil {
			return nil, err
		}
		records := make([]record, len(items))
		for i, it := range items {
			records[i] = accountRecord(it)
		}
		return records, nil
	}

	t.create = func(ctx context.Context, values map[string]string) (int, error) {
		ownerID, err := parseIntField(values, "owner_id")
		if err != nil {
			return 0, err
		}
		bankID, err := parseIntField(values, "bank_id")
		if err != nil {
			return 0, err
		}
		return svc.Create(ctx, values["number"], ownerID, bankID, values["transit"] == "true")
	}

	t.update = func(ctx context.Context, id int, values map[string]string) error {
		ownerID, err := parseIntField(values, "owner_id")
		if err != nil {
			return err
		}
		bankID, err := parseIntField(values, "bank_id")
		if err != nil {
			return err
		}
		number := values["number"]
		transit := values["transit"] == "true"
		return svc.Update(ctx, id, &number, &ownerID, &bankID, &transit)
	}

	t.remove = func(ctx context.Context, id int) error {
		return svc.Delete(ctx, id)
	}

	return t
}

// варианты владельцев
func ownerPickerOptions(svc *application.OwnerService) func(ctx context.Context) ([]pickerOption, error) {
	return func(ctx context.Context) ([]pickerOption, error) {
		owners, err := svc.List(ctx)
		if err != nil {
			return nil, err
		}
		opts := make([]pickerOption, len(owners))
		for i, o := range owners {
			opts[i] = pickerOption{id: o.ID, title: fmt.Sprintf("#%d %s", o.ID, ownerDisplayName(o))}
		}
		return opts, nil
	}
}

// варианты банков
func bankPickerOptions(svc *application.BankService) func(ctx context.Context) ([]pickerOption, error) {
	return func(ctx context.Context) ([]pickerOption, error) {
		banks, err := svc.List(ctx)
		if err != nil {
			return nil, err
		}
		opts := make([]pickerOption, len(banks))
		for i, b := range banks {
			opts[i] = pickerOption{id: b.ID, title: fmt.Sprintf("#%d %s", b.ID, b.Name)}
		}
		return opts, nil
	}
}

func accountRecord(it application.AccountListItem) record {
	a := it.Account
	return record{
		id:    a.ID,
		title: fmt.Sprintf("#%d %s", a.ID, a.Number),
		desc:  fmt.Sprintf("%s / %s", it.OwnerName, it.BankName),
		detail: fmt.Sprintf(
			"ID: %d\nNumber: %s\nOwner: %s (id %d)\nBank: %s (id %d)\nTransit: %t",
			a.ID, a.Number, it.OwnerName, a.OwnerID, it.BankName, a.BankID, a.IsTransit,
		),
		values: map[string]string{
			"number":         a.Number,
			"owner_id":       strconv.Itoa(a.OwnerID),
			"owner_id_label": it.OwnerName,
			"bank_id":        strconv.Itoa(a.BankID),
			"bank_id_label":  it.BankName,
			"transit":        strconv.FormatBool(a.IsTransit),
		},
	}
}
