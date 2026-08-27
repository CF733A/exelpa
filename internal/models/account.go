package models

type Account struct {
	ID        string `json:"id" db:"id"`
	Number    string `json:"number" db:"number"`
	OwnerID   string `json:"owner_id" db:"owner_id"`
	Bank      string `json:"bank" db:"bank"`
	IsTransit bool   `json:"is_transit" db:"is_transit"`
}