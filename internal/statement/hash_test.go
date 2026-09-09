package statement

import (
	"testing"
	"time"
)

func TestIdentityHash_Deterministic(t *testing.T) {
	d := time.Date(2026, 7, 6, 0, 0, 0, 0, time.UTC)
	a := IdentityHash(1, d, "992732")
	b := IdentityHash(1, d, "992732")
	if a != b {
		t.Fatal("expected identical hash for identical input")
	}
	if len(a) != 64 {
		t.Fatalf("expected hex sha256 (64 chars), got %d", len(a))
	}
}

func TestIdentityHash_NoConcatenationCollision(t *testing.T) {
	d := time.Date(2026, 7, 6, 0, 0, 0, 0, time.UTC)
	a := IdentityHash(1, d, "23")
	b := IdentityHash(12, d, "3")
	if a == b {
		t.Fatal("expected different hashes for accountID=1,doc=23 vs accountID=12,doc=3")
	}
}

func TestIdentityHash_DifferentDateDiffers(t *testing.T) {
	d1 := time.Date(2026, 7, 6, 0, 0, 0, 0, time.UTC)
	d2 := time.Date(2026, 7, 7, 0, 0, 0, 0, time.UTC)
	if IdentityHash(1, d1, "1") == IdentityHash(1, d2, "1") {
		t.Fatal("expected different hashes for different dates")
	}
}
