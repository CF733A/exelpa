package models

type Bank struct {
	ID   int     `json:"id" db:"id"`
	Name string  `json:"name" db:"name"`
	Bik  *string `json:"bik" db:"bik"`
}