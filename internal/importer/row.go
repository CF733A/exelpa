package importer

import (
	"fmt"
	"strings"
)

// номера колонок
const (
	colFullName = 1
	colCompany  = 2
	colBank     = 3
	colTransit  = 4
	colAccounts = 5
)

// ошибка строки
type RowError struct {
	Row    int
	Column int
	Reason string
}

func (e RowError) Error() string {
	return fmt.Sprintf("row %d, column %d: %s", e.Row, e.Column, e.Reason)
}

// разобранная строка
type parsedRow struct {
	Row int

	LastName    string
	FirstName   string
	MiddleName  string // отчество
	CompanyName string
	BankName    string
	IsTransit   bool
	Accounts    []string // номера счетов
}

// разбор строки
func parseRow(raw RawRow) (*parsedRow, *RowError) {
	fullName := strings.TrimSpace(raw.FullName)
	companyName := strings.TrimSpace(raw.CompanyName)
	if fullName == "" && companyName == "" {
		return nil, nil
	}

	var lastName, firstName, middleName string
	if fullName != "" {
		words := strings.Fields(raw.FullName)
		switch len(words) {
		case 2:
			lastName, firstName = words[0], words[1]
		case 3:
			lastName, firstName, middleName = words[0], words[1], words[2]
		default:
			return nil, &RowError{
				Row: raw.Row, Column: colFullName,
				Reason: fmt.Sprintf("ФИО должно состоять из 2 или 3 слов, получено %d", len(words)),
			}
		}
	}

	bankName := strings.TrimSpace(raw.BankName)
	if bankName == "" {
		return nil, &RowError{Row: raw.Row, Column: colBank, Reason: "БАНК не может быть пустым"}
	}

	if strings.TrimSpace(raw.Accounts) == "" {
		return nil, &RowError{Row: raw.Row, Column: colAccounts, Reason: "СЧЕТА не могут быть пустыми"}
	}

	accounts := make([]string, 0, 1)
	for _, part := range strings.Split(raw.Accounts, ",") {
		num := strings.TrimSpace(part)
		if num == "" {
			return nil, &RowError{Row: raw.Row, Column: colAccounts, Reason: "пустой номер счёта в списке"}
		}
		if !isDigits(num) {
			return nil, &RowError{
				Row: raw.Row, Column: colAccounts,
				Reason: fmt.Sprintf("номер счёта %q должен состоять только из цифр", num),
			}
		}
		accounts = append(accounts, num)
	}

	return &parsedRow{
		Row:         raw.Row,
		LastName:    lastName,
		FirstName:   firstName,
		MiddleName:  middleName,
		CompanyName: companyName,
		BankName:    bankName,
		IsTransit:   strings.TrimSpace(raw.Transit) != "",
		Accounts:    accounts,
	}, nil
}

func isDigits(s string) bool {
	for _, r := range s {
		if r < '0' || r > '9' {
			return false
		}
	}
	return len(s) > 0
}
