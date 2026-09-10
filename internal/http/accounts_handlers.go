package http

import (
	"encoding/json"
	"net/http"
	"strconv"

	"github.com/go-chi/chi/v5"

	"exelpa-v2/internal/application"
	"exelpa-v2/internal/run"
)

// тело запроса создания счёта
type accountCreateRequest struct {
	OwnerID   int    `json:"owner_id"`
	BankID    int    `json:"bank_id"`
	Number    string `json:"number"`
	IsTransit *bool  `json:"is_transit"`
}

// тело запроса изменения счёта (owner_id и is_transit неизменяемы)
type accountUpdateRequest struct {
	Number string `json:"number"`
	BankID int    `json:"bank_id"`
}

// элемент ответа списка счетов
type accountListItemResponse struct {
	ID               int    `json:"id"`
	Number           string `json:"number"`
	OwnerID          int    `json:"owner_id"`
	OwnerDisplayName string `json:"owner_display_name"`
	BankID           int    `json:"bank_id"`
	BankName         string `json:"bank_name"`
	IsTransit        bool   `json:"is_transit"`
}

func newAccountListItemResponse(item application.AccountListItem) accountListItemResponse {
	return accountListItemResponse{
		ID:               item.Account.ID,
		Number:           item.Account.Number,
		OwnerID:          item.Account.OwnerID,
		OwnerDisplayName: item.OwnerName,
		BankID:           item.Account.BankID,
		BankName:         item.BankName,
		IsTransit:        item.Account.IsTransit,
	}
}

// ответ списка счетов с пагинацией
type accountListResponse struct {
	Items    []accountListItemResponse `json:"items"`
	Page     int                       `json:"page"`
	PageSize int                       `json:"page_size"`
	Total    int                       `json:"total"`
}

// ответ создания/изменения счёта
type accountResponse struct {
	ID        int    `json:"id"`
	Number    string `json:"number"`
	OwnerID   int    `json:"owner_id"`
	BankID    int    `json:"bank_id"`
	IsTransit bool   `json:"is_transit"`
}

func handleAccountsList(app *run.App) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		q := r.URL.Query()

		var ownerID *int
		if raw := q.Get("owner_id"); raw != "" {
			id, err := strconv.Atoi(raw)
			if err != nil {
				writeJSONError(w, http.StatusBadRequest, "invalid owner_id")
				return
			}
			ownerID = &id
		}

		var bankID *int
		if raw := q.Get("bank_id"); raw != "" {
			id, err := strconv.Atoi(raw)
			if err != nil {
				writeJSONError(w, http.StatusBadRequest, "invalid bank_id")
				return
			}
			bankID = &id
		}

		page := 0
		if raw := q.Get("page"); raw != "" {
			p, err := strconv.Atoi(raw)
			if err != nil {
				writeJSONError(w, http.StatusBadRequest, "invalid page")
				return
			}
			page = p
		}

		pageSize := 0
		if raw := q.Get("page_size"); raw != "" {
			ps, err := strconv.Atoi(raw)
			if err != nil {
				writeJSONError(w, http.StatusBadRequest, "invalid page_size")
				return
			}
			pageSize = ps
		}

		result, err := app.Accounts.ListPage(r.Context(), application.AccountListFilter{
			OwnerID:  ownerID,
			BankID:   bankID,
			Page:     page,
			PageSize: pageSize,
		})
		if err != nil {
			writeServiceError(w, err)
			return
		}

		items := make([]accountListItemResponse, len(result.Items))
		for i, item := range result.Items {
			items[i] = newAccountListItemResponse(item)
		}
		writeJSON(w, http.StatusOK, accountListResponse{
			Items:    items,
			Page:     result.Page,
			PageSize: result.PageSize,
			Total:    result.Total,
		})
	}
}

func handleAccountsCreate(app *run.App) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var req accountCreateRequest
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			writeJSONError(w, http.StatusBadRequest, "invalid request body")
			return
		}

		isTransit := false
		if req.IsTransit != nil {
			isTransit = *req.IsTransit
		}

		id, err := app.Accounts.Create(r.Context(), req.Number, req.OwnerID, req.BankID, isTransit)
		if err != nil {
			writeServiceError(w, err)
			return
		}
		writeJSON(w, http.StatusCreated, accountResponse{
			ID:        id,
			Number:    req.Number,
			OwnerID:   req.OwnerID,
			BankID:    req.BankID,
			IsTransit: isTransit,
		})
	}
}

func handleAccountsUpdate(app *run.App) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		id, err := strconv.Atoi(chi.URLParam(r, "id"))
		if err != nil {
			writeJSONError(w, http.StatusBadRequest, "invalid account id")
			return
		}

		var req accountUpdateRequest
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			writeJSONError(w, http.StatusBadRequest, "invalid request body")
			return
		}

		bankID := req.BankID
		if err := app.Accounts.Update(r.Context(), id, &req.Number, nil, &bankID, nil); err != nil {
			writeServiceError(w, err)
			return
		}

		account, err := app.Accounts.FindByNumber(r.Context(), req.Number)
		if err != nil {
			writeServiceError(w, err)
			return
		}
		writeJSON(w, http.StatusOK, accountResponse{
			ID:        account.ID,
			Number:    account.Number,
			OwnerID:   account.OwnerID,
			BankID:    account.BankID,
			IsTransit: account.IsTransit,
		})
	}
}

func handleAccountsDelete(app *run.App) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		id, err := strconv.Atoi(chi.URLParam(r, "id"))
		if err != nil {
			writeJSONError(w, http.StatusBadRequest, "invalid account id")
			return
		}

		if err := app.Accounts.Delete(r.Context(), id); err != nil {
			writeServiceError(w, err)
			return
		}
		w.WriteHeader(http.StatusNoContent)
	}
}
