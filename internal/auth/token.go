// пакет auth реализует подпись/проверку JWT (HS256) и хэширование паролей
package auth

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"
)

var (
	// ErrInvalidToken — токен не прошёл проверку подписи/формата
	ErrInvalidToken = errors.New("invalid token")
	// ErrTokenExpired — срок действия токена истёк
	ErrTokenExpired = errors.New("token expired")
)

var jwtHeader = base64.RawURLEncoding.EncodeToString([]byte(`{"alg":"HS256","typ":"JWT"}`))

type claims struct {
	Sub int   `json:"sub"`
	Exp int64 `json:"exp"`
}

// NewToken подписывает новый токен для userID с истечением через ttl от текущего момента
func NewToken(userID int, secret []byte, ttl time.Duration) (string, time.Time) {
	exp := time.Now().Add(ttl)

	payload, err := json.Marshal(claims{Sub: userID, Exp: exp.Unix()})
	if err != nil {
		panic(fmt.Sprintf("auth: marshal claims: %v", err))
	}
	encodedPayload := base64.RawURLEncoding.EncodeToString(payload)

	signingInput := jwtHeader + "." + encodedPayload
	signature := sign(signingInput, secret)

	return signingInput + "." + signature, exp
}

// ParseToken проверяет подпись и срок действия токена, возвращает userID
func ParseToken(token string, secret []byte) (int, error) {
	parts := strings.Split(token, ".")
	if len(parts) != 3 {
		return 0, ErrInvalidToken
	}

	signingInput := parts[0] + "." + parts[1]
	expectedSignature := sign(signingInput, secret)
	if !hmac.Equal([]byte(expectedSignature), []byte(parts[2])) {
		return 0, ErrInvalidToken
	}

	payload, err := base64.RawURLEncoding.DecodeString(parts[1])
	if err != nil {
		return 0, ErrInvalidToken
	}

	var c claims
	if err := json.Unmarshal(payload, &c); err != nil {
		return 0, ErrInvalidToken
	}

	if time.Now().After(time.Unix(c.Exp, 0)) {
		return 0, ErrTokenExpired
	}

	return c.Sub, nil
}

func sign(signingInput string, secret []byte) string {
	mac := hmac.New(sha256.New, secret)
	mac.Write([]byte(signingInput))
	return base64.RawURLEncoding.EncodeToString(mac.Sum(nil))
}
