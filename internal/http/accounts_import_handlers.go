package http

import (
	"encoding/json"
	"errors"
	"io"
	"net/http"

	"github.com/go-chi/chi/v5"

	"exelpa-v2/internal/importer"
	"exelpa-v2/internal/run"
)

// максимальный размер загружаемого файла импорта, разбираемый в память
const maxImportUploadSize = 20 << 20 // 20 MiB

// пауза - объект "требуется решение"
type accountImportPauseResponse struct {
	SessionID string `json:"session_id"`
	Dialog    string `json:"dialog"`
	Row       int    `json:"row"`

	Message string `json:"message,omitempty"`

	OwnerFullName string `json:"owner_full_name,omitempty"`
	OwnerCompany  string `json:"owner_company,omitempty"`

	BankName string `json:"bank_name,omitempty"`
}

// финальный отчёт импорта файла
type accountImportReportResponse struct {
	Filename        string  `json:"filename"`
	CreatedAccounts int     `json:"created_accounts"`
	SkippedExisting int     `json:"skipped_existing"`
	CancelledAtRow  *int    `json:"cancelled_at_row"`
	Error           *string `json:"error"`
}

// тело запроса решения администратора
type accountImportResolveRequest struct {
	Cancel bool `json:"cancel"`

	FirstName          string  `json:"first_name"`
	LastName           string  `json:"last_name"`
	MiddleName         string  `json:"middle_name"`
	CompanyName        string  `json:"company_name"`
	ClientGroupID      *int    `json:"client_group_id"`
	NewClientGroupName *string `json:"new_client_group_name"`

	BankName string  `json:"bank_name"`
	Bik      *string `json:"bik"`
}

func newAccountImportPauseResponse(p *importer.AccountImportPause) accountImportPauseResponse {
	return accountImportPauseResponse{
		SessionID:     p.SessionID,
		Dialog:        string(p.Kind),
		Row:           p.Row,
		Message:       p.Message,
		OwnerFullName: p.OwnerFullName,
		OwnerCompany:  p.OwnerCompany,
		BankName:      p.BankName,
	}
}

func newAccountImportReportResponse(r *importer.AccountImportReport) accountImportReportResponse {
	return accountImportReportResponse{
		Filename:        r.Filename,
		CreatedAccounts: r.CreatedAccounts,
		SkippedExisting: r.SkippedExisting,
		CancelledAtRow:  r.CancelledAtRow,
		Error:           r.Error,
	}
}

// writeAccountImportOutcome пишет либо паузу (200, объект "требуется решение"),
// либо финальный отчёт (200) - ровно одно из двух полей outcome заполнено
func writeAccountImportOutcome(w http.ResponseWriter, outcome *importer.AccountImportOutcome) {
	if outcome.Pause != nil {
		writeJSON(w, http.StatusOK, newAccountImportPauseResponse(outcome.Pause))
		return
	}
	writeJSON(w, http.StatusOK, newAccountImportReportResponse(outcome.Report))
}

func handleAccountsImportStart(app *run.App) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if err := r.ParseMultipartForm(maxImportUploadSize); err != nil {
			writeJSONError(w, http.StatusBadRequest, "invalid multipart upload")
			return
		}

		file, header, err := r.FormFile("file")
		if err != nil {
			writeJSONError(w, http.StatusBadRequest, "file is required")
			return
		}
		defer file.Close()

		data, err := io.ReadAll(file)
		if err != nil {
			writeJSONError(w, http.StatusBadRequest, "failed to read uploaded file")
			return
		}

		outcome, err := app.AccountImport.StartImport(r.Context(), header.Filename, data)
		if err != nil {
			writeJSONError(w, http.StatusBadRequest, "failed to parse xlsx file: "+err.Error())
			return
		}
		writeAccountImportOutcome(w, outcome)
	}
}

func handleAccountsImportResolve(app *run.App) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		sessionID := chi.URLParam(r, "session_id")

		var req accountImportResolveRequest
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			writeJSONError(w, http.StatusBadRequest, "invalid request body")
			return
		}

		decision := importer.AccountImportDecision{
			Cancel:             req.Cancel,
			FirstName:          req.FirstName,
			LastName:           req.LastName,
			MiddleName:         req.MiddleName,
			CompanyName:        req.CompanyName,
			ClientGroupID:      req.ClientGroupID,
			NewClientGroupName: req.NewClientGroupName,
			BankName:           req.BankName,
			Bik:                req.Bik,
		}

		outcome, err := app.AccountImport.Resolve(r.Context(), sessionID, decision)
		if err != nil {
			if errors.Is(err, importer.ErrImportSessionNotFound) {
				writeJSONError(w, http.StatusNotFound, err.Error())
				return
			}
			writeServiceError(w, err)
			return
		}
		writeAccountImportOutcome(w, outcome)
	}
}
