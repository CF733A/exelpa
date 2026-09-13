package auth

import (
	"strings"
	"testing"
	"time"
)

func TestNewTokenParseToken_RoundTrip(t *testing.T) {
	secret := []byte("test-secret")
	token, exp := NewToken(42, secret, time.Hour)

	userID, err := ParseToken(token, secret)
	if err != nil {
		t.Fatalf("ParseToken() error = %v", err)
	}
	if userID != 42 {
		t.Fatalf("userID = %d, want 42", userID)
	}
	if exp.Before(time.Now()) {
		t.Fatalf("exp = %v, want in the future", exp)
	}
}

func TestParseToken_Expired(t *testing.T) {
	secret := []byte("test-secret")
	token, _ := NewToken(1, secret, -time.Hour)

	if _, err := ParseToken(token, secret); err != ErrTokenExpired {
		t.Fatalf("ParseToken() error = %v, want %v", err, ErrTokenExpired)
	}
}

func TestParseToken_WrongSecret(t *testing.T) {
	token, _ := NewToken(1, []byte("secret-a"), time.Hour)

	if _, err := ParseToken(token, []byte("secret-b")); err != ErrInvalidToken {
		t.Fatalf("ParseToken() error = %v, want %v", err, ErrInvalidToken)
	}
}

func TestParseToken_TamperedPayload(t *testing.T) {
	secret := []byte("test-secret")
	token, _ := NewToken(1, secret, time.Hour)

	tampered, _ := NewToken(999, secret, time.Hour)
	// подмена payload чужим значением при сохранении исходной подписи
	parts := strings.Split(token, ".")
	tamperedParts := strings.Split(tampered, ".")
	forged := parts[0] + "." + tamperedParts[1] + "." + parts[2]

	if _, err := ParseToken(forged, secret); err != ErrInvalidToken {
		t.Fatalf("ParseToken() error = %v, want %v", err, ErrInvalidToken)
	}
}

func TestParseToken_Malformed(t *testing.T) {
	if _, err := ParseToken("not-a-token", []byte("secret")); err != ErrInvalidToken {
		t.Fatalf("ParseToken() error = %v, want %v", err, ErrInvalidToken)
	}
}
