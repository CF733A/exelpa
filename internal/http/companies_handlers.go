package http

import (
	"context"
	"encoding/json"
	"net/http"
	"strconv"

	"github.com/go-chi/chi/v5"

	"exelpa-v2/internal/models"
	"exelpa-v2/internal/run"
)

// тело запроса создания/изменения компании
type companyRequest struct {
	GroupID     int    `json:"group_id"`
	CompanyName string `json:"company_name"`
	LastName    string `json:"last_name"`
	FirstName   string `json:"first_name"`
	MiddleName  string `json:"middle_name"`
}

// ответ API для компании/ИП
type companyResponse struct {
	ID           int     `json:"id"`
	GroupID      int     `json:"group_id"`
	GroupName    string  `json:"group_name"`
	IsIndividual bool    `json:"is_individual"`
	CompanyName  *string `json:"company_name"`
	LastName     *string `json:"last_name"`
	FirstName    *string `json:"first_name"`
	MiddleName   *string `json:"middle_name"`
}

func newCompanyResponse(o models.Owner, groupName string) companyResponse {
	return companyResponse{
		ID:           o.ID,
		GroupID:      o.ClientGroupID,
		GroupName:    groupName,
		IsIndividual: o.IsIndividual,
		CompanyName:  o.CompanyName,
		LastName:     nullIfEmpty(o.LastName),
		FirstName:    nullIfEmpty(o.FirstName),
		MiddleName:   o.MiddleName,
	}
}

func nullIfEmpty(s string) *string {
	if s == "" {
		return nil
	}
	return &s
}

func handleCompaniesList(app *run.App) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var groupID *int
		if raw := r.URL.Query().Get("group_id"); raw != "" {
			id, err := strconv.Atoi(raw)
			if err != nil {
				writeJSONError(w, http.StatusBadRequest, "invalid group_id")
				return
			}
			groupID = &id
		}

		items, err := app.Owners.ListWithGroup(r.Context(), groupID)
		if err != nil {
			writeServiceError(w, err)
			return
		}

		resp := make([]companyResponse, len(items))
		for i, item := range items {
			resp[i] = newCompanyResponse(item.Owner, item.GroupName)
		}
		writeJSON(w, http.StatusOK, resp)
	}
}

func handleCompaniesCreate(app *run.App) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var req companyRequest
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			writeJSONError(w, http.StatusBadRequest, "invalid request body")
			return
		}

		id, err := app.Owners.Create(r.Context(), req.FirstName, req.LastName, &req.MiddleName, &req.CompanyName, req.GroupID)
		if err != nil {
			writeServiceError(w, err)
			return
		}

		owner, group, err := companyWithGroup(r.Context(), app, id)
		if err != nil {
			writeServiceError(w, err)
			return
		}
		writeJSON(w, http.StatusCreated, newCompanyResponse(*owner, group))
	}
}

func handleCompaniesUpdate(app *run.App) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		id, err := strconv.Atoi(chi.URLParam(r, "id"))
		if err != nil {
			writeJSONError(w, http.StatusBadRequest, "invalid company id")
			return
		}

		var req companyRequest
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			writeJSONError(w, http.StatusBadRequest, "invalid request body")
			return
		}

		if err := app.Owners.Update(r.Context(), id, &req.FirstName, &req.LastName, &req.MiddleName, &req.CompanyName, &req.GroupID); err != nil {
			writeServiceError(w, err)
			return
		}

		owner, group, err := companyWithGroup(r.Context(), app, id)
		if err != nil {
			writeServiceError(w, err)
			return
		}
		writeJSON(w, http.StatusOK, newCompanyResponse(*owner, group))
	}
}

func handleCompaniesDelete(app *run.App) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		id, err := strconv.Atoi(chi.URLParam(r, "id"))
		if err != nil {
			writeJSONError(w, http.StatusBadRequest, "invalid company id")
			return
		}

		if err := app.Owners.Delete(r.Context(), id); err != nil {
			writeServiceError(w, err)
			return
		}
		w.WriteHeader(http.StatusNoContent)
	}
}

// companyWithGroup перечитывает владельца и подтягивает название его группы для ответа
func companyWithGroup(ctx context.Context, app *run.App, id int) (*models.Owner, string, error) {
	owner, err := app.Owners.GetByID(ctx, id)
	if err != nil {
		return nil, "", err
	}
	group, err := app.ClientGroups.GetByID(ctx, owner.ClientGroupID)
	if err != nil {
		return nil, "", err
	}
	return owner, group.Name, nil
}
