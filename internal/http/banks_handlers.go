package http

import (
	"encoding/json"
	"net/http"
	"strconv"

	"github.com/go-chi/chi/v5"

	"exelpa-v2/internal/models"
	"exelpa-v2/internal/run"
)

// тело запроса создания/изменения банка
type bankRequest struct {
	Name string  `json:"name"`
	Bik  *string `json:"bik"`
}

func handleBanksList(app *run.App) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		banks, err := app.Banks.List(r.Context())
		if err != nil {
			writeServiceError(w, err)
			return
		}
		writeJSON(w, http.StatusOK, banks)
	}
}

func handleBanksCreate(app *run.App) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var req bankRequest
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			writeJSONError(w, http.StatusBadRequest, "invalid request body")
			return
		}

		id, err := app.Banks.Create(r.Context(), req.Name, req.Bik)
		if err != nil {
			writeServiceError(w, err)
			return
		}
		writeJSON(w, http.StatusCreated, models.Bank{ID: id, Name: req.Name, Bik: req.Bik})
	}
}

func handleBanksUpdate(app *run.App) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		id, err := strconv.Atoi(chi.URLParam(r, "id"))
		if err != nil {
			writeJSONError(w, http.StatusBadRequest, "invalid bank id")
			return
		}

		var req bankRequest
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			writeJSONError(w, http.StatusBadRequest, "invalid request body")
			return
		}

		if err := app.Banks.Update(r.Context(), id, req.Name, req.Bik); err != nil {
			writeServiceError(w, err)
			return
		}
		writeJSON(w, http.StatusOK, models.Bank{ID: id, Name: req.Name, Bik: req.Bik})
	}
}

func handleBanksDelete(app *run.App) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		id, err := strconv.Atoi(chi.URLParam(r, "id"))
		if err != nil {
			writeJSONError(w, http.StatusBadRequest, "invalid bank id")
			return
		}

		if err := app.Banks.Delete(r.Context(), id); err != nil {
			writeServiceError(w, err)
			return
		}
		w.WriteHeader(http.StatusNoContent)
	}
}
