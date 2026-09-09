package tui

import (
	"context"
	"fmt"
	"strconv"
	"strings"

	"exelpa-v2/internal/application"
	"exelpa-v2/internal/models"
)

func newOwnersTab(svc *application.OwnerService, groupSvc *application.ClientGroupService) *entityTab {
	t := newEntityTab("Owners", []field{
		{key: "first_name", label: "First name", kind: fieldText},
		{key: "last_name", label: "Last name", kind: fieldText},
		{key: "middle_name", label: "Middle name", kind: fieldText},
		{key: "company_name", label: "Company name", kind: fieldText},
		{
			key: "client_group_id", label: "Client group", required: true, kind: fieldPicker,
			picker:      groupPickerOptions(groupSvc),
			createLabel: "+ Create new group",
			create:      groupCreateOption(groupSvc),
		},
	})

	t.fetch = func(ctx context.Context) ([]record, error) {
		owners, err := svc.List(ctx)
		if err != nil {
			return nil, err
		}
		groups, err := groupSvc.List(ctx)
		if err != nil {
			return nil, err
		}
		groupNames := make(map[int]string, len(groups))
		for _, g := range groups {
			groupNames[g.ID] = g.Name
		}

		records := make([]record, len(owners))
		for i, o := range owners {
			records[i] = ownerRecord(o, groupNames[o.ClientGroupID])
		}
		return records, nil
	}

	t.create = func(ctx context.Context, values map[string]string) (int, error) {
		var middleName, companyName *string
		if v := values["middle_name"]; v != "" {
			middleName = &v
		}
		if v := values["company_name"]; v != "" {
			companyName = &v
		}
		clientGroupID, err := parseIntField(values, "client_group_id")
		if err != nil {
			return 0, err
		}
		return svc.Create(ctx, values["first_name"], values["last_name"], middleName, companyName, clientGroupID)
	}

	t.update = func(ctx context.Context, id int, values map[string]string) error {
		firstName, lastName := values["first_name"], values["last_name"]
		middleName := values["middle_name"]
		companyName := values["company_name"]
		clientGroupID, err := parseIntField(values, "client_group_id")
		if err != nil {
			return err
		}
		return svc.Update(ctx, id, &firstName, &lastName, &middleName, &companyName, &clientGroupID)
	}

	t.remove = func(ctx context.Context, id int) error {
		return svc.Delete(ctx, id)
	}

	return t
}

// заголовок владельца в списке: ФИО, либо название компании, если ФИО не заполнено
func ownerDisplayName(o models.Owner) string {
	name := strings.TrimSpace(fmt.Sprintf("%s %s", o.LastName, o.FirstName))
	if name != "" {
		return name
	}
	if o.CompanyName != nil {
		return strings.TrimSpace(*o.CompanyName)
	}
	return ""
}

func ownerRecord(o models.Owner, groupName string) record {
	middleName := ""
	if o.MiddleName != nil {
		middleName = *o.MiddleName
	}
	companyName := ""
	if o.CompanyName != nil {
		companyName = *o.CompanyName
	}
	return record{
		id:    o.ID,
		title: fmt.Sprintf("#%d %s", o.ID, ownerDisplayName(o)),
		desc:  middleName,
		detail: fmt.Sprintf(
			"ID: %d\nFirst name: %s\nLast name: %s\nMiddle name: %s\nCompany name: %s\nClient group: %s (id %d)",
			o.ID, o.FirstName, o.LastName, middleName, companyName, groupName, o.ClientGroupID,
		),
		values: map[string]string{
			"first_name":            o.FirstName,
			"last_name":             o.LastName,
			"middle_name":           middleName,
			"company_name":          companyName,
			"client_group_id":       strconv.Itoa(o.ClientGroupID),
			"client_group_id_label": fmt.Sprintf("#%d %s", o.ClientGroupID, groupName),
		},
	}
}
