package http

import (
	"bytes"
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"exelpa-v2/internal/application"
	"exelpa-v2/internal/auth"
	"exelpa-v2/internal/run"
)

const testJWTSecret = "test-secret"

type fakeUserFinder struct {
	username     string
	id           int
	passwordHash string
}

func (f *fakeUserFinder) FindByUsername(_ context.Context, username string) (int, string, error) {
	if username != f.username {
		return 0, "", application.ErrNotFound
	}
	return f.id, f.passwordHash, nil
}

func newAuthTestApp(t *testing.T) *run.App {
	t.Helper()
	hash, err := auth.HashPassword("aleksey")
	if err != nil {
		t.Fatalf("HashPassword() error = %v", err)
	}
	return &run.App{
		Users:     &fakeUserFinder{username: "aleksey", id: 1, passwordHash: hash},
		JWTSecret: testJWTSecret,
	}
}

func TestHandleAuthLogin_Success(t *testing.T) {
	app := newAuthTestApp(t)
	handler := handleAuthLogin(app)

	req := httptest.NewRequest(http.MethodPost, "/api/auth/login", bytes.NewBufferString(`{"username":"aleksey","password":"aleksey"}`))
	rec := httptest.NewRecorder()
	handler(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d, body=%s", rec.Code, http.StatusOK, rec.Body.String())
	}
	cookies := rec.Result().Cookies()
	if len(cookies) != 1 || cookies[0].Value == "" {
		t.Fatalf("expected a session cookie to be set, got %+v", cookies)
	}
	if _, err := auth.ParseToken(cookies[0].Value, []byte(testJWTSecret)); err != nil {
		t.Fatalf("ParseToken() error = %v", err)
	}
}

func TestHandleAuthLogin_WrongPassword(t *testing.T) {
	app := newAuthTestApp(t)
	handler := handleAuthLogin(app)

	req := httptest.NewRequest(http.MethodPost, "/api/auth/login", bytes.NewBufferString(`{"username":"aleksey","password":"wrong"}`))
	rec := httptest.NewRecorder()
	handler(rec, req)

	assertUnauthorizedLoginError(t, rec)
}

func TestHandleAuthLogin_UnknownUser(t *testing.T) {
	app := newAuthTestApp(t)
	handler := handleAuthLogin(app)

	req := httptest.NewRequest(http.MethodPost, "/api/auth/login", bytes.NewBufferString(`{"username":"nobody","password":"aleksey"}`))
	rec := httptest.NewRecorder()
	handler(rec, req)

	assertUnauthorizedLoginError(t, rec)
}

func assertUnauthorizedLoginError(t *testing.T, rec *httptest.ResponseRecorder) {
	t.Helper()
	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("status = %d, want %d, body=%s", rec.Code, http.StatusUnauthorized, rec.Body.String())
	}
	resp := decodeJSON[map[string]string](t, rec.Body)
	if resp["error"] != "Неверный логин или пароль." {
		t.Fatalf("error = %q, want %q", resp["error"], "Неверный логин или пароль.")
	}
	if len(rec.Result().Cookies()) != 0 {
		t.Fatalf("expected no cookie on failed login, got %+v", rec.Result().Cookies())
	}
}

func TestHandleAuthLogout_ClearsCookie(t *testing.T) {
	app := newAuthTestApp(t)
	handler := handleAuthLogout(app)

	req := httptest.NewRequest(http.MethodPost, "/api/auth/logout", nil)
	rec := httptest.NewRecorder()
	handler(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusOK)
	}
	cookies := rec.Result().Cookies()
	if len(cookies) != 1 {
		t.Fatalf("expected exactly one cookie, got %+v", cookies)
	}
	if !cookies[0].Expires.Before(time.Now()) {
		t.Fatalf("cookie expires %v, want in the past", cookies[0].Expires)
	}
}

func TestHandleAuthMe_ReturnsOK(t *testing.T) {
	app := newAuthTestApp(t)
	handler := handleAuthMe(app)

	req := httptest.NewRequest(http.MethodGet, "/api/auth/me", nil)
	rec := httptest.NewRecorder()
	handler(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusOK)
	}
}
