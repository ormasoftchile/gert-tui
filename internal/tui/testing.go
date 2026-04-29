package tui

import "github.com/ormasoftchile/gert/pkg/engine"

// IsImplemented returns true when the full TUI implementation is complete.
// Tests will skip if this returns false.
func IsImplemented() bool {
	// Roy has implemented the core TUI functionality
	return true
}

// WrapEvent wraps an engine.Event for use in Update() calls during testing.
func WrapEvent(evt engine.Event) eventMsg {
	return eventMsg(evt)
}

// WrapPrompt wraps a PromptRequest for use in Update() calls during testing.
func WrapPrompt(req PromptRequest) promptMsg {
	return promptMsg(req)
}

// PromptMsg is an alias for promptMsg to make it accessible in tests
type PromptMsg = promptMsg

// Test helpers for TUIApp
func (m *TUIApp) Width() int                       { return m.width }
func (m *TUIApp) Height() int                      { return m.height }
func (m *TUIApp) GetStepStatus(stepID string) string {
	for _, step := range m.steps {
		if step.ID == stepID {
			return step.Status
		}
	}
	return ""
}

func (m *TUIApp) GetStepOutput(stepID string) []string {
	// Output is stored globally, not per-step in Roy's implementation
	// Return the full output buffer
	return m.output
}

func (m *TUIApp) GetRunStatus() string { return m.status }

func (m *TUIApp) HasPendingPrompt() bool { return m.pendingPrompt != nil }

func (m *TUIApp) GetErr() string { return m.err }

func (m *TUIApp) GetPromptSel() int { return m.promptSel }

func (m *TUIApp) GetPendingPrompt() PromptRequestMsg {
	if m.pendingPrompt == nil {
		return PromptRequestMsg{}
	}
	// Convert PromptRequest to PromptRequestMsg for tests
	return PromptRequestMsg{
		Kind: m.pendingPrompt.Kind,
	}
}

// PromptRequestMsg for test compatibility
type PromptRequestMsg struct {
	Kind   string
	StepID string
	Prompt string
}
