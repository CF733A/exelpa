package middleware

import (
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"exelpa-v2/internal/auth"
)

func TestRequireSession_NoCookie(t *testing.T) {
	called := false
	handler := RequireSession([]byte("secret"), time.Hour)(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		called = true
	}))

	req := httptest.NewRequest(http.MethodGet, "/api/anything", nil)
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)

	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusUnauthorized)
	}
	if called {
		t.Fatalf("next handler was called, want not called")
	}
}

func TestRequireSession_ExpiredToken(t *testing.T) {
	secret := []byte("secret")
	token, _ := auth.NewToken(1, secret, -time.Hour)

	called := false
	handler := RequireSession(secret, time.Hour)(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		called = true
	}))

	req := httptest.NewRequest(http.MethodGet, "/api/anything", nil)
	req.AddCookie(&http.Cookie{Name: CookieName, Value: token})
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)

	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusUnauthorized)
	}
	if called {
		t.Fatalf("next handler was called, want not called")
	}
}

func TestRequireSession_ValidToken(t *testing.T) {
	secret := []byte("secret")
	token, exp := auth.NewToken(7, secret, time.Hour)

	var gotUserID int
	var gotOK bool
	handler := RequireSession(secret, 5*time.Hour)(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotUserID, gotOK = UserIDFromContext(r.Context())
		w.WriteHeader(http.StatusOK)
	}))

	req := httptest.NewRequest(http.MethodGet, "/api/anything", nil)
	req.AddCookie(&http.Cookie{Name: CookieName, Value: token})
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusOK)
	}
	if !gotOK || gotUserID != 7 {
		t.Fatalf("UserIDFromContext() = (%d, %v), want (7, true)", gotUserID, gotOK)
	}

	res := rec.Result()
	cookies := res.Cookies()
	if len(cookies) != 1 {
		t.Fatalf("got %d cookies, want 1", len(cookies))
	}
	renewed := cookies[0]
	if renewed.Name != CookieName {
		t.Fatalf("cookie name = %q, want %q", renewed.Name, CookieName)
	}
	if !renewed.Expires.After(exp) {
		t.Fatalf("renewed cookie expires %v, want after original %v", renewed.Expires, exp)
	}
}
