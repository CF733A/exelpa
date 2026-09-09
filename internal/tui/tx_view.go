package tui

import (
	"fmt"
	"sort"
	"strconv"
	"strings"
	"time"

	tea "github.com/charmbracelet/bubbletea"

	"exelpa-v2/internal/application"
)

// размер страницы списка операций (см. capability transaction-viewing)
const txViewPageSize = 20

type txViewStep int

const (
	txViewStepOwner txViewStep = iota
	txViewStepBank
	txViewStepAccount
	txViewStepDates
)

// состояние последовательного фильтра и результата просмотра транзакций
type txViewState struct {
	step txViewStep

	// весь список счетов, снятый один раз при открытии фильтра; используется
	// для каскадного сужения владелец → банк → счёт без повторных запросов
	accounts []application.AccountListItem

	ownerID    int
	ownerLabel string
	bankID     int
	bankLabel  string
	accountID  int
	accountNum string
	isTransit  bool

	from, to time.Time

	page   int
	result application.PagedResult
}

// открыть последовательный фильтр просмотра транзакций (пункт 7 главного меню)
func (m *model) openTxViewFilter() (tea.Model, tea.Cmd) {
	items, err := m.app.Accounts.List(m.ctx)
	if err != nil {
		m.setError(fmt.Errorf("просмотр транзакций: %w", err))
		return m, nil
	}

	m.txView = &txViewState{accounts: items}
	return m.openTxViewOwnerPicker()
}

func (m *model) openTxViewOwnerPicker() (tea.Model, tea.Cmd) {
	seen := map[int]bool{}
	var opts []pickerOption
	for _, it := range m.txView.accounts {
		if seen[it.Account.OwnerID] {
			continue
		}
		seen[it.Account.OwnerID] = true
		opts = append(opts, pickerOption{id: it.Account.OwnerID, title: it.OwnerName})
	}
	sortPickerOptionsByTitle(opts)

	m.txView.step = txViewStepOwner
	m.picker = newPickerModel("Владелец", opts, m.txView.ownerID, "")
	m.picker.setSize(m.width, m.height-6)
	m.mode = modePicker
	m.clearStatus()
	return m, nil
}

func (m *model) openTxViewBankPicker() (tea.Model, tea.Cmd) {
	seen := map[int]bool{}
	var opts []pickerOption
	for _, it := range m.txView.accounts {
		if it.Account.OwnerID != m.txView.ownerID || seen[it.Account.BankID] {
			continue
		}
		seen[it.Account.BankID] = true
		opts = append(opts, pickerOption{id: it.Account.BankID, title: it.BankName})
	}
	sortPickerOptionsByTitle(opts)

	m.txView.step = txViewStepBank
	m.picker = newPickerModel("Банк (счета "+m.txView.ownerLabel+")", opts, m.txView.bankID, "")
	m.picker.setSize(m.width, m.height-6)
	m.mode = modePicker
	m.clearStatus()
	return m, nil
}

func (m *model) openTxViewAccountPicker() (tea.Model, tea.Cmd) {
	var opts []pickerOption
	for _, it := range m.txView.accounts {
		if it.Account.OwnerID != m.txView.ownerID || it.Account.BankID != m.txView.bankID {
			continue
		}
		opts = append(opts, pickerOption{id: it.Account.ID, title: it.Account.Number})
	}
	sortPickerOptionsByTitle(opts)

	m.txView.step = txViewStepAccount
	m.picker = newPickerModel("Счёт", opts, m.txView.accountID, "")
	m.picker.setSize(m.width, m.height-6)
	m.mode = modePicker
	m.clearStatus()
	return m, nil
}

func sortPickerOptionsByTitle(opts []pickerOption) {
	sort.Slice(opts, func(i, j int) bool { return opts[i].title < opts[j].title })
}

// обработка выбора на текущем шаге последовательного фильтра
func (m *model) handleTxViewPickerSelect(msg pickerSelectMsg) (tea.Model, tea.Cmd) {
	switch m.txView.step {
	case txViewStepOwner:
		m.txView.ownerID = msg.id
		m.txView.ownerLabel = msg.label
		m.picker = nil
		return m.openTxViewBankPicker()
	case txViewStepBank:
		m.txView.bankID = msg.id
		m.txView.bankLabel = msg.label
		m.picker = nil
		return m.openTxViewAccountPicker()
	case txViewStepAccount:
		m.txView.accountID = msg.id
		m.txView.accountNum = msg.label
		for _, it := range m.txView.accounts {
			if it.Account.ID == msg.id {
				m.txView.isTransit = it.Account.IsTransit
				break
			}
		}
		m.picker = nil
		return m.openTxViewDateForm()
	}
	return m, nil
}

// отмена (Esc) на любом шаге фильтра или формы периода — возврат к меню
// без запуска просмотра
func (m *model) handleTxViewCancel() (tea.Model, tea.Cmd) {
	m.txView = nil
	m.picker = nil
	m.form = nil
	m.mode = modeMenu
	return m, nil
}

// форма ввода периода (последний обязательный шаг фильтра)
func (m *model) openTxViewDateForm() (tea.Model, tea.Cmd) {
	m.txView.step = txViewStepDates

	fromInput := newTextInput()
	fromInput.CharLimit = 8
	fromInput.Placeholder = "ДДММГГГГ"
	fromInput.Focus()

	toInput := newTextInput()
	toInput.CharLimit = 8
	toInput.Placeholder = "ДДММГГГГ"

	f := &formModel{
		title: fmt.Sprintf(
			"Период операций — счёт %s (%s / %s)\nВведите даты в формате ДДММГГГГ (без разделителей):",
			m.txView.accountNum, m.txView.ownerLabel, m.txView.bankLabel,
		),
		fields: []formField{
			{def: field{key: "from", label: "Дата от", required: true, kind: fieldText}, input: fromInput},
			{def: field{key: "to", label: "Дата до", required: true, kind: fieldText}, input: toInput},
		},
	}
	m.form = f
	m.mode = modeForm
	m.clearStatus()
	return m, nil
}

// отправка формы периода: разбор дат и запуск просмотра первой страницы
func (m *model) handleTxViewDateSubmit(msg formSubmitMsg) (tea.Model, tea.Cmd) {
	from, err := parseDDMMYYYY(msg.values["from"])
	if err != nil {
		m.form.err = "Дата от: " + err.Error()
		return m, nil
	}
	to, err := parseDDMMYYYY(msg.values["to"])
	if err != nil {
		m.form.err = "Дата до: " + err.Error()
		return m, nil
	}

	m.txView.from = from
	m.txView.to = to
	m.txView.page = 1
	m.form = nil
	return m.loadTxViewPage()
}

// разбор даты в формате ДДММГГГГ (8 цифр без разделителей)
func parseDDMMYYYY(raw string) (time.Time, error) {
	s := strings.TrimSpace(raw)
	if len(s) != 8 {
		return time.Time{}, fmt.Errorf("ожидается 8 цифр в формате ДДММГГГГ")
	}
	for _, r := range s {
		if r < '0' || r > '9' {
			return time.Time{}, fmt.Errorf("ожидается 8 цифр в формате ДДММГГГГ")
		}
	}

	day, _ := strconv.Atoi(s[0:2])
	month, _ := strconv.Atoi(s[2:4])
	year, _ := strconv.Atoi(s[4:8])

	t := time.Date(year, time.Month(month), day, 0, 0, 0, 0, time.UTC)
	if t.Year() != year || int(t.Month()) != month || t.Day() != day {
		return time.Time{}, fmt.Errorf("некорректная дата")
	}
	return t, nil
}

// загрузить/перезагрузить текущую страницу результата просмотра
func (m *model) loadTxViewPage() (tea.Model, tea.Cmd) {
	result, err := m.app.TransactionView.View(
		m.ctx, m.txView.accountID, m.txView.isTransit, m.txView.from, m.txView.to, m.txView.page,
	)
	if err != nil {
		m.setError(fmt.Errorf("просмотр транзакций: %w", err))
		m.txView = nil
		m.mode = modeMenu
		return m, nil
	}

	m.txView.result = result
	m.mode = modeTxViewResult
	m.clearStatus()
	return m, nil
}

func (m *model) txViewMaxPage() int {
	if m.txView.result.Total == 0 {
		return 1
	}
	return (m.txView.result.Total + txViewPageSize - 1) / txViewPageSize
}

func (m *model) txViewNextPage() (tea.Model, tea.Cmd) {
	if m.txView.page >= m.txViewMaxPage() {
		return m, nil
	}
	m.txView.page++
	return m.loadTxViewPageRows()
}

func (m *model) txViewPrevPage() (tea.Model, tea.Cmd) {
	if m.txView.page <= 1 {
		return m, nil
	}
	m.txView.page--
	return m.loadTxViewPageRows()
}

// loadTxViewPageRows обновляет только строки текущей страницы (без
// пересчёта Total/DebitSum/CreditSum) — используется при переключении
// страниц уже открытой выборки; метрики остаются от исходного loadTxViewPage
func (m *model) loadTxViewPageRows() (tea.Model, tea.Cmd) {
	rows, err := m.app.TransactionView.Rows(
		m.ctx, m.txView.accountID, m.txView.isTransit, m.txView.from, m.txView.to, m.txView.page,
	)
	if err != nil {
		m.setError(fmt.Errorf("просмотр транзакций: %w", err))
		return m, nil
	}
	m.txView.result.Rows = rows
	return m, nil
}

func (m *model) renderTxViewResult() string {
	tv := m.txView
	var b strings.Builder

	b.WriteString(formTitleStyle.Render("Просмотр транзакций"))
	b.WriteString("\n")
	fmt.Fprintf(&b, "Владелец: %s   Банк: %s   Счёт: %s\n", tv.ownerLabel, tv.bankLabel, tv.accountNum)
	fmt.Fprintf(&b, "Период: %s — %s\n\n", tv.from.Format("02.01.2006"), tv.to.Format("02.01.2006"))

	fmt.Fprintf(&b, "Суммарный Debit: %s ₽   Суммарный Credit: %s ₽\n", formatKopecks(tv.result.DebitSum), formatKopecks(tv.result.CreditSum))
	fmt.Fprintf(&b, "Всего записей: %d\n\n", tv.result.Total)

	if len(tv.result.Rows) == 0 {
		b.WriteString("Операций, подходящих под фильтры, не найдено\n")
	} else {
		for _, r := range tv.result.Rows {
			fmt.Fprintf(&b, "%s  %-15s  %-25s  D: %12s  C: %12s  %s\n",
				r.Date.Format("02.01.2006"),
				truncateText(r.DocumentNumber, 15),
				truncateText(r.CounterpartyName, 25),
				formatKopecks(r.DebitAmount),
				formatKopecks(r.CreditAmount),
				r.Purpose,
			)
		}
	}

	fmt.Fprintf(&b, "\nСтраница %d из %d\n", tv.page, m.txViewMaxPage())
	b.WriteString("\n←/p: пред. страница  →/n: след. страница  esc: меню")
	return b.String()
}

// сумма в минимальных единицах валюты (копейках) в виде рублёвой строки
func formatKopecks(v int64) string {
	sign := ""
	if v < 0 {
		sign = "-"
		v = -v
	}
	return fmt.Sprintf("%s%d.%02d", sign, v/100, v%100)
}

func truncateText(s string, maxLen int) string {
	r := []rune(s)
	if len(r) <= maxLen {
		return s
	}
	if maxLen <= 1 {
		return string(r[:maxLen])
	}
	return string(r[:maxLen-1]) + "…"
}
