package interaction

import (
	"testing"

	tea "github.com/charmbracelet/bubbletea"
)

func toAck(m tea.Model) AckModel {
	return m.(AckModel)
}

func TestAckModel_EnterEmitsAck(t *testing.T) {
	msg := AckRequestMsg{
		StepID:       "stepID",
		Instructions: "Press Enter to continue",
	}
	var m tea.Model = NewAckModel(msg)
	
	// Send KeyEnter
	_, cmd := sendKey(m, tea.KeyEnter)
	
	// Extract DoneMsg
	done, ok := getDoneMsg(cmd)
	if !ok {
		t.Fatal("expected DoneMsg, got none")
	}
	
	// Verify response
	if done.Response.Kind != "ack" {
		t.Errorf("Response.Kind = %q, want %q", done.Response.Kind, "ack")
	}
	
	if done.Response.StepID != "stepID" {
		t.Errorf("Response.StepID = %q, want %q", done.Response.StepID, "stepID")
	}
}

func TestAckModel_OtherKeysNoop(t *testing.T) {
	msg := AckRequestMsg{
		StepID:       "stepID",
		Instructions: "Press Enter to continue",
	}
	var m tea.Model = NewAckModel(msg)
	
	// Send KeyDown
	_, cmd := sendKey(m, tea.KeyDown)
	assertNoDone(t, cmd)
	
	// Send rune 'x'
	_, cmd = sendRune(m, 'x')
	assertNoDone(t, cmd)
	
	// Send KeyBackspace
	_, cmd = sendKey(m, tea.KeyBackspace)
	assertNoDone(t, cmd)
	
	// Send Tab
	_, cmd = sendKey(m, tea.KeyTab)
	assertNoDone(t, cmd)
}
