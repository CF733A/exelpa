package models

import "time"

type TransitTransaction struct {
	IdentityHash        string    `json:"identity_hash" db:"identity_hash"`
	AccountID           int       `json:"account_id" db:"account_id"`
	Date                time.Time `json:"date" db:"date"`
	DocumentNumber      string    `json:"document_number" db:"document_number"`
	CounterpartyName    string    `json:"counterparty_name" db:"counterparty_name"`
	CounterpartyINN     string    `json:"counterparty_inn" db:"counterparty_inn"`
	CounterpartyBIK     string    `json:"counterparty_bik" db:"counterparty_bik"`
	CounterpartyAccount string    `json:"counterparty_account" db:"counterparty_account"`

	// Валюта контракта (валюта самого счёта/операции)
	Currency     string `json:"currency" db:"currency"`
	DebitAmount  int64  `json:"debit_amount" db:"debit_amount"`
	CreditAmount int64  `json:"credit_amount" db:"credit_amount"`

	// Рублёвый эквивалент — обязателен по валютному контролю, всегда RUB
	RurDebitAmount  int64 `json:"rur_debit_amount" db:"rur_debit_amount"`
	RurCreditAmount int64 `json:"rur_credit_amount" db:"rur_credit_amount"`

	Purpose string `json:"purpose" db:"purpose"`
}