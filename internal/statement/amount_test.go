package statement

import "testing"

func TestParseAmount(t *testing.T) {
	cases := []struct {
		in   string
		want int64
	}{
		{"292 021,54", 29202154},
		{"292 021,54", 29202154},
		{"0", 0},
		{"139920", 13992000},
		{"10001", 1000100},
		{"55.4", 5540},
		{"5.4", 540},
		{"-100,50", -10050},
		{"2590921.6800000002", 259092168},
	}
	for _, c := range cases {
		got, err := ParseAmount(c.in)
		if err != nil {
			t.Fatalf("ParseAmount(%q) unexpected error: %v", c.in, err)
		}
		if got != c.want {
			t.Errorf("ParseAmount(%q) = %d, want %d", c.in, got, c.want)
		}
	}
}

func TestParseAmount_Invalid(t *testing.T) {
	for _, in := range []string{"", "abc", "12,3x", "  "} {
		if _, err := ParseAmount(in); err == nil {
			t.Errorf("ParseAmount(%q) expected error, got nil", in)
		}
	}
}
