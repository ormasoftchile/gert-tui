package tui

import (
	"strings"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/ormasoftchile/gert-tui/internal/interaction"
	"github.com/ormasoftchile/gert-tui/internal/session"
)

// IsImplemented returns true when the full TUI implementation is complete.
// Tests will skip if this returns false.
func IsImplemented() bool {
	// Roy has implemented the core TUI functionality
	return true
}

// WrapSessionMsg wraps any session.* message for Update() calls in tests.
// This is a passthrough for the new architecture.
func WrapSessionMsg(msg tea.Msg) tea.Msg {
	return msg
}

// WrapEvent is kept for backward compat but is now a no-op passthrough.
// Tests should use session messages directly.
func WrapEvent(msg tea.Msg) tea.Msg {
	return msg
}

// WrapPrompt is kept for backward compat but is now a no-op passthrough.
// Tests should use session messages directly.
func WrapPrompt(msg tea.Msg) tea.Msg {
	return msg
}

// Test helpers for TUIApp
func (m *TUIApp) Width() int  { return m.width }
func (m *TUIApp) Height() int { return m.height }

func (m *TUIApp) GetStepStatus(stepID string) string {
	node := m.graph.Node(stepID)
	if node == nil {
		return ""
	}
	return string(node.Status)
}

func (m *TUIApp) GetStepOutput(stepID string) []string {
	// Output is stored globally, not per-step in Roy's implementation
	// Return the full output buffer
	return m.output
}

func (m *TUIApp) GetRunStatus() string { return m.status }

func (m *TUIApp) GetErr() string { return m.err }

// IsSpinning returns true when the spinner is active.
func (m *TUIApp) IsSpinning() bool { return m.spinning }

// HasPendingPrompt is kept for backward compat, maps to HasActiveInteraction.
func (m *TUIApp) HasPendingPrompt() bool {
	return m.activeInteraction != nil
}

// HasActiveInteraction returns true when an interaction is pending.
func (m *TUIApp) HasActiveInteraction() bool {
	return m.activeInteraction != nil
}

// GetActiveInteractionKind returns the type name of the active interaction.
// This inspects the type of the interaction model to determine the kind.
func (m *TUIApp) GetActiveInteractionKind() string {
	if m.activeInteraction == nil {
		return ""
	}
	// Type switch to identify the interaction model
	switch m.activeInteraction.(type) {
	case interaction.ChoiceModel:
		return "choice"
	case interaction.MultiFieldFormModel:
		return "form"
	case interaction.SingleFieldModel:
		return "form"
	case interaction.AckModel:
		return "ack"
	default:
		return "unknown"
	}
}

// GetSteps returns all step views (for E2E assertions)
func (m *TUIApp) GetSteps() []StepView {
	nodes := m.graph.Nodes()
	views := make([]StepView, len(nodes))
	for i, n := range nodes {
		views[i] = StepView{
			ID:     n.ID,
			Name:   n.Name,
			Status: string(n.Status),
			Depth:  n.Depth,
		}
	}
	return views
}

// GetDisplaySteps returns steps in render (tree) order with depth/indent info.
// This matches what the user sees in the rendered step list, including any
// synthesized include rows.
func (m *TUIApp) GetDisplaySteps() []StepView {
	rows := m.buildStepRows()
	out := make([]StepView, 0, len(rows))
	for _, r := range rows {
		out = append(out, r.step)
	}
	return out
}

// GetRawSteps returns m.steps in arrival order, including hidden fence noops
// (`__with`/`__capture`). Use this when you need raw structural metadata
// (ParentID, IncludeAlias, etc.) for every event the engine fired.
func (m *TUIApp) GetRawSteps() []StepView {
	out := make([]StepView, len(m.steps))
	copy(out, m.steps)
	return out
}

// GetStepOutputStr returns the accumulated stdout captured for a CLI step.
func (m *TUIApp) GetStepOutputStr(stepID string) string {
	node := m.graph.Node(stepID)
	if node == nil {
		return ""
	}
	return node.Output
}

// GetActiveFormFieldValue returns the current value of a named field in the
// active MultiFieldFormModel. Returns "" if no form is active or field not found.
func (m *TUIApp) GetActiveFormFieldValue(fieldName string) string {
	if m.activeInteraction == nil {
		return ""
	}
	if fm, ok := m.activeInteraction.(interaction.MultiFieldFormModel); ok {
		return fm.FieldValue(fieldName)
	}
	return ""
}

// IsRunCompleted returns true when the run has completed successfully.
func (a *TUIApp) IsRunCompleted() bool { return a.status == "completed" }

// FocusStep sets the focused step in the RunGraph.
// Used in tests to simulate the user navigating to a step after completion.
func (m *TUIApp) FocusStep(id string) {
	m.graph.Focus(id)
}

// UnfocusStep clears step focus.
func (m *TUIApp) UnfocusStep() {
	m.graph.Unfocus()
}

// GetFocusedOutput returns the output for the focused step,
// or all step outputs concatenated (with separators) when unfocused.
func (m *TUIApp) GetFocusedOutput() string {
	return m.graph.FocusedOutput()
}

// GetLastFormPrompt returns the prompt text of the most recently shown form.
// Tests use this to assert on the content of collector/form steps.
func (m *TUIApp) GetLastFormPrompt() string { return m.lastFormPrompt }

// GetStepCount returns the number of visible step rows with the given ID
// prefix. Counts m.steps entries (which are keyed by (ID, IterationIndex))
// rather than graph nodes (keyed by ID only), so iterate sub-step rows are
// counted once per iteration. Useful for asserting that an iterate body
// ran the expected number of times.
func (m *TUIApp) GetStepCount(idPrefix string) int {
	count := 0
	for i := range m.steps {
		if strings.HasPrefix(m.steps[i].ID, idPrefix) {
			count++
		}
	}
	return count
}

// Used in E2E tests to auto-answer prompts without simulating keystrokes.
func (m *TUIApp) ForceRespond(r session.InteractionResponse) {
	m.sess.Respond(r)
	m.activeInteraction = nil
	m.reviewingInteraction = false
	m.outputScroll = 0
}

// GetView returns the current rendered view of the TUI (for snapshot assertions).
func (m *TUIApp) GetView() string { return m.View() }

// RegisterRunbook registers a runbook in the graph's provenance table.
// Call this in tests before AddNode to set up provenance.
func (m *TUIApp) RegisterRunbook(ref session.RunbookRef) {
	m.graph.RegisterRunbook(ref)
}

// RegisterStep registers a step spec in the graph's provenance table.
func (m *TUIApp) RegisterStep(ref session.StepRef) {
	m.graph.RegisterStep(ref)
}

// GetNodeProvenance returns the provenance chain for a node.
// Returns (stepRef, runbookRef, includeChain) — nil values if node has no provenance.
func (m *TUIApp) GetNodeProvenance(nodeID string) (*session.StepRef, *session.RunbookRef, []*session.RunbookRef) {
	return m.graph.GetNodeProvenance(nodeID)
}

// AddTestNode adds a node directly to the graph for testing purposes.
// Only use in tests where you need to set provenance fields not yet supported by the engine.
func (m *TUIApp) AddTestNode(node session.RunNode) {
	m.graph.AddNode(node)
}

// GetRightPanelContent returns the unstyled text that the right panel would display.
// This mirrors renderOutput's content selection: step output when available, or the
// detail card (name/kind/status) for steps with no output, or "(no output)" when idle.
func (m *TUIApp) GetRightPanelContent() string {
	raw := m.graph.FocusedOutput()
	if raw == "" {
		raw = m.stepDetailCard()
	}
	return raw
}
