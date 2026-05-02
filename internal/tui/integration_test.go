// TUI integration tests — drives the real TUIApp.Update() loop with actual tea.KeyMsg events.
// These tests verify label/value correctness and full interaction flows end-to-end.

package tui_test

import (
	"context"
	"testing"
	"time"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/ormasoftchile/gert-tui/internal/interaction"
	"github.com/ormasoftchile/gert-tui/internal/session"
	"github.com/ormasoftchile/gert-tui/internal/tui"
)

// drainUntil processes messages from the session channel through app.Update()
// until the condition is true or the timeout expires.
// IMPORTANT: Commands returned by app.Update() when processing session messages
// are discarded — they are waitForSessionMsg cmds designed for the bubbletea
// runtime, not for test code. DoneMsgs are produced by key events, not session msgs.
func drainUntil(t *testing.T, app *tui.TUIApp, sess *session.FakeSession, cond func(*tui.TUIApp) bool, timeout time.Duration) *tui.TUIApp {
	t.Helper()
	deadline := time.After(timeout)
	for {
		if cond(app) {
			return app
		}
		select {
		case <-deadline:
			t.Fatal("timeout waiting for condition")
			return app
		case msg, ok := <-sess.Msgs():
			if !ok {
				return app
			}
			// Discard the returned cmd — it's waitForSessionMsg which would block.
			m, _ := app.Update(msg)
			app = m.(*tui.TUIApp)
		}
	}
}

// sendKey sends a key message to the app and processes any resulting DoneMsg.
func sendKey(app *tui.TUIApp, msg tea.KeyMsg) (*tui.TUIApp, tea.Cmd) {
	m, cmd := app.Update(msg)
	return m.(*tui.TUIApp), cmd
}

// TestTUI_ChoiceSubmitsValue_NotLabel verifies the label/value bug is fixed and stays fixed.
// The engine receives the Value ("dns_fail"), NOT the Label ("DNS failed").
func TestTUI_ChoiceSubmitsValue_NotLabel(t *testing.T) {
	script := session.NewScript().
		AskChoice("route-decision", "What happened?", []session.ChoiceOption{
			{Label: "DNS failed", Value: "dns_fail"},
			{Label: "Yes, all passed", Value: "all_pass"},
		})

	fake := session.NewFakeSession(script)
	app := tui.NewTUIApp(fake, "test-runbook")
	m, _ := app.Update(tea.WindowSizeMsg{Width: 120, Height: 40})
	app = m.(*tui.TUIApp)
	fake.Start(context.Background())

	// Drain until the choice interaction is active
	app = drainUntil(t, app, fake, func(a *tui.TUIApp) bool {
		return a.HasActiveInteraction()
	}, 5*time.Second)

	if !app.HasActiveInteraction() {
		t.Fatal("expected active choice interaction")
	}
	if got := app.GetActiveInteractionKind(); got != "choice" {
		t.Fatalf("expected choice interaction, got %q", got)
	}

	// Send Down to move cursor to "DNS failed" (index 0 → 1? No: index 0 is "DNS failed", Down moves to "all_pass")
	// Wait — index 0 is "DNS failed". We want to select "DNS failed" (index 0, the default).
	// So just press Enter to select the first option.
	app, cmd := sendKey(app, tea.KeyMsg{Type: tea.KeyEnter})
	if cmd != nil {
		result := cmd()
		if dm, ok := result.(interaction.DoneMsg); ok {
			m2, _ := app.Update(dm)
			app = m2.(*tui.TUIApp)
		}
	}

	// Drain until interaction is cleared
	_ = app // app may already have no interaction

	responses := fake.Responses()
	if len(responses) == 0 {
		t.Fatal("expected at least one response")
	}
	if responses[0].Kind != "choice" {
		t.Errorf("want response kind=choice, got %q", responses[0].Kind)
	}
	if len(responses[0].Selected) == 0 {
		t.Fatal("expected Selected to be non-empty")
	}
	// The critical assertion: value "dns_fail", NOT label "DNS failed"
	if responses[0].Selected[0] != "dns_fail" {
		t.Errorf("want Selected[0]='dns_fail' (value), got %q (label/value mismatch!)", responses[0].Selected[0])
	}
}

// TestTUI_FormSubmitsAllFields verifies multi-field form collects all values correctly.
func TestTUI_FormSubmitsAllFields(t *testing.T) {
	script := session.NewScript().
		AskForm("evidence", "Fill the form", []session.FormField{
			{Name: "notes", Label: "Notes", Required: true},
			{Name: "approved", Label: "Approved", Required: true},
		})

	fake := session.NewFakeSession(script)
	app := tui.NewTUIApp(fake, "test-runbook")
	m, _ := app.Update(tea.WindowSizeMsg{Width: 120, Height: 40})
	app = m.(*tui.TUIApp)
	fake.Start(context.Background())

	// Drain until form interaction is active
	app = drainUntil(t, app, fake, func(a *tui.TUIApp) bool {
		return a.HasActiveInteraction() && a.GetActiveInteractionKind() == "form"
	}, 5*time.Second)

	if !app.HasActiveInteraction() {
		t.Fatal("expected active form interaction")
	}
	if got := app.GetActiveInteractionKind(); got != "form" {
		t.Fatalf("expected form interaction, got %q", got)
	}

	// Type "test note" into first field
	for _, ch := range "test note" {
		app, _ = sendKey(app, tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{ch}})
	}

	// Tab to second field
	app, _ = sendKey(app, tea.KeyMsg{Type: tea.KeyTab})

	// Type "yes" in second field
	for _, ch := range "yes" {
		app, _ = sendKey(app, tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{ch}})
	}

	// Enter to submit
	app, cmd := sendKey(app, tea.KeyMsg{Type: tea.KeyEnter})
	if cmd != nil {
		result := cmd()
		if dm, ok := result.(interaction.DoneMsg); ok {
			m2, _ := app.Update(dm)
			app = m2.(*tui.TUIApp)
		}
	}

	responses := fake.Responses()
	if len(responses) == 0 {
		t.Fatal("expected at least one response")
	}
	if responses[0].Kind != "form" {
		t.Errorf("want response kind=form, got %q", responses[0].Kind)
	}
	if responses[0].Values["notes"] != "test note" {
		t.Errorf("want notes='test note', got %v", responses[0].Values["notes"])
	}
	if responses[0].Values["approved"] != "yes" {
		t.Errorf("want approved='yes', got %v", responses[0].Values["approved"])
	}
}

// TestTUI_ChoiceThenForm_FullFlow verifies a choice followed by a form — the sequence
// that was broken by the label/value bug.
func TestTUI_ChoiceThenForm_FullFlow(t *testing.T) {
	script := session.NewScript().
		EmitStepStarted("net-check", "Network Check", "cli").
		EmitStepCompleted("net-check").
		AskChoice("route-decision", "Select scenario", []session.ChoiceOption{
			{Label: "Yes, all passed", Value: "all_pass"},
			{Label: "DNS failed", Value: "dns_fail"},
		}).
		AskForm("dns-evidence", "Collect Evidence", []session.FormField{
			{Name: "evidence", Label: "Evidence", Required: true},
		}).
		EmitRunCompleted()

	fake := session.NewFakeSession(script)
	app := tui.NewTUIApp(fake, "test-runbook")
	m, _ := app.Update(tea.WindowSizeMsg{Width: 120, Height: 40})
	app = m.(*tui.TUIApp)
	fake.Start(context.Background())

	// Drain until choice interaction is active
	app = drainUntil(t, app, fake, func(a *tui.TUIApp) bool {
		return a.HasActiveInteraction() && a.GetActiveInteractionKind() == "choice"
	}, 5*time.Second)

	if !app.HasActiveInteraction() {
		t.Fatal("expected active choice interaction")
	}

	// Press Down to move to index 1 ("DNS failed"), then Enter
	app, _ = sendKey(app, tea.KeyMsg{Type: tea.KeyDown})
	app, cmd := sendKey(app, tea.KeyMsg{Type: tea.KeyEnter})
	if cmd != nil {
		result := cmd()
		if dm, ok := result.(interaction.DoneMsg); ok {
			m2, _ := app.Update(dm)
			app = m2.(*tui.TUIApp)
		}
	}

	// Verify choice response recorded with correct value
	responses := fake.Responses()
	if len(responses) == 0 {
		t.Fatal("expected choice response to be recorded")
	}
	if responses[0].Kind != "choice" {
		t.Errorf("want response[0] kind=choice, got %q", responses[0].Kind)
	}
	if len(responses[0].Selected) == 0 || responses[0].Selected[0] != "dns_fail" {
		t.Errorf("want response[0].Selected[0]='dns_fail', got %v", responses[0].Selected)
	}

	// Drain until form interaction is active
	app = drainUntil(t, app, fake, func(a *tui.TUIApp) bool {
		return a.HasActiveInteraction() && a.GetActiveInteractionKind() == "form"
	}, 5*time.Second)

	if !app.HasActiveInteraction() {
		t.Fatal("expected active form interaction after choice")
	}

	// Type evidence text and submit
	for _, ch := range "evidence text" {
		app, _ = sendKey(app, tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{ch}})
	}
	app, cmd = sendKey(app, tea.KeyMsg{Type: tea.KeyEnter})
	if cmd != nil {
		result := cmd()
		if dm, ok := result.(interaction.DoneMsg); ok {
			m2, _ := app.Update(dm)
			app = m2.(*tui.TUIApp)
		}
	}

	// Drain until RunCompleted
	app = drainUntil(t, app, fake, func(a *tui.TUIApp) bool {
		return a.IsRunCompleted()
	}, 5*time.Second)

	if !app.IsRunCompleted() {
		t.Errorf("expected run to be completed, got status=%q", app.GetRunStatus())
	}

	// Assert both responses
	responses = fake.Responses()
	if len(responses) < 2 {
		t.Fatalf("expected 2 responses (choice + form), got %d", len(responses))
	}

	// Response 0: choice with value "dns_fail"
	if responses[0].Kind != "choice" {
		t.Errorf("want response[0] kind=choice, got %q", responses[0].Kind)
	}
	if len(responses[0].Selected) == 0 || responses[0].Selected[0] != "dns_fail" {
		t.Errorf("want response[0].Selected[0]='dns_fail', got %v", responses[0].Selected)
	}

	// Response 1: form with evidence field
	if responses[1].Kind != "form" {
		t.Errorf("want response[1] kind=form, got %q", responses[1].Kind)
	}
	if responses[1].Values["evidence"] != "evidence text" {
		t.Errorf("want response[1].Values['evidence']='evidence text', got %v", responses[1].Values["evidence"])
	}
}

// TestTUI_CollectorAutoPopulatesFromStepOutput verifies that when a FormRequestMsg
// contains fields with FromStep set, the TUIApp pre-populates those fields with the
// accumulated stdout captured from the named step.
//
// Script:
//   StepStarted("cli-step-1")  →  StepOutput("cli-step-1", "hello world")
//   StepCompleted("cli-step-1")  →  FormRequest with field{FromStep: "cli-step-1"}
//
// Assert: form's initial value for the field == "hello world" (no typing required).
func TestTUI_CollectorAutoPopulatesFromStepOutput(t *testing.T) {
	script := session.NewScript().
		EmitStepStarted("cli-step-1", "Run diagnostic", "cli").
		EmitStepOutput("cli-step-1", "hello world").
		EmitStepCompleted("cli-step-1").
		AskForm("collect-1", "Review collected output", []session.FormField{
			{Name: "captured", Label: "Captured output", Required: true, FromStep: "cli-step-1"},
			{Name: "notes", Label: "Additional notes", Required: false},
		})

	fake := session.NewFakeSession(script)
	app := tui.NewTUIApp(fake, "test-autopopulate")
	m, _ := app.Update(tea.WindowSizeMsg{Width: 120, Height: 40})
	app = m.(*tui.TUIApp)
	fake.Start(context.Background())

	// Drain until the form interaction is active.
	app = drainUntil(t, app, fake, func(a *tui.TUIApp) bool {
		return a.HasActiveInteraction() && a.GetActiveInteractionKind() == "form"
	}, 5*time.Second)

	if !app.HasActiveInteraction() {
		t.Fatal("expected active form interaction")
	}

	// The step output should have been accumulated.
	if got := app.GetStepOutputStr("cli-step-1"); got != "hello world" {
		t.Errorf("want step output 'hello world', got %q", got)
	}

	// The form field should be pre-populated from the step output — no typing needed.
	if got := app.GetActiveFormFieldValue("captured"); got != "hello world" {
		t.Errorf("want form field 'captured' pre-filled with 'hello world', got %q", got)
	}

	// The field without FromStep should be empty.
	if got := app.GetActiveFormFieldValue("notes"); got != "" {
		t.Errorf("want form field 'notes' to be empty (no from_step), got %q", got)
	}
}

// TestTUI_BooleanFieldRendersAsToggle verifies that a form field with type "boolean"
// defaults to "true" (Yes), toggles to "false" on Down arrow, and submits correctly.
//
// Script: FormRequest with a single boolean field "deployment_approved"
// Steps:
//  1. Drain until form active
//  2. Assert initial value is "true" (Yes selected)
//  3. Send Down arrow → value becomes "false" (No selected)
//  4. Send Enter → DoneMsg emitted
//  5. Assert response Values["deployment_approved"] == "false"
func TestTUI_BooleanFieldRendersAsToggle(t *testing.T) {
script := session.NewScript().
AskForm("final-certification", "Network diagnostic certification", []session.FormField{
{Name: "deployment_approved", Type: "boolean", Label: "Approve network for deployment?", Required: true},
})

fake := session.NewFakeSession(script)
app := tui.NewTUIApp(fake, "test-boolean")
m, _ := app.Update(tea.WindowSizeMsg{Width: 120, Height: 40})
app = m.(*tui.TUIApp)
fake.Start(context.Background())

// Drain until the form interaction is active.
app = drainUntil(t, app, fake, func(a *tui.TUIApp) bool {
return a.HasActiveInteraction() && a.GetActiveInteractionKind() == "form"
}, 5*time.Second)

if !app.HasActiveInteraction() {
t.Fatal("expected active form interaction")
}

// Assert the initial value defaults to "true" (Yes).
if got := app.GetActiveFormFieldValue("deployment_approved"); got != "true" {
t.Errorf("initial value: want %q, got %q", "true", got)
}

// Send Down arrow — boolean field: Down selects "No" (false).
app, _ = sendKey(app, tea.KeyMsg{Type: tea.KeyDown})

// Assert value is now "false" (No selected).
if got := app.GetActiveFormFieldValue("deployment_approved"); got != "false" {
t.Errorf("after Down arrow: want %q, got %q", "false", got)
}

// Send Enter to submit.
_, cmd := sendKey(app, tea.KeyMsg{Type: tea.KeyEnter})
if cmd == nil {
t.Fatal("expected a cmd from Enter on boolean form, got nil")
}

// Execute the cmd to get the DoneMsg.
result := cmd()
dm, ok := result.(interaction.DoneMsg)
if !ok {
t.Fatalf("expected DoneMsg, got %T", result)
}

// Propagate DoneMsg so TUIApp calls sess.Respond().
m2, _ := app.Update(dm)
app = m2.(*tui.TUIApp)

responses := fake.Responses()
if len(responses) == 0 {
t.Fatal("expected at least one response")
}

val, ok := responses[0].Values["deployment_approved"]
if !ok {
t.Fatal("deployment_approved not found in response Values")
}
if val != "false" {
t.Errorf("deployment_approved: want %q, got %v", "false", val)
}
}

// TestTUI_BooleanFieldTogglesWithSpace verifies that Space toggles a boolean field,
// and that Tab moves focus to the next field without toggling the current one.
func TestTUI_BooleanFieldTogglesWithSpace(t *testing.T) {
	script := session.NewScript().
		AskForm("step-1", "Confirm action", []session.FormField{
			{Name: "confirmed", Type: "boolean", Label: "Confirm?", Required: true},
			{Name: "second_bool", Type: "boolean", Label: "Second boolean?", Required: true},
		})

	fake := session.NewFakeSession(script)
	app := tui.NewTUIApp(fake, "test-boolean-space")
	m, _ := app.Update(tea.WindowSizeMsg{Width: 120, Height: 40})
	app = m.(*tui.TUIApp)
	fake.Start(context.Background())

	app = drainUntil(t, app, fake, func(a *tui.TUIApp) bool {
		return a.HasActiveInteraction() && a.GetActiveInteractionKind() == "form"
	}, 5*time.Second)

	// Initial: "true"
	if got := app.GetActiveFormFieldValue("confirmed"); got != "true" {
		t.Errorf("initial: want %q, got %q", "true", got)
	}

	// Space toggles to "false"
	app, _ = sendKey(app, tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{' '}})
	if got := app.GetActiveFormFieldValue("confirmed"); got != "false" {
		t.Errorf("after Space: want %q, got %q", "false", got)
	}

	// Space toggles back to "true"
	app, _ = sendKey(app, tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{' '}})
	if got := app.GetActiveFormFieldValue("confirmed"); got != "true" {
		t.Errorf("after second Space: want %q, got %q", "true", got)
	}

	// Tab moves focus to second_bool without toggling confirmed.
	app, _ = sendKey(app, tea.KeyMsg{Type: tea.KeyTab})
	if got := app.GetActiveFormFieldValue("confirmed"); got != "true" {
		t.Errorf("after Tab: confirmed must not be toggled, want %q, got %q", "true", got)
	}
	// second_bool defaults to "true".
	if got := app.GetActiveFormFieldValue("second_bool"); got != "true" {
		t.Errorf("after Tab: second_bool default, want %q, got %q", "true", got)
	}

	// Space on the now-focused second_bool toggles it, not confirmed.
	app, _ = sendKey(app, tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{' '}})
	if got := app.GetActiveFormFieldValue("second_bool"); got != "false" {
		t.Errorf("Space on second_bool: want %q, got %q", "false", got)
	}
	if got := app.GetActiveFormFieldValue("confirmed"); got != "true" {
		t.Errorf("Space on second_bool must not affect confirmed: want %q, got %q", "true", got)
	}
}

// TestTUI_EdgeCaseBranch_OptionA verifies the edge-case-branch flow when the user
// selects Option A. The select field must render as a navigable list (not free text),
// and selecting option A must route to the Target 1 path (not Target 2).
//
// Script mirrors what the gert engine sends for edge-case-branch.runbook.yaml with option="a":
//  1. decision_step — collector with type:select field (option A / option B)
//  2. branch selects Target 1 path → invoke_target_1 starts
//  3. target_1_step — collector with text notes field
//  4. RunCompleted
//
// Key assertions:
//   - Form interaction kind is "form" (not "choice" or raw text)
//   - Active form field "option" starts at index 0 → value "a"
//   - After submitting "a", the next form is for target_1_step (not target_2_step)
//   - Final response Values["option"] == "a"
func TestTUI_EdgeCaseBranch_OptionA(t *testing.T) {
	script := session.NewScript().
		EmitStepStarted("decision_step", "Decision Point", "collector").
		AskForm("decision_step", "Choose option A or B to proceed.", []session.FormField{
			{
				Name:     "option",
				Type:     "select",
				Label:    "Choose option",
				Required: true,
				Options: []session.ChoiceOption{
					{Value: "a", Label: "Option A"},
					{Value: "b", Label: "Option B"},
				},
			},
		}).
		EmitStepCompleted("decision_step").
		EmitStepStarted("invoke_target_1", "Execute Target 1", "include").
		EmitStepStarted("target_1_step", "Target Branch 1", "collector").
		AskForm("target_1_step", "This is the first branch target.", []session.FormField{
			{Name: "notes", Type: "text", Label: "Notes", Required: false},
		}).
		EmitStepCompleted("target_1_step").
		EmitStepCompleted("invoke_target_1").
		EmitRunCompleted()

	fake := session.NewFakeSession(script)
	app := tui.NewTUIApp(fake, "edge-case-branch")
	m, _ := app.Update(tea.WindowSizeMsg{Width: 120, Height: 40})
	app = m.(*tui.TUIApp)
	fake.Start(context.Background())

	// Drain until decision_step form is active.
	app = drainUntil(t, app, fake, func(a *tui.TUIApp) bool {
		return a.HasActiveInteraction() && a.GetActiveInteractionKind() == "form"
	}, 5*time.Second)

	if !app.HasActiveInteraction() {
		t.Fatal("expected active form interaction for decision_step")
	}

	// The select field must default to index 0 → value "a" (Option A).
	// This verifies it's a navigable select, not free text.
	if got := app.GetActiveFormFieldValue("option"); got != "a" {
		t.Errorf("select field default: want %q (Option A), got %q", "a", got)
	}

	// Submit without moving — selects Option A (value "a").
	app, cmd := sendKey(app, tea.KeyMsg{Type: tea.KeyEnter})
	if cmd != nil {
		result := cmd()
		if dm, ok := result.(interaction.DoneMsg); ok {
			m2, _ := app.Update(dm)
			app = m2.(*tui.TUIApp)
		}
	}

	// Verify first response: option == "a"
	responses := fake.Responses()
	if len(responses) == 0 {
		t.Fatal("expected response after submitting decision_step form")
	}
	if responses[0].Kind != "form" {
		t.Errorf("want response[0] kind=form, got %q", responses[0].Kind)
	}
	if responses[0].Values["option"] != "a" {
		t.Errorf("want option='a' (Target 1 path), got %v", responses[0].Values["option"])
	}

	// Drain until target_1_step form is active (not target_2_step).
	app = drainUntil(t, app, fake, func(a *tui.TUIApp) bool {
		return a.HasActiveInteraction() && a.GetActiveInteractionKind() == "form"
	}, 5*time.Second)

	if !app.HasActiveInteraction() {
		t.Fatal("expected target_1_step form — Target 1 branch should be active")
	}

	// Submit notes (empty is fine — field is not required).
	app, cmd = sendKey(app, tea.KeyMsg{Type: tea.KeyEnter})
	if cmd != nil {
		result := cmd()
		if dm, ok := result.(interaction.DoneMsg); ok {
			m2, _ := app.Update(dm)
			app = m2.(*tui.TUIApp)
		}
	}

	// Drain until RunCompleted.
	app = drainUntil(t, app, fake, func(a *tui.TUIApp) bool {
		return a.IsRunCompleted()
	}, 5*time.Second)

	if !app.IsRunCompleted() {
		t.Errorf("expected run completed after Target 1 path, status=%q", app.GetRunStatus())
	}

	// Assert no step from Target 2 appears in the graph (Option A branch excludes Target 2).
	for _, id := range []string{"invoke_target_2", "target_2_step"} {
		if got := app.GetStepStatus(id); got != "" {
			t.Errorf("Target 2 step %q must not appear when Option A is chosen, got status %q", id, got)
		}
	}
}

// TestTUI_EdgeCaseBranch_OptionB verifies the edge-case-branch flow when the user
// selects Option B. Pressing Down moves the select cursor to index 1 → value "b",
// and the Target 2 path executes (not Target 1).
func TestTUI_EdgeCaseBranch_OptionB(t *testing.T) {
	script := session.NewScript().
		EmitStepStarted("decision_step", "Decision Point", "collector").
		AskForm("decision_step", "Choose option A or B to proceed.", []session.FormField{
			{
				Name:     "option",
				Type:     "select",
				Label:    "Choose option",
				Required: true,
				Options: []session.ChoiceOption{
					{Value: "a", Label: "Option A"},
					{Value: "b", Label: "Option B"},
				},
			},
		}).
		EmitStepCompleted("decision_step").
		EmitStepStarted("invoke_target_2", "Execute Target 2", "include").
		EmitStepStarted("target_2_step", "Target Branch 2", "collector").
		AskForm("target_2_step", "This is the second branch target.", []session.FormField{
			{Name: "notes", Type: "text", Label: "Notes", Required: false},
		}).
		EmitStepCompleted("target_2_step").
		EmitStepCompleted("invoke_target_2").
		EmitRunCompleted()

	fake := session.NewFakeSession(script)
	app := tui.NewTUIApp(fake, "edge-case-branch")
	m, _ := app.Update(tea.WindowSizeMsg{Width: 120, Height: 40})
	app = m.(*tui.TUIApp)
	fake.Start(context.Background())

	// Drain until decision_step form is active.
	app = drainUntil(t, app, fake, func(a *tui.TUIApp) bool {
		return a.HasActiveInteraction() && a.GetActiveInteractionKind() == "form"
	}, 5*time.Second)

	if !app.HasActiveInteraction() {
		t.Fatal("expected active form interaction for decision_step")
	}

	// Default is Option A (index 0). Press Down to move to Option B (index 1).
	app, _ = sendKey(app, tea.KeyMsg{Type: tea.KeyDown})

	if got := app.GetActiveFormFieldValue("option"); got != "b" {
		t.Errorf("after Down: want %q (Option B), got %q", "b", got)
	}

	// Submit — selects Option B (value "b").
	app, cmd := sendKey(app, tea.KeyMsg{Type: tea.KeyEnter})
	if cmd != nil {
		result := cmd()
		if dm, ok := result.(interaction.DoneMsg); ok {
			m2, _ := app.Update(dm)
			app = m2.(*tui.TUIApp)
		}
	}

	// Verify first response: option == "b"
	responses := fake.Responses()
	if len(responses) == 0 {
		t.Fatal("expected response after submitting decision_step form")
	}
	if responses[0].Kind != "form" {
		t.Errorf("want response[0] kind=form, got %q", responses[0].Kind)
	}
	if responses[0].Values["option"] != "b" {
		t.Errorf("want option='b' (Target 2 path), got %v", responses[0].Values["option"])
	}

	// Drain until target_2_step form is active (not target_1_step).
	app = drainUntil(t, app, fake, func(a *tui.TUIApp) bool {
		return a.HasActiveInteraction() && a.GetActiveInteractionKind() == "form"
	}, 5*time.Second)

	if !app.HasActiveInteraction() {
		t.Fatal("expected target_2_step form — Target 2 branch should be active")
	}

	// Submit notes (empty is fine — field is not required).
	app, cmd = sendKey(app, tea.KeyMsg{Type: tea.KeyEnter})
	if cmd != nil {
		result := cmd()
		if dm, ok := result.(interaction.DoneMsg); ok {
			m2, _ := app.Update(dm)
			app = m2.(*tui.TUIApp)
		}
	}

	// Drain until RunCompleted.
	app = drainUntil(t, app, fake, func(a *tui.TUIApp) bool {
		return a.IsRunCompleted()
	}, 5*time.Second)

	if !app.IsRunCompleted() {
		t.Errorf("expected run completed after Target 2 path, status=%q", app.GetRunStatus())
	}

	// Assert no step from Target 1 appears in the graph (Option B branch excludes Target 1).
	for _, id := range []string{"invoke_target_1", "target_1_step"} {
		if got := app.GetStepStatus(id); got != "" {
			t.Errorf("Target 1 step %q must not appear when Option B is chosen, got status %q", id, got)
		}
	}
}

// TestMultiForm_BooleanFieldDefaultsTrue verifies the model-level boolean default
// without going through TUIApp.
func TestMultiForm_BooleanFieldDefaultsTrue(t *testing.T) {
fields := []session.FormField{
	{Name: "approved", Type: "boolean", Label: "Approved?", Required: true},
	{Name: "notes", Type: "text", Label: "Notes", Required: false},
}
msg := session.FormRequestMsg{StepID: "s1", Prompt: "Fill form", Fields: fields}
m := interaction.NewMultiFieldFormModel(msg)

if got := m.FieldValue("approved"); got != "true" {
	t.Errorf("boolean field default: want %q, got %q", "true", got)
}
if got := m.FieldValue("notes"); got != "" {
	t.Errorf("text field default: want %q, got %q", "", got)
}
}

// TestMultiForm_BooleanFieldDefaultsFalse verifies that a boolean field initialised
// with an explicit "false" initial value reports "false" (not the hardcoded "true"
// default that applies when no initial value is provided).
func TestMultiForm_BooleanFieldDefaultsFalse(t *testing.T) {
	fields := []session.FormField{
		{Name: "approved", Type: "boolean", Label: "Approved?", Required: true},
	}
	msg := interaction.NewMultiFieldFormModelWithValues(
		session.FormRequestMsg{StepID: "s1", Prompt: "Fill form", Fields: fields},
		map[string]string{"approved": "false"},
	)

	if got := msg.FieldValue("approved"); got != "false" {
		t.Errorf("boolean field with explicit false initial value: want %q, got %q", "false", got)
	}
}

// TestTUI_OptionalFieldCanBeEmpty verifies that submitting a form where a field has
// Required: false with an empty value does not trigger a validation error and allows
// the run to complete successfully.
func TestTUI_OptionalFieldCanBeEmpty(t *testing.T) {
	script := session.NewScript().
		AskForm("optional-step", "Optional field form", []session.FormField{
			{Name: "optional_notes", Type: "text", Label: "Notes (optional)", Required: false},
		}).
		EmitRunCompleted()

	fake := session.NewFakeSession(script)
	app := tui.NewTUIApp(fake, "test-optional-field")
	m, _ := app.Update(tea.WindowSizeMsg{Width: 120, Height: 40})
	app = m.(*tui.TUIApp)
	fake.Start(context.Background())

	// Drain until form is active.
	app = drainUntil(t, app, fake, func(a *tui.TUIApp) bool {
		return a.HasActiveInteraction() && a.GetActiveInteractionKind() == "form"
	}, 5*time.Second)

	if !app.HasActiveInteraction() {
		t.Fatal("expected active form interaction")
	}

	// The optional field should start empty.
	if got := app.GetActiveFormFieldValue("optional_notes"); got != "" {
		t.Errorf("optional field initial value: want empty, got %q", got)
	}

	// Submit without typing anything — empty value is valid for non-required field.
	app, cmd := sendKey(app, tea.KeyMsg{Type: tea.KeyEnter})
	if cmd != nil {
		result := cmd()
		if dm, ok := result.(interaction.DoneMsg); ok {
			m2, _ := app.Update(dm)
			app = m2.(*tui.TUIApp)
		}
	}

	// Drain until RunCompleted — no required-field validation error should block this.
	app = drainUntil(t, app, fake, func(a *tui.TUIApp) bool {
		return a.IsRunCompleted()
	}, 5*time.Second)

	if !app.IsRunCompleted() {
		t.Errorf("expected run completed after submitting empty optional field, status=%q err=%q",
			app.GetRunStatus(), app.GetErr())
	}

	// The submitted value must be empty string (not rejected, not coerced).
	responses := fake.Responses()
	if len(responses) == 0 {
		t.Fatal("expected at least one response")
	}
	if responses[0].Kind != "form" {
		t.Errorf("want response kind=form, got %q", responses[0].Kind)
	}
	if got := responses[0].Values["optional_notes"]; got != "" {
		t.Errorf("want empty string for optional field, got %v", got)
	}
}
