package interaction

import (
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/ormasoftchile/gert-tui/internal/session"
)

var (
	activeFieldStyle   = lipgloss.NewStyle().Border(lipgloss.RoundedBorder()).BorderForeground(lipgloss.Color("#89b4fa"))
	inactiveFieldStyle = lipgloss.NewStyle().Border(lipgloss.RoundedBorder()).BorderForeground(lipgloss.Color("#585b70"))
	errorStyle         = lipgloss.NewStyle().Foreground(lipgloss.Color("#f38ba8"))
)

// SingleFieldModel handles single text input field with label.
type SingleFieldModel struct {
	stepID   string
	prompt   string
	name     string
	label    string
	required bool
	value    string
	err      string
	width    int
}

// NewSingleFieldModel creates a new SingleFieldModel from a FormRequestMsg.
// Only valid if msg.Fields has exactly 1 field.
func NewSingleFieldModel(msg session.FormRequestMsg) SingleFieldModel {
	field := msg.Fields[0]
	return SingleFieldModel{
		stepID:   msg.StepID,
		prompt:   msg.Prompt,
		name:     field.Name,
		label:    field.Label,
		required: field.Required,
		value:    "",
		err:      "",
	}
}


// WithWidth sets available width for rendering.
func (m SingleFieldModel) WithWidth(w int) SingleFieldModel {
	m.width = w
	return m
}
// Init implements tea.Model.
func (m SingleFieldModel) Init() tea.Cmd {
	return nil
}

// Update implements tea.Model.
func (m SingleFieldModel) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.KeyMsg:
		switch msg.String() {
		case "backspace":
			if len(m.value) > 0 {
				runes := []rune(m.value)
				m.value = string(runes[:len(runes)-1])
			}
			m.err = ""
		case "enter":
			if m.required && m.value == "" {
				m.err = "This field is required"
				return m, nil
			}
			return m, func() tea.Msg {
				values := map[string]any{m.name: m.value}
				return DoneMsg{
					Response: session.InteractionResponse{
						Kind:   "form",
						StepID: m.stepID,
						Values: values,
					},
				}
			}
		default:
			// Handle rune input
			if len(msg.Runes) > 0 {
				m.value += string(msg.Runes)
				m.err = ""
			}
		}
	}
	return m, nil
}

// View implements tea.Model.
func (m SingleFieldModel) View() string {
	var s string
	s += m.prompt + "\n\n"
	s += m.label + ":\n"
	
	// Render the input field with cursor
	fieldContent := m.value + "│"
	fw := m.width - 2 // activeFieldStyle has rounded border (1 char each side)
	if fw < 40 {
		fw = 40
	}
	s += activeFieldStyle.Width(fw).Render(fieldContent) + "\n"
	
	if m.err != "" {
		s += "\n" + errorStyle.Render(m.err)
	}
	
	return s
}
