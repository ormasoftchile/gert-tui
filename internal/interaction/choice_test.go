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

// Choice tests

func TestChoiceModel_DownMovesSelection(t *testing.T) {
	msg := session.ChoiceRequestMsg{
		StepID:  "stepID",
		Prompt:  "Choose one",
		Options: []string{"option1", "option2", "option3"},
	}
	var m tea.Model = NewChoiceModel(msg)
	
	// Initial selection should be 0
	choice := toChoice(m)
	if choice.sel != 0 {
		t.Errorf("initial selection = %d, want 0", choice.sel)
	}
	
	// Send KeyDown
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
		Options: []string{"option1", "option2", "option3"},
	}
	var m tea.Model = NewChoiceModel(msg)
	
	// Start at sel=0, send KeyUp
	m, _ = sendKey(m, tea.KeyUp)
	choice := toChoice(m)
	
	// Should still be at 0 (no wrap)
	if choice.sel != 0 {
		t.Errorf("after KeyUp at top: selection = %d, want 0", choice.sel)
	}
}

func TestChoiceModel_EnterReturnsSelected(t *testing.T) {
	options := []string{"option1", "option2", "option3"}
	msg := session.ChoiceRequestMsg{
		StepID:  "stepID",
		Prompt:  "Choose one",
		Options: options,
	}
	var m tea.Model = NewChoiceModel(msg)
	
	// Move to option[1]
	m, _ = sendKey(m, tea.KeyDown)
	
	// Send KeyEnter
	_, cmd := sendKey(m, tea.KeyEnter)
	
	// Extract DoneMsg
	done, ok := getDoneMsg(cmd)
	if !ok {
		t.Fatal("expected DoneMsg, got none")
	}
	
	// Verify response
	if done.Response.Kind != "choice" {
		t.Errorf("Response.Kind = %q, want %q", done.Response.Kind, "choice")
	}
	
	if len(done.Response.Selected) != 1 {
		t.Fatalf("len(Response.Selected) = %d, want 1", len(done.Response.Selected))
	}
	
	if done.Response.Selected[0] != options[1] {
		t.Errorf("Response.Selected[0] = %q, want %q", done.Response.Selected[0], options[1])
	}
	
	if done.Response.StepID != "stepID" {
		t.Errorf("Response.StepID = %q, want %q", done.Response.StepID, "stepID")
	}
}

func TestChoiceModel_TabWraps(t *testing.T) {
	msg := session.ChoiceRequestMsg{
		StepID:  "stepID",
		Prompt:  "Choose one",
		Options: []string{"option1", "option2", "option3"},
	}
	var m tea.Model = NewChoiceModel(msg)
	
	// Move to last option (index 2)
	m, _ = sendKey(m, tea.KeyDown)
	m, _ = sendKey(m, tea.KeyDown)
	
	choice := toChoice(m)
	if choice.sel != 2 {
		t.Fatalf("setup: selection = %d, want 2", choice.sel)
	}
	
	// Send Tab
	m, _ = sendKey(m, tea.KeyTab)
	choice = toChoice(m)
	
	// Should wrap to 0
	if choice.sel != 0 {
		t.Errorf("after Tab at end: selection = %d, want 0 (wrap)", choice.sel)
	}
}

func TestChoiceModel_DownAtBottomDoesNotWrap(t *testing.T) {
	msg := session.ChoiceRequestMsg{
		StepID:  "stepID",
		Prompt:  "Choose one",
		Options: []string{"option1", "option2", "option3"},
	}
	var m tea.Model = NewChoiceModel(msg)
	
	// Move to last option
	m, _ = sendKey(m, tea.KeyDown)
	m, _ = sendKey(m, tea.KeyDown)
	
	choice := toChoice(m)
	if choice.sel != 2 {
		t.Fatalf("setup: selection = %d, want 2", choice.sel)
	}
	
	// Send KeyDown (should clamp at 2, not wrap)
	m, _ = sendKey(m, tea.KeyDown)
	choice = toChoice(m)
	
	// Should stay at 2 (Roy's implementation clamps down, not wraps)
	if choice.sel != 2 {
		t.Errorf("after KeyDown at bottom: selection = %d, want 2 (clamp)", choice.sel)
	}
}

func TestChoiceModel_JKeyMovesDown(t *testing.T) {
	msg := session.ChoiceRequestMsg{
		StepID:  "stepID",
		Prompt:  "Choose one",
		Options: []string{"option1", "option2", "option3"},
	}
	var m tea.Model = NewChoiceModel(msg)
	
	// Send 'j' (vim-style down)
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
		Options: []string{"option1", "option2", "option3"},
	}
	var m tea.Model = NewChoiceModel(msg)
	
	// Move to option 1
	m, _ = sendKey(m, tea.KeyDown)
	
	// Send 'k' (vim-style up)
	m, _ = sendRune(m, 'k')
	choice := toChoice(m)
	
	if choice.sel != 0 {
		t.Errorf("after 'k': selection = %d, want 0", choice.sel)
	}
}
