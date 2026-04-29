package interaction

import (
	"testing"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/ormasoftchile/gert-tui/internal/session"
)

func toMultiForm(m tea.Model) MultiFieldFormModel {
	return m.(MultiFieldFormModel)
}

func TestMultiFieldForm_InitialFocusIsField0(t *testing.T) {
	msg := session.FormRequestMsg{
		StepID: "stepID",
		Prompt: "Fill form",
		Fields: []session.FormField{
			{Name: "field0", Label: "Field 0", Required: false},
			{Name: "field1", Label: "Field 1", Required: false},
		},
	}
	var m tea.Model = NewMultiFieldFormModel(msg)
	
	mf := toMultiForm(m)
	if mf.activeIdx != 0 {
		t.Errorf("activeIdx = %d, want 0", mf.activeIdx)
	}
}

func TestMultiFieldForm_TabAdvancesField(t *testing.T) {
	msg := session.FormRequestMsg{
		StepID: "stepID",
		Prompt: "Fill form",
		Fields: []session.FormField{
			{Name: "field0", Label: "Field 0", Required: false},
			{Name: "field1", Label: "Field 1", Required: false},
		},
	}
	var m tea.Model = NewMultiFieldFormModel(msg)
	
	// Type something in field 0
	m, _ = sendRune(m, 'a')
	m, _ = sendRune(m, 'a')
	m, _ = sendRune(m, 'a')
	
	// Send Tab
	m, _ = sendKey(m, tea.KeyTab)
	
	mf := toMultiForm(m)
	if mf.activeIdx != 1 {
		t.Errorf("after Tab: activeIdx = %d, want 1", mf.activeIdx)
	}
}

func TestMultiFieldForm_ShiftTabRevertsField(t *testing.T) {
	msg := session.FormRequestMsg{
		StepID: "stepID",
		Prompt: "Fill form",
		Fields: []session.FormField{
			{Name: "field0", Label: "Field 0", Required: false},
			{Name: "field1", Label: "Field 1", Required: false},
		},
	}
	var m tea.Model = NewMultiFieldFormModel(msg)
	
	// Tab to field 1
	m, _ = sendKey(m, tea.KeyTab)
	
	mf := toMultiForm(m)
	if mf.activeIdx != 1 {
		t.Fatalf("setup: activeIdx = %d, want 1", mf.activeIdx)
	}
	
	// Shift+Tab back
	m, _ = sendKey(m, tea.KeyShiftTab)
	
	mf = toMultiForm(m)
	if mf.activeIdx != 0 {
		t.Errorf("after ShiftTab: activeIdx = %d, want 0", mf.activeIdx)
	}
}

func TestMultiFieldForm_TypeCharsSavedPerField(t *testing.T) {
	msg := session.FormRequestMsg{
		StepID: "stepID",
		Prompt: "Fill form",
		Fields: []session.FormField{
			{Name: "field0", Label: "Field 0", Required: false},
			{Name: "field1", Label: "Field 1", Required: false},
		},
	}
	var m tea.Model = NewMultiFieldFormModel(msg)
	
	// Type "alpha" in field 0
	for _, c := range []rune{'a', 'l', 'p', 'h', 'a'} {
		m, _ = sendRune(m, c)
	}
	
	// Tab to field 1
	m, _ = sendKey(m, tea.KeyTab)
	
	// Type "beta" in field 1
	for _, c := range []rune{'b', 'e', 't', 'a'} {
		m, _ = sendRune(m, c)
	}
	
	mf := toMultiForm(m)
	
	if mf.values["field0"] != "alpha" {
		t.Errorf("values[field0] = %q, want %q", mf.values["field0"], "alpha")
	}
	
	if mf.values["field1"] != "beta" {
		t.Errorf("values[field1] = %q, want %q", mf.values["field1"], "beta")
	}
}

func TestMultiFieldForm_BackspaceDeletesCharInActiveField(t *testing.T) {
	msg := session.FormRequestMsg{
		StepID: "stepID",
		Prompt: "Fill form",
		Fields: []session.FormField{
			{Name: "field0", Label: "Field 0", Required: false},
			{Name: "field1", Label: "Field 1", Required: false},
		},
	}
	var m tea.Model = NewMultiFieldFormModel(msg)
	
	// Type "hello" in field 0
	for _, c := range []rune{'h', 'e', 'l', 'l', 'o'} {
		m, _ = sendRune(m, c)
	}
	
	// Backspace
	m, _ = sendKey(m, tea.KeyBackspace)
	
	mf := toMultiForm(m)
	if mf.values["field0"] != "hell" {
		t.Errorf("after backspace: values[field0] = %q, want %q", mf.values["field0"], "hell")
	}
}

func TestMultiFieldForm_BackspaceDoesNotAffectOtherFields(t *testing.T) {
	msg := session.FormRequestMsg{
		StepID: "stepID",
		Prompt: "Fill form",
		Fields: []session.FormField{
			{Name: "field0", Label: "Field 0", Required: false},
			{Name: "field1", Label: "Field 1", Required: false},
		},
	}
	var m tea.Model = NewMultiFieldFormModel(msg)
	
	// Type "alpha" in field 0
	for _, c := range []rune{'a', 'l', 'p', 'h', 'a'} {
		m, _ = sendRune(m, c)
	}
	
	// Tab to field 1
	m, _ = sendKey(m, tea.KeyTab)
	
	// Type "beta" in field 1
	for _, c := range []rune{'b', 'e', 't', 'a'} {
		m, _ = sendRune(m, c)
	}
	
	// Backspace in field 1
	m, _ = sendKey(m, tea.KeyBackspace)
	
	mf := toMultiForm(m)
	
	// field0 should still be "alpha"
	if mf.values["field0"] != "alpha" {
		t.Errorf("values[field0] = %q, want %q (should not be affected)", mf.values["field0"], "alpha")
	}
	
	// field1 should be "bet"
	if mf.values["field1"] != "bet" {
		t.Errorf("values[field1] = %q, want %q", mf.values["field1"], "bet")
	}
}

func TestMultiFieldForm_EnterSubmitsAllFields(t *testing.T) {
	msg := session.FormRequestMsg{
		StepID: "stepID",
		Prompt: "Fill form",
		Fields: []session.FormField{
			{Name: "field0", Label: "Field 0", Required: false},
			{Name: "field1", Label: "Field 1", Required: false},
		},
	}
	var m tea.Model = NewMultiFieldFormModel(msg)
	
	// Fill field 0 with "val0"
	for _, c := range []rune{'v', 'a', 'l', '0'} {
		m, _ = sendRune(m, c)
	}
	
	// Tab to field 1
	m, _ = sendKey(m, tea.KeyTab)
	
	// Fill field 1 with "val1"
	for _, c := range []rune{'v', 'a', 'l', '1'} {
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
	
	val0, ok := done.Response.Values["field0"]
	if !ok {
		t.Fatal("field0 not in Response.Values")
	}
	if val0 != "val0" {
		t.Errorf("Response.Values[field0] = %v, want %q", val0, "val0")
	}
	
	val1, ok := done.Response.Values["field1"]
	if !ok {
		t.Fatal("field1 not in Response.Values")
	}
	if val1 != "val1" {
		t.Errorf("Response.Values[field1] = %v, want %q", val1, "val1")
	}
}

func TestMultiFieldForm_EnterWithEmptyRequiredRejectsSubmit(t *testing.T) {
	msg := session.FormRequestMsg{
		StepID: "stepID",
		Prompt: "Fill form",
		Fields: []session.FormField{
			{Name: "field0", Label: "Field 0", Required: true},
			{Name: "field1", Label: "Field 1", Required: false},
		},
	}
	var m tea.Model = NewMultiFieldFormModel(msg)
	
	// Don't fill field 0, send Enter
	m, cmd := sendKey(m, tea.KeyEnter)
	
	// Should NOT emit DoneMsg
	if cmd != nil {
		msg := cmd()
		if _, ok := msg.(DoneMsg); ok {
			t.Error("expected no DoneMsg when required field is empty, but got one")
		}
	}
	
	// Model should have error message
	mf := toMultiForm(m)
	if mf.err == "" {
		t.Error("expected err to be set when submitting with empty required field")
	}
}

func TestMultiFieldForm_ValuesPersistWhenSwitchingFields(t *testing.T) {
	// THIS IS THE REGRESSION TEST FOR THE OLD BUG
	msg := session.FormRequestMsg{
		StepID: "stepID",
		Prompt: "Fill form",
		Fields: []session.FormField{
			{Name: "field0", Label: "Field 0", Required: false},
			{Name: "field1", Label: "Field 1", Required: false},
		},
	}
	var m tea.Model = NewMultiFieldFormModel(msg)
	
	// Type "first_value" in field 0
	for _, c := range []rune("first_value") {
		m, _ = sendRune(m, c)
	}
	
	mf := toMultiForm(m)
	if mf.values["field0"] != "first_value" {
		t.Fatalf("setup: values[field0] = %q, want %q", mf.values["field0"], "first_value")
	}
	
	// Tab to field 1 (triggers save)
	m, _ = sendKey(m, tea.KeyTab)
	
	mf = toMultiForm(m)
	if mf.activeIdx != 1 {
		t.Fatalf("after Tab: activeIdx = %d, want 1", mf.activeIdx)
	}
	
	// Tab back to field 0 (triggers restore)
	m, _ = sendKey(m, tea.KeyShiftTab)
	
	mf = toMultiForm(m)
	
	// Assert values["field0"] still equals "first_value" (not lost)
	if mf.values["field0"] != "first_value" {
		t.Errorf("after switching back: values[field0] = %q, want %q (VALUE WAS LOST!)", 
			mf.values["field0"], "first_value")
	}
	
	// Assert activeIdx is back to 0
	if mf.activeIdx != 0 {
		t.Errorf("after ShiftTab: activeIdx = %d, want 0", mf.activeIdx)
	}
}

func TestMultiFieldForm_TabAtLastFieldWraps(t *testing.T) {
	msg := session.FormRequestMsg{
		StepID: "stepID",
		Prompt: "Fill form",
		Fields: []session.FormField{
			{Name: "field0", Label: "Field 0", Required: false},
			{Name: "field1", Label: "Field 1", Required: false},
		},
	}
	var m tea.Model = NewMultiFieldFormModel(msg)
	
	// Tab to last field
	m, _ = sendKey(m, tea.KeyTab)
	
	mf := toMultiForm(m)
	if mf.activeIdx != 1 {
		t.Fatalf("setup: activeIdx = %d, want 1", mf.activeIdx)
	}
	
	// Tab again (should wrap to field 0 per Roy's implementation)
	m, _ = sendKey(m, tea.KeyTab)
	
	mf = toMultiForm(m)
	if mf.activeIdx != 0 {
		t.Errorf("after Tab at last field: activeIdx = %d, want 0 (wrap)", mf.activeIdx)
	}
}

func TestMultiFieldForm_ShiftTabAtFirstFieldWraps(t *testing.T) {
	msg := session.FormRequestMsg{
		StepID: "stepID",
		Prompt: "Fill form",
		Fields: []session.FormField{
			{Name: "field0", Label: "Field 0", Required: false},
			{Name: "field1", Label: "Field 1", Required: false},
		},
	}
	var m tea.Model = NewMultiFieldFormModel(msg)
	
	// Already at field 0, send ShiftTab (should wrap to last field)
	m, _ = sendKey(m, tea.KeyShiftTab)
	
	mf := toMultiForm(m)
	if mf.activeIdx != 1 {
		t.Errorf("after ShiftTab at first field: activeIdx = %d, want 1 (wrap)", mf.activeIdx)
	}
}
