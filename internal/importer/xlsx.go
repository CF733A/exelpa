// импорт xlsx
package importer

import (
	"bytes"
	"fmt"
	"io"

	"github.com/xuri/excelize/v2"
)

// сырая строка файла
type RawRow struct {
	Row         int
	FullName    string
	CompanyName string
	BankName    string
	Transit     string
	Accounts    string
}

// чтение файла с диска по пути
func ParseFile(path string) ([]RawRow, error) {
	f, err := excelize.OpenFile(path)
	if err != nil {
		return nil, fmt.Errorf("open %s: %w", path, err)
	}
	defer f.Close()

	rows, err := parseWorkbook(f)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", path, err)
	}
	return rows, nil
}

// ParseReader читает xlsx из произвольного источника (например, тела
// multipart-загрузки), не требуя пути на диске
func ParseReader(r io.Reader) ([]RawRow, error) {
	data, err := io.ReadAll(r)
	if err != nil {
		return nil, fmt.Errorf("read upload: %w", err)
	}

	f, err := excelize.OpenReader(bytes.NewReader(data))
	if err != nil {
		return nil, fmt.Errorf("open upload: %w", err)
	}
	defer f.Close()

	return parseWorkbook(f)
}

// parseWorkbook извлекает строки данных (со 2-й строки, 1-я - заголовок) из
// первого листа уже открытой книги
func parseWorkbook(f *excelize.File) ([]RawRow, error) {
	sheets := f.GetSheetList()
	if len(sheets) == 0 {
		return nil, fmt.Errorf("no sheets found")
	}

	rows, err := f.GetRows(sheets[0], excelize.Options{RawCellValue: true})
	if err != nil {
		return nil, fmt.Errorf("read rows: %w", err)
	}

	var out []RawRow
	for i, row := range rows {
		rowNum := i + 1
		if rowNum == 1 {
			continue // заголовок
		}
		out = append(out, RawRow{
			Row:         rowNum,
			FullName:    cellAt(row, 0),
			CompanyName: cellAt(row, 1),
			BankName:    cellAt(row, 2),
			Transit:     cellAt(row, 3),
			Accounts:    cellAt(row, 4),
		})
	}
	return out, nil
}

// ячейка по индексу
func cellAt(row []string, idx int) string {
	if idx >= len(row) {
		return ""
	}
	return row[idx]
}
