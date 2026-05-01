package interaction

import (
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/ormasoftchile/gert-tui/internal/session"
)

// MultiFieldFormModel handles multi-field forms. All fields shown simultaneously.
type MultiFieldFormModel struct {
	stepID     string
	prompt     string
	fields     []session.FormField
	values     map[string]string
	selectIdxs map[string]int // current selection index for each "select" field
	activeIdx  int
	err        string
	width      int // available width for rendering input fields
}


// WithWidth sets the available width for rendering. Returns a new model.
func (m MultiFieldFormModel) WithWidth(w int) MultiFieldFormModel {
	m.width = w
	return m
}
// MultiFormModel is a type alias for backward compatibility with tests.
type MultiFormModel = MultiFieldFormModel

// NewMultiFieldFormModel creates a new MultiFieldFormModel from a FormRequestMsg.
func NewMultiFieldFormModel(msg session.FormRequestMsg) MultiFieldFormModel {
	return NewMultiFieldFormModelWithValues(msg, nil)
}

// NewMultiFieldFormModelWithValues creates a new MultiFieldFormModel with pre-filled initial values.
// initialValues maps field name → pre-filled string. Fields not present in initialValues start empty.
// Boolean fields default to "true" (Yes) when not present in initialValues.
// Select fields default to the first option when not present in initialValues.
func NewMultiFieldFormModelWithValues(msg session.FormRequestMsg, initialValues map[string]string) MultiFieldFormModel {
	values := make(map[string]string)
	selectIdxs := make(map[string]int)
	for _, field := range msg.Fields {
		if v, ok := initialValues[field.Name]; ok {
			values[field.Name] = v
			if field.Type == "select" {
				for i, opt := range field.Options {
					if opt.Value == v {
						selectIdxs[field.Name] = i
						break
					}
				}
			}
		} else if field.Type == "boolean" {
			values[field.Name] = "true"
		} else if field.Type == "select" && len(field.Options) > 0 {
			selectIdxs[field.Name] = 0
			values[field.Name] = field.Options[0].Value
		} else {
			values[field.Name] = ""
		}
	}
	return MultiFieldFormModel{
		stepID:     msg.StepID,
		prompt:     msg.Prompt,
		fields:     msg.Fields,
		values:     values,
		selectIdxs: selectIdxs,
		activeIdx:  0,
		err:        "",
	}
}

// NewMultiFormModel creates a new MultiFormModel with individual parameters.
// This constructor is used by tests and provides a simpler API.
func NewMultiFormModel(stepID, prompt string, fields []session.FormField) MultiFormModel {
	values := make(map[string]string)
	selectIdxs := make(map[string]int)
	for _, field := range fields {
		if field.Type == "boolean" {
			values[field.Name] = "true"
		} else if field.Type == "select" && len(field.Options) > 0 {
			selectIdxs[field.Name] = 0
			values[field.Name] = field.Options[0].Value
		} else {
			values[field.Name] = ""
		}
	}
	return MultiFormModel{
		stepID:     stepID,
		prompt:     prompt,
		fields:     fields,
		values:     values,
		selectIdxs: selectIdxs,
		activeIdx:  0,
		err:        "",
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
		activeField := m.fields[m.activeIdx]
		activeFieldName := activeField.Name

		if activeField.Type == "boolean" {
			switch msg.String() {
			case "left", "up":
				m.values[activeFieldName] = "true"
				m.err = ""
			case "right", "down":
				m.values[activeFieldName] = "false"
				m.err = ""
			case " ":
				// Space toggles
				if m.values[activeFieldName] == "true" {
					m.values[activeFieldName] = "false"
				} else {
					m.values[activeFieldName] = "true"
				}
				m.err = ""
			case "tab":
				m.activeIdx = (m.activeIdx + 1) % len(m.fields)
			case "shift+tab":
				m.activeIdx--
				if m.activeIdx < 0 {
					m.activeIdx = len(m.fields) - 1
				}
			case "enter":
				for _, field := range m.fields {
					if field.Required && m.values[field.Name] == "" {
						m.err = field.Label + " is required"
						return m, nil
					}
				}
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
			}
			return m, nil
		}

		if activeField.Type == "select" {
			opts := activeField.Options
			idx := m.selectIdxs[activeFieldName]
			switch msg.String() {
			case "up", "k":
				if idx > 0 {
					idx--
					m.selectIdxs[activeFieldName] = idx
					if len(opts) > 0 {
						m.values[activeFieldName] = opts[idx].Value
					}
				}
				m.err = ""
			case "down", "j":
				if idx < len(opts)-1 {
					idx++
					m.selectIdxs[activeFieldName] = idx
					if len(opts) > 0 {
						m.values[activeFieldName] = opts[idx].Value
					}
				}
				m.err = ""
			case "tab":
				m.activeIdx = (m.activeIdx + 1) % len(m.fields)
			case "shift+tab":
				m.activeIdx--
				if m.activeIdx < 0 {
					m.activeIdx = len(m.fields) - 1
				}
			case "enter":
				for _, field := range m.fields {
					if field.Required && m.values[field.Name] == "" {
						m.err = field.Label + " is required"
						return m, nil
					}
				}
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
			}
			return m, nil
		}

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

	hintStyle := lipgloss.NewStyle().Foreground(lipgloss.Color("#585b70")).Italic(true)

	for i, field := range m.fields {
		s += field.Label
		if field.Required {
			s += " *"
		}
		s += ":\n"

		if field.Type == "boolean" {
			s += renderBoolToggle(m.values[field.Name], i == m.activeIdx) + "\n"
		} else if field.Type == "select" {
			fw := m.width - 2
			if fw < 40 {
				fw = 40
			}
			s += renderSelectField(field, m.selectIdxs[field.Name], i == m.activeIdx, fw) + "\n"
		} else {
			fieldValue := m.values[field.Name]
			// fw = width - 2: activeFieldStyle has a rounded border (1 char each side),
			// so content width fw produces a rendered box of exactly m.width chars.
			fw := m.width - 2
			if fw < 40 {
				fw = 40
			}
			if i == m.activeIdx {
				s += activeFieldStyle.Width(fw).Render(fieldValue+"│") + "\n"
			} else {
				s += inactiveFieldStyle.Width(fw).Render(fieldValue) + "\n"
			}
		}

		if field.Hint != "" {
			s += hintStyle.Render("  "+field.Hint) + "\n"
		}

		s += "\n"
	}

	if m.err != "" {
		s += errorStyle.Render(m.err) + "\n"
	}

	s += lipgloss.NewStyle().Foreground(lipgloss.Color("#585b70")).Render("Tab: navigate fields • ↑↓: move/select • ←→/Space: toggle boolean • Enter: submit")

	return s
}

// renderSelectField renders a select field as a navigable list of options.
func renderSelectField(field session.FormField, selIdx int, active bool, width int) string {
	var s string
	for i, opt := range field.Options {
		if i == selIdx {
			s += selectedIndicatorStyle.Render("▸ "+opt.Label) + "\n"
		} else {
			s += normalIndicatorStyle.Render("  "+opt.Label) + "\n"
		}
	}
	if active {
		return activeFieldStyle.Width(width).Render(s)
	}
	return inactiveFieldStyle.Width(width).Render(s)
}

// renderBoolToggle renders a boolean field as an inline Yes/No selector.
// The selected option is highlighted; when active the border is blue, else grey.
func renderBoolToggle(value string, active bool) string {
	selectedStyle := lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("#a6e3a1"))
	unselectedStyle := lipgloss.NewStyle().Foreground(lipgloss.Color("#585b70"))

	var yes, no string
	if value == "true" {
		yes = selectedStyle.Render("● Yes")
		no = unselectedStyle.Render("○ No")
	} else {
		yes = unselectedStyle.Render("○ Yes")
		no = selectedStyle.Render("● No")
	}

	content := yes + "   " + no
	if active {
		return activeFieldStyle.Render(content)
	}
	return inactiveFieldStyle.Render(content)
}
