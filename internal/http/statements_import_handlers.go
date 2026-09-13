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

// пауза - объект "требуется решение" (диалог "новый счёт")
type statementImportPauseResponse struct {
	SessionID     string `json:"session_id"`
	AccountNumber string `json:"account_number"`
	BankHint      string `json:"bank_hint,omitempty"`
	OwnerHint     string `json:"owner_hint,omitempty"`
}

// финальный отчёт импорта файла
type statementImportReportResponse struct {
	Filename     string  `json:"filename"`
	RowsInserted int     `json:"rows_inserted"`
	Cancelled    bool    `json:"cancelled"`
	Error        *string `json:"error"`
}

// тело запроса решения администратора
type statementImportResolveRequest struct {
	Action    string `json:"action"`
	OwnerID   *int   `json:"owner_id"`
	BankID    *int   `json:"bank_id"`
	IsTransit *bool  `json:"is_transit"`
}

func newStatementImportPauseResponse(p *importer.StatementImportPause) statementImportPauseResponse {
	return statementImportPauseResponse{
		SessionID:     p.SessionID,
		AccountNumber: p.AccountNumber,
		BankHint:      p.BankHint,
		OwnerHint:     p.OwnerHint,
	}
}

func newStatementImportReportResponse(r *importer.StatementImportReport) statementImportReportResponse {
	return statementImportReportResponse{
		Filename:     r.Filename,
		RowsInserted: r.RowsInserted,
		Cancelled:    r.Cancelled,
		Error:        r.Error,
	}
}

// writeStatementImportOutcome пишет либо паузу (200, объект "требуется
// решение"), либо финальный отчёт (200) - ровно одно из двух полей outcome заполнено
func writeStatementImportOutcome(w http.ResponseWriter, outcome *importer.StatementImportOutcome) {
	if outcome.Pause != nil {
		writeJSON(w, http.StatusOK, newStatementImportPauseResponse(outcome.Pause))
		return
	}
	writeJSON(w, http.StatusOK, newStatementImportReportResponse(outcome.Report))
}

func handleStatementsImportStart(app *run.App) http.HandlerFunc {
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

		outcome, err := app.StatementImport.StartImport(r.Context(), header.Filename, data)
		if err != nil {
			writeJSONError(w, http.StatusBadRequest, "failed to process statement file: "+err.Error())
			return
		}
		writeStatementImportOutcome(w, outcome)
	}
}

func handleStatementsImportResolve(app *run.App) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		sessionID := chi.URLParam(r, "session_id")

		var req statementImportResolveRequest
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			writeJSONError(w, http.StatusBadRequest, "invalid request body")
			return
		}

		decision := importer.StatementImportDecision{
			Action:    req.Action,
			OwnerID:   req.OwnerID,
			BankID:    req.BankID,
			IsTransit: req.IsTransit,
		}

		outcome, err := app.StatementImport.Resolve(r.Context(), sessionID, decision)
		if err != nil {
			if errors.Is(err, importer.ErrStatementImportSessionNotFound) {
				writeJSONError(w, http.StatusNotFound, err.Error())
				return
			}
			writeServiceError(w, err)
			return
		}
		writeStatementImportOutcome(w, outcome)
	}
}
