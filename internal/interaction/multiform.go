package interaction

import (
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/ormasoftchile/gert-tui/internal/session"
)

// MultiFieldFormModel handles multi-field forms. All fields shown simultaneously.
type MultiFieldFormModel struct {
	stepID    string
	prompt    string
	fields    []session.FormField
	values    map[string]string
	activeIdx int
	err       string
}

// MultiFormModel is a type alias for backward compatibility with tests.
type MultiFormModel = MultiFieldFormModel

// NewMultiFieldFormModel creates a new MultiFieldFormModel from a FormRequestMsg.
func NewMultiFieldFormModel(msg session.FormRequestMsg) MultiFieldFormModel {
	return NewMultiFieldFormModelWithValues(msg, nil)
}

// NewMultiFieldFormModelWithValues creates a new MultiFieldFormModel with pre-filled initial values.
// initialValues maps field name → pre-filled string. Fields not present in initialValues start empty.
func NewMultiFieldFormModelWithValues(msg session.FormRequestMsg, initialValues map[string]string) MultiFieldFormModel {
	values := make(map[string]string)
	for _, field := range msg.Fields {
		if v, ok := initialValues[field.Name]; ok {
			values[field.Name] = v
		} else {
			values[field.Name] = ""
		}
	}
	return MultiFieldFormModel{
		stepID:    msg.StepID,
		prompt:    msg.Prompt,
		fields:    msg.Fields,
		values:    values,
		activeIdx: 0,
		err:       "",
	}
}

// NewMultiFormModel creates a new MultiFormModel with individual parameters.
// This constructor is used by tests and provides a simpler API.
func NewMultiFormModel(stepID, prompt string, fields []session.FormField) MultiFormModel {
	values := make(map[string]string)
	for _, field := range fields {
		values[field.Name] = ""
	}
	return MultiFormModel{
		stepID:    stepID,
		prompt:    prompt,
		fields:    fields,
		values:    values,
		activeIdx: 0,
		err:       "",
	}
}

// FieldValue returns the current value of a named field. Used by tests.
func (m MultiFieldFormModel) FieldValue(name string) string {
	return m.values[name]
}

// Init implements tea.Model.
func (m MultiFieldFormModel) Init() tea.Cmd {
	return nil
}

// Update implements tea.Model.
func (m MultiFieldFormModel) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.KeyMsg:
		activeFieldName := m.fields[m.activeIdx].Name
		
		switch msg.String() {
		case "backspace":
			if len(m.values[activeFieldName]) > 0 {
				runes := []rune(m.values[activeFieldName])
				m.values[activeFieldName] = string(runes[:len(runes)-1])
			}
			m.err = ""
		case "tab", "down":
			// Move to next field (wraps)
			m.activeIdx = (m.activeIdx + 1) % len(m.fields)
		case "shift+tab", "up":
			// Move to previous field (wraps)
			m.activeIdx--
			if m.activeIdx < 0 {
				m.activeIdx = len(m.fields) - 1
			}
		case "enter":
			// Validate all required fields
			for _, field := range m.fields {
				if field.Required && m.values[field.Name] == "" {
					m.err = field.Label + " is required"
					return m, nil
				}
			}
			// All valid, emit response
			values := make(map[string]any)
			for k, v := range m.values {
				values[k] = v
			}
			return m, func() tea.Msg {
				return DoneMsg{
					Response: session.InteractionResponse{
						Kind:   "form",
						StepID: m.stepID,
						Values: values,
					},
				}
			}
		default:
			// Handle rune input - edit the active field
			if len(msg.Runes) > 0 {
				m.values[activeFieldName] += string(msg.Runes)
				m.err = ""
			}
		}
	}
	return m, nil
}

// View implements tea.Model.
func (m MultiFieldFormModel) View() string {
	var s string
	s += m.prompt + "\n\n"
	
	for i, field := range m.fields {
		s += field.Label
		if field.Required {
			s += " *"
		}
		s += ":\n"
		
		// Render field value with border
		fieldValue := m.values[field.Name]
		if i == m.activeIdx {
			// Active field: blue border, show cursor
			s += activeFieldStyle.Render(fieldValue+"│") + "\n"
		} else {
			// Inactive field: grey border, no cursor
			s += inactiveFieldStyle.Render(fieldValue) + "\n"
		}
		
		// Show hint if present
		if field.Hint != "" {
			hintStyle := lipgloss.NewStyle().Foreground(lipgloss.Color("#585b70")).Italic(true)
			s += hintStyle.Render("  "+field.Hint) + "\n"
		}
		
		s += "\n"
	}
	
	if m.err != "" {
		s += errorStyle.Render(m.err) + "\n"
	}
	
	s += lipgloss.NewStyle().Foreground(lipgloss.Color("#585b70")).Render("Tab/↑↓: navigate • Enter: submit")
	
	return s
}
