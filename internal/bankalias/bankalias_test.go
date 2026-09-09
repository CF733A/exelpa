package bankalias

import "testing"

func TestNormalize(t *testing.T) {
	cases := []struct {
		raw  string
		want string
	}{
		{"Тинькофф", "Т-Банк"},
		{"TINKOFF", "Т-Банк"},
		{"  сбер  ", "Сбербанк"},
		{"Ёбер", "Ёбер"}, // не алиас — возвращается как есть (после trim)
		{"Неизвестный Банк", "Неизвестный Банк"},
	}
	for _, tc := range cases {
		if got := Normalize(tc.raw); got != tc.want {
			t.Errorf("Normalize(%q) = %q, want %q", tc.raw, got, tc.want)
		}
	}
}

func TestCanonicalNames_NoDuplicates(t *testing.T) {
	names := CanonicalNames()
	seen := make(map[string]bool, len(names))
	for _, n := range names {
		if seen[n] {
			t.Fatalf("duplicate canonical name: %q", n)
		}
		seen[n] = true
	}
	if len(names) == 0 {
		t.Fatal("expected at least one canonical name")
	}
}
