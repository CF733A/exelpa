package importer

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"exelpa-v2/internal/application"
	"exelpa-v2/internal/bankalias"
)

// итог импорта
type Result struct {
	// обработано строк
	RowsProcessed int
	Errors        []RowError
}

// сервис импорта
type Service struct {
	tx TxRunner
}

func NewService(tx TxRunner) *Service {
	return &Service{tx: tx}
}

// ключ ещё не существующего владельца: ФИО+компания без учёта регистра
type OwnerKey struct {
	FirstName   string
	LastName    string
	MiddleName  string
	CompanyName string
}

func ownerKeyOf(row *parsedRow) OwnerKey {
	return OwnerKey{
		FirstName:   strings.ToLower(strings.TrimSpace(row.FirstName)),
		LastName:    strings.ToLower(strings.TrimSpace(row.LastName)),
		MiddleName:  strings.ToLower(strings.TrimSpace(row.MiddleName)),
		CompanyName: strings.ToLower(strings.TrimSpace(row.CompanyName)),
	}
}

// ScanNewOwners разбирает файл и возвращает ключи владельцев, которых ещё нет
// в БД, в порядке первого появления, без каких-либо записей в БД. Строки с
// ошибками парсинга и полностью пустые строки игнорируются - при коммите они
// либо снова дадут ту же ошибку, либо будут тихо пропущены.
func (s *Service) ScanNewOwners(ctx context.Context, path string) ([]OwnerKey, error) {
	rawRows, err := ParseFile(path)
	if err != nil {
		return nil, err
	}

	seen := make(map[OwnerKey]bool)
	var keys []OwnerKey
	for _, raw := range rawRows {
		parsed, rowErr := parseRow(raw)
		if rowErr != nil || parsed == nil {
			continue
		}

		key := ownerKeyOf(parsed)
		if seen[key] {
			continue
		}
		seen[key] = true

		var exists bool
		err := s.tx.WithinTx(ctx, func(deps *Deps) error {
			_, ferr := deps.Owners.FindByNameAndCompany(ctx, parsed.FirstName, parsed.LastName, parsed.MiddleName, parsed.CompanyName)
			if ferr == nil {
				exists = true
				return nil
			}
			if errors.Is(ferr, application.ErrNotFound) {
				return nil
			}
			return ferr
		})
		if err != nil {
			return nil, fmt.Errorf("scan row %d: %w", raw.Row, err)
		}
		if !exists {
			keys = append(keys, key)
		}
	}
	return keys, nil
}

// запуск импорта; resolvedGroups сопоставляет ключ ещё не существующего
// владельца с уже выбранной/созданной для него группой компаний (см.
// ScanNewOwners) - владелец, для которого группа не разрешена (её нет в
// карте), считается ошибкой строки и не создаётся
func (s *Service) RunFile(ctx context.Context, path string, resolvedGroups map[OwnerKey]int) (*Result, error) {
	rawRows, err := ParseFile(path)
	if err != nil {
		return nil, err
	}

	result := &Result{}
	for _, raw := range rawRows {
		parsed, rowErr := parseRow(raw)
		if rowErr != nil {
			result.RowsProcessed++
			result.Errors = append(result.Errors, *rowErr)
			continue
		}
		if parsed == nil {
			continue // пропуск пустой строки
		}

		result.RowsProcessed++
		if rowErr := s.processRow(ctx, parsed, resolvedGroups); rowErr != nil {
			result.Errors = append(result.Errors, *rowErr)
		}
	}
	return result, nil
}

// обработка строки
func (s *Service) processRow(ctx context.Context, row *parsedRow, resolvedGroups map[OwnerKey]int) *RowError {
	var bizErr *RowError
	err := s.tx.WithinTx(ctx, func(deps *Deps) error {
		bizErr = resolveRow(ctx, deps, row, resolvedGroups)
		if bizErr != nil {
			return bizErr
		}
		return nil
	})
	if bizErr != nil {
		return bizErr
	}
	if err != nil {
		return &RowError{Row: row.Row, Column: colFullName, Reason: fmt.Sprintf("ошибка транзакции: %v", err)}
	}
	return nil
}

// разрешение строки
func resolveRow(ctx context.Context, deps *Deps, row *parsedRow, resolvedGroups map[OwnerKey]int) *RowError {
	ownerID, ownerIsNew, err := resolveOwner(ctx, deps.Owners, row, resolvedGroups)
	if err != nil {
		return &RowError{Row: row.Row, Column: colFullName, Reason: err.Error()}
	}

	bankID, err := resolveBank(ctx, deps.Banks, row.BankName)
	if err != nil {
		return &RowError{Row: row.Row, Column: colBank, Reason: err.Error()}
	}

	newAccounts := 0
	for _, number := range row.Accounts {
		existing, err := deps.Accounts.FindByNumber(ctx, number)
		if err != nil {
			if !errors.Is(err, application.ErrNotFound) {
				return &RowError{Row: row.Row, Column: colAccounts, Reason: err.Error()}
			}
			if _, err := deps.Accounts.Create(ctx, number, ownerID, bankID, row.IsTransit); err != nil {
				return &RowError{Row: row.Row, Column: colAccounts, Reason: err.Error()}
			}
			newAccounts++
			continue
		}

		if existing.OwnerID != ownerID || existing.BankID != bankID {
			return &RowError{
				Row: row.Row, Column: colAccounts,
				Reason: fmt.Sprintf("номер счёта %q уже принадлежит другому владельцу/банку", number),
			}
		}
		// уже импортировано
	}

	if ownerIsNew && newAccounts == 0 {
		return &RowError{
			Row: row.Row, Column: colAccounts,
			Reason: "нельзя создать нового владельца без хотя бы одного счёта",
		}
	}

	return nil
}

// поиск/создание владельца
func resolveOwner(ctx context.Context, owners OwnerUsecase, row *parsedRow, resolvedGroups map[OwnerKey]int) (id int, isNew bool, err error) {
	existing, err := owners.FindByNameAndCompany(ctx, row.FirstName, row.LastName, row.MiddleName, row.CompanyName)
	if err == nil {
		return existing.ID, false, nil
	}
	if !errors.Is(err, application.ErrNotFound) {
		return 0, false, err
	}

	clientGroupID, ok := resolvedGroups[ownerKeyOf(row)]
	if !ok {
		return 0, false, fmt.Errorf("для нового владельца не выбрана группа компаний")
	}

	middleName, companyName := row.MiddleName, row.CompanyName
	id, err = owners.Create(ctx, row.FirstName, row.LastName, &middleName, &companyName, clientGroupID)
	if err != nil {
		return 0, false, err
	}
	return id, true, nil
}

// поиск банка; автосоздание не выполняется - незнакомое название банка SHALL
// быть ошибкой строки (см. openspec capability owner-import, требование
// "Канонизация и дедуп банка": интерактивное разрешение нового банка в TUI не
// реализуется, строка с неизвестным банком становится обычной построчной
// ошибкой)
func resolveBank(ctx context.Context, banks BankUsecase, rawName string) (int, error) {
	canonical := bankalias.Normalize(rawName)

	existing, err := banks.FindByName(ctx, canonical)
	if err == nil {
		return existing.ID, nil
	}
	if !errors.Is(err, application.ErrNotFound) {
		return 0, err
	}

	return 0, fmt.Errorf("%w: банк %q не найден", application.ErrNotFound, canonical)
}
