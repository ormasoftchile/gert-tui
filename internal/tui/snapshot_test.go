package tui_test

import (
	"testing"

	"github.com/charmbracelet/x/exp/golden"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/ormasoftchile/gert-tui/internal/tui"
	"github.com/ormasoftchile/gert/pkg/engine"
	"github.com/ormasoftchile/gert/pkg/input"
)

func TestSnapshot_InitialRender(t *testing.T) {
	if !tui.IsImplemented() {
		t.Skip("TUIApp implementation pending")
	}

	handle := newFakeRunHandle()
	promptReqs := make(chan tui.PromptRequest, 1)
	app := tui.NewTUIApp(handle, "test.yaml", promptReqs)

	// Send window size
	updatedModel, _ := app.Update(tea.WindowSizeMsg{Width: 80, Height: 24})
	app = updatedModel.(*tui.TUIApp)

	// Get the rendered view
	got := app.View()
	golden.RequireEqual(t, []byte(got))
}

func TestSnapshot_StepRunning(t *testing.T) {
	if !tui.IsImplemented() {
		t.Skip("TUIApp implementation pending")
	}

	handle := newFakeRunHandle()
	promptReqs := make(chan tui.PromptRequest, 1)
	app := tui.NewTUIApp(handle, "test.yaml", promptReqs)

	// Set window size
	updatedModel, _ := app.Update(tea.WindowSizeMsg{Width: 80, Height: 24})
	app = updatedModel.(*tui.TUIApp)

	// Send step/started event
	evt := engine.Event{
		Kind:    "step/started",
		Payload: map[string]any{"step_id": "step-1"},
	}
	updatedModel, _ = app.Update(tui.WrapEvent(evt))
	app = updatedModel.(*tui.TUIApp)

	// Get the rendered view
	got := app.View()
	golden.RequireEqual(t, []byte(got))
}

func TestSnapshot_StepCompleted(t *testing.T) {
	if !tui.IsImplemented() {
		t.Skip("TUIApp implementation pending")
	}

	handle := newFakeRunHandle()
	promptReqs := make(chan tui.PromptRequest, 1)
	app := tui.NewTUIApp(handle, "test.yaml", promptReqs)

	// Set window size
	updatedModel, _ := app.Update(tea.WindowSizeMsg{Width: 80, Height: 24})
	app = updatedModel.(*tui.TUIApp)

	// Send step/started event
	evt1 := engine.Event{
		Kind:    "step/started",
		Payload: map[string]any{"step_id": "step-1"},
	}
	updatedModel, _ = app.Update(tui.WrapEvent(evt1))
	app = updatedModel.(*tui.TUIApp)

	// Send step/completed event with output
	evt2 := engine.Event{
		Kind:    "step/completed",
		Payload: map[string]any{"step_id": "step-1"},
	}
	updatedModel, _ = app.Update(tui.WrapEvent(evt2))
	app = updatedModel.(*tui.TUIApp)

	// Add some output manually (simulating what would come from step/output events)
	// Since we can't easily inject output, we'll just show completed state
	got := app.View()
	golden.RequireEqual(t, []byte(got))
}

func TestSnapshot_PromptModal(t *testing.T) {
	if !tui.IsImplemented() {
		t.Skip("TUIApp implementation pending")
	}

	handle := newFakeRunHandle()
	promptReqs := make(chan tui.PromptRequest, 1)
	app := tui.NewTUIApp(handle, "test.yaml", promptReqs)

	// Set window size
	updatedModel, _ := app.Update(tea.WindowSizeMsg{Width: 80, Height: 24})
	app = updatedModel.(*tui.TUIApp)

	// Send a prompt request (simulating what would come from the prompt channel)
	// We'll create a choice prompt
	choiceReq := input.ChoiceRequest{
		StepID:  "step-2",
		Prompt:  "Select a network diagnostic to run",
		Options: []input.Option{
			{Label: "DNS Lookup", Value: "dns"},
			{Label: "Traceroute", Value: "traceroute"},
			{Label: "SSL Certificate Check", Value: "ssl"},
		},
		Multiple: false,
	}

	// Create a prompt request and send it to the app
	promptReq := tui.PromptRequest{
		Kind:     "choice",
		Payload:  choiceReq,
		Response: make(chan any, 1),
		Err:      make(chan error, 1),
	}

	// Convert to promptMsg and update the app
	updatedModel, _ = app.Update(tui.WrapPrompt(promptReq))
	app = updatedModel.(*tui.TUIApp)

	// Get the rendered view
	got := app.View()
	golden.RequireEqual(t, []byte(got))
}

func TestSnapshot_NarrowTerminal(t *testing.T) {
	if !tui.IsImplemented() {
		t.Skip("TUIApp implementation pending")
	}

	handle := newFakeRunHandle()
	promptReqs := make(chan tui.PromptRequest, 1)
	app := tui.NewTUIApp(handle, "test.yaml", promptReqs)

	// Send narrow window size (below 80×24 minimum)
	updatedModel, _ := app.Update(tea.WindowSizeMsg{Width: 40, Height: 20})
	app = updatedModel.(*tui.TUIApp)

	// Get the rendered view (should show degraded/error message)
	got := app.View()
	golden.RequireEqual(t, []byte(got))
}

func TestSnapshot_RunComplete(t *testing.T) {
	if !tui.IsImplemented() {
		t.Skip("TUIApp implementation pending")
	}

	handle := newFakeRunHandle()
	promptReqs := make(chan tui.PromptRequest, 1)
	app := tui.NewTUIApp(handle, "test.yaml", promptReqs)

	// Set window size
	updatedModel, _ := app.Update(tea.WindowSizeMsg{Width: 80, Height: 24})
	app = updatedModel.(*tui.TUIApp)

	// Complete all steps
	for _, stepID := range []string{"step-1", "step-2", "step-3"} {
		evt1 := engine.Event{
			Kind:    "step/started",
			Payload: map[string]any{"step_id": stepID},
		}
		updatedModel, _ = app.Update(tui.WrapEvent(evt1))
		app = updatedModel.(*tui.TUIApp)

		evt2 := engine.Event{
			Kind:    "step/completed",
			Payload: map[string]any{"step_id": stepID},
		}
		updatedModel, _ = app.Update(tui.WrapEvent(evt2))
		app = updatedModel.(*tui.TUIApp)
	}

	// Send run/completed event
	evt := engine.Event{
		Kind:    "run/completed",
		Payload: map[string]any{},
	}
	updatedModel, _ = app.Update(tui.WrapEvent(evt))
	app = updatedModel.(*tui.TUIApp)

	// Get the rendered view
	got := app.View()
	golden.RequireEqual(t, []byte(got))
}
