package ownername

import "testing"

func TestNormalize_StopWordsDropped(t *testing.T) {
	got := Normalize("Клиент: индивидуальный предприниматель ЛОГВИНЕНКО АРТЕМ АЛЕКСАНДРОВИЧ")
	want := Normalize("Логвиненко Артем Александрович")
	if got != want {
		t.Fatalf("expected normalized forms to match, got %q vs %q", got, want)
	}
}

func TestNormalize_CaseInsensitive(t *testing.T) {
	if Normalize("Иванов Иван") != Normalize("ИВАНОВ иван") {
		t.Fatal("expected case-insensitive comparison")
	}
}

func TestNormalize_WordOrderIndependent(t *testing.T) {
	if Normalize("Иванов Иван") != Normalize("Иван Иванов") {
		t.Fatal("expected word order to not affect normalization")
	}
}

func TestNormalize_WhitespaceVariants(t *testing.T) {
	messy := "Иванов  Иван\n\t"
	if Normalize(messy) != Normalize("Иванов Иван") {
		t.Fatalf("expected \\xa0/\\n/\\t to normalize like a single space, got %q", Normalize(messy))
	}
}

func TestNormalize_OrgFormStopWords(t *testing.T) {
	cases := []string{"ООО Ромашка", "ооо ромашка", "РОМАШКА ООО"}
	want := Normalize("Ромашка")
	for _, c := range cases {
		if got := Normalize(c); got != want {
			t.Fatalf("Normalize(%q) = %q, want %q", c, got, want)
		}
	}
}

func TestMatch_ByName(t *testing.T) {
	candidates := []Candidate{
		{ID: 1, FirstName: "Артем", LastName: "Логвиненко", MiddleName: "Александрович"},
	}
	c, ok := Match("Индивидуальный Предприниматель ЛОГВИНЕНКО АРТЕМ АЛЕКСАНДРОВИЧ", candidates)
	if !ok || c.ID != 1 {
		t.Fatalf("expected match by name, got ok=%v id=%d", ok, c.ID)
	}
}

func TestMatch_ByCompany(t *testing.T) {
	candidates := []Candidate{
		{ID: 2, CompanyName: "Ромашка"},
	}
	c, ok := Match("ООО Ромашка", candidates)
	if !ok || c.ID != 2 {
		t.Fatalf("expected match by company, got ok=%v id=%d", ok, c.ID)
	}
}

func TestMatch_NoMatch(t *testing.T) {
	candidates := []Candidate{
		{ID: 1, FirstName: "Иван", LastName: "Иванов"},
	}
	if _, ok := Match("Петров Петр", candidates); ok {
		t.Fatal("expected no match")
	}
}

func TestMatch_EmptyRawNeverMatches(t *testing.T) {
	candidates := []Candidate{
		{ID: 1, FirstName: "Иван", LastName: "Иванов"},
	}
	if _, ok := Match("   ", candidates); ok {
		t.Fatal("expected empty raw value to never match")
	}
}
