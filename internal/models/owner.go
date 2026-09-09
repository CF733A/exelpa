package models

type Owner struct {
	ID            int     `json:"id" db:"id"`
	FirstName     string  `json:"first_name" db:"first_name"`
	LastName      string  `json:"last_name" db:"last_name"`
	MiddleName    *string `json:"middle_name,omitempty" db:"middle_name"`
	CompanyName   *string `json:"company_name,omitempty" db:"company_name"`
	ClientGroupID int     `json:"client_group_id" db:"client_group_id"`
	IsIndividual  bool    `json:"is_individual" db:"is_individual"`
}
