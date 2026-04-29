package interaction

import "github.com/ormasoftchile/gert-tui/internal/session"

// DoneMsg is emitted by any interaction model when the user has completed the interaction.
// The parent TUIApp receives this and calls session.Respond(Response).
type DoneMsg struct {
	Response session.InteractionResponse
}

// AckRequestMsg is a simple "press Enter to continue" prompt.
type AckRequestMsg struct {
	StepID       string
	Instructions string
}
