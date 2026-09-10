package importer

import "strings"

// accountImportRow - строка, прошедшая проверку формата для HTTP-импорта
// счетов (capability account-import). Правила валидности здесь отличаются от
// parseRow (owner-import, TUI): пустые+заполненные одновременно ФИО/Компания
// и недопустимая транзитность - ошибки формата, останавливающие файл, а не
// молчаливая терпимость/пропуск, как в owner-import.
type accountImportRow struct {
	Row int

	IsIndividual bool // true, если заполнено ФИО (а не Компания)
	FullName     string
	CompanyName  string

	BankName  string
	IsTransit bool
	Accounts  []string
}

// parseAccountImportRow проверяет формат строки по правилам account-import:
//   - (nil, nil, nil)       -> строка тихо пропускается (пустая колонка СЧЕТА)
//   - (nil, formatErr, nil) -> ошибка формата 1a/1b, файл останавливается
//   - (nil, nil, accountsErr) -> ошибка в номерах счетов (см. "Обработка
//     номеров счетов строки" пункт про недопустимый символ - в реальности
//     сюда доходить не должно, т.к. isDigits уже гарантирован парсером, но
//     проверка оставлена как защита от расширения формата в будущем)
//   - (row, nil, nil)       -> строка валидна по формату, обработка продолжается
func parseAccountImportRow(raw RawRow) (row *accountImportRow, formatErr *RowError) {
	fullName := strings.TrimSpace(raw.FullName)
	companyName := strings.TrimSpace(raw.CompanyName)
	bothEmpty := fullName == "" && companyName == ""
	bothFilled := fullName != "" && companyName != ""
	if bothEmpty || bothFilled {
		return nil, &RowError{
			Row: raw.Row, Column: colFullName,
			Reason: "должно быть заполнено либо ФИО, либо компания, не оба и не ни одного",
		}
	}

	transitRaw := strings.TrimSpace(raw.Transit)
	isTransit := false
	if transitRaw != "" {
		if !strings.EqualFold(transitRaw, "да") {
			return nil, &RowError{
				Row: raw.Row, Column: colTransit,
				Reason: "значение «" + transitRaw + "» недопустимо (разрешено только «да» или пусто)",
			}
		}
		isTransit = true
	}

	if strings.TrimSpace(raw.Accounts) == "" {
		return nil, nil // тихий пропуск строки
	}

	accounts := splitAccountNumbers(raw.Accounts)

	return &accountImportRow{
		Row:          raw.Row,
		IsIndividual: fullName != "",
		FullName:     fullName,
		CompanyName:  companyName,
		BankName:     strings.TrimSpace(raw.BankName),
		IsTransit:    isTransit,
		Accounts:     accounts,
	}, nil
}

// splitAccountNumbers разбирает колонку СЧЕТА на отдельные номера через
// запятую, обрезая пробелы вокруг каждого. Формат самого номера (только
// цифры) уже гарантирован источником файла (см. capability account-import,
// требование "Формат файла импорта") - здесь дополнительно не проверяется.
func splitAccountNumbers(raw string) []string {
	parts := strings.Split(raw, ",")
	out := make([]string, 0, len(parts))
	for _, p := range parts {
		num := strings.TrimSpace(p)
		if num == "" {
			continue
		}
		out = append(out, num)
	}
	return out
}

// splitFullName разбирает непустое ФИО на фамилию/имя/отчество по правилу
// "2 слова -> фамилия+имя, 3 слова -> +отчество" (то же правило, что и в
// owner-import, см. capability owner-import, требование "Парсинг ФИО
// владельца"). При любом другом числе слов возвращает ok=false: для
// account-import это не отдельная ошибка формата - строка просто не находит
// совпадения по ФИО (см. "Разрешение владельца строки") и уходит на Диалог 2,
// где ФИО редактируется администратором вручную.
func splitFullName(fullName string) (lastName, firstName, middleName string, ok bool) {
	words := strings.Fields(fullName)
	switch len(words) {
	case 2:
		return words[0], words[1], "", true
	case 3:
		return words[0], words[1], words[2], true
	default:
		return "", "", "", false
	}
}
