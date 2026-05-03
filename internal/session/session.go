package session

import (
	"context"

	tea "github.com/charmbracelet/bubbletea"
)

// Session is the interface between the engine and the bubbletea TUI.
// It decouples the engine event loop from bubbletea's Update/View cycle.
type Session interface {
	// Start begins the session, launching background goroutines to drain
	// engine events and translate them into tea.Msg values.
	Start(ctx context.Context)

	// Msgs returns a channel of bubbletea messages to be handled by Update().
	// The TUI should subscribe to this channel via tea.Cmd.
	Msgs() <-chan tea.Msg

	// Respond sends a user response back to the engine for a pending interaction.
	// This unblocks the engine's prompt provider and allows execution to continue.
	Respond(r InteractionResponse)
}

// Typed messages that flow from Session into bubbletea via Msgs().
// These replace the generic engine.Event and PromptRequest types.

// StepStartedMsg indicates a step has begun execution.
type StepStartedMsg struct {
	StepID       string
	Title        string
	Type         string
	NestDepth    int
	DisplayOrder int
	// Structural metadata (see /Volumes/Projects/gert/pkg/engine/run.go ResolvedStep).
	// Empty when the step is top-level.
	ParentStepID string
	ParentKind   string // "iterate" | "branch" | "parallel" | "include" | "compensate"
	IncludeAlias string
	BranchLabel  string
}

// StepOutputMsg carries streaming output from a running step.
type StepOutputMsg struct {
	StepID string
	Text   string
}

// StepCompletedMsg indicates a step finished successfully.
type StepCompletedMsg struct {
	StepID string
}

// StepFailedMsg indicates a step failed.
type StepFailedMsg struct {
	StepID string
	Reason string
}

// StepSkippedMsg indicates a step was skipped due to a condition.
type StepSkippedMsg struct {
	StepID string
}

// RunCompletedMsg indicates the entire run finished successfully.
type RunCompletedMsg struct{}

// RunFailedMsg indicates the entire run failed.
type RunFailedMsg struct {
	Reason string
}

// IterationStartedMsg indicates the iterate executor entered a new iteration
// of its loop body. StepID is the iterate step's own ID. As is the loop
// variable name (e.g. "svc"); Value is the current bound value
// (e.g. "registry.npmjs.org"). Index/Total are 1-based; Total may be -1 when
// the size of the collection is not yet known.
type IterationStartedMsg struct {
	StepID string
	Index  int
	Total  int
	As     string
	Value  any
}

// IterationCompletedMsg signals end-of-iteration. Status is "completed" or
// "failed".
type IterationCompletedMsg struct {
	StepID string
	Index  int
	Total  int
	As     string
	Value  any
	Status string
}

// ChoiceOption is a single selectable option with a display label and a value
// to submit back to the engine. The engine evaluates conditions against Value,
// not Label.
type ChoiceOption struct {
	Label string
	Value string
}

// ChoiceRequestMsg asks the user to select from a list of options.
type ChoiceRequestMsg struct {
	StepID  string
	Prompt  string
	Options []ChoiceOption
}

// DecisionRequestMsg asks the user to select a branch route.
type DecisionRequestMsg struct {
	StepID  string
	Prompt  string
	Routes  []ChoiceOption
}

// FormField describes one field in a form request.
type FormField struct {
	Name     string
	Type     string // "text" (default), "boolean", or "select"
	Label    string
	Required bool
	Hint     string
	// Options is populated for Type=="select" fields.
	Options []ChoiceOption
	// FromStep, when set, instructs the TUI to pre-populate this field with
	// the captured stdout of the named preceding CLI step.
	FromStep string
	// InitialValue is the pre-populated value for this field (set by LiveSession
	// when FromStep is used, to avoid race conditions).
	InitialValue string
}

// FormRequestMsg asks the user to fill out a multi-field form.
type FormRequestMsg struct {
	StepID string
	Prompt string
	Fields []FormField
}

// InteractionResponse is sent back via Respond() after the user completes an interaction.
type InteractionResponse struct {
	Kind     string         // "choice", "decision", "form"
	StepID   string         // the step that requested the interaction
	Selected []string       // for choice
	Label    string         // for decision
	Values   map[string]any // for form
}
