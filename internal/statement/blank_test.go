package statement

import "testing"

func TestIsBlank(t *testing.T) {
	cases := map[string]bool{
		"":                true,
		"   ":             true,
		"\n\t":            true,
		"null":            true,
		"NULL":            true,
		"N/A":             true,
		"n/a":             true,
		"-":               true,
		"—":               true,
		"0":               false,
		"обычное значение": false,
		" x ":              false,
	}
	for input, want := range cases {
		if got := IsBlank(input); got != want {
			t.Errorf("IsBlank(%q) = %v, want %v", input, got, want)
		}
	}
}
