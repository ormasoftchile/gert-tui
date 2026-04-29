package interaction

import (
	"testing"

	tea "github.com/charmbracelet/bubbletea"
)

func toChecklist(m tea.Model) ChecklistModel {
	return m.(ChecklistModel)
}

func TestChecklistModel_YAnswersItem(t *testing.T) {
	items := []string{"item1", "item2", "item3"}
	var m tea.Model = NewChecklistModel("stepID", "Check items", items)
	
	// Send 'y'
	m, _ = sendRune(m, 'y')
	
	cl := toChecklist(m)
	
	// answers[0] should be true
	if !cl.answers[0] {
		t.Errorf("answers[0] = %v, want true", cl.answers[0])
	}
	
	// cursor should advance to 1
	if cl.cursor != 1 {
		t.Errorf("cursor = %d, want 1", cl.cursor)
	}
}

func TestChecklistModel_NAnswersItem(t *testing.T) {
	items := []string{"item1", "item2", "item3"}
	var m tea.Model = NewChecklistModel("stepID", "Check items", items)
	
	// Send 'n'
	m, _ = sendRune(m, 'n')
	
	cl := toChecklist(m)
	
	// answers[0] should be false
	if cl.answers[0] {
		t.Errorf("answers[0] = %v, want false", cl.answers[0])
	}
	
	// cursor should advance to 1
	if cl.cursor != 1 {
		t.Errorf("cursor = %d, want 1", cl.cursor)
	}
}

func TestChecklistModel_NavigateWithArrows(t *testing.T) {
	items := []string{"item1", "item2", "item3"}
	var m tea.Model = NewChecklistModel("stepID", "Check items", items)
	
	// Cursor at 0, send KeyDown
	m, _ = sendKey(m, tea.KeyDown)
	
	cl := toChecklist(m)
	if cl.cursor != 1 {
		t.Errorf("after KeyDown: cursor = %d, want 1", cl.cursor)
	}
	
	// Send KeyUp
	m, _ = sendKey(m, tea.KeyUp)
	
	cl = toChecklist(m)
	if cl.cursor != 0 {
		t.Errorf("after KeyUp: cursor = %d, want 0", cl.cursor)
	}
}

func TestChecklistModel_EnterAfterAllAnsweredEmitsDone(t *testing.T) {
	items := []string{"item1", "item2"}
	var m tea.Model = NewChecklistModel("stepID", "Check items", items)
	
	// Answer all items
	m, _ = sendRune(m, 'y') // item1 = yes
	m, _ = sendRune(m, 'n') // item2 = no
	
	cl := toChecklist(m)
	if !cl.done {
		t.Fatalf("setup: done should be true after answering all items")
	}
	
	// Send Enter
	_, cmd := sendKey(m, tea.KeyEnter)
	
	// Extract DoneMsg
	done, ok := getDoneMsg(cmd)
	if !ok {
		t.Fatal("expected DoneMsg after answering all items and pressing Enter, got none")
	}
	
	// Verify response
	if done.Response.Kind != "checklist" && done.Response.Kind != "ack" {
		t.Errorf("Response.Kind = %q, want %q or %q", done.Response.Kind, "checklist", "ack")
	}
	
	if done.Response.StepID != "stepID" {
		t.Errorf("Response.StepID = %q, want %q", done.Response.StepID, "stepID")
	}
}

func TestChecklistModel_EnterBeforeAllAnsweredDoesNotEmit(t *testing.T) {
	items := []string{"item1", "item2", "item3"}
	var m tea.Model = NewChecklistModel("stepID", "Check items", items)
	
	// Answer only item1
	m, _ = sendRune(m, 'y')
	
	// Send Enter (should not emit because not all answered)
	_, cmd := sendKey(m, tea.KeyEnter)
	
	assertNoDone(t, cmd)
}

func TestChecklistModel_DownAtBottomDoesNotCrash(t *testing.T) {
	items := []string{"item1", "item2"}
	var m tea.Model = NewChecklistModel("stepID", "Check items", items)
	
	// Move to last item
	m, _ = sendKey(m, tea.KeyDown)
	
	cl := toChecklist(m)
	if cl.cursor != 1 {
		t.Fatalf("setup: cursor = %d, want 1", cl.cursor)
	}
	
	// Send KeyDown again (should stay at 1 or wrap, but not crash)
	m, _ = sendKey(m, tea.KeyDown)
	
	cl = toChecklist(m)
	// Behavior can be wrap or clamp, just check no crash
	if cl.cursor < 0 || cl.cursor >= len(items) {
		t.Errorf("cursor out of bounds: %d", cl.cursor)
	}
}

func TestChecklistModel_UpAtTopDoesNotCrash(t *testing.T) {
	items := []string{"item1", "item2"}
	var m tea.Model = NewChecklistModel("stepID", "Check items", items)
	
	// Send KeyUp at top (should stay at 0 or wrap, but not crash)
	m, _ = sendKey(m, tea.KeyUp)
	
	cl := toChecklist(m)
	if cl.cursor < 0 || cl.cursor >= len(items) {
		t.Errorf("cursor out of bounds: %d", cl.cursor)
	}
}

func TestChecklistModel_ChangeAnswerBeforeSubmit(t *testing.T) {
	items := []string{"item1", "item2"}
	var m tea.Model = NewChecklistModel("stepID", "Check items", items)
	
	// Answer item1 with 'y'
	m, _ = sendRune(m, 'y')
	
	cl := toChecklist(m)
	if !cl.answers[0] {
		t.Fatalf("setup: answers[0] should be true")
	}
	
	// Navigate back to item1
	m, _ = sendKey(m, tea.KeyUp)
	
	// Change answer to 'n'
	m, _ = sendRune(m, 'n')
	
	cl = toChecklist(m)
	if cl.answers[0] {
		t.Errorf("after changing answer: answers[0] = %v, want false", cl.answers[0])
	}
}

func TestChecklistModel_JKeyMovesDown(t *testing.T) {
	items := []string{"item1", "item2", "item3"}
	var m tea.Model = NewChecklistModel("stepID", "Check items", items)
	
	// Send 'j' (vim-style down)
	m, _ = sendRune(m, 'j')
	
	cl := toChecklist(m)
	if cl.cursor != 1 {
		t.Errorf("after 'j': cursor = %d, want 1", cl.cursor)
	}
}

func TestChecklistModel_KKeyMovesUp(t *testing.T) {
	items := []string{"item1", "item2", "item3"}
	var m tea.Model = NewChecklistModel("stepID", "Check items", items)
	
	// Move to item1
	m, _ = sendKey(m, tea.KeyDown)
	
	// Send 'k' (vim-style up)
	m, _ = sendRune(m, 'k')
	
	cl := toChecklist(m)
	if cl.cursor != 0 {
		t.Errorf("after 'k': cursor = %d, want 0", cl.cursor)
	}
}
