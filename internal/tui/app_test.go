package tui_test

import (
	"context"
	"io"
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/ormasoftchile/gert-tui/internal/tui"
	"github.com/ormasoftchile/gert/pkg/engine"
	"github.com/ormasoftchile/gert/pkg/input"
)

// fakeHandle is a minimal engine.RunHandle for tests.
type fakeHandle struct {
	state  engine.RunState
	events chan engine.Event
}

func (f *fakeHandle) State() engine.RunState     { return f.state }
func (f *fakeHandle) Events() <-chan engine.Event { return f.events }
func (f *fakeHandle) Next(_ context.Context) (*engine.StepResult, error) {
	return nil, io.EOF
}
func (f *fakeHandle) Cancel(_ context.Context, _ string) error { return nil }
func (f *fakeHandle) Approve(_ context.Context, _ engine.ApprovalDecision) error {
	return nil
}
func (f *fakeHandle) SubmitEvidence(_ context.Context, _ string, _ map[string]*engine.EvidenceValue) error {
	return nil
}

// newTestApp builds a *TUIApp with the given step IDs and a 120×40 window.
func newTestApp(stepIDs ...string) *tui.TUIApp {
	steps := make([]engine.ResolvedStep, len(stepIDs))
	for i, id := range stepIDs {
		steps[i] = engine.ResolvedStep{ID: id, Depth: 0}
	}
	plan := &engine.ExecutionPlan{Steps: steps}
	h := &fakeHandle{
		state:  engine.RunState{Plan: plan},
		events: make(chan engine.Event, 10),
	}
	app := tui.NewTUIApp(h, "test-runbook", make(chan tui.PromptRequest, 1))
	m, _ := app.Update(tea.WindowSizeMsg{Width: 120, Height: 40})
	return m.(*tui.TUIApp)
}

// updateApp is a helper that calls Update and casts back to *TUIApp.
func updateApp(app *tui.TUIApp, msg tea.Msg) (*tui.TUIApp, tea.Cmd) {
	m, cmd := app.Update(msg)
	return m.(*tui.TUIApp), cmd
}

func TestUpdate_WindowSizeMsg(t *testing.T) {
	app := newTestApp()
	if app.Width() != 120 {
		t.Errorf("want width=120, got %d", app.Width())
	}
	if app.Height() != 40 {
		t.Errorf("want height=40, got %d", app.Height())
	}
}

func TestUpdate_StepStartedEvent(t *testing.T) {
	app := newTestApp("step1")
	app, _ = updateApp(app, tui.WrapEvent(engine.Event{
		Kind:    "step/started",
		Payload: map[string]any{"step_id": "step1"},
	}))
	if got := app.GetStepStatus("step1"); got != "running" {
		t.Errorf("want step status=running, got %q", got)
	}
}

func TestUpdate_StepCompletedEvent(t *testing.T) {
	app := newTestApp("step1")
	app, _ = updateApp(app, tui.WrapEvent(engine.Event{
		Kind:    "step/completed",
		Payload: map[string]any{"step_id": "step1"},
	}))
	if got := app.GetStepStatus("step1"); got != "completed" {
		t.Errorf("want step status=completed, got %q", got)
	}
}

func TestUpdate_StepFailedEvent(t *testing.T) {
	app := newTestApp("step1")
	app, _ = updateApp(app, tui.WrapEvent(engine.Event{
		Kind:    "step/failed",
		Payload: map[string]any{"step_id": "step1", "error": "timeout"},
	}))
	if got := app.GetStepStatus("step1"); got != "failed" {
		t.Errorf("want step status=failed, got %q", got)
	}
	if got := app.GetErr(); got != "timeout" {
		t.Errorf("want err=timeout, got %q", got)
	}
}

func TestUpdate_StepSkippedEvent(t *testing.T) {
	app := newTestApp("step1")
	app, _ = updateApp(app, tui.WrapEvent(engine.Event{
		Kind:    "step/skipped",
		Payload: map[string]any{"step_id": "step1"},
	}))
	if got := app.GetStepStatus("step1"); got != "skipped" {
		t.Errorf("want step status=skipped, got %q", got)
	}
}

func TestUpdate_StepOutputEvent(t *testing.T) {
	app := newTestApp("step1")
	app, _ = updateApp(app, tui.WrapEvent(engine.Event{
		Kind:    "step/output",
		Payload: map[string]any{"step_id": "step1", "output": "hello world"},
	}))
	output := app.GetStepOutput("step1")
	found := false
	for _, line := range output {
		if strings.Contains(line, "hello world") {
			found = true
			break
		}
	}
	if !found {
		t.Errorf("expected output to contain 'hello world', got %v", output)
	}
}

func TestUpdate_RunCompletedEvent(t *testing.T) {
	app := newTestApp("step1")
	app, cmd := updateApp(app, tui.WrapEvent(engine.Event{
		Kind:    "run/completed",
		Payload: map[string]any{},
	}))
	if got := app.GetRunStatus(); got != "completed" {
		t.Errorf("want run status=completed, got %q", got)
	}
	if cmd == nil {
		t.Error("want tea.Quit cmd, got nil")
	}
	if _, ok := cmd().(tea.QuitMsg); !ok {
		t.Error("expected cmd() to return tea.QuitMsg")
	}
}

func TestUpdate_RunFailedEvent(t *testing.T) {
	app := newTestApp("step1")
	app, _ = updateApp(app, tui.WrapEvent(engine.Event{
		Kind:    "run/failed",
		Payload: map[string]any{},
	}))
	if got := app.GetRunStatus(); got != "failed" {
		t.Errorf("want run status=failed, got %q", got)
	}
}

func TestUpdate_QKey_NoPrompt(t *testing.T) {
	app := newTestApp()
	_, cmd := updateApp(app, tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'q'}})
	if cmd == nil {
		t.Error("want quit cmd after pressing q, got nil")
	}
	if _, ok := cmd().(tea.QuitMsg); !ok {
		t.Error("expected cmd() to return tea.QuitMsg")
	}
}

func TestUpdate_CtrlC_NoPrompt(t *testing.T) {
	app := newTestApp()
	_, cmd := updateApp(app, tea.KeyMsg{Type: tea.KeyCtrlC})
	if cmd == nil {
		t.Error("want quit cmd after ctrl+c, got nil")
	}
	if _, ok := cmd().(tea.QuitMsg); !ok {
		t.Error("expected cmd() to return tea.QuitMsg")
	}
}

func TestUpdate_PromptDownKeyIncreasesSel(t *testing.T) {
	app := newTestApp("step1")
	pr := tui.PromptRequest{
		Kind: "choice",
		Payload: input.ChoiceRequest{
			Options: []input.Option{
				{Label: "Option A", Value: "a"},
				{Label: "Option B", Value: "b"},
			},
		},
		Response: make(chan interface{}, 1),
		Err:      make(chan error, 1),
	}
	app, _ = updateApp(app, tui.WrapPrompt(pr))
	if !app.HasPendingPrompt() {
		t.Fatal("expected a pending prompt after WrapPrompt")
	}
	initialSel := app.GetPromptSel()

	app, _ = updateApp(app, tea.KeyMsg{Type: tea.KeyDown})
	if app.GetPromptSel() <= initialSel {
		t.Errorf("expected promptSel > %d after down key, got %d", initialSel, app.GetPromptSel())
	}
}

func TestUpdate_PromptEnterClearsPrompt(t *testing.T) {
	app := newTestApp("step1")
	respCh := make(chan interface{}, 1)
	pr := tui.PromptRequest{
		Kind: "choice",
		Payload: input.ChoiceRequest{
			Options: []input.Option{
				{Label: "Option A", Value: "a"},
				{Label: "Option B", Value: "b"},
			},
		},
		Response: respCh,
		Err:      make(chan error, 1),
	}
	app, _ = updateApp(app, tui.WrapPrompt(pr))
	if !app.HasPendingPrompt() {
		t.Fatal("expected pending prompt")
	}

	app, _ = updateApp(app, tea.KeyMsg{Type: tea.KeyEnter})
	if app.HasPendingPrompt() {
		t.Error("expected no pending prompt after enter")
	}

	select {
	case resp := <-respCh:
		cr, ok := resp.(*input.ChoiceResponse)
		if !ok {
			t.Fatalf("expected *input.ChoiceResponse, got %T", resp)
		}
		if len(cr.Selected) == 0 {
			t.Error("expected at least one selected option in response")
		}
	default:
		t.Error("expected response to be sent to channel after enter")
	}
}
