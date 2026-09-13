// пакет middleware содержит HTTP-middleware веб-интерфейса
package middleware

import (
	"context"
	"errors"
	"net/http"
	"time"

	"exelpa-v2/internal/auth"
)

// CookieName — имя cookie, хранящей токен сессии
const CookieName = "token"

type contextKey int

const userIDContextKey contextKey = iota

// UserIDFromContext возвращает user_id, положенный RequireSession в контекст запроса
func UserIDFromContext(ctx context.Context) (int, bool) {
	userID, ok := ctx.Value(userIDContextKey).(int)
	return userID, ok
}

// RequireSession проверяет токен сессии из cookie и продлевает его при успехе
func RequireSession(secret []byte, ttl time.Duration) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			cookie, err := r.Cookie(CookieName)
			if err != nil {
				writeUnauthorized(w)
				return
			}

			userID, err := auth.ParseToken(cookie.Value, secret)
			if err != nil {
				if errors.Is(err, auth.ErrTokenExpired) || errors.Is(err, auth.ErrInvalidToken) {
					writeUnauthorized(w)
					return
				}
				writeUnauthorized(w)
				return
			}

			token, exp := auth.NewToken(userID, secret, ttl)
			setSessionCookie(w, token, exp)

			ctx := context.WithValue(r.Context(), userIDContextKey, userID)
			next.ServeHTTP(w, r.WithContext(ctx))
		})
	}
}

// SetSessionCookie выставляет cookie с новым токеном сессии (используется при логине)
func SetSessionCookie(w http.ResponseWriter, token string, exp time.Time) {
	setSessionCookie(w, token, exp)
}

// ClearSessionCookie инвалидирует cookie сессии на стороне клиента (используется при logout)
func ClearSessionCookie(w http.ResponseWriter) {
	http.SetCookie(w, &http.Cookie{
		Name:     CookieName,
		Value:    "",
		Path:     "/",
		Expires:  time.Unix(0, 0),
		MaxAge:   -1,
		HttpOnly: true,
		Secure:   true,
		SameSite: http.SameSiteStrictMode,
	})
}

func setSessionCookie(w http.ResponseWriter, token string, exp time.Time) {
	http.SetCookie(w, &http.Cookie{
		Name:     CookieName,
		Value:    token,
		Path:     "/",
		Expires:  exp,
		HttpOnly: true,
		Secure:   true,
		SameSite: http.SameSiteStrictMode,
	})
}

func writeUnauthorized(w http.ResponseWriter) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusUnauthorized)
	_, _ = w.Write([]byte(`{"error":"unauthorized"}`))
}
