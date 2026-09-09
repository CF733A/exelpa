package tui

import (
	"strconv"
	"strings"

	"github.com/charmbracelet/bubbles/textinput"
	tea "github.com/charmbracelet/bubbletea"
)

func newTextInput() textinput.Model {
	ti := textinput.New()
	ti.CharLimit = 128
	ti.Width = 40
	return ti
}

// строка формы
type formField struct {
	def         field
	input       textinput.Model
	boolVal     bool
	pickerID    int    // id выбора
	pickerLabel string // подпись выбора
}

// форма
type formModel struct {
	title     string
	fields    []formField
	focus     int
	err       string
	editingID int // 0 = создание
}

// форма отправлена
type formSubmitMsg struct {
	values    map[string]string
	editingID int
}

// форма отменена
type formCancelMsg struct{}

func (f *formModel) Init() tea.Cmd { return nil }

func (f *formModel) Update(msg tea.Msg) (*formModel, tea.Cmd) {
	keyMsg, ok := msg.(tea.KeyMsg)
	if !ok {
		return f, nil
	}

	switch keyMsg.String() {
	case "esc":
		return f, func() tea.Msg { return formCancelMsg{} }
	case "up", "shift+tab":
		f.moveFocus(-1)
		return f, nil
	case "down", "tab":
		f.moveFocus(1)
		return f, nil
	case "enter":
		return f, f.submit()
	case " ":
		if f.fields[f.focus].def.kind == fieldBool {
			f.fields[f.focus].boolVal = !f.fields[f.focus].boolVal
			return f, nil
		}
	}

	if f.fields[f.focus].def.kind == fieldText {
		var cmd tea.Cmd
		f.fields[f.focus].input, cmd = f.fields[f.focus].input.Update(keyMsg)
		return f, cmd
	}
	return f, nil
}

// текущее поле
func (f *formModel) focusedField() *formField {
	return &f.fields[f.focus]
}

func (f *formModel) moveFocus(delta int) {
	if f.fields[f.focus].def.kind == fieldText {
		f.fields[f.focus].input.Blur()
	}
	f.focus = (f.focus + delta + len(f.fields)) % len(f.fields)
	if f.fields[f.focus].def.kind == fieldText {
		f.fields[f.focus].input.Focus()
	}
}

func (f *formModel) submit() tea.Cmd {
	values := make(map[string]string, len(f.fields))
	for _, ff := range f.fields {
		switch ff.def.kind {
		case fieldBool:
			values[ff.def.key] = strconv.FormatBool(ff.boolVal)
		case fieldPicker:
			if ff.def.required && ff.pickerID == 0 {
				f.err = ff.def.label + " is required"
				return nil
			}
			values[ff.def.key] = strconv.Itoa(ff.pickerID)
		default:
			v := strings.TrimSpace(ff.input.Value())
			if ff.def.required && v == "" {
				f.err = ff.def.label + " is required"
				return nil
			}
			values[ff.def.key] = v
		}
	}
	f.err = ""
	editingID := f.editingID
	return func() tea.Msg { return formSubmitMsg{values: values, editingID: editingID} }
}

func (f *formModel) View() string {
	var b strings.Builder
	b.WriteString(formTitleStyle.Render(f.title))
	b.WriteString("\n")

	for i, ff := range f.fields {
		label := formLabelStyle
		if i == f.focus {
			label = formFocusedLabelStyle
		}
		b.WriteString(label.Render(ff.def.label + ":"))
		switch ff.def.kind {
		case fieldBool:
			mark := "[ ]"
			if ff.boolVal {
				mark = "[x]"
			}
			b.WriteString(" " + mark + " (space to toggle)")
		case fieldPicker:
			display := ff.pickerLabel
			if display == "" {
				display = "(not selected)"
			}
			b.WriteString(" " + display + " (enter to choose)")
		default:
			b.WriteString(" " + ff.input.View())
		}
		b.WriteString("\n")
	}

	if f.err != "" {
		b.WriteString("\n" + errorStyle.Render("Error: "+f.err))
	}
	b.WriteString("\n\ntab/shift+tab: move  space: toggle  enter: submit/choose  esc: cancel")
	return b.String()
}
