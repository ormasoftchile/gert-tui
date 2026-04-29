package interaction

import (
	tea "github.com/charmbracelet/bubbletea"
	"github.com/ormasoftchile/gert-tui/internal/session"
)

// AckModel is a simple "press Enter to continue" prompt for manual runbook steps.
type AckModel struct {
	stepID       string
	instructions string
}

// NewAckModel creates a new AckModel from an AckRequestMsg.
func NewAckModel(msg AckRequestMsg) AckModel {
	return AckModel{
		stepID:       msg.StepID,
		instructions: msg.Instructions,
	}
}

// Init implements tea.Model.
func (m AckModel) Init() tea.Cmd {
	return nil
}

// Update implements tea.Model.
func (m AckModel) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.KeyMsg:
		switch msg.String() {
		case "enter":
			return m, func() tea.Msg {
				return DoneMsg{
					Response: session.InteractionResponse{
						Kind:   "ack",
						StepID: m.stepID,
					},
				}
			}
		}
	}
	return m, nil
}

// View implements tea.Model.
func (m AckModel) View() string {
	return m.instructions + "\n\nPress Enter to continue"
}
