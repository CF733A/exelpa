package models

// ПОКА НЕ ТРОГАТЬ!!!

// import "time"

// // Transaction — базовая транзакция для обычного расчетного счета.
// type Transaction struct {
// 	IdentityHash        string    `json:"identity_hash" db:"identity_hash"`
// 	Account             string    `json:"account" db:"account"`
// 	Date                time.Time `json:"date" db:"date"`
// 	DocumentNumber      string    `json:"document_number" db:"document_number"`
// 	CounterpartyName    string    `json:"counterparty_name" db:"counterparty_name"`
// 	CounterpartyINN     string    `json:"counterparty_inn" db:"counterparty_inn"`
// 	CounterpartyBIK     string    `json:"counterparty_bik" db:"counterparty_bik"`
// 	CounterpartyAccount string    `json:"counterparty_account" db:"counterparty_account"`
// 	Currency            string    `json:"currency" db:"currency"`           // Единая валюта счета (например, RUB)
// 	DebitAmount         int64     `json:"debit_amount" db:"debit_amount"`   // В копейках/фэнях
// 	CreditAmount        int64     `json:"credit_amount" db:"credit_amount"` // В копейках/фэнях
// 	Purpose             string    `json:"purpose" db:"purpose"`
// }

// // TransitTransaction — транзакция для транзитного счета с поддержкой разных валют на дебете и кредите.
// type TransitTransaction struct {
// 	IdentityHash        string    `json:"identity_hash" db:"identity_hash"`
// 	Account             string    `json:"account" db:"account"`
// 	Date                time.Time `json:"date" db:"date"`
// 	DocumentNumber      string    `json:"document_number" db:"document_number"`
// 	CounterpartyName    string    `json:"counterparty_name" db:"counterparty_name"`
// 	CounterpartyINN     string    `json:"counterparty_inn" db:"counterparty_inn"`
// 	CounterpartyBIK     string    `json:"counterparty_bik" db:"counterparty_bik"`
// 	CounterpartyAccount string    `json:"counterparty_account" db:"counterparty_account"`
// 	DebitCurrency       string    `json:"debit_currency" db:"debit_currency"`   // Валюта дебета (например, CNY)
// 	DebitAmount         int64     `json:"debit_amount" db:"debit_amount"`       // В минимальных единицах
// 	CreditCurrency      string    `json:"credit_currency" db:"credit_currency"` // Валюта кредита (например, RUR)
// 	CreditAmount        int64     `json:"credit_amount" db:"credit_amount"`     // В минимальных единицах
// 	Purpose             string    `json:"purpose" db:"purpose"`
// }