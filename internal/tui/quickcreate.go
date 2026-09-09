package tui

import (
	"strings"

	"github.com/charmbracelet/bubbles/textinput"
	tea "github.com/charmbracelet/bubbletea"
)

// мини-форма создания новой записи прямо из picker-поля (например, новой группы компаний)
type quickCreateModel struct {
	title string
	input textinput.Model
	err   string
}

// название введено и подтверждено
type quickCreateSubmitMsg struct{ name string }

// отменено
type quickCreateCancelMsg struct{}

func newQuickCreateModel(title string) *quickCreateModel {
	input := newTextInput()
	input.Focus()
	return &quickCreateModel{title: title, input: input}
}

func (c *quickCreateModel) Update(msg tea.KeyMsg) (*quickCreateModel, tea.Cmd) {
	switch msg.String() {
	case "esc":
		return c, func() tea.Msg { return quickCreateCancelMsg{} }
	case "enter":
		name := strings.TrimSpace(c.input.Value())
		if name == "" {
			c.err = "Name is required"
			return c, nil
		}
		c.err = ""
		return c, func() tea.Msg { return quickCreateSubmitMsg{name: name} }
	}
	var cmd tea.Cmd
	c.input, cmd = c.input.Update(msg)
	return c, cmd
}

func (c *quickCreateModel) View() string {
	var b strings.Builder
	b.WriteString(formTitleStyle.Render(c.title))
	b.WriteString("\n")
	b.WriteString(c.input.View())
	if c.err != "" {
		b.WriteString("\n" + errorStyle.Render("Error: "+c.err))
	}
	b.WriteString("\n\nenter: create  esc: back to list")
	return b.String()
}
