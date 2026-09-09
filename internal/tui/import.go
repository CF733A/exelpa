package tui

import (
	"fmt"
	"strings"

	tea "github.com/charmbracelet/bubbletea"

	"exelpa-v2/internal/importer"
)

// путь к файлу импорта
const importFilePath = "storage/incoming/acc_owners/owners.xlsx"

// диалог перед импортом
func (m *model) openImportConfirm() (tea.Model, tea.Cmd) {
	m.pendingImport = true
	m.confirm = &confirmModel{
		message: fmt.Sprintf("Импортировать владельцев и счета из файла %s?\nОперация необратима. (y/n)", importFilePath),
	}
	m.mode = modeConfirm
	m.clearStatus()
	return m, nil
}

// запуск импорта
func (m *model) runImport() (tea.Model, tea.Cmd) {
	m.mode = modeList
	m.confirm = nil

	pending, err := m.app.Import.ScanNewOwners(m.ctx, importFilePath)
	if err != nil {
		m.setError(fmt.Errorf("import: %w", err))
		return m, nil
	}

	if len(pending) == 0 {
		return m.commitImport(nil)
	}

	m.importPending = pending
	m.importIndex = 0
	m.importResolved = make(map[importer.OwnerKey]int, len(pending))
	return m.openImportGroupPicker()
}

// открыть выбор/создание группы компаний для очередного нового владельца из импорта
func (m *model) openImportGroupPicker() (tea.Model, tea.Cmd) {
	opts, err := groupPickerOptions(m.app.ClientGroups)(m.ctx)
	if err != nil {
		m.setError(fmt.Errorf("import: %w", err))
		return m, nil
	}

	key := m.importPending[m.importIndex]
	title := fmt.Sprintf("Client group for new owner: %s", importOwnerLabel(key))
	m.pickerForImport = true
	m.picker = newPickerModel(title, opts, 0, "+ Create new group")
	m.picker.setSize(m.width, m.height-6)
	m.mode = modePicker
	m.clearStatus()
	return m, nil
}

// выбрана существующая группа для текущего нового владельца
func (m *model) handleImportGroupResolved(groupID int) (tea.Model, tea.Cmd) {
	return m.resolveCurrentImportOwner(groupID)
}

// выбор группы для текущего нового владельца отменён — владелец останется ошибкой строки
func (m *model) handleImportGroupSkipped() (tea.Model, tea.Cmd) {
	m.picker = nil
	return m.advanceImportResolution()
}

func (m *model) resolveCurrentImportOwner(groupID int) (tea.Model, tea.Cmd) {
	key := m.importPending[m.importIndex]
	m.importResolved[key] = groupID
	m.picker = nil
	return m.advanceImportResolution()
}

func (m *model) advanceImportResolution() (tea.Model, tea.Cmd) {
	m.importIndex++
	if m.importIndex >= len(m.importPending) {
		m.pickerForImport = false
		return m.commitImport(m.importResolved)
	}
	return m.openImportGroupPicker()
}

// сборка отображаемого названия нового владельца для заголовка выбора группы
func importOwnerLabel(key importer.OwnerKey) string {
	name := strings.TrimSpace(fmt.Sprintf("%s %s", key.LastName, key.FirstName))
	if name != "" {
		return name
	}
	return key.CompanyName
}

// коммит импорта: транзакционная обработка всех строк с уже разрешёнными группами
func (m *model) commitImport(resolvedGroups map[importer.OwnerKey]int) (tea.Model, tea.Cmd) {
	m.pickerForImport = false
	m.importPending = nil
	m.importIndex = 0
	m.importResolved = nil

	result, err := m.app.Import.RunFile(m.ctx, importFilePath, resolvedGroups)
	if err != nil {
		m.mode = modeList
		m.setError(fmt.Errorf("import: %w", err))
		return m, nil
	}

	m.mode = modeList
	m.importResult = result
	m.activeTab = tabLogs

	// обновить кэш вкладок
	if m.owners.loaded {
		m.doReload(m.owners)
	}
	if m.banks.loaded {
		m.doReload(m.banks)
	}
	if m.accounts.loaded {
		m.doReload(m.accounts)
	}
	if m.groups.loaded {
		m.doReload(m.groups)
	}

	if len(result.Errors) == 0 {
		m.setStatus(fmt.Sprintf("Импорт завершён: обработано строк — %d, ошибок нет", result.RowsProcessed), false)
	} else {
		m.setStatus(fmt.Sprintf("Импорт завершён: обработано строк — %d, ошибок — %d", result.RowsProcessed, len(result.Errors)), true)
	}
	return m, nil
}

// рендер логов: результат импорта владельцев и результат импорта выписок
// отображаются раздельно, каждый в своей секции
func (m *model) renderLogs() string {
	var b strings.Builder

	if m.importResult == nil {
		b.WriteString(logsPlaceholderText)
	} else if len(m.importResult.Errors) == 0 {
		fmt.Fprintf(&b, "Последний импорт владельцев: обработано строк — %d, ошибок нет", m.importResult.RowsProcessed)
	} else {
		fmt.Fprintf(&b, "Последний импорт владельцев: обработано строк — %d, ошибок — %d\n\n", m.importResult.RowsProcessed, len(m.importResult.Errors))
		for _, e := range m.importResult.Errors {
			fmt.Fprintf(&b, "Ошибка при парсинге, строка:%d, колонка:%d, причина: %s\n", e.Row, e.Column, e.Reason)
		}
	}

	b.WriteString("\n\n")
	b.WriteString(m.renderStatementLogs())

	return strings.TrimRight(b.String(), "\n")
}
