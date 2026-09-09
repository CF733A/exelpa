package statement

import (
	"regexp"
	"strings"

	"github.com/xuri/excelize/v2"
)

// TochkaParser разбирает выписки Точки в двух независимых форматах экспорта:
//   - «Операции» — построчная таблица операций, колонки сопоставляются по
//     тексту заголовка; номер счёта берётся из данных колонки «Счёт» (не из
//     имени листа); владелец на этом листе не размечен и берётся из
//     «Выписка»-листа того же файла, если он есть (см. ниже);
//   - «Выписка» — тот же набор операций, но каждая размазана на несколько
//     строк (шапка операции, затем строки «ИНН:»/«Р/С:»); владелец и счёт
//     размечены прямо на этом листе.
//
// Если оба листа присутствуют в одном файле (как в example-фикстуре — оба
// описывают один и тот же счёт за один период), они обрабатываются как два
// независимых источника операций; совпадающие операции дают одинаковый
// IdentityHash и не дублируются в БД (штатная идемпотентность).
type TochkaParser struct{}

func NewTochkaParser() *TochkaParser { return &TochkaParser{} }

func (p *TochkaParser) Name() string { return "Точка" }

var tochkaInnRe = regexp.MustCompile(`(?i)инн:\s*\d{10,12}`)

// Detect распознаёт любой из двух форматов независимо, каждый — по своей
// паре независимых признаков.
func (p *TochkaParser) Detect(f *excelize.File) bool {
	var hasOperationsHeader, hasOperationsDateLabel bool
	var hasStatementHeader, hasInnLine bool

	for _, sheet := range f.GetSheetList() {
		rows, err := f.GetRows(sheet)
		if err != nil {
			continue
		}
		if containsText(rows, "Номер документа") {
			hasOperationsHeader = true
		}
		if containsText(rows, "Дата документа") {
			hasOperationsDateLabel = true
		}
		if containsText(rows, "Выписка по счету") {
			hasStatementHeader = true
		}
		if rowsMatch(rows, tochkaInnRe) {
			hasInnLine = true
		}
	}

	return (hasOperationsHeader && hasOperationsDateLabel) || (hasStatementHeader && hasInnLine)
}

func rowsMatch(rows [][]string, re *regexp.Regexp) bool {
	for _, row := range rows {
		for _, cell := range row {
			if re.MatchString(cell) {
				return true
			}
		}
	}
	return false
}

func (p *TochkaParser) Parse(f *excelize.File) ([]SheetResult, error) {
	sheetNames := f.GetSheetList()
	allRows := make(map[string][][]string, len(sheetNames))
	for _, name := range sheetNames {
		rows, err := f.GetRows(name)
		if err != nil {
			return nil, err
		}
		allRows[name] = rows
	}

	// собрать по всему файлу пары (номер счёта -> владелец), размеченные на
	// «Выписка»-листах, чтобы «Операции»-листы того же файла могли ими
	// воспользоваться, если сами владельца не содержат
	identities := map[string]string{}
	for _, rows := range allRows {
		if accountCell, ok := findCellContaining(rows, "счет:"); ok {
			account := firstDigitsRun(accountCell)
			if ownerCell, ok := findCellContaining(rows, "клиент:"); ok && account != "" {
				identities[account] = strings.TrimSpace(stripDocTag(ownerCell))
			}
		}
	}

	var results []SheetResult
	for _, name := range sheetNames {
		rows := allRows[name]

		if _, header, ok := findHeaderRow(rows, "номер документа", "дата документа"); ok {
			results = append(results, parseTochkaOperations(rows, header, identities))
			continue
		}
		if containsText(rows, "Выписка по счету") {
			results = append(results, parseTochkaStatement(rows))
			continue
		}
		// лист без разметки ни одного из форматов - не значимый
	}
	return results, nil
}

// parseTochkaOperations разбирает формат «Операции» (headerIdx уже найден,
// header - карта заголовок->колонка).
func parseTochkaOperations(rows [][]string, header map[string]int, identities map[string]string) SheetResult {
	headerIdx, _, _ := findHeaderRow(rows, "номер документа", "дата документа")

	result := SheetResult{}
	for _, raw := range rows[headerIdx+1:] {
		docNumber := strings.TrimSpace(col(header, raw, "номер документа"))
		if strings.EqualFold(docNumber, "DocumentNumber") {
			continue // строка-подсказка с именами полей модели (только в example-файле)
		}
		if IsBlank(docNumber) {
			continue // пустая/итоговая строка
		}

		if result.AccountNumber == "" {
			result.AccountNumber = firstDigitsRun(col(header, raw, "счёт"))
			result.OwnerRaw = identities[result.AccountNumber]
		}

		result.Rows = append(result.Rows, Row{
			Date:                col(header, raw, "дата документа"),
			DocumentNumber:      docNumber,
			CounterpartyName:    col(header, raw, "контрагент"),
			CounterpartyINN:     col(header, raw, "инн контрагента"),
			CounterpartyBIK:     col(header, raw, "бик банка контрагента"),
			CounterpartyAccount: col(header, raw, "счёт контрагента"),
			DebitAmount:         col(header, raw, "списание"),
			CreditAmount:        col(header, raw, "зачисление"),
			Purpose:             col(header, raw, "назначение платежа"),
		})
	}
	return result
}

var tochkaDateHeaderRe = regexp.MustCompile(`^Дата:\s*(\d{2}\.\d{2}\.\d{4})`)

// parseTochkaStatement разбирает формат «Выписка»: данные размазаны на
// несколько строк на одну операцию (строка с номером/контрагентом/
// назначением/суммой, затем строки "ИНН:"/"Р/С:"), группы предваряются
// строкой "Дата: DD.MM.YYYY", действующей до следующей такой строки.
func parseTochkaStatement(rows [][]string) SheetResult {
	result := SheetResult{}
	if accountCell, ok := findCellContaining(rows, "счет:"); ok {
		result.AccountNumber = firstDigitsRun(accountCell)
	}
	if ownerCell, ok := findCellContaining(rows, "клиент:"); ok {
		result.OwnerRaw = strings.TrimSpace(stripDocTag(ownerCell))
	}

	currentDate := ""
	for i := 0; i < len(rows); i++ {
		row := rows[i]

		if m := findDateHeader(row); m != "" {
			currentDate = m
			continue
		}

		docNumber := strings.TrimSpace(cellAt(row, 1))
		if currentDate == "" || !isDigits(docNumber) {
			continue // не строка операции (шапка/подытог/пустая строка)
		}

		bik, _ := stripPrefix(cellAt(row, 3), "БИК:")
		inn := ""
		account := ""
		if i+1 < len(rows) {
			if v, ok := stripPrefix(cellAt(rows[i+1], 3), "ИНН:"); ok {
				inn = v
			}
		}
		if i+2 < len(rows) {
			if v, ok := stripPrefix(cellAt(rows[i+2], 3), "Р/С:"); ok {
				account = v
			}
		}

		result.Rows = append(result.Rows, Row{
			Date:                currentDate,
			DocumentNumber:      docNumber,
			CounterpartyName:    strings.TrimSpace(cellAt(row, 2)),
			CounterpartyINN:     inn,
			CounterpartyBIK:     bik,
			CounterpartyAccount: account,
			DebitAmount:         cellAt(row, 9),
			CreditAmount:        cellAt(row, 10),
			Purpose:             strings.TrimSpace(cellAt(row, 5)),
		})
		i += 2 // строки ИНН:/Р/С: уже учтены, пропускаем их как самостоятельные строки
	}
	return result
}

func findDateHeader(row []string) string {
	for _, cell := range row {
		if m := tochkaDateHeaderRe.FindStringSubmatch(strings.TrimSpace(cell)); m != nil {
			return m[1]
		}
	}
	return ""
}

// findCellContaining возвращает первую ячейку rows, содержащую (без учёта
// регистра) substr как подстроку.
func findCellContaining(rows [][]string, substr string) (string, bool) {
	target := strings.ToLower(substr)
	for _, row := range rows {
		for _, cell := range row {
			if strings.Contains(strings.ToLower(cell), target) {
				return cell, true
			}
		}
	}
	return "", false
}
