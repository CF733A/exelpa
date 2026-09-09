// импорт xlsx
package importer

import (
	"fmt"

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

// чтение файла
func ParseFile(path string) ([]RawRow, error) {
	f, err := excelize.OpenFile(path)
	if err != nil {
		return nil, fmt.Errorf("open %s: %w", path, err)
	}
	defer f.Close()

	sheets := f.GetSheetList()
	if len(sheets) == 0 {
		return nil, fmt.Errorf("%s: no sheets found", path)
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
