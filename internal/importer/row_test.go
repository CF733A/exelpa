package importer

import "testing"

func TestParseRow(t *testing.T) {
	t.Run("both name and company empty is silently skipped", func(t *testing.T) {
		raw := RawRow{Row: 2, FullName: "  ", CompanyName: " ", BankName: "Sber", Accounts: "123"}
		parsed, rowErr := parseRow(raw)
		if rowErr != nil {
			t.Fatalf("unexpected error: %v", rowErr)
		}
		if parsed != nil {
			t.Fatalf("expected nil parsed row, got %+v", parsed)
		}
	})

	t.Run("empty full name with company is a valid legal-entity owner", func(t *testing.T) {
		raw := RawRow{Row: 2, FullName: "", CompanyName: "ООО Ромашка", BankName: "Sber", Accounts: "123"}
		parsed, rowErr := parseRow(raw)
		if rowErr != nil {
			t.Fatalf("unexpected error: %v", rowErr)
		}
		if parsed == nil {
			t.Fatalf("expected parsed row, got nil")
		}
		if parsed.LastName != "" || parsed.FirstName != "" || parsed.MiddleName != "" {
			t.Fatalf("expected empty name fields, got %+v", parsed)
		}
		if parsed.CompanyName != "ООО Ромашка" {
			t.Fatalf("unexpected company name: %q", parsed.CompanyName)
		}
	})

	t.Run("valid full name with empty company is a valid individual owner", func(t *testing.T) {
		raw := RawRow{Row: 2, FullName: "Ivanov Ivan", CompanyName: "", BankName: "Sber", Accounts: "123"}
		parsed, rowErr := parseRow(raw)
		if rowErr != nil {
			t.Fatalf("unexpected error: %v", rowErr)
		}
		if parsed == nil {
			t.Fatalf("expected parsed row, got nil")
		}
		if parsed.LastName != "Ivanov" || parsed.FirstName != "Ivan" {
			t.Fatalf("unexpected name fields: %+v", parsed)
		}
		if parsed.CompanyName != "" {
			t.Fatalf("expected empty company name, got %q", parsed.CompanyName)
		}
	})

	t.Run("malformed full name is an error even with company present", func(t *testing.T) {
		raw := RawRow{Row: 2, FullName: "OnlyOneWord", CompanyName: "ООО Ромашка", BankName: "Sber", Accounts: "123"}
		parsed, rowErr := parseRow(raw)
		if rowErr == nil {
			t.Fatalf("expected error, got parsed row %+v", parsed)
		}
		if rowErr.Column != colFullName {
			t.Fatalf("expected error on column %d, got %d", colFullName, rowErr.Column)
		}
	})

	t.Run("both name and company present with all fields", func(t *testing.T) {
		raw := RawRow{Row: 2, FullName: "Ivanov Ivan Ivanovich", CompanyName: "ООО Ромашка", BankName: "Sber", Accounts: "123"}
		parsed, rowErr := parseRow(raw)
		if rowErr != nil {
			t.Fatalf("unexpected error: %v", rowErr)
		}
		if parsed.LastName != "Ivanov" || parsed.FirstName != "Ivan" || parsed.MiddleName != "Ivanovich" {
			t.Fatalf("unexpected name fields: %+v", parsed)
		}
		if parsed.CompanyName != "ООО Ромашка" {
			t.Fatalf("unexpected company name: %q", parsed.CompanyName)
		}
	})
}
