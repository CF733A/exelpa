package tui

import (
	"strconv"
	"strings"

	tea "github.com/charmbracelet/bubbletea"
)

// пункт главного меню
type menuItem struct {
	number int
	label  string
}

var menuItems = []menuItem{
	{1, "Создать группу компаний"},
	{2, "Создать владельца счёта"},
	{3, "Создать банк"},
	{4, "Создание счёта"},
	{5, "Импортировать владельцев счёта"},
	{6, "Импортировать выписки"},
	{7, "Просмотр транзакций"},
	{8, "Выход"},
}

// главное меню
type menuModel struct {
	selected int // индекс в menuItems
}

func newMenuModel() *menuModel {
	return &menuModel{}
}

func (m *menuModel) moveSelection(delta int) {
	m.selected = (m.selected + delta + len(menuItems)) % len(menuItems)
}

func (m *menuModel) View() string {
	var b strings.Builder
	b.WriteString(formTitleStyle.Render("exelpa — главное меню"))
	b.WriteString("\n\n")
	for i, item := range menuItems {
		label := strconv.Itoa(item.number) + ". " + item.label
		if i == m.selected {
			b.WriteString(formFocusedLabelStyle.Render("> " + label))
		} else {
			b.WriteString(formLabelStyle.Render("  " + label))
		}
		b.WriteString("\n")
	}
	b.WriteString("\n1-8: select  ↑/↓: navigate  enter: select  esc: browse tabs")
	return b.String()
}

// обработка клавиш меню; возвращает выбранный пункт (1-8) или 0, если выбор не сделан
func (m *menuModel) handleKey(msg tea.KeyMsg) int {
	switch msg.String() {
	case "up", "shift+tab":
		m.moveSelection(-1)
		return 0
	case "down", "tab":
		m.moveSelection(1)
		return 0
	case "enter":
		return menuItems[m.selected].number
	case "1", "2", "3", "4", "5", "6", "7", "8":
		n, _ := strconv.Atoi(msg.String())
		return n
	}
	return 0
}
