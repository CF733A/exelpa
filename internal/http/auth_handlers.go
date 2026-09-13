package http

import (
	"encoding/json"
	"net/http"

	"exelpa-v2/internal/auth"
	sessionmw "exelpa-v2/internal/middleware"
	"exelpa-v2/internal/run"
)

// тело запроса входа
type authLoginRequest struct {
	Username string `json:"username"`
	Password string `json:"password"`
}

// POST /api/auth/login — не требует авторизации
func handleAuthLogin(app *run.App) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var req authLoginRequest
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			writeJSONError(w, http.StatusUnauthorized, "Неверный логин или пароль.")
			return
		}

		userID, passwordHash, err := app.Users.FindByUsername(r.Context(), req.Username)
		if err != nil {
			writeJSONError(w, http.StatusUnauthorized, "Неверный логин или пароль.")
			return
		}
		if err := auth.ComparePassword(passwordHash, req.Password); err != nil {
			writeJSONError(w, http.StatusUnauthorized, "Неверный логин или пароль.")
			return
		}

		token, exp := auth.NewToken(userID, []byte(app.JWTSecret), sessionTTL)
		sessionmw.SetSessionCookie(w, token, exp)
		w.WriteHeader(http.StatusOK)
	}
}

// POST /api/auth/logout — под middleware
func handleAuthLogout(app *run.App) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		sessionmw.ClearSessionCookie(w)
		w.WriteHeader(http.StatusOK)
	}
}

// GET /api/auth/me — под middleware; сам факт вызова означает валидную сессию
func handleAuthMe(app *run.App) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	}
}
