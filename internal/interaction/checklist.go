package interaction

import (
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/ormasoftchile/gert-tui/internal/session"
)

var (
	yesStyle = lipgloss.NewStyle().Foreground(lipgloss.Color("#a6e3a1"))
	noStyle  = lipgloss.NewStyle().Foreground(lipgloss.Color("#f38ba8"))
)

// ChecklistModel handles per-item yes/no checklist.
type ChecklistModel struct {
	stepID  string
	prompt  string
	items   []string
	answers map[int]bool
	cursor  int
	done    bool
}

// NewChecklistModel creates a new ChecklistModel.
func NewChecklistModel(stepID, prompt string, items []string) ChecklistModel {
	return ChecklistModel{
		stepID:  stepID,
		prompt:  prompt,
		items:   items,
		answers: make(map[int]bool),
		cursor:  0,
		done:    false,
	}
}

// Init implements tea.Model.
func (m ChecklistModel) Init() tea.Cmd {
	return nil
}

// Update implements tea.Model.
func (m ChecklistModel) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.KeyMsg:
		switch msg.String() {
		case "y", "Y":
			m.answers[m.cursor] = true
			// Advance cursor if not at end
			if m.cursor < len(m.items)-1 {
				m.cursor++
			}
			// Check if all answered
			m.done = len(m.answers) == len(m.items)
		case "n", "N":
			m.answers[m.cursor] = false
			// Advance cursor if not at end
			if m.cursor < len(m.items)-1 {
				m.cursor++
			}
			// Check if all answered
			m.done = len(m.answers) == len(m.items)
		case "up", "k":
			if m.cursor > 0 {
				m.cursor--
			}
		case "down", "j":
			if m.cursor < len(m.items)-1 {
				m.cursor++
			}
		case "enter":
			if m.done {
				// Build response with checklist results
				results := make(map[string]any)
				for i, item := range m.items {
					results[item] = m.answers[i]
				}
				return m, func() tea.Msg {
					return DoneMsg{
						Response: session.InteractionResponse{
							Kind:   "checklist",
							StepID: m.stepID,
							Values: results,
						},
					}
				}
			}
		}
	}
	return m, nil
}

// View implements tea.Model.
func (m ChecklistModel) View() string {
	var s string
	s += m.prompt + "\n\n"
	
	for i, item := range m.items {
		// Determine indicator
		indicator := "[ ]"
		if answer, answered := m.answers[i]; answered {
			if answer {
				indicator = yesStyle.Render("[y]")
			} else {
				indicator = noStyle.Render("[n]")
			}
		}
		
		// Highlight current item
		line := indicator + " " + item
		if i == m.cursor {
			line = selectedIndicatorStyle.Render("▸ ") + line
		} else {
			line = "  " + line
		}
		
		s += line + "\n"
	}
	
	s += "\n"
	s += lipgloss.NewStyle().Foreground(lipgloss.Color("#585b70")).Render("y/n: answer • ↑↓: navigate")
	if m.done {
		s += " • " + lipgloss.NewStyle().Foreground(lipgloss.Color("#a6e3a1")).Render("Enter: submit")
	}
	
	return s
}
