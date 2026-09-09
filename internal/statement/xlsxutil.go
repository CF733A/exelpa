package statement

import (
	"regexp"
	"strings"
)

// docTagSuffix убирает завершающий тег вида "(Owner)"/"(Account)"/
// "(DetectSignal)"/"(Currency:CNY)", которым в example-файлах банков
// помечены отдельные ячейки для документирования маппинга колонок; в
// реальных выписках такого суффикса нет. Применяется только к заголовкам
// (короткие управляемые подписи) и к значению владельца/счёта — не к
// свободнотекстовым полям строки операции (Purpose, CounterpartyName),
// которые в реальных данных иногда законно оканчиваются скобками.
var docTagSuffix = regexp.MustCompile(`\s*\([^()]*\)\s*$`)

func stripDocTag(s string) string {
	return docTagSuffix.ReplaceAllString(s, "")
}

// firstDigitsRun возвращает первый по порядку непрерывный отрезок цифр в s
// (не обязательно с начала строки — например, ячейка "Счет: 4080...66 (РУБ)
// (Account)" содержит номер счёта не в начале). Реальный номер счёта состоит
// только из цифр, поэтому этим же способом естественно отбрасываются
// документационные суффиксы/префиксы вида "(Account)"/"Счет:" в
// example-файлах.
var digitsRunRe = regexp.MustCompile(`[0-9]+`)

func firstDigitsRun(s string) string {
	return digitsRunRe.FindString(s)
}

// stripPrefix убирает регистронезависимый префикс prefix у trimmed s, если
// он есть, возвращая остаток без обрамляющих пробелов.
func stripPrefix(s, prefix string) (string, bool) {
	s = strings.TrimSpace(s)
	if len(s) < len(prefix) || !strings.EqualFold(s[:len(prefix)], prefix) {
		return "", false
	}
	return strings.TrimSpace(s[len(prefix):]), true
}

// cellAt возвращает значение ячейки по индексу колонки (0-based) в строке,
// либо пустую строку, если строка короче.
func cellAt(row []string, idx int) string {
	if idx < 0 || idx >= len(row) {
		return ""
	}
	return row[idx]
}

// findLabelValue ищет в rows ячейку с текстом label (без учёта регистра и
// обрамляющих пробелов) и возвращает значение соседней справа ячейки той же
// строки.
func findLabelValue(rows [][]string, label string) (string, bool) {
	target := strings.ToLower(strings.TrimSpace(label))
	for _, row := range rows {
		for i, cell := range row {
			if strings.ToLower(strings.TrimSpace(cell)) == target {
				if v := cellAt(row, i+1); v != "" {
					return v, true
				}
			}
		}
	}
	return "", false
}

// findHeaderRow ищет первую строку, содержащую (без учёта регистра) все
// тексты из required, и возвращает её индекс (0-based в rows) и карту
// "текст заголовка в нижнем регистре" -> индекс колонки (0-based).
func findHeaderRow(rows [][]string, required ...string) (rowIdx int, header map[string]int, ok bool) {
	for ri, row := range rows {
		colOf := make(map[string]int, len(row))
		for ci, cell := range row {
			key := strings.ToLower(strings.TrimSpace(stripDocTag(cell)))
			if key == "" {
				continue
			}
			if _, exists := colOf[key]; !exists {
				colOf[key] = ci
			}
		}
		allFound := true
		for _, req := range required {
			if _, exists := colOf[strings.ToLower(req)]; !exists {
				allFound = false
				break
			}
		}
		if allFound {
			return ri, colOf, true
		}
	}
	return 0, nil, false
}

// containsText сообщает, встречается ли text (без учёта регистра) как
// подстрока хотя бы одной ячейки rows.
func containsText(rows [][]string, text string) bool {
	target := strings.ToLower(text)
	for _, row := range rows {
		for _, cell := range row {
			if strings.Contains(strings.ToLower(cell), target) {
				return true
			}
		}
	}
	return false
}

// col возвращает значение колонки headerText в строке row по карте header
// (индексы 0-based), либо пустую строку, если такого заголовка нет.
func col(header map[string]int, row []string, headerText string) string {
	idx, ok := header[strings.ToLower(headerText)]
	if !ok {
		return ""
	}
	return cellAt(row, idx)
}
