package interaction

import (
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/ormasoftchile/gert-tui/internal/session"
	"golang.org/x/text/unicode/norm"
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
		v, ok := initialValues[field.Name]
		if !ok && field.InitialValue != "" {
			// Falls back to a field-declared default (e.g. an enum input's
			// plan-time-validated default rendered by internal/enumui) when
			// the caller's initialValues map has nothing for this field.
			v, ok = field.InitialValue, true
		}
		if ok {
			values[field.Name] = v
			if field.Type == "select" {
				for i, opt := range field.Options {
					// Preselect by NFC-normalised comparison, not raw bytes
					// (AR-CE-5 rule 3 / CE-U-04): a member supplied from
					// outside the file (e.g. a declared default sourced via
					// a different encoding) must still match its declared
					// option. Submission below still uses the option's own
					// verbatim Value — this normalisation is comparison-only.
					if nfcEqual(opt.Value, v) {
						selectIdxs[field.Name] = i
						values[field.Name] = opt.Value
						break
					}
				}
			}
		} else if field.Type == "boolean" {
			values[field.Name] = "true"
		} else if field.Type == "select" && len(field.Options) > 0 {
			if field.NoAutoSelect {
				// AR-CE-3 rule 5: no implicit selection. Leave unselected
				// (sentinel -1) until the operator moves the cursor or a
				// declared default (handled by the branch above) applies.
				selectIdxs[field.Name] = -1
				values[field.Name] = ""
			} else {
				selectIdxs[field.Name] = 0
				values[field.Name] = field.Options[0].Value
			}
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
			if field.InitialValue != "" {
				idx := -1
				for i, opt := range field.Options {
					if nfcEqual(opt.Value, field.InitialValue) {
						idx = i
						break
					}
				}
				if idx >= 0 {
					selectIdxs[field.Name] = idx
					values[field.Name] = field.Options[idx].Value
					continue
				}
			}
			if field.NoAutoSelect {
				selectIdxs[field.Name] = -1
				values[field.Name] = ""
			} else {
				selectIdxs[field.Name] = 0
				values[field.Name] = field.Options[0].Value
			}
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

// nfcEqual compares two strings by NFC-normalised codepoints, not raw bytes
// (AR-CE-5 rule 3, barbara-client-enum-compatibility-ruling.md §5: "Preselec­
// tion/echo matching MUST compare NFC-normalised codepoints, not raw bytes.
// The TUI's exact opt.Value == v preselect (multiform.go:43-49) is the wrong
// shape for enum data arriving from outside the file... and MUST be
// normalised on the comparison path only."). This is comparison-only: the
// value that gets submitted is always the option's own verbatim Value, never
// a normalised copy (AR-CE-5 rule 2).
func nfcEqual(a, b string) bool {
	if a == b {
		return true
	}
	return norm.NFC.String(a) == norm.NFC.String(b)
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
