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

func TestTitleCase_AllCaps(t *testing.T) {
	if got := TitleCase("ЛОГВИНЕНКО"); got != "Логвиненко" {
		t.Fatalf("TitleCase(all caps) = %q, want %q", got, "Логвиненко")
	}
}

func TestTitleCase_FullName(t *testing.T) {
	if got := TitleCase("ЛОГВИНЕНКО АРТЕМ АЛЕКСАНДРОВИЧ"); got != "Логвиненко Артем Александрович" {
		t.Fatalf("TitleCase(full name) = %q, want %q", got, "Логвиненко Артем Александрович")
	}
}

func TestTitleCase_HyphenatedSurname(t *testing.T) {
	if got := TitleCase("ПЕТРОВ-ВОДКИН"); got != "Петров-Водкин" {
		t.Fatalf("TitleCase(hyphenated) = %q, want %q", got, "Петров-Водкин")
	}
}

func TestTitleCase_AlreadyProperCase(t *testing.T) {
	if got := TitleCase("Иванов Иван"); got != "Иванов Иван" {
		t.Fatalf("TitleCase(already proper) = %q, want unchanged %q", got, "Иванов Иван")
	}
}

func TestTitleCase_MixedCaseNormalized(t *testing.T) {
	if got := TitleCase("иВАНов"); got != "Иванов" {
		t.Fatalf("TitleCase(mixed case) = %q, want %q", got, "Иванов")
	}
}

func TestTitleCase_CollapsesExtraWhitespace(t *testing.T) {
	if got := TitleCase("  ЛОГВИНЕНКО   АРТЕМ  "); got != "Логвиненко Артем" {
		t.Fatalf("TitleCase(extra whitespace) = %q, want %q", got, "Логвиненко Артем")
	}
}

func TestTitleCase_Empty(t *testing.T) {
	if got := TitleCase("   "); got != "" {
		t.Fatalf("TitleCase(blank) = %q, want empty", got)
	}
}
