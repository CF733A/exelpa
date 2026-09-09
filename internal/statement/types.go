// Package statement реализует общий пайплайн импорта банковских выписок:
// распознавание банка по формату файла, извлечение операций и передачу их
// на сохранение — независимо от конкретного банка (см. BankParser).
package statement

import "github.com/xuri/excelize/v2"

// Row — сырая строка операции одного значимого листа, до типизации сумм/дат.
// Currency/RurDebitAmount/RurCreditAmount заполняются только если формат
// банка различает валюту контракта и рублёвый эквивалент (транзитный лист);
// иначе остаются пустыми.
type Row struct {
	Date                string
	DocumentNumber      string
	CounterpartyName    string
	CounterpartyINN     string
	CounterpartyBIK     string
	CounterpartyAccount string
	DebitAmount         string
	CreditAmount        string
	Purpose             string

	Currency        string
	RurDebitAmount  string
	RurCreditAmount string
}

// SheetResult — результат разбора одного значимого листа файла.
type SheetResult struct {
	AccountNumber string
	OwnerRaw      string
	Rows          []Row
}

// BankParser — реализация конкретного банка: определение формата файла и
// извлечение сырых данных. Добавление нового банка не требует изменений
// общего пайплайна — только новую реализацию этого интерфейса.
type BankParser interface {
	// Name — каноническое имя банка (совпадает с internal/bankalias).
	Name() string
	// Detect проверяет признаки формата файла; сама реализация внутри
	// обязана требовать совпадения НЕ МЕНЕЕ ДВУХ независимых признаков
	// через И, а не один — это ответственность конкретного банка.
	Detect(f *excelize.File) bool
	// Parse возвращает по одному SheetResult на каждый значимый лист файла.
	Parse(f *excelize.File) ([]SheetResult, error)
}
