package interaction

import (
	"testing"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/ormasoftchile/gert-tui/internal/session"
)

// Test helpers

func sendKey(m tea.Model, key tea.KeyType) (tea.Model, tea.Cmd) {
	return m.Update(tea.KeyMsg{Type: key})
}

func sendRune(m tea.Model, r rune) (tea.Model, tea.Cmd) {
	return m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{r}})
}

func getDoneMsg(cmd tea.Cmd) (DoneMsg, bool) {
	if cmd == nil {
		return DoneMsg{}, false
	}
	msg := cmd()
	done, ok := msg.(DoneMsg)
	return done, ok
}

func assertNoDone(t *testing.T, cmd tea.Cmd) {
	t.Helper()
	if cmd == nil {
		return
	}
	msg := cmd()
	if _, ok := msg.(DoneMsg); ok {
		t.Error("unexpected DoneMsg emitted")
	}
}

func toChoice(m tea.Model) ChoiceModel {
	return m.(ChoiceModel)
}

// makeOptions creates ChoiceOptions where label != value, so tests can verify
// the correct one is submitted.
func makeOptions(pairs ...string) []session.ChoiceOption {
	opts := make([]session.ChoiceOption, len(pairs)/2)
	for i := 0; i < len(pairs); i += 2 {
		opts[i/2] = session.ChoiceOption{Label: pairs[i], Value: pairs[i+1]}
	}
	return opts
}

// Choice tests

func TestChoiceModel_DownMovesSelection(t *testing.T) {
	msg := session.ChoiceRequestMsg{
		StepID:  "stepID",
		Prompt:  "Choose one",
		Options: makeOptions("Label A", "val_a", "Label B", "val_b", "Label C", "val_c"),
	}
	var m tea.Model = NewChoiceModel(msg)

	choice := toChoice(m)
	if choice.sel != 0 {
		t.Errorf("initial selection = %d, want 0", choice.sel)
	}

	m, _ = sendKey(m, tea.KeyDown)
	choice = toChoice(m)
	if choice.sel != 1 {
		t.Errorf("after KeyDown: selection = %d, want 1", choice.sel)
	}
}

func TestChoiceModel_UpAtTopDoesNotWrap(t *testing.T) {
	msg := session.ChoiceRequestMsg{
		StepID:  "stepID",
		Prompt:  "Choose one",
		Options: makeOptions("Label A", "val_a", "Label B", "val_b"),
	}
	var m tea.Model = NewChoiceModel(msg)

	m, _ = sendKey(m, tea.KeyUp)
	choice := toChoice(m)
	if choice.sel != 0 {
		t.Errorf("after KeyUp at top: selection = %d, want 0", choice.sel)
	}
}

// TestChoiceModel_EnterSubmitsValue verifies that the VALUE (not label) is
// sent in Selected. This is the critical bug that was missed: if Selected
// contains the label ("DNS failed") the branch condition `all_passed == 'dns_fail'`
// never matches.
func TestChoiceModel_EnterSubmitsValue(t *testing.T) {
	msg := session.ChoiceRequestMsg{
		StepID: "check-status",
		Prompt: "Did all three checks pass?",
		Options: makeOptions(
			"Yes, all passed", "all_pass",
			"DNS failed", "dns_fail",
			"Ping failed but DNS worked", "routing_fail",
			"HTTPS failed but ping worked", "tls_fail",
		),
	}
	var m tea.Model = NewChoiceModel(msg)

	// Move to "DNS failed" (index 1)
	m, _ = sendKey(m, tea.KeyDown)

	_, cmd := sendKey(m, tea.KeyEnter)
	done, ok := getDoneMsg(cmd)
	if !ok {
		t.Fatal("expected DoneMsg, got none")
	}

	if done.Response.Kind != "choice" {
		t.Errorf("Response.Kind = %q, want %q", done.Response.Kind, "choice")
	}
	if len(done.Response.Selected) != 1 {
		t.Fatalf("len(Response.Selected) = %d, want 1", len(done.Response.Selected))
	}
	// Must be VALUE "dns_fail", not label "DNS failed"
	if done.Response.Selected[0] != "dns_fail" {
		t.Errorf("Response.Selected[0] = %q, want %q (not the label %q)",
			done.Response.Selected[0], "dns_fail", "DNS failed")
	}
	if done.Response.StepID != "check-status" {
		t.Errorf("Response.StepID = %q, want %q", done.Response.StepID, "check-status")
	}
}

func TestChoiceModel_EnterFirstOptionSubmitsValue(t *testing.T) {
	msg := session.ChoiceRequestMsg{
		StepID:  "q",
		Prompt:  "Pick",
		Options: makeOptions("Yes, all passed", "all_pass", "DNS failed", "dns_fail"),
	}
	var m tea.Model = NewChoiceModel(msg)

	_, cmd := sendKey(m, tea.KeyEnter)
	done, ok := getDoneMsg(cmd)
	if !ok {
		t.Fatal("expected DoneMsg")
	}
	if done.Response.Selected[0] != "all_pass" {
		t.Errorf("got %q, want %q", done.Response.Selected[0], "all_pass")
	}
}

func TestChoiceModel_ViewDisplaysLabel(t *testing.T) {
	msg := session.ChoiceRequestMsg{
		StepID:  "q",
		Prompt:  "Pick",
		Options: makeOptions("DNS failed", "dns_fail"),
	}
	m := NewChoiceModel(msg)
	view := m.View()
	if !contains(view, "DNS failed") {
		t.Errorf("View should display label %q, got:\n%s", "DNS failed", view)
	}
	if contains(view, "dns_fail") {
		t.Errorf("View must NOT display internal value %q", "dns_fail")
	}
}

func TestChoiceModel_TabWraps(t *testing.T) {
	msg := session.ChoiceRequestMsg{
		StepID:  "stepID",
		Prompt:  "Choose one",
		Options: makeOptions("A", "a", "B", "b", "C", "c"),
	}
	var m tea.Model = NewChoiceModel(msg)

	m, _ = sendKey(m, tea.KeyDown)
	m, _ = sendKey(m, tea.KeyDown)
	choice := toChoice(m)
	if choice.sel != 2 {
		t.Fatalf("setup: selection = %d, want 2", choice.sel)
	}

	m, _ = sendKey(m, tea.KeyTab)
	choice = toChoice(m)
	if choice.sel != 0 {
		t.Errorf("after Tab at end: selection = %d, want 0 (wrap)", choice.sel)
	}
}

func TestChoiceModel_DownAtBottomDoesNotWrap(t *testing.T) {
	msg := session.ChoiceRequestMsg{
		StepID:  "stepID",
		Prompt:  "Choose one",
		Options: makeOptions("A", "a", "B", "b", "C", "c"),
	}
	var m tea.Model = NewChoiceModel(msg)

	m, _ = sendKey(m, tea.KeyDown)
	m, _ = sendKey(m, tea.KeyDown)
	m, _ = sendKey(m, tea.KeyDown)
	choice := toChoice(m)
	if choice.sel != 2 {
		t.Errorf("after KeyDown at bottom: selection = %d, want 2 (clamp)", choice.sel)
	}
}

func TestChoiceModel_JKeyMovesDown(t *testing.T) {
	msg := session.ChoiceRequestMsg{
		StepID:  "stepID",
		Prompt:  "Choose one",
		Options: makeOptions("A", "a", "B", "b", "C", "c"),
	}
	var m tea.Model = NewChoiceModel(msg)

	m, _ = sendRune(m, 'j')
	choice := toChoice(m)
	if choice.sel != 1 {
		t.Errorf("after 'j': selection = %d, want 1", choice.sel)
	}
}

func TestChoiceModel_KKeyMovesUp(t *testing.T) {
	msg := session.ChoiceRequestMsg{
		StepID:  "stepID",
		Prompt:  "Choose one",
		Options: makeOptions("A", "a", "B", "b", "C", "c"),
	}
	var m tea.Model = NewChoiceModel(msg)

	m, _ = sendKey(m, tea.KeyDown)
	m, _ = sendRune(m, 'k')
	choice := toChoice(m)
	if choice.sel != 0 {
		t.Errorf("after 'k': selection = %d, want 0", choice.sel)
	}
}

func contains(s, substr string) bool {
	return len(s) >= len(substr) && (s == substr || len(s) > 0 && containsHelper(s, substr))
}

func containsHelper(s, substr string) bool {
	for i := 0; i <= len(s)-len(substr); i++ {
		if s[i:i+len(substr)] == substr {
			return true
		}
	}
	return false
}
