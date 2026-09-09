package statement

import (
	"errors"

	"github.com/xuri/excelize/v2"
)

// ErrUnknownFormat — ни один зарегистрированный банк не подтвердил формат файла.
var ErrUnknownFormat = errors.New("unknown bank format")

// ErrAmbiguousFormat — формат файла подтверждён более чем одним банком.
var ErrAmbiguousFormat = errors.New("ambiguous bank format")

// Resolve находит единственный подходящий парсер среди parsers для файла f:
// 0 совпадений — ErrUnknownFormat, 1 — этот парсер, 2+ — ErrAmbiguousFormat
// (без произвольного выбора первого по порядку).
func Resolve(f *excelize.File, parsers []BankParser) (BankParser, error) {
	var matched []BankParser
	for _, p := range parsers {
		if p.Detect(f) {
			matched = append(matched, p)
		}
	}
	switch len(matched) {
	case 0:
		return nil, ErrUnknownFormat
	case 1:
		return matched[0], nil
	default:
		return nil, ErrAmbiguousFormat
	}
}
