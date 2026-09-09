package tui

import (
	"strings"

	"github.com/charmbracelet/bubbles/list"
	tea "github.com/charmbracelet/bubbletea"
)

// вариант выбора
type pickerOption struct {
	id       int
	title    string
	isCreate bool // синтетический пункт "создать новую запись"
}

func (o pickerOption) Title() string       { return o.title }
func (o pickerOption) Description() string { return "" }
func (o pickerOption) FilterValue() string { return o.title }

// экран выбора
type pickerModel struct {
	lst list.Model
}

// выбор сделан
type pickerSelectMsg struct {
	id    int
	label string
}

// выбор отменён
type pickerCancelMsg struct{}

// выбран пункт создания новой записи
type pickerCreateMsg struct{}

// createLabel: если непусто, в конец списка добавляется синтетический пункт создания новой
// записи (в конец, а не в начало, чтобы курсор по умолчанию не попадал на "создать",
// а оставался на первой существующей записи, если она есть)
func newPickerModel(title string, opts []pickerOption, selectedID int, createLabel string) *pickerModel {
	if createLabel != "" {
		opts = append(append([]pickerOption{}, opts...), pickerOption{title: createLabel, isCreate: true})
	}

	items := make([]list.Item, len(opts))
	for i, o := range opts {
		items[i] = o
	}
	delegate := list.NewDefaultDelegate()
	l := list.New(items, delegate, 0, 0)
	l.Title = title
	l.SetShowHelp(false)
	l.SetShowStatusBar(false)
	l.SetFilteringEnabled(false)

	for i, o := range opts {
		if !o.isCreate && o.id == selectedID {
			l.Select(i)
			break
		}
	}

	return &pickerModel{lst: l}
}

func (p *pickerModel) setSize(width, height int) {
	p.lst.SetSize(width, height)
}

func (p *pickerModel) Update(msg tea.Msg) (*pickerModel, tea.Cmd) {
	if keyMsg, ok := msg.(tea.KeyMsg); ok {
		switch keyMsg.String() {
		case "esc":
			return p, func() tea.Msg { return pickerCancelMsg{} }
		case "enter":
			item := p.lst.SelectedItem()
			if item == nil {
				return p, nil
			}
			opt := item.(pickerOption)
			if opt.isCreate {
				return p, func() tea.Msg { return pickerCreateMsg{} }
			}
			return p, func() tea.Msg { return pickerSelectMsg{id: opt.id, label: opt.title} }
		}
	}
	var cmd tea.Cmd
	p.lst, cmd = p.lst.Update(msg)
	return p, cmd
}

func (p *pickerModel) View() string {
	var b strings.Builder
	b.WriteString(p.lst.View())
	b.WriteString("\n↑/↓: navigate  enter: select  esc: cancel")
	return b.String()
}
