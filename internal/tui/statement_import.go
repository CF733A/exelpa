package tui

import (
	"fmt"
	"path/filepath"
	"strings"

	tea "github.com/charmbracelet/bubbletea"

	"exelpa-v2/internal/application"
	"exelpa-v2/internal/statement"
)

// ошибка одного файла пачки импорта выписок
type statementFileError struct {
	path   string
	reason string
}

// накопленный результат обработки пачки (в процессе/итоговый)
type statementBatchResult struct {
	filesProcessed int
	rowsInserted   int
	errors         []statementFileError
}

func (r *statementBatchResult) addFileError(path, reason string) {
	r.errors = append(r.errors, statementFileError{path: filepath.Base(path), reason: reason})
}

// активный блокирующий диалог создания счёта
type statementAccountPending struct {
	FilePath      string
	AccountNumber string
	OwnerID       int
	OwnerLabel    string
	BankHint      string
}

// диалог подтверждения перед запуском импорта выписок (пункт 6 главного меню)
func (m *model) openStatementImportConfirm() (tea.Model, tea.Cmd) {
	m.pendingStatementImport = true
	m.confirm = &confirmModel{
		message: fmt.Sprintf(
			"Импортировать выписки из директории %s?\nОперация необратима: файлы будут перемещены, данные — записаны в БД. (y/n)",
			m.app.StatementFiles.IncomingDir,
		),
	}
	m.mode = modeConfirm
	m.clearStatus()
	return m, nil
}

// запуск импорта выписок: сканирование директории и начало обработки очереди
func (m *model) runStatementImport() (tea.Model, tea.Cmd) {
	m.mode = modeList
	m.confirm = nil

	entries, err := m.app.StatementFiles.ScanEntries()
	if err != nil {
		m.setError(fmt.Errorf("импорт выписок: %w", err))
		return m, nil
	}

	m.statementQueue = entries
	m.statementBatch = &statementBatchResult{}
	return m.advanceStatementQueue()
}

// обработать следующий файл/архив очереди; при паузе на новом счёте
// возвращает управление пользователю, иначе продолжает до конца очереди
func (m *model) advanceStatementQueue() (tea.Model, tea.Cmd) {
	for len(m.statementQueue) > 0 {
		path := m.statementQueue[0]
		m.statementQueue = m.statementQueue[1:]

		if strings.EqualFold(filepath.Ext(path), ".zip") {
			extracted, err := m.app.StatementFiles.ExtractArchive(path)
			if err != nil {
				m.statementBatch.addFileError(path, err.Error())
				if mvErr := m.app.StatementFiles.MoveToErr(path); mvErr != nil {
					m.setError(fmt.Errorf("импорт выписок: %w", mvErr))
					return m, nil
				}
				continue
			}
			if mvErr := m.app.StatementFiles.MoveToArchive(path); mvErr != nil {
				m.setError(fmt.Errorf("импорт выписок: %w", mvErr))
				return m, nil
			}
			// извлечённые xlsx обрабатываются в рамках этой же пачки
			m.statementQueue = append(extracted, m.statementQueue...)
			continue
		}

		return m.processStatementFile(path)
	}

	return m.finishStatementImport()
}

// обработать один xlsx-файл; при обнаружении несуществующего счёта
// показывает блокирующий диалог его создания вместо продолжения очереди
func (m *model) processStatementFile(path string) (tea.Model, tea.Cmd) {
	outcome, pending := m.app.Statement.ProcessFile(m.ctx, path)
	if pending != nil {
		m.statementAccountPending = &statementAccountPending{
			FilePath:      path,
			AccountNumber: pending.AccountNumber,
			OwnerID:       pending.OwnerID,
			OwnerLabel:    pending.OwnerLabel,
			BankHint:      pending.BankHint,
		}
		m.form = newStatementAccountForm(m.app.Banks, pending)
		m.mode = modeForm
		m.clearStatus()
		return m, nil
	}

	m.statementBatch.filesProcessed++
	m.statementBatch.rowsInserted += outcome.RowsInserted
	if outcome.Success() {
		if err := m.app.StatementFiles.MoveToArchive(path); err != nil {
			m.setError(fmt.Errorf("импорт выписок: %w", err))
			return m, nil
		}
	} else {
		m.statementBatch.addFileError(path, outcome.Reason)
		if err := m.app.StatementFiles.MoveToErr(path); err != nil {
			m.setError(fmt.Errorf("импорт выписок: %w", err))
			return m, nil
		}
	}

	return m.advanceStatementQueue()
}

// подтверждение диалога создания счёта: создать счёт и повторно обработать
// тот же файл целиком (уже сохранённые строки идемпотентно не дублируются
// благодаря IdentityHash)
func (m *model) handleStatementAccountFormSubmit(msg formSubmitMsg) (tea.Model, tea.Cmd) {
	pending := m.statementAccountPending
	bankID, err := parseIntField(msg.values, "bank_id")
	if err != nil {
		m.form.err = err.Error()
		return m, nil
	}
	isTransit := msg.values["transit"] == "true"

	if _, err := m.app.Accounts.Create(m.ctx, pending.AccountNumber, pending.OwnerID, bankID, isTransit); err != nil {
		m.form.err = err.Error()
		return m, nil
	}

	filePath := pending.FilePath
	m.statementAccountPending = nil
	m.form = nil
	m.mode = modeList
	return m.processStatementFile(filePath)
}

// отказ в диалоге создания счёта: файл считается ошибочным, обработка пачки
// продолжается со следующего файла
func (m *model) handleStatementAccountDeclined() (tea.Model, tea.Cmd) {
	pending := m.statementAccountPending
	m.statementAccountPending = nil
	m.form = nil
	m.mode = modeList

	m.statementBatch.filesProcessed++
	m.statementBatch.addFileError(pending.FilePath, fmt.Sprintf("счёт %s: создание отклонено администратором", pending.AccountNumber))
	if err := m.app.StatementFiles.MoveToErr(pending.FilePath); err != nil {
		m.setError(fmt.Errorf("импорт выписок: %w", err))
		return m, nil
	}
	return m.advanceStatementQueue()
}

// завершение пачки: публикация результата в Logs, перезагрузка вкладок
func (m *model) finishStatementImport() (tea.Model, tea.Cmd) {
	result := m.statementBatch
	m.statementBatch = nil
	m.statementResult = result
	m.activeTab = tabLogs

	if m.accounts.loaded {
		m.doReload(m.accounts)
	}
	if m.banks.loaded {
		m.doReload(m.banks)
	}
	if m.owners.loaded {
		m.doReload(m.owners)
	}

	if len(result.errors) == 0 {
		m.setStatus(fmt.Sprintf("Импорт выписок завершён: файлов — %d, строк сохранено — %d, ошибок нет", result.filesProcessed, result.rowsInserted), false)
	} else {
		m.setStatus(fmt.Sprintf("Импорт выписок завершён: файлов — %d, строк сохранено — %d, ошибок — %d", result.filesProcessed, result.rowsInserted, len(result.errors)), true)
	}
	return m, nil
}

// мини-форма блокирующего диалога создания счёта: владелец и номер счёта
// уже известны (подставлены в заголовок), явно запрашиваются признак
// транзитности и банк (список существующих банков, без ввода ID вручную)
func newStatementAccountForm(bankSvc *application.BankService, pending *statement.PendingAccount) *formModel {
	f := &formModel{
		title: fmt.Sprintf(
			"Новый счёт %s для владельца %s (банк по формату файла: %s)\nПодтвердите создание счёта:",
			pending.AccountNumber, pending.OwnerLabel, pending.BankHint,
		),
	}
	f.fields = []formField{
		{def: field{key: "bank_id", label: "Bank", required: true, kind: fieldPicker, picker: bankPickerOptions(bankSvc)}},
		{def: field{key: "transit", label: "Transit", kind: fieldBool}},
	}
	return f
}

func (m *model) renderStatementLogs() string {
	if m.statementResult == nil {
		return "Импорт выписок ещё не запускался"
	}
	r := m.statementResult
	var b strings.Builder
	fmt.Fprintf(&b, "Последний импорт выписок: файлов обработано — %d, строк сохранено — %d, ошибок — %d\n", r.filesProcessed, r.rowsInserted, len(r.errors))
	for _, e := range r.errors {
		fmt.Fprintf(&b, "Ошибка импорта выписок, файл: %s, причина: %s\n", e.path, e.reason)
	}
	return strings.TrimRight(b.String(), "\n")
}
