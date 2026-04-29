package interaction

import (
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/ormasoftchile/gert-tui/internal/session"
)

var (
	selectedIndicatorStyle = lipgloss.NewStyle().Foreground(lipgloss.Color("#89b4fa"))
	normalIndicatorStyle   = lipgloss.NewStyle().Foreground(lipgloss.Color("#585b70"))
)

// ChoiceModel renders a list of options with a cursor. Up/Down moves selection. Enter submits.
type ChoiceModel struct {
	stepID  string
	prompt  string
	options []string
	sel     int
}

// NewChoiceModel creates a new ChoiceModel from a ChoiceRequestMsg.
func NewChoiceModel(msg session.ChoiceRequestMsg) ChoiceModel {
	return ChoiceModel{
		stepID:  msg.StepID,
		prompt:  msg.Prompt,
		options: msg.Options,
		sel:     0,
	}
}

// Init implements tea.Model.
func (m ChoiceModel) Init() tea.Cmd {
	return nil
}

// Update implements tea.Model.
func (m ChoiceModel) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.KeyMsg:
		switch msg.String() {
		case "up", "k":
			if m.sel > 0 {
				m.sel--
			}
		case "down", "j":
			if m.sel < len(m.options)-1 {
				m.sel++
			}
		case "tab":
			m.sel = (m.sel + 1) % len(m.options)
		case "enter":
			return m, func() tea.Msg {
				return DoneMsg{
					Response: session.InteractionResponse{
						Kind:     "choice",
						StepID:   m.stepID,
						Selected: []string{m.options[m.sel]},
					},
				}
			}
		}
	}
	return m, nil
}

// View implements tea.Model.
func (m ChoiceModel) View() string {
	var s string
	s += m.prompt + "\n\n"
	for i, opt := range m.options {
		if i == m.sel {
			s += selectedIndicatorStyle.Render("▸ "+opt) + "\n"
		} else {
			s += normalIndicatorStyle.Render("  "+opt) + "\n"
		}
	}
	return s
}
