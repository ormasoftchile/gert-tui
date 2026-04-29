package tui_test

import (
"testing"

"github.com/ormasoftchile/gert-tui/internal/tui"
"github.com/ormasoftchile/gert/pkg/engine"
tea "github.com/charmbracelet/bubbletea"
)

func TestTUIApp_WindowSizeMsg(t *testing.T) {
if !tui.IsImplemented() {
t.Skip("TUIApp implementation pending")
}

handle := newFakeRunHandle()
promptReqs := make(chan tui.PromptRequest, 1)
app := tui.NewTUIApp(handle, "test.yaml", promptReqs)

msg := tea.WindowSizeMsg{Width: 120, Height: 40}
updatedModel, _ := app.Update(msg)
updatedApp := updatedModel.(*tui.TUIApp)

if updatedApp.Width() != 120 {
t.Errorf("expected width=120, got %d", updatedApp.Width())
}
if updatedApp.Height() != 40 {
t.Errorf("expected height=40, got %d", updatedApp.Height())
}
}

func TestTUIApp_StepRunningEvent(t *testing.T) {
if !tui.IsImplemented() {
t.Skip("TUIApp implementation pending")
}

handle := newFakeRunHandle()
promptReqs := make(chan tui.PromptRequest, 1)
app := tui.NewTUIApp(handle, "test.yaml", promptReqs)

evt := engine.Event{
Kind:    "step/started",
Payload: map[string]any{"step_id": "step-1"},
}

updatedModel, _ := app.Update(tui.WrapEvent(evt))
updatedApp := updatedModel.(*tui.TUIApp)

stepStatus := updatedApp.GetStepStatus("step-1")
if stepStatus != "running" {
t.Errorf("expected step status=running, got %s", stepStatus)
}
}

func TestTUIApp_StepCompletedEvent(t *testing.T) {
if !tui.IsImplemented() {
t.Skip("TUIApp implementation pending")
}

handle := newFakeRunHandle()
promptReqs := make(chan tui.PromptRequest, 1)
app := tui.NewTUIApp(handle, "test.yaml", promptReqs)

updatedModel, _ := app.Update(tui.WrapEvent(engine.Event{
Kind:    "step/completed",
Payload: map[string]any{"step_id": "step-2"},
}))
updatedApp := updatedModel.(*tui.TUIApp)

stepStatus := updatedApp.GetStepStatus("step-2")
if stepStatus != "completed" {
t.Errorf("expected step status=completed, got %s", stepStatus)
}
}

func TestTUIApp_StepFailedEvent(t *testing.T) {
if !tui.IsImplemented() {
t.Skip("TUIApp implementation pending")
}

handle := newFakeRunHandle()
promptReqs := make(chan tui.PromptRequest, 1)
app := tui.NewTUIApp(handle, "test.yaml", promptReqs)

updatedModel, _ := app.Update(tui.WrapEvent(engine.Event{
Kind:    "step/failed",
Payload: map[string]any{"step_id": "step-3", "error": "command not found"},
}))
updatedApp := updatedModel.(*tui.TUIApp)

if updatedApp.GetStepStatus("step-3") != "failed" {
t.Errorf("expected step status=failed, got %s", updatedApp.GetStepStatus("step-3"))
}
}

func TestTUIApp_RunFailedEvent(t *testing.T) {
if !tui.IsImplemented() {
t.Skip("TUIApp implementation pending")
}

handle := newFakeRunHandle()
promptReqs := make(chan tui.PromptRequest, 1)
app := tui.NewTUIApp(handle, "test.yaml", promptReqs)

updatedModel, _ := app.Update(tui.WrapEvent(engine.Event{
Kind:    "run/failed",
Payload: map[string]any{"error": "critical failure"},
}))
updatedApp := updatedModel.(*tui.TUIApp)

if updatedApp.GetRunStatus() != "failed" {
t.Errorf("expected run status=failed, got %s", updatedApp.GetRunStatus())
}
}
