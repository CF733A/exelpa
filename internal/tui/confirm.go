package tui

import (
	"strings"

	tea "github.com/charmbracelet/bubbletea"
)

// диалог подтверждения
type confirmModel struct {
	message  string
	targetID int
}

// подтверждено
type confirmYesMsg struct{ targetID int }

// отклонено
type confirmNoMsg struct{}

func (c *confirmModel) Update(msg tea.KeyMsg) tea.Cmd {
	switch msg.String() {
	case "y", "Y":
		targetID := c.targetID
		return func() tea.Msg { return confirmYesMsg{targetID: targetID} }
	case "n", "N", "esc":
		return func() tea.Msg { return confirmNoMsg{} }
	case "q":
		return tea.Quit
	}
	return nil
}

func (c *confirmModel) View() string {
	var b strings.Builder
	b.WriteString(formTitleStyle.Render("Confirm"))
	b.WriteString("\n")
	b.WriteString(c.message)
	b.WriteString("\n\ny: confirm  n/esc: cancel")
	return b.String()
}
