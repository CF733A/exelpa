package auth

import "testing"

func TestHashPassword_ComparePassword(t *testing.T) {
	hash, err := HashPassword("aleksey")
	if err != nil {
		t.Fatalf("HashPassword() error = %v", err)
	}
	if hash == "aleksey" {
		t.Fatalf("HashPassword() returned plaintext")
	}

	if err := ComparePassword(hash, "aleksey"); err != nil {
		t.Fatalf("ComparePassword() error = %v, want nil", err)
	}
}

func TestComparePassword_WrongPassword(t *testing.T) {
	hash, err := HashPassword("aleksey")
	if err != nil {
		t.Fatalf("HashPassword() error = %v", err)
	}

	if err := ComparePassword(hash, "wrong"); err == nil {
		t.Fatalf("ComparePassword() error = nil, want error")
	}
}
