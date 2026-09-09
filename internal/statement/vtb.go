package statement

import (
	"regexp"
	"strings"

	"github.com/xuri/excelize/v2"
)

// VTBParser разбирает выписки ВТБ: один лист = один счёт (в файле может
// быть несколько листов-счетов), номер счёта и владелец размечены в шапке
// листа ("Номер счета:"/"Владелец счёта:"), таблица операций сопоставляется
// по тексту заголовка колонки. Обычный лист содержит колонки "Дебет,
// RUR"/"Кредит, RUR"; транзитный — дополнительно "Дебет/Кредит" в валюте
// контракта (например CNY) рядом с рублёвым эквивалентом.
type VTBParser struct{}

func NewVTBParser() *VTBParser { return &VTBParser{} }

func (p *VTBParser) Name() string { return "ВТБ" }

// Detect требует одновременного присутствия (в любом листе файла) двух
// независимых признаков: заголовка "ВЫПИСКА" и подписи "Начальная дата:".
func (p *VTBParser) Detect(f *excelize.File) bool {
	var hasStatementHeader, hasStartDateLabel bool
	for _, sheet := range f.GetSheetList() {
		rows, err := f.GetRows(sheet)
		if err != nil {
			continue
		}
		if containsText(rows, "ВЫПИСКА") {
			hasStatementHeader = true
		}
		if containsText(rows, "Начальная дата:") {
			hasStartDateLabel = true
		}
	}
	return hasStatementHeader && hasStartDateLabel
}

func (p *VTBParser) Parse(f *excelize.File) ([]SheetResult, error) {
	var results []SheetResult
	for _, sheetName := range f.GetSheetList() {
		rows, err := f.GetRows(sheetName)
		if err != nil {
			return nil, err
		}

		headerIdx, header, ok := findHeaderRow(rows, "дата", "номер", "назначение")
		if !ok {
			continue // лист без разметки таблицы операций - не значимый
		}

		accountRaw, _ := findLabelValue(rows, "Номер счета:")
		ownerRaw, _ := findLabelValue(rows, "Владелец счёта:")

		result := SheetResult{
			AccountNumber: firstDigitsRun(accountRaw),
			OwnerRaw:      strings.TrimSpace(stripDocTag(ownerRaw)),
		}

		debitCols, creditCols := vtbAmountColumns(header)

		for _, raw := range rows[headerIdx+1:] {
			dateVal := strings.TrimSpace(col(header, raw, "дата"))
			if strings.EqualFold(dateVal, "Date") {
				// строка-подсказка с именами полей модели, встречается
				// только в example-файле, в реальных выписках её нет
				continue
			}
			if dateVal == "" || strings.HasPrefix(strings.ToLower(dateVal), "итого") {
				break // конец таблицы операций
			}

			r := Row{
				Date:                dateVal,
				DocumentNumber:      col(header, raw, "номер"),
				CounterpartyName:    col(header, raw, "контрагент"),
				CounterpartyINN:     col(header, raw, "инн контрагента"),
				CounterpartyBIK:     col(header, raw, "бик банка контрагента"),
				CounterpartyAccount: col(header, raw, "счет контрагента"),
				Purpose:             col(header, raw, "назначение"),
			}

			switch {
			case debitCols.other != "":
				// транзитный лист: other - валюта контракта, rur - рублёвый эквивалент
				r.Currency = debitCols.otherCode
				r.DebitAmount = col(header, raw, debitCols.other)
				r.CreditAmount = col(header, raw, creditCols.other)
				r.RurDebitAmount = col(header, raw, debitCols.rur)
				r.RurCreditAmount = col(header, raw, creditCols.rur)
			case debitCols.rur != "":
				r.DebitAmount = col(header, raw, debitCols.rur)
				r.CreditAmount = col(header, raw, creditCols.rur)
			}

			result.Rows = append(result.Rows, r)
		}

		results = append(results, result)
	}
	return results, nil
}

type vtbCurrencyCols struct {
	rur, other, otherCode string
}

var (
	vtbDebitColRe  = regexp.MustCompile(`^дебет,\s*(\S+)$`)
	vtbCreditColRe = regexp.MustCompile(`^кредит,\s*(\S+)$`)
)

// vtbAmountColumns находит колонки сумм по тексту заголовка: единственная
// пара "Дебет, RUR"/"Кредит, RUR" - обычный лист; пара RUR-колонок плюс пара
// другой валюты - транзитный лист (валюта контракта + рублёвый эквивалент).
func vtbAmountColumns(header map[string]int) (debit, credit vtbCurrencyCols) {
	for key := range header {
		if m := vtbDebitColRe.FindStringSubmatch(key); m != nil {
			assignCurrencyCol(&debit, key, m[1])
		}
		if m := vtbCreditColRe.FindStringSubmatch(key); m != nil {
			assignCurrencyCol(&credit, key, m[1])
		}
	}
	return debit, credit
}

func assignCurrencyCol(c *vtbCurrencyCols, headerKey, code string) {
	code = strings.ToUpper(code)
	if code == "RUR" || code == "RUB" {
		c.rur = headerKey
		return
	}
	c.other = headerKey
	c.otherCode = code
}
