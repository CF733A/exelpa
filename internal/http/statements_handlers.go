package http

import (
	"net/http"
	"strconv"
	"time"

	"exelpa-v2/internal/application"
	"exelpa-v2/internal/run"
)

// элемент ответа выписки; Currency/RurDebitAmount/RurCreditAmount
// присутствуют только для account_type=transit
type statementItemResponse struct {
	IdentityHash        string `json:"identity_hash"`
	AccountID           int    `json:"account_id"`
	Date                string `json:"date"`
	DocumentNumber      string `json:"document_number"`
	CounterpartyName    string `json:"counterparty_name"`
	CounterpartyINN     string `json:"counterparty_inn"`
	CounterpartyBIK     string `json:"counterparty_bik"`
	CounterpartyAccount string `json:"counterparty_account"`
	DebitAmount         int64  `json:"debit_amount"`
	CreditAmount        int64  `json:"credit_amount"`
	Purpose             string `json:"purpose"`

	Currency        string `json:"currency,omitempty"`
	RurDebitAmount  *int64 `json:"rur_debit_amount,omitempty"`
	RurCreditAmount *int64 `json:"rur_credit_amount,omitempty"`
}

func newStatementItemResponse(row application.StatementRow, isTransit bool) statementItemResponse {
	resp := statementItemResponse{
		IdentityHash:        row.IdentityHash,
		AccountID:           row.AccountID,
		Date:                row.Date.Format("2006-01-02"),
		DocumentNumber:      row.DocumentNumber,
		CounterpartyName:    row.CounterpartyName,
		CounterpartyINN:     row.CounterpartyINN,
		CounterpartyBIK:     row.CounterpartyBIK,
		CounterpartyAccount: row.CounterpartyAccount,
		DebitAmount:         row.DebitAmount,
		CreditAmount:        row.CreditAmount,
		Purpose:             row.Purpose,
	}
	if isTransit {
		resp.Currency = row.Currency
		resp.RurDebitAmount = &row.RurDebitAmount
		resp.RurCreditAmount = &row.RurCreditAmount
	}
	return resp
}

// итоговая строка выписки; rur_* присутствуют только для account_type=transit
type statementTotalsResponse struct {
	DebitAmount  int64 `json:"debit_amount"`
	CreditAmount int64 `json:"credit_amount"`
	Difference   int64 `json:"difference"`

	RurDebitAmount  *int64 `json:"rur_debit_amount,omitempty"`
	RurCreditAmount *int64 `json:"rur_credit_amount,omitempty"`
	RurDifference   *int64 `json:"rur_difference,omitempty"`
}

func newStatementTotalsResponse(totals application.StatementTotals, isTransit bool) statementTotalsResponse {
	resp := statementTotalsResponse{
		DebitAmount:  totals.DebitAmount,
		CreditAmount: totals.CreditAmount,
		Difference:   totals.Difference,
	}
	if isTransit {
		resp.RurDebitAmount = &totals.RurDebitAmount
		resp.RurCreditAmount = &totals.RurCreditAmount
		resp.RurDifference = &totals.RurDifference
	}
	return resp
}

// ответ списка операций выписки с пагинацией и итогами
type statementListResponse struct {
	Items    []statementItemResponse `json:"items"`
	Page     int                     `json:"page"`
	PageSize int                     `json:"page_size"`
	Total    int                     `json:"total"`
	Totals   statementTotalsResponse `json:"totals"`
}

func handleStatementsList(app *run.App) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		q := r.URL.Query()

		groupID, err := strconv.Atoi(q.Get("group_id"))
		if err != nil {
			writeJSONError(w, http.StatusBadRequest, "invalid group_id")
			return
		}

		var companyID *int
		if raw := q.Get("company_id"); raw != "" {
			id, err := strconv.Atoi(raw)
			if err != nil {
				writeJSONError(w, http.StatusBadRequest, "invalid company_id")
				return
			}
			companyID = &id
		}

		var accountID *int
		if raw := q.Get("account_id"); raw != "" {
			id, err := strconv.Atoi(raw)
			if err != nil {
				writeJSONError(w, http.StatusBadRequest, "invalid account_id")
				return
			}
			accountID = &id
		}

		accountType := q.Get("account_type")

		from, err := time.Parse("2006-01-02", q.Get("date_from"))
		if err != nil {
			writeJSONError(w, http.StatusBadRequest, "invalid date_from")
			return
		}
		to, err := time.Parse("2006-01-02", q.Get("date_to"))
		if err != nil {
			writeJSONError(w, http.StatusBadRequest, "invalid date_to")
			return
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

		result, err := app.Statements.List(r.Context(), application.StatementQuery{
			GroupID:     groupID,
			CompanyID:   companyID,
			AccountID:   accountID,
			AccountType: accountType,
			From:        from,
			To:          to,
			Page:        page,
			PageSize:    pageSize,
		})
		if err != nil {
			writeServiceError(w, err)
			return
		}

		isTransit := accountType == application.StatementAccountTypeTransit
		items := make([]statementItemResponse, len(result.Items))
		for i, row := range result.Items {
			items[i] = newStatementItemResponse(row, isTransit)
		}
		writeJSON(w, http.StatusOK, statementListResponse{
			Items:    items,
			Page:     result.Page,
			PageSize: result.PageSize,
			Total:    result.Total,
			Totals:   newStatementTotalsResponse(result.Totals, isTransit),
		})
	}
}
