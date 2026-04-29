package interaction

import (
	"testing"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/ormasoftchile/gert-tui/internal/session"
)

func toSingleField(m tea.Model) SingleFieldModel {
	return m.(SingleFieldModel)
}

func TestSingleFieldModel_TypeChars(t *testing.T) {
	msg := session.FormRequestMsg{
		StepID: "stepID",
		Prompt: "Prompt",
		Fields: []session.FormField{
			{
				Name:     "testfield",
				Label:    "Enter text",
				Required: false,
				Hint:     "",
			},
		},
	}
	var m tea.Model = NewSingleFieldModel(msg)
	
	// Type "hello"
	chars := []rune{'h', 'e', 'l', 'l', 'o'}
	for _, c := range chars {
		m, _ = sendRune(m, c)
	}
	
	sf := toSingleField(m)
	if sf.value != "hello" {
		t.Errorf("value = %q, want %q", sf.value, "hello")
	}
}

func TestSingleFieldModel_BackspaceDeletesChar(t *testing.T) {
	msg := session.FormRequestMsg{
		StepID: "stepID",
		Prompt: "Prompt",
		Fields: []session.FormField{
			{
				Name:     "testfield",
				Label:    "Enter text",
				Required: false,
				Hint:     "",
			},
		},
	}
	var m tea.Model = NewSingleFieldModel(msg)
	
	// Type "hello"
	chars := []rune{'h', 'e', 'l', 'l', 'o'}
	for _, c := range chars {
		m, _ = sendRune(m, c)
	}
	
	// Send Backspace
	m, _ = sendKey(m, tea.KeyBackspace)
	
	sf := toSingleField(m)
	if sf.value != "hell" {
		t.Errorf("after backspace: value = %q, want %q", sf.value, "hell")
	}
}

func TestSingleFieldModel_BackspaceOnEmpty(t *testing.T) {
	msg := session.FormRequestMsg{
		StepID: "stepID",
		Prompt: "Prompt",
		Fields: []session.FormField{
			{
				Name:     "testfield",
				Label:    "Enter text",
				Required: false,
				Hint:     "",
			},
		},
	}
	var m tea.Model = NewSingleFieldModel(msg)
	
	// Send Backspace on empty field
	m, _ = sendKey(m, tea.KeyBackspace)
	
	sf := toSingleField(m)
	if sf.value != "" {
		t.Errorf("after backspace on empty: value = %q, want %q", sf.value, "")
	}
}

func TestSingleFieldModel_EnterSubmits(t *testing.T) {
	fieldName := "testfield"
	msg := session.FormRequestMsg{
		StepID: "stepID",
		Prompt: "Prompt",
		Fields: []session.FormField{
			{
				Name:     fieldName,
				Label:    "Enter text",
				Required: false,
				Hint:     "",
			},
		},
	}
	var m tea.Model = NewSingleFieldModel(msg)
	
	// Type "hello"
	chars := []rune{'h', 'e', 'l', 'l', 'o'}
	for _, c := range chars {
		m, _ = sendRune(m, c)
	}
	
	// Send Enter
	_, cmd := sendKey(m, tea.KeyEnter)
	
	// Extract DoneMsg
	done, ok := getDoneMsg(cmd)
	if !ok {
		t.Fatal("expected DoneMsg, got none")
	}
	
	// Verify response
	if done.Response.Kind != "form" {
		t.Errorf("Response.Kind = %q, want %q", done.Response.Kind, "form")
	}
	
	// Roy's implementation uses field.Label as the key, not field.Name
	val, ok := done.Response.Values["Enter text"]
	if !ok {
		t.Fatalf("'Enter text' (label) not in Response.Values, keys: %v", done.Response.Values)
	}
	
	if val != "hello" {
		t.Errorf("Response.Values['Enter text'] = %v, want %q", val, "hello")
	}
}

func TestSingleFieldModel_EnterOnEmptyRequiredRejectsSubmit(t *testing.T) {
	msg := session.FormRequestMsg{
		StepID: "stepID",
		Prompt: "Prompt",
		Fields: []session.FormField{
			{
				Name:     "testfield",
				Label:    "Enter text",
				Required: true,
				Hint:     "",
			},
		},
	}
	var m tea.Model = NewSingleFieldModel(msg)
	
	// Don't type anything, send Enter
	m, cmd := sendKey(m, tea.KeyEnter)
	
	// Should NOT emit DoneMsg
	if cmd != nil {
		msg := cmd()
		if _, ok := msg.(DoneMsg); ok {
			t.Error("expected no DoneMsg on empty required field, but got one")
		}
	}
	
	// Model should have error message
	sf := toSingleField(m)
	if sf.err == "" {
		t.Error("expected err to be set when submitting empty required field")
	}
}

func TestSingleFieldModel_ClearError(t *testing.T) {
	msg := session.FormRequestMsg{
		StepID: "stepID",
		Prompt: "Prompt",
		Fields: []session.FormField{
			{
				Name:     "testfield",
				Label:    "Enter text",
				Required: true,
				Hint:     "",
			},
		},
	}
	var m tea.Model = NewSingleFieldModel(msg)
	
	// Try to submit empty (generates error)
	m, _ = sendKey(m, tea.KeyEnter)
	sf := toSingleField(m)
	if sf.err == "" {
		t.Fatal("setup failed: expected err to be set")
	}
	
	// Type something (should clear error)
	m, _ = sendRune(m, 'a')
	sf = toSingleField(m)
	
	if sf.err != "" {
		t.Errorf("err should be cleared after typing, got %q", sf.err)
	}
}
