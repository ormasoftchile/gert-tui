package tui_test

import (
	"context"

	"github.com/ormasoftchile/gert-tui/internal/tui"
	"github.com/ormasoftchile/gert/pkg/engine"
)

// fakeRunHandle implements engine.RunHandle for testing
type fakeRunHandle struct {
	plan   *engine.ExecutionPlan
	state  engine.RunState
	events chan engine.Event
}

func newFakeRunHandle() *fakeRunHandle {
	plan := &engine.ExecutionPlan{
		RunID:       "test-run-123",
		RunbookPath: "test.yaml",
		Steps: []engine.ResolvedStep{
			{ID: "step-1", Kind: "cli"},
			{ID: "step-2", Kind: "choice"},
			{ID: "step-3", Kind: "cli"},
		},
	}

	return &fakeRunHandle{
		plan: plan,
		state: engine.RunState{
			RunID:            "test-run-123",
			RunbookPath:      "test.yaml",
			Status:           engine.RunStatusRunning,
			CurrentStep:      "step-1",
			CurrentStepIndex: 0,
			Plan:             plan,
		},
		events: make(chan engine.Event, 10),
	}
}

func (f *fakeRunHandle) Next(ctx context.Context) (*engine.StepResult, error) {
	// Stub implementation
	return nil, nil
}

func (f *fakeRunHandle) Approve(ctx context.Context, decision engine.ApprovalDecision) error {
	return nil
}

func (f *fakeRunHandle) SubmitEvidence(ctx context.Context, stepID string, ev map[string]*engine.EvidenceValue) error {
	return nil
}

func (f *fakeRunHandle) Cancel(ctx context.Context, reason string) error {
	return nil
}

func (f *fakeRunHandle) State() engine.RunState {
	return f.state
}

func (f *fakeRunHandle) Events() <-chan engine.Event {
	return f.events
}

func (f *fakeRunHandle) SendEvent(evt engine.Event) {
	f.events <- evt
}

// Check if implementation exists by attempting to call IsImplemented
// This is a compile-time check - if tui package doesn't have this function,
// tests will be skipped
func init() {
	// This will cause compilation to fail if tui package doesn't exist
	// In that case, Roy should add a stub IsImplemented() function
	_ = tui.IsImplemented
}
