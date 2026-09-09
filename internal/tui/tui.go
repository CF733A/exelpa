// tui
package tui

import (
	"context"
	"fmt"
	"strings"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"

	"exelpa-v2/internal/importer"
	"exelpa-v2/internal/run"
)

type tabID int

const (
	tabAccounts tabID = iota
	tabBanks
	tabOwners
	tabGroups
	tabLogs
	tabCount
)

var tabNames = [tabCount]string{"Accounts", "Banks", "Owners", "Groups", "Logs"}

type mode int

const (
	modeList mode = iota
	modeForm
	modeConfirm
	modePicker
	modeQuickCreate
	modeMenu
	modeTxViewResult
)

// корневая модель
type model struct {
	ctx context.Context
	app *run.App

	activeTab tabID
	mode      mode

	accounts *entityTab
	banks    *entityTab
	owners   *entityTab
	groups   *entityTab

	form    *formModel
	confirm *confirmModel
	formTab *entityTab

	picker           *pickerModel
	pickerFieldIndex int
	pickerForImport  bool

	quickCreate *quickCreateModel

	menu *menuModel

	pendingImport  bool
	importResult   *importer.Result
	importPending  []importer.OwnerKey
	importIndex    int
	importResolved map[importer.OwnerKey]int

	pendingStatementImport  bool
	statementQueue          []string
	statementBatch          *statementBatchResult
	statementResult         *statementBatchResult
	statementAccountPending *statementAccountPending

	txView *txViewState

	width, height int
	statusMsg     string
	statusErr     bool
}

// запуск tui
func Run(ctx context.Context, app *run.App) error {
	m := newModel(ctx, app)
	p := tea.NewProgram(m, tea.WithAltScreen())
	_, err := p.Run()
	return err
}

func newModel(ctx context.Context, app *run.App) *model {
	return &model{
		ctx:      ctx,
		app:      app,
		mode:     modeMenu,
		menu:     newMenuModel(),
		accounts: newAccountsTab(app.Accounts, app.Owners, app.Banks),
		banks:    newBanksTab(app.Banks),
		owners:   newOwnersTab(app.Owners, app.ClientGroups),
		groups:   newGroupsTab(app.ClientGroups),
	}
}

func (m *model) Init() tea.Cmd {
	m.ensureLoaded()
	return nil
}

func (m *model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.width, m.height = msg.Width, msg.Height
		m.resize()
		return m, nil
	case tea.KeyMsg:
		return m.handleKey(msg)
	case formSubmitMsg:
		if m.txView != nil {
			return m.handleTxViewDateSubmit(msg)
		}
		if m.statementAccountPending != nil {
			return m.handleStatementAccountFormSubmit(msg)
		}
		return m.handleFormSubmit(msg)
	case formCancelMsg:
		if m.txView != nil {
			return m.handleTxViewCancel()
		}
		if m.statementAccountPending != nil {
			return m.handleStatementAccountDeclined()
		}
		m.mode = modeList
		m.form = nil
		return m, nil
	case confirmYesMsg:
		return m.handleConfirmYes(msg)
	case confirmNoMsg:
		m.mode = modeList
		m.confirm = nil
		m.pendingImport = false
		m.pendingStatementImport = false
		return m, nil
	case pickerSelectMsg:
		if m.txView != nil {
			return m.handleTxViewPickerSelect(msg)
		}
		if m.pickerForImport {
			return m.handleImportGroupResolved(msg.id)
		}
		return m.handlePickerSelect(msg)
	case pickerCancelMsg:
		if m.txView != nil {
			return m.handleTxViewCancel()
		}
		if m.pickerForImport {
			return m.handleImportGroupSkipped()
		}
		m.mode = modeForm
		m.picker = nil
		return m, nil
	case pickerCreateMsg:
		return m.openQuickCreate()
	case quickCreateSubmitMsg:
		return m.handleQuickCreateSubmit(msg)
	case quickCreateCancelMsg:
		m.mode = modePicker
		m.quickCreate = nil
		return m, nil
	}
	return m, nil
}

func (m *model) handleKey(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	if msg.String() == "ctrl+c" {
		return m, tea.Quit
	}

	switch m.mode {
	case modeForm:
		if msg.String() == "enter" && m.form.focusedField().def.kind == fieldPicker {
			return m.openPicker()
		}
		var cmd tea.Cmd
		m.form, cmd = m.form.Update(msg)
		return m, cmd
	case modeConfirm:
		return m, m.confirm.Update(msg)
	case modePicker:
		var cmd tea.Cmd
		m.picker, cmd = m.picker.Update(msg)
		return m, cmd
	case modeQuickCreate:
		var cmd tea.Cmd
		m.quickCreate, cmd = m.quickCreate.Update(msg)
		return m, cmd
	case modeTxViewResult:
		switch msg.String() {
		case "q":
			return m, tea.Quit
		case "esc":
			m.txView = nil
			m.mode = modeMenu
			return m, nil
		case "right", "n":
			return m.txViewNextPage()
		case "left", "p":
			return m.txViewPrevPage()
		}
		return m, nil
	case modeMenu:
		if msg.String() == "q" {
			return m, tea.Quit
		}
		if msg.String() == "esc" {
			m.mode = modeList
			return m, nil
		}
		if n := m.menu.handleKey(msg); n != 0 {
			return m.selectMenuItem(n)
		}
		return m, nil
	}

	switch msg.String() {
	case "q":
		return m, tea.Quit
	case "esc":
		m.mode = modeMenu
		return m, nil
	case "left", "shift+tab":
		m.activeTab = (m.activeTab - 1 + tabCount) % tabCount
		m.ensureLoaded()
		return m, nil
	case "right", "tab":
		m.activeTab = (m.activeTab + 1) % tabCount
		m.ensureLoaded()
		return m, nil
	case "i":
		return m.openImportConfirm()
	case "n":
		return m.openCreateForm()
	case "e":
		return m.openEditForm()
	case "d":
		return m.openDeleteConfirm()
	case "r":
		m.reloadCurrent()
		return m, nil
	}

	if t := m.currentTab(); t != nil {
		var cmd tea.Cmd
		t.lst, cmd = t.lst.Update(msg)
		return m, cmd
	}
	return m, nil
}

// применить выбор пункта главного меню
func (m *model) selectMenuItem(n int) (tea.Model, tea.Cmd) {
	switch n {
	case 1:
		m.activeTab = tabGroups
		m.ensureLoaded()
		return m.openCreateForm()
	case 2:
		m.activeTab = tabOwners
		m.ensureLoaded()
		return m.openCreateForm()
	case 3:
		m.activeTab = tabBanks
		m.ensureLoaded()
		return m.openCreateForm()
	case 4:
		m.activeTab = tabAccounts
		m.ensureLoaded()
		return m.openCreateForm()
	case 5:
		return m.openImportConfirm()
	case 6:
		return m.openStatementImportConfirm()
	case 7:
		return m.openTxViewFilter()
	case 8:
		return m, tea.Quit
	}
	return m, nil
}

func (m *model) currentTab() *entityTab {
	switch m.activeTab {
	case tabAccounts:
		return m.accounts
	case tabBanks:
		return m.banks
	case tabOwners:
		return m.owners
	case tabGroups:
		return m.groups
	default:
		return nil
	}
}

func (m *model) ensureLoaded() {
	t := m.currentTab()
	if t == nil || t.loaded {
		return
	}
	m.doReload(t)
}

func (m *model) reloadCurrent() {
	if t := m.currentTab(); t != nil {
		m.doReload(t)
	}
}

func (m *model) doReload(t *entityTab) {
	if err := t.reload(m.ctx); err != nil {
		m.setError(fmt.Errorf("load %s: %w", strings.ToLower(t.name), err))
		return
	}
}

func (m *model) openCreateForm() (tea.Model, tea.Cmd) {
	t := m.currentTab()
	if t == nil {
		return m, nil
	}
	m.formTab = t
	m.form = t.newForm(nil)
	m.mode = modeForm
	m.clearStatus()
	return m, nil
}

func (m *model) openEditForm() (tea.Model, tea.Cmd) {
	t := m.currentTab()
	if t == nil {
		return m, nil
	}
	rec, ok := t.selected()
	if !ok {
		return m, nil
	}
	m.formTab = t
	m.form = t.newForm(&rec)
	m.mode = modeForm
	m.clearStatus()
	return m, nil
}

func (m *model) openDeleteConfirm() (tea.Model, tea.Cmd) {
	t := m.currentTab()
	if t == nil {
		return m, nil
	}
	rec, ok := t.selected()
	if !ok {
		return m, nil
	}

	singular := strings.ToLower(strings.TrimSuffix(t.name, "s"))
	message := fmt.Sprintf("Delete %s #%d? (y/n)", singular, rec.id)
	switch m.activeTab {
	case tabOwners, tabBanks:
		if count := m.countLinkedAccounts(rec.id); count > 0 {
			message = fmt.Sprintf(
				"Delete %s #%d? %d linked account(s) will be deleted too (cascade). (y/n)",
				singular, rec.id, count,
			)
		}
	case tabGroups:
		if count := m.countLinkedOwners(rec.id); count > 0 {
			message = fmt.Sprintf(
				"Delete %s #%d? %d owner(s) (and their accounts) will be deleted too (cascade). (y/n)",
				singular, rec.id, count,
			)
		}
	}

	m.formTab = t
	m.confirm = &confirmModel{message: message, targetID: rec.id}
	m.mode = modeConfirm
	m.clearStatus()
	return m, nil
}

// подсчёт связанных счетов
func (m *model) countLinkedAccounts(id int) int {
	items, err := m.app.Accounts.List(m.ctx)
	if err != nil {
		return 0
	}
	count := 0
	for _, it := range items {
		switch m.activeTab {
		case tabOwners:
			if it.Account.OwnerID == id {
				count++
			}
		case tabBanks:
			if it.Account.BankID == id {
				count++
			}
		}
	}
	return count
}

// подсчёт владельцев, ссылающихся на группу компаний
func (m *model) countLinkedOwners(groupID int) int {
	owners, err := m.app.Owners.List(m.ctx)
	if err != nil {
		return 0
	}
	count := 0
	for _, o := range owners {
		if o.ClientGroupID == groupID {
			count++
		}
	}
	return count
}

// открыть выбор
func (m *model) openPicker() (tea.Model, tea.Cmd) {
	fieldIndex := m.form.focus
	def := m.form.fields[fieldIndex].def

	opts, err := def.picker(m.ctx)
	if err != nil {
		m.setError(fmt.Errorf("load %s options: %w", strings.ToLower(def.label), err))
		return m, nil
	}

	m.pickerFieldIndex = fieldIndex
	m.picker = newPickerModel("Select "+def.label, opts, m.form.fields[fieldIndex].pickerID, def.createLabel)
	m.picker.setSize(m.width, m.height-6)
	m.mode = modePicker
	m.clearStatus()
	return m, nil
}

// открыть мини-форму создания новой записи из picker-поля
func (m *model) openQuickCreate() (tea.Model, tea.Cmd) {
	title := "Create Client group"
	if !m.pickerForImport {
		title = "Create " + m.form.fields[m.pickerFieldIndex].def.label
	}
	m.quickCreate = newQuickCreateModel(title)
	m.mode = modeQuickCreate
	m.clearStatus()
	return m, nil
}

func (m *model) handleQuickCreateSubmit(msg quickCreateSubmitMsg) (tea.Model, tea.Cmd) {
	if m.pickerForImport {
		id, err := m.app.ClientGroups.Create(m.ctx, msg.name)
		if err != nil {
			m.quickCreate.err = err.Error()
			return m, nil
		}
		m.quickCreate = nil
		m.picker = nil
		return m.resolveCurrentImportOwner(id)
	}

	def := m.form.fields[m.pickerFieldIndex].def

	id, label, err := def.create(m.ctx, msg.name)
	if err != nil {
		m.quickCreate.err = err.Error()
		return m, nil
	}

	m.form.fields[m.pickerFieldIndex].pickerID = id
	m.form.fields[m.pickerFieldIndex].pickerLabel = label
	m.mode = modeForm
	m.quickCreate = nil
	m.picker = nil
	return m, nil
}

func (m *model) handlePickerSelect(msg pickerSelectMsg) (tea.Model, tea.Cmd) {
	m.form.fields[m.pickerFieldIndex].pickerID = msg.id
	m.form.fields[m.pickerFieldIndex].pickerLabel = msg.label
	m.mode = modeForm
	m.picker = nil
	return m, nil
}

func (m *model) handleFormSubmit(msg formSubmitMsg) (tea.Model, tea.Cmd) {
	t := m.formTab
	var err error
	if msg.editingID == 0 {
		_, err = t.create(m.ctx, msg.values)
	} else {
		err = t.update(m.ctx, msg.editingID, msg.values)
	}
	if err != nil {
		m.form.err = err.Error()
		return m, nil
	}

	m.mode = modeList
	m.form = nil
	m.doReload(t)
	m.setStatus(t.name+" saved", false)
	return m, nil
}

func (m *model) handleConfirmYes(msg confirmYesMsg) (tea.Model, tea.Cmd) {
	if m.pendingImport {
		m.pendingImport = false
		return m.runImport()
	}
	if m.pendingStatementImport {
		m.pendingStatementImport = false
		return m.runStatementImport()
	}

	t := m.formTab
	m.mode = modeList
	m.confirm = nil

	if err := t.remove(m.ctx, msg.targetID); err != nil {
		m.setError(fmt.Errorf("delete: %w", err))
		return m, nil
	}

	m.doReload(t)
	// каскадное удаление
	if t != m.accounts && m.accounts.loaded {
		m.doReload(m.accounts)
	}
	m.setStatus("Deleted", false)
	return m, nil
}

func (m *model) setStatus(msg string, isErr bool) {
	m.statusMsg = msg
	m.statusErr = isErr
}

func (m *model) setError(err error) {
	m.setStatus(err.Error(), true)
}

func (m *model) clearStatus() {
	m.statusMsg = ""
	m.statusErr = false
}

func (m *model) resize() {
	listWidth := m.width / 3
	if listWidth < 20 {
		listWidth = 20
	}
	contentHeight := m.height - 6
	if contentHeight < 5 {
		contentHeight = 5
	}
	m.accounts.setSize(listWidth, contentHeight)
	m.banks.setSize(listWidth, contentHeight)
	m.owners.setSize(listWidth, contentHeight)
	m.groups.setSize(listWidth, contentHeight)
	if m.picker != nil {
		m.picker.setSize(m.width, contentHeight)
	}
}

func (m *model) View() string {
	if m.width == 0 {
		return "loading..."
	}

	if m.mode == modeMenu {
		return m.menu.View() + "\n" + m.renderStatusBar()
	}

	tabBar := m.renderTabs()

	var body string
	switch m.mode {
	case modeForm:
		body = m.form.View()
	case modeConfirm:
		body = m.confirm.View()
	case modePicker:
		body = m.picker.View()
	case modeQuickCreate:
		body = m.quickCreate.View()
	case modeTxViewResult:
		body = m.renderTxViewResult()
	default:
		body = m.renderListAndDetail()
	}

	return tabBar + "\n" + body + "\n" + m.renderStatusBar()
}

func (m *model) renderTabs() string {
	parts := make([]string, len(tabNames))
	for i, name := range tabNames {
		style := tabStyle
		if tabID(i) == m.activeTab {
			style = activeTabStyle
		}
		parts[i] = style.Render(name)
	}
	return tabBarStyle.Width(m.width).Render(lipgloss.JoinHorizontal(lipgloss.Top, parts...))
}

func (m *model) renderListAndDetail() string {
	if m.activeTab == tabLogs {
		return placeholderStyle.Width(m.width).Render(m.renderLogs())
	}

	t := m.currentTab()
	listView := listPaneStyle.Render(t.lst.View())
	rec, ok := t.selected()
	detailView := detailPaneStyle.Render(detailTitleStyle.Render("Details") + "\n\n" + renderDetail(rec, ok))
	return lipgloss.JoinHorizontal(lipgloss.Top, listView, detailView)
}

func (m *model) renderStatusBar() string {
	if m.mode == modeMenu {
		return statusBarStyle.Width(m.width).Render("esc: browse tabs  q: quit")
	}

	help := "esc: menu  tab/shift+tab: switch tab  ↑/↓: navigate  n: new  e: edit  d: delete  i: import  q: quit"
	if m.currentTab() == nil {
		help = "esc: menu  tab/shift+tab: switch tab  i: import  q: quit"
	}

	line := help
	if m.statusMsg != "" {
		style := statusBarStyle
		if m.statusErr {
			style = errorStyle
		}
		line = style.Render(m.statusMsg) + "  |  " + help
	}
	return statusBarStyle.Width(m.width).Render(line)
}
