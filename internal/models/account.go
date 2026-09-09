package models

type Account struct {
	ID        int    `json:"id" db:"id"`
	Number    string `json:"number" db:"number"`
	OwnerID   int    `json:"owner_id" db:"owner_id"`
	BankID    int    `json:"bank_id" db:"bank_id"`
	IsTransit bool   `json:"is_transit" db:"is_transit"`
}