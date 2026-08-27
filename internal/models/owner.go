package models

type Owner struct {
	ID         string  `json:"id" db:"id"`
	FirstName  string  `json:"first_name" db:"first_name"`
	LastName   string  `json:"last_name" db:"last_name"`
	MiddleName *string `json:"middle_name,omitempty" db:"middle_name"`
}