// Phase 3 Gate Tests — Session-Based TUIApp

package tui_test

import (
	"context"
	"fmt"
	"strings"
	"testing"
	"time"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/ormasoftchile/gert-tui/internal/interaction"
	"github.com/ormasoftchile/gert-tui/internal/session"
	"github.com/ormasoftchile/gert-tui/internal/tui"
)

// newTestApp creates a TUIApp with a scripted FakeSession
func newTestAppWithSession(script *session.Script) *tui.TUIApp {
	fake := session.NewFakeSession(script)
	app := tui.NewTUIApp(fake, "test-runbook")
	// Size it
	m, _ := app.Update(tea.WindowSizeMsg{Width: 120, Height: 40})
	return m.(*tui.TUIApp)
}

// sendMsg sends a message directly to Update()
func sendMsg(app *tui.TUIApp, msg tea.Msg) (*tui.TUIApp, tea.Cmd) {
	m, cmd := app.Update(msg)
	return m.(*tui.TUIApp), cmd
}

// Test 1: StepListUpdatesOnStarted
func TestApp_StepListUpdatesOnStarted(t *testing.T) {
	script := session.NewScript().
		EmitStepStarted("step1", "Step 1", "cli")

	app := newTestAppWithSession(script)

	// Send StepStartedMsg directly
	app, _ = sendMsg(app, session.StepStartedMsg{StepID: "step1", Title: "Step 1", Type: "cli"})

	if got := app.GetStepStatus("step1"); got != "running" {
		t.Errorf("want step1 status=running, got %q", got)
	}
}

// Test 2: StepListUpdatesOnCompleted
func TestApp_StepListUpdatesOnCompleted(t *testing.T) {
	script := session.NewScript().
		EmitStepStarted("step1", "Step 1", "cli").
		EmitStepCompleted("step1")

	app := newTestAppWithSession(script)

	// First send StepStartedMsg to add the step
	app, _ = sendMsg(app, session.StepStartedMsg{StepID: "step1", Title: "Step 1", Type: "cli"})

	// Then send StepCompletedMsg
	app, _ = sendMsg(app, session.StepCompletedMsg{StepID: "step1"})

	if got := app.GetStepStatus("step1"); got != "completed" {
		t.Errorf("want step1 status=completed, got %q", got)
	}
}

// Test 3: OutputAppendsOnOutput
func TestApp_OutputAppendsOnOutput(t *testing.T) {
	script := session.NewScript().
		EmitStepStarted("step1", "Step 1", "cli").
		EmitStepOutput("step1", "hello world")

	app := newTestAppWithSession(script)

	// Send StepOutputMsg directly
	app, _ = sendMsg(app, session.StepOutputMsg{StepID: "step1", Text: "hello world"})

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

// Test 4: ShowsChoiceModelWhenPrompted
func TestApp_ShowsChoiceModelWhenPrompted(t *testing.T) {
	script := session.NewScript().
		AskChoice("step1", "Choose an option", []session.ChoiceOption{{Label: "a", Value: "a"}, {Label: "b", Value: "b"}})

	app := newTestAppWithSession(script)

	// Send ChoiceRequestMsg directly
	app, _ = sendMsg(app, session.ChoiceRequestMsg{
		StepID:  "step1",
		Prompt:  "Choose an option",
		Options: []session.ChoiceOption{{Label: "a", Value: "a"}, {Label: "b", Value: "b"}},
	})

	if !app.HasActiveInteraction() {
		t.Error("expected HasActiveInteraction() == true after ChoiceRequestMsg")
	}

	if got := app.GetActiveInteractionKind(); got != "choice" {
		t.Errorf("want interaction kind=choice, got %q", got)
	}
}

// Test 5: ShowsFormModelWhenPrompted
func TestApp_ShowsFormModelWhenPrompted(t *testing.T) {
	script := session.NewScript().
		AskForm("step1", "Fill the form", []session.FormField{
			{Name: "f1", Label: "Field 1", Required: true},
			{Name: "f2", Label: "Field 2", Required: false},
		})

	app := newTestAppWithSession(script)

	// Send FormRequestMsg directly (2 fields → MultiFieldFormModel)
	app, _ = sendMsg(app, session.FormRequestMsg{
		StepID: "step1",
		Prompt: "Fill the form",
		Fields: []session.FormField{
			{Name: "f1", Label: "Field 1", Required: true},
			{Name: "f2", Label: "Field 2", Required: false},
		},
	})

	if !app.HasActiveInteraction() {
		t.Error("expected HasActiveInteraction() == true after FormRequestMsg")
	}

	if got := app.GetActiveInteractionKind(); got != "form" {
		t.Errorf("want interaction kind=form, got %q", got)
	}
}

// Test 6: SubmittingInteractionRespondsToSession
func TestApp_SubmittingInteractionRespondsToSession(t *testing.T) {
	script := session.NewScript().
		AskChoice("step1", "Choose", []session.ChoiceOption{{Label: "option1", Value: "option1"}, {Label: "option2", Value: "option2"}})

	fake := session.NewFakeSession(script)
	app := tui.NewTUIApp(fake, "test-runbook")
	fake.Start(context.Background())

	// Size the window
	m, _ := app.Update(tea.WindowSizeMsg{Width: 120, Height: 40})
	app = m.(*tui.TUIApp)

	// Send ChoiceRequestMsg
	app, _ = sendMsg(app, session.ChoiceRequestMsg{
		StepID:  "step1",
		Prompt:  "Choose",
		Options: []session.ChoiceOption{{Label: "option1", Value: "option1"}, {Label: "option2", Value: "option2"}},
	})

	if !app.HasActiveInteraction() {
		t.Fatal("expected active interaction after ChoiceRequestMsg")
	}

	// Press Down to select second option
	m2, _ := app.Update(tea.KeyMsg{Type: tea.KeyDown})
	app = m2.(*tui.TUIApp)

	// Press Enter to submit
	m3, cmd := app.Update(tea.KeyMsg{Type: tea.KeyEnter})
	app = m3.(*tui.TUIApp)

	// The Enter produces a DoneMsg — send it back to the app
	if cmd != nil {
		doneMsg := cmd()
		if dm, ok := doneMsg.(interaction.DoneMsg); ok {
			m4, _ := app.Update(dm)
			app = m4.(*tui.TUIApp)
		}
	}

	// FakeSession should have recorded the choice response
	responses := fake.Responses()
	if len(responses) == 0 {
		t.Fatal("expected choice response to be recorded in FakeSession")
	}
	if responses[0].Kind != "choice" {
		t.Errorf("want response kind=choice, got %q", responses[0].Kind)
	}

	// After submit, activeInteraction should be nil
	if app.HasActiveInteraction() {
		t.Error("expected no active interaction after submit")
	}
}

// Test 7: RunCompletedIssuesQuit
func TestApp_RunCompletedIssuesQuit(t *testing.T) {
	script := session.NewScript().
		EmitRunCompleted()

	app := newTestAppWithSession(script)

	// Send RunCompletedMsg
	app, _ = sendMsg(app, session.RunCompletedMsg{})

	if got := app.GetRunStatus(); got != "completed" {
		t.Errorf("want run status=completed, got %q", got)
	}

	// Run completed should NOT quit immediately — user must press q.
	// Verify that pressing q now quits.
	_, cmd := sendMsg(app, tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("q")})
	if cmd == nil {
		t.Fatal("expected a cmd after pressing q, got nil")
	}
	msg := cmd()
	if _, ok := msg.(tea.QuitMsg); !ok {
		t.Errorf("expected tea.QuitMsg after q, got %T", msg)
	}
}

// Test 8: RunFailedShowsErrorBanner
func TestApp_RunFailedShowsErrorBanner(t *testing.T) {
	script := session.NewScript().
		EmitRunFailed("network error")

	app := newTestAppWithSession(script)

	// Send RunFailedMsg
	app, _ = sendMsg(app, session.RunFailedMsg{Reason: "network error"})

	if got := app.GetRunStatus(); got != "failed" {
		t.Errorf("want run status=failed, got %q", got)
	}

	if got := app.GetErr(); got != "network error" {
		t.Errorf("want err=network error, got %q", got)
	}
}

// Test 9: FullDnsFailFlow — THE BIG ONE
func TestApp_FullDnsFailFlow(t *testing.T) {
	// Build a scripted session representing the dns_fail path
	script := session.NewScript().
		EmitStepStarted("net-check", "Network Check", "cli").
		EmitStepOutput("net-check", "checking network...").
		EmitStepCompleted("net-check").
		AskChoice("route-decision", "Select test scenario", []session.ChoiceOption{
			{Label: "Yes, all passed", Value: "all_pass"},
			{Label: "DNS failed", Value: "dns_fail"},
			{Label: "Routing failed", Value: "routing_fail"},
			{Label: "TLS failed", Value: "tls_fail"},
		}).
		EmitStepStarted("branch-diagnostics", "Branch Diagnostics", "branch").
		AskForm("dns-evidence", "Collect DNS Evidence", []session.FormField{
			{Name: "dns_config", Label: "DNS Config", Required: true},
			{Name: "alt_dns_result", Label: "Alt DNS Result", Required: false},
		}).
		EmitStepCompleted("branch-diagnostics").
		EmitRunCompleted()

	fake := session.NewFakeSession(script)
	app := tui.NewTUIApp(fake, "net-diag")
	fake.Start(context.Background())

	// Size the window
	m, _ := app.Update(tea.WindowSizeMsg{Width: 120, Height: 40})
	app = m.(*tui.TUIApp)

	// Helper: drain messages from fake session until an interaction appears or timeout
	drainUntilInteraction := func(app *tui.TUIApp) *tui.TUIApp {
		for i := 0; i < 20; i++ {
			select {
			case msg := <-fake.Msgs():
				m, _ := app.Update(msg)
				app = m.(*tui.TUIApp)
				if app.HasActiveInteraction() {
					return app
				}
			case <-time.After(10 * time.Millisecond):
				// Give goroutine time to send messages
				if app.HasActiveInteraction() {
					return app
				}
			}
		}
		return app
	}

	// Step 1: drain until choice interaction appears
	app = drainUntilInteraction(app)

	// At this point, net-check should be completed
	if got := app.GetStepStatus("net-check"); got != "completed" {
		t.Errorf("want net-check=completed, got %q", got)
	}

	// Choice interaction should be active
	if !app.HasActiveInteraction() {
		t.Fatal("expected choice interaction after route-decision")
	}
	if got := app.GetActiveInteractionKind(); got != "choice" {
		t.Errorf("want choice interaction, got %q", got)
	}

	// Step 2: user selects "dns_fail" (index 1) — press Down then Enter
	m2, _ := app.Update(tea.KeyMsg{Type: tea.KeyDown})
	app = m2.(*tui.TUIApp)
	m3, cmd := app.Update(tea.KeyMsg{Type: tea.KeyEnter})
	app = m3.(*tui.TUIApp)

	// The Enter produces a DoneMsg — send it back to the app
	if cmd != nil {
		doneMsg := cmd()
		if dm, ok := doneMsg.(interaction.DoneMsg); ok {
			m4, _ := app.Update(dm)
			app = m4.(*tui.TUIApp)
		}
	}

	// FakeSession should have recorded the choice response
	responses := fake.Responses()
	if len(responses) == 0 {
		t.Fatal("expected choice response to be recorded")
	}
	if responses[0].Kind != "choice" {
		t.Errorf("want response kind=choice, got %q", responses[0].Kind)
	}

	// Step 3: drain until form interaction appears
	app = drainUntilInteraction(app)
	if !app.HasActiveInteraction() {
		t.Fatal("expected form interaction after dns-evidence")
	}
	if got := app.GetActiveInteractionKind(); got != "form" {
		t.Errorf("want form interaction, got %q", got)
	}

	// Step 4: fill the form — type "8.8.8.8" in field 0
	for _, ch := range "8.8.8.8" {
		m5, _ := app.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{ch}})
		app = m5.(*tui.TUIApp)
	}
	// Tab to field 1
	m6, _ := app.Update(tea.KeyMsg{Type: tea.KeyTab})
	app = m6.(*tui.TUIApp)
	// Type "ok" in field 1
	for _, ch := range "ok" {
		m7, _ := app.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{ch}})
		app = m7.(*tui.TUIApp)
	}
	// Enter to submit
	m8, cmd2 := app.Update(tea.KeyMsg{Type: tea.KeyEnter})
	app = m8.(*tui.TUIApp)
	if cmd2 != nil {
		doneMsg2 := cmd2()
		if dm, ok := doneMsg2.(interaction.DoneMsg); ok {
			m9, _ := app.Update(dm)
			app = m9.(*tui.TUIApp)
		}
	}

	// FakeSession should have recorded form response
	responses = fake.Responses()
	if len(responses) < 2 {
		t.Fatalf("expected 2 responses (choice + form), got %d", len(responses))
	}
	formResp := responses[1]
	if formResp.Kind != "form" {
		t.Errorf("want form response, got %q", formResp.Kind)
	}
	if formResp.Values["dns_config"] != "8.8.8.8" {
		t.Errorf("want dns_config=8.8.8.8, got %v", formResp.Values["dns_config"])
	}

	// Step 5: Drain remaining messages (branch-diagnostics completed, run completed)
	app = drainUntilInteraction(app) // This will return when no more interactions

	// The run should be completed now
	if got := app.GetRunStatus(); got != "completed" {
		t.Errorf("want final status=completed, got %q", got)
	}
}

// Keep valid tests from old files

// TestView_TerminalTooSmall — from view_test.go
func TestView_TerminalTooSmall(t *testing.T) {
	script := session.NewScript()
	app := newTestAppWithSession(script)
	app, _ = sendMsg(app, tea.WindowSizeMsg{Width: 79, Height: 24})
	view := app.View()
	if !strings.Contains(view, "Terminal too small") {
		t.Errorf("expected 'Terminal too small' in view for 79x24 terminal, got:\n%s", view)
	}
}

// TestView_NormalSize_NoTooSmallMessage — from view_test.go
func TestView_NormalSize_NoTooSmallMessage(t *testing.T) {
	script := session.NewScript()
	app := newTestAppWithSession(script)
	view := app.View()
	if strings.Contains(view, "Terminal too small") {
		t.Errorf("did not expect 'Terminal too small' for 120x40 terminal, got:\n%s", view)
	}
}

// TestUpdate_WindowSizeMsg — from old app_test.go (adapted)
func TestUpdate_WindowSizeMsg(t *testing.T) {
	script := session.NewScript()
	app := newTestAppWithSession(script)
	if app.Width() != 120 {
		t.Errorf("want width=120, got %d", app.Width())
	}
	if app.Height() != 40 {
		t.Errorf("want height=40, got %d", app.Height())
	}
}

// TestUpdate_QKey_NoInteraction — from old app_test.go (adapted)
func TestUpdate_QKey_NoInteraction(t *testing.T) {
	script := session.NewScript()
	app := newTestAppWithSession(script)
	_, cmd := sendMsg(app, tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'q'}})
	if cmd == nil {
		t.Error("want quit cmd after pressing q, got nil")
	}
	if _, ok := cmd().(tea.QuitMsg); !ok {
		t.Error("expected cmd() to return tea.QuitMsg")
	}
}

// TestUpdate_CtrlC_NoInteraction — from old app_test.go (adapted)
func TestUpdate_CtrlC_NoInteraction(t *testing.T) {
	script := session.NewScript()
	app := newTestAppWithSession(script)
	_, cmd := sendMsg(app, tea.KeyMsg{Type: tea.KeyCtrlC})
	if cmd == nil {
		t.Error("want quit cmd after ctrl+c, got nil")
	}
	if _, ok := cmd().(tea.QuitMsg); !ok {
		t.Error("expected cmd() to return tea.QuitMsg")
	}
}

// Phase 4 Gate Tests — Spinner and Step Metadata

// Test 1: StepStartedMsg carries Title metadata from session layer
func TestSession_StepStartedMsg_CarriesTitle(t *testing.T) {
	script := session.NewScript().
		EmitStepStarted("check-dns", "Check DNS", "cli").
		EmitRunCompleted()
	fake := session.NewFakeSession(script)
	fake.Start(context.Background())

	msg := <-fake.Msgs()
	started, ok := msg.(session.StepStartedMsg)
	if !ok {
		t.Fatalf("expected StepStartedMsg, got %T", msg)
	}
	if started.Title != "Check DNS" {
		t.Errorf("want Title='Check DNS', got %q", started.Title)
	}
	if started.Type != "cli" {
		t.Errorf("want Type='cli', got %q", started.Type)
	}
}

// Test 2: Spinner becomes active when step starts
func TestApp_SpinnerActiveWhileStepRunning(t *testing.T) {
	fake := session.NewFakeSession(session.NewScript())
	app := tui.NewTUIApp(fake, "test")
	m, _ := app.Update(tea.WindowSizeMsg{Width: 120, Height: 40})
	app = m.(*tui.TUIApp)

	app, _ = sendMsg(app, session.StepStartedMsg{StepID: "step1", Title: "Step 1", Type: "cli"})
	if !app.IsSpinning() {
		t.Error("expected spinner active when step is running")
	}
}

// Test 3: Spinner clears when step completes
func TestApp_SpinnerClearsOnStepCompleted(t *testing.T) {
	fake := session.NewFakeSession(session.NewScript())
	app := tui.NewTUIApp(fake, "test")
	m, _ := app.Update(tea.WindowSizeMsg{Width: 120, Height: 40})
	app = m.(*tui.TUIApp)

	app, _ = sendMsg(app, session.StepStartedMsg{StepID: "step1", Title: "Step 1", Type: "cli"})
	app, _ = sendMsg(app, session.StepCompletedMsg{StepID: "step1"})
	if app.IsSpinning() {
		t.Error("expected spinner inactive after step completed")
	}
}

// Test 4: View shows step title in step list
func TestView_StepTitleShownInStepList(t *testing.T) {
	fake := session.NewFakeSession(session.NewScript())
	app := tui.NewTUIApp(fake, "test")
	m, _ := app.Update(tea.WindowSizeMsg{Width: 120, Height: 40})
	app = m.(*tui.TUIApp)

	// Send a step with a meaningful title
	app, _ = sendMsg(app, session.StepStartedMsg{
		StepID: "check-dns",
		Title:  "Check DNS Resolution",
		Type:   "cli",
	})

	view := app.View()
	if !strings.Contains(view, "Check DNS Resolution") {
		t.Errorf("expected step title in view, got:\n%s", view)
	}
}

// TestApp_DisplayOrder_NestedChain checks that the rendered display reflects
// authoring order. The engine emits step/started on step entry (outermost
// first for sequential includes), so arrival order already matches authoring
// order — we just verify it survives addOrUpdateStep.
func TestApp_DisplayOrder_NestedChain(t *testing.T) {
	app := tui.NewTUIApp(session.NewFakeSession(session.NewScript()), "test")

	msgs := []session.StepStartedMsg{
		{StepID: "invoke_level_2", Title: "Invoke level 2", Type: "include", NestDepth: 0, DisplayOrder: 0},
		{StepID: "invoke_level_3", Title: "Invoke level 3", Type: "include", NestDepth: 1, DisplayOrder: 1},
		{StepID: "invoke_level_4", Title: "Invoke level 4", Type: "include", NestDepth: 2, DisplayOrder: 2},
		{StepID: "invoke_level_5", Title: "Invoke level 5", Type: "include", NestDepth: 3, DisplayOrder: 3},
		{StepID: "done", Title: "Chain complete", Type: "noop", NestDepth: 4, DisplayOrder: 4},
	}
	for _, msg := range msgs {
		m, _ := app.Update(msg)
		app = m.(*tui.TUIApp)
	}

	got := app.GetDisplaySteps()
	want := []struct {
		id    string
		depth int
	}{
		{"invoke_level_2", 0},
		{"invoke_level_3", 1},
		{"invoke_level_4", 2},
		{"invoke_level_5", 3},
		{"done", 4},
	}

	if len(got) != len(want) {
		t.Fatalf("len(GetDisplaySteps)=%d, want %d; steps=%v", len(got), len(want), got)
	}
	for i, w := range want {
		if got[i].ID != w.id {
			t.Errorf("display[%d]: got ID=%q, want %q", i, got[i].ID, w.id)
		}
		if got[i].Depth != w.depth {
			t.Errorf("display[%d] %q: got Depth=%d, want %d", i, w.id, got[i].Depth, w.depth)
		}
	}
}

// Right panel content tests

// TestApp_RightPanel_DetailCard_NoOutput verifies that focusing a step with no output
// shows a detail card with its name, kind, and status — not a blank panel.
func TestApp_RightPanel_DetailCard_NoOutput(t *testing.T) {
	app := tui.NewTUIApp(session.NewFakeSession(session.NewScript()), "test")
	m, _ := app.Update(tea.WindowSizeMsg{Width: 120, Height: 40})
	app = m.(*tui.TUIApp)

	app, _ = sendMsg(app, session.StepStartedMsg{StepID: "done", Title: "Chain complete", Type: "noop", NestDepth: 0, DisplayOrder: 0})
	app, _ = sendMsg(app, session.StepCompletedMsg{StepID: "done"})

	app.FocusStep("done")

	got := app.GetRightPanelContent()

	if !strings.Contains(got, "Chain complete") {
		t.Errorf("detail card should contain step name 'Chain complete', got:\n%s", got)
	}
	if !strings.Contains(got, "noop") {
		t.Errorf("detail card should contain kind 'noop', got:\n%s", got)
	}
	if !strings.Contains(got, "completed") {
		t.Errorf("detail card should contain status 'completed', got:\n%s", got)
	}
	if !strings.Contains(got, "(no-op step)") {
		t.Errorf("noop detail card should contain '(no-op step)', got:\n%s", got)
	}
	if strings.Contains(got, "(no output)") {
		t.Errorf("noop detail card should not show '(no output)' placeholder, got:\n%s", got)
	}
}

// TestApp_RightPanel_IterateDetail verifies that focusing an iterate step
// produces a structural summary listing each iteration value, instead of the
// bare "(no output)" placeholder.
func TestApp_RightPanel_IterateDetail(t *testing.T) {
	app := tui.NewTUIApp(session.NewFakeSession(session.NewScript()), "test")
	m, _ := app.Update(tea.WindowSizeMsg{Width: 120, Height: 40})
	app = m.(*tui.TUIApp)

	app, _ = sendMsg(app, session.StepStartedMsg{StepID: "loop", Title: "Loop", Type: "iterate"})
	app, _ = sendMsg(app, session.IterationStartedMsg{StepID: "loop", Index: 1, Total: 2, As: "svc", Value: "alpha"})
	app, _ = sendMsg(app, session.IterationCompletedMsg{StepID: "loop", Index: 1, Total: 2, As: "svc", Value: "alpha", Status: "completed"})
	app, _ = sendMsg(app, session.IterationStartedMsg{StepID: "loop", Index: 2, Total: 2, As: "svc", Value: "beta"})
	app, _ = sendMsg(app, session.IterationCompletedMsg{StepID: "loop", Index: 2, Total: 2, As: "svc", Value: "beta", Status: "completed"})
	app, _ = sendMsg(app, session.StepCompletedMsg{StepID: "loop"})

	app.FocusStep("loop")
	got := app.GetRightPanelContent()

	for _, want := range []string{"Iterating over `svc`", "svc = alpha", "svc = beta"} {
		if !strings.Contains(got, want) {
			t.Errorf("iterate detail should contain %q, got:\n%s", want, got)
		}
	}
	if strings.Contains(got, "(no output)") {
		t.Errorf("iterate detail should not show '(no output)', got:\n%s", got)
	}
}

// TestApp_RightPanel_BranchDetail verifies that focusing a branch step
// produces a summary identifying the taken arm.
func TestApp_RightPanel_BranchDetail(t *testing.T) {
	app := tui.NewTUIApp(session.NewFakeSession(session.NewScript()), "test")
	m, _ := app.Update(tea.WindowSizeMsg{Width: 120, Height: 40})
	app = m.(*tui.TUIApp)

	app, _ = sendMsg(app, session.StepStartedMsg{StepID: "decide", Title: "Decide", Type: "branch"})
	app, _ = sendMsg(app, session.StepStartedMsg{
		StepID: "approve", Title: "Approve", Type: "display",
		ParentStepID: "decide", ParentKind: "branch", BranchLabel: "All checks passed",
	})
	app, _ = sendMsg(app, session.StepCompletedMsg{StepID: "approve"})
	app, _ = sendMsg(app, session.StepCompletedMsg{StepID: "decide"})

	app.FocusStep("decide")
	got := app.GetRightPanelContent()

	if !strings.Contains(got, "Taken arm: All checks passed") {
		t.Errorf("branch detail should report taken arm, got:\n%s", got)
	}
	if strings.Contains(got, "(no output)") {
		t.Errorf("branch detail should not show '(no output)', got:\n%s", got)
	}
}

// TestApp_RightPanel_StepOutput verifies that when a step has captured stdout, the right
// panel shows that output (not the detail card).
func TestApp_RightPanel_StepOutput(t *testing.T) {
	app := tui.NewTUIApp(session.NewFakeSession(session.NewScript()), "test")
	m, _ := app.Update(tea.WindowSizeMsg{Width: 120, Height: 40})
	app = m.(*tui.TUIApp)

	app, _ = sendMsg(app, session.StepStartedMsg{StepID: "ping", Title: "Ping host", Type: "cli", NestDepth: 0, DisplayOrder: 0})
	app, _ = sendMsg(app, session.StepOutputMsg{StepID: "ping", Text: "PING 8.8.8.8: 56 bytes"})
	app, _ = sendMsg(app, session.StepCompletedMsg{StepID: "ping"})

	app.FocusStep("ping")

	got := app.GetRightPanelContent()

	if !strings.Contains(got, "PING 8.8.8.8") {
		t.Errorf("right panel should show stdout when available, got:\n%s", got)
	}
	if strings.Contains(got, "Kind:") {
		t.Errorf("right panel should not show detail card when output exists, got:\n%s", got)
	}
}

// TestApp_RightPanel_Unfocused_NoOutput verifies that when nothing is focused and no step
// has output, the panel shows the "(no output)" placeholder.
func TestApp_RightPanel_Unfocused_NoOutput(t *testing.T) {
	app := tui.NewTUIApp(session.NewFakeSession(session.NewScript()), "test")
	m, _ := app.Update(tea.WindowSizeMsg{Width: 120, Height: 40})
	app = m.(*tui.TUIApp)

	app, _ = sendMsg(app, session.StepStartedMsg{StepID: "s1", Title: "Noop", Type: "noop"})
	app, _ = sendMsg(app, session.StepCompletedMsg{StepID: "s1"})

	got := app.GetRightPanelContent()
	if !strings.Contains(got, "(no output)") {
		t.Errorf("unfocused panel with no output should show '(no output)', got:\n%s", got)
	}
}

// TestApp_RightPanel_Unfocused_WithOutput verifies that unfocused panel aggregates all step output.
func TestApp_RightPanel_Unfocused_WithOutput(t *testing.T) {
	app := tui.NewTUIApp(session.NewFakeSession(session.NewScript()), "test")
	m, _ := app.Update(tea.WindowSizeMsg{Width: 120, Height: 40})
	app = m.(*tui.TUIApp)

	app, _ = sendMsg(app, session.StepStartedMsg{StepID: "s1", Title: "Step 1", Type: "cli"})
	app, _ = sendMsg(app, session.StepOutputMsg{StepID: "s1", Text: "line from step1"})
	app, _ = sendMsg(app, session.StepCompletedMsg{StepID: "s1"})

	got := app.GetRightPanelContent()
	if !strings.Contains(got, "line from step1") {
		t.Errorf("unfocused panel with output should show aggregated output, got:\n%s", got)
	}
}

func TestApp_PendingFormAllowsReviewingPreviousStep(t *testing.T) {
	app := tui.NewTUIApp(session.NewFakeSession(session.NewScript()), "test")
	m, _ := app.Update(tea.WindowSizeMsg{Width: 120, Height: 40})
	app = m.(*tui.TUIApp)

	app, _ = sendMsg(app, session.StepStartedMsg{StepID: "ping", Title: "Ping host", Type: "tool"})
	app, _ = sendMsg(app, session.StepOutputMsg{StepID: "ping", Text: "three replies received"})
	app, _ = sendMsg(app, session.StepCompletedMsg{StepID: "ping"})
	app, _ = sendMsg(app, session.StepStartedMsg{StepID: "review", Title: "Review results", Type: "collector"})
	app, _ = sendMsg(app, session.FormRequestMsg{
		StepID: "review",
		Prompt: "Provide feedback",
		Fields: []session.FormField{{Name: "notes", Label: "Notes", Type: "text"}},
	})

	app, _ = sendMsg(app, tea.KeyMsg{Type: tea.KeyEsc})

	if !app.HasActiveInteraction() {
		t.Fatal("reviewing prior output must preserve the pending form")
	}
	if got := app.GetView(); !strings.Contains(got, "three replies received") {
		t.Fatalf("review mode should show the previous tool output, got:\n%s", got)
	}
	if got := app.GetView(); !strings.Contains(got, "Reviewing run output") || strings.Contains(got, "Provide feedback") {
		t.Fatalf("review mode should collapse the form into a review footer, got:\n%s", got)
	}
	app, _ = sendMsg(app, tea.KeyMsg{Type: tea.KeyEsc})
	if got := app.GetView(); !strings.Contains(got, "Provide feedback") {
		t.Fatalf("leaving review mode should restore the pending form, got:\n%s", got)
	}
}

func TestApp_PageUpScrollsOverflowingStepOutput(t *testing.T) {
	app := tui.NewTUIApp(session.NewFakeSession(session.NewScript()), "test")
	m, _ := app.Update(tea.WindowSizeMsg{Width: 100, Height: 24})
	app = m.(*tui.TUIApp)

	app, _ = sendMsg(app, session.StepStartedMsg{StepID: "tool", Title: "Verbose tool", Type: "tool"})
	lines := make([]string, 40)
	for i := range lines {
		lines[i] = fmt.Sprintf("output-line-%02d", i+1)
	}
	app, _ = sendMsg(app, session.StepOutputMsg{StepID: "tool", Text: strings.Join(lines, "\n")})
	app, _ = sendMsg(app, session.StepCompletedMsg{StepID: "tool"})
	app, _ = sendMsg(app, session.RunCompletedMsg{})
	app.FocusStep("tool")

	before := app.GetView()
	if !strings.Contains(before, "output-line-40") {
		t.Fatalf("output should initially follow the tail, got:\n%s", before)
	}

	app, _ = sendMsg(app, tea.KeyMsg{Type: tea.KeyPgUp})
	after := app.GetView()
	if strings.Contains(after, "output-line-40") || !strings.Contains(after, "output-line-01") {
		t.Fatalf("PageUp should reveal earlier output, got:\n%s", after)
	}
}

// TestApp_FocusNavigationUsesDisplayOrder verifies that ↑/↓ navigation focuses
// steps in arrival order (which equals authoring order for sequential
// execution).
func TestApp_FocusNavigationUsesDisplayOrder(t *testing.T) {
	app := tui.NewTUIApp(session.NewFakeSession(session.NewScript()), "test")
	m, _ := app.Update(tea.WindowSizeMsg{Width: 120, Height: 40})
	app = m.(*tui.TUIApp)

	msgs := []session.StepStartedMsg{
		{StepID: "invoke_level_2", Title: "Invoke level 2", Type: "include", NestDepth: 0, DisplayOrder: 0},
		{StepID: "invoke_level_3", Title: "Invoke level 3", Type: "include", NestDepth: 1, DisplayOrder: 1},
		{StepID: "invoke_level_4", Title: "Invoke level 4", Type: "include", NestDepth: 2, DisplayOrder: 2},
		{StepID: "invoke_level_5", Title: "Invoke level 5", Type: "include", NestDepth: 3, DisplayOrder: 3},
		{StepID: "done", Title: "Chain complete", Type: "noop", NestDepth: 4, DisplayOrder: 4},
	}
	for _, msg := range msgs {
		app, _ = sendMsg(app, msg)
		app, _ = sendMsg(app, session.StepCompletedMsg{StepID: msg.StepID})
	}
	app, _ = sendMsg(app, session.RunCompletedMsg{})

	// Press ↓ once — should focus display position 0 = "Invoke level 2"
	app, _ = sendMsg(app, tea.KeyMsg{Type: tea.KeyDown})

	got := app.GetRightPanelContent()

	if !strings.Contains(got, "Invoke level 2") {
		t.Errorf("navigation to display[0] should show 'Invoke level 2', got:\n%s", got)
	}
	if strings.Contains(got, "Chain complete") {
		t.Errorf("display[0] must NOT show 'Chain complete' (execution order bug), got:\n%s", got)
	}

	// Press ↓ again — should focus display position 1 = "Invoke level 3"
	app, _ = sendMsg(app, tea.KeyMsg{Type: tea.KeyDown})
	got = app.GetRightPanelContent()
	if !strings.Contains(got, "Invoke level 3") {
		t.Errorf("navigation to display[1] should show 'Invoke level 3', got:\n%s", got)
	}
}
