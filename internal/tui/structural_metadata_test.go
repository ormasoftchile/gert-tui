package tui_test

import (
	"testing"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/ormasoftchile/gert-tui/internal/session"
	"github.com/ormasoftchile/gert-tui/internal/tui"
)

// TestStepStarted_PlumbsStructuralMetadata feeds a sequence of StepStartedMsg
// values that mirror the engine's wire format for collect-health and asserts
// that the resulting StepView entries carry the parent/include/branch fields.
// This is the layer-3 contract: session message → StepView state.
func TestStepStarted_PlumbsStructuralMetadata(t *testing.T) {
	script := session.NewScript()
	fake := session.NewFakeSession(script)
	app := tui.NewTUIApp(fake, "collect-health")

	m, _ := app.Update(tea.WindowSizeMsg{Width: 120, Height: 40})
	app = m.(*tui.TUIApp)

	// Send a curated sequence — only fields that matter for this test.
	msgs := []session.StepStartedMsg{
		{StepID: "check_loop", Title: "check_loop", Type: "iterate", DisplayOrder: 0},
		{StepID: "check_host__with", Title: "check_host__with", Type: "noop", DisplayOrder: 1, ParentStepID: "check_loop", ParentKind: "iterate"},
		{StepID: "dns_lookup", Title: "DNS lookup", Type: "tool", DisplayOrder: 2, ParentStepID: "check_host", ParentKind: "include"},
		{StepID: "ping_host", Title: "Ping", Type: "tool", DisplayOrder: 3, ParentStepID: "check_host", ParentKind: "include"},
		{StepID: "summarize", Title: "Summarize", Type: "noop", DisplayOrder: 4, ParentStepID: "check_host", ParentKind: "include"},
		{StepID: "check_host__capture", Title: "check_host__capture", Type: "noop", DisplayOrder: 5, ParentStepID: "check_loop", ParentKind: "iterate"},
		{StepID: "accumulate", Title: "Record", Type: "noop", DisplayOrder: 6, ParentStepID: "check_loop", ParentKind: "iterate"},
		{StepID: "show_result", Title: "show_result", Type: "branch", DisplayOrder: 7},
		{StepID: "go_ahead", Title: "Go ahead", Type: "display", DisplayOrder: 8, ParentStepID: "show_result", ParentKind: "branch", BranchLabel: "All checks passed"},
		{StepID: "done", Title: "Pre-install check complete", Type: "end", DisplayOrder: 9},
	}
	for _, msg := range msgs {
		m, _ = app.Update(msg)
		app = m.(*tui.TUIApp)
	}

	type want struct {
		kind         string
		parentID     string
		parentKind   string
		includeAlias string
		branchLabel  string
	}
	expected := map[string]want{
		"check_loop":          {kind: "iterate"},
		"check_host__with":    {kind: "noop", parentID: "check_loop", parentKind: "iterate"},
		"dns_lookup":          {kind: "tool", parentID: "check_host", parentKind: "include"},
		"ping_host":           {kind: "tool", parentID: "check_host", parentKind: "include"},
		"summarize":           {kind: "noop", parentID: "check_host", parentKind: "include"},
		"check_host__capture": {kind: "noop", parentID: "check_loop", parentKind: "iterate"},
		"accumulate":          {kind: "noop", parentID: "check_loop", parentKind: "iterate"},
		"show_result":         {kind: "branch"},
		"go_ahead":            {kind: "display", parentID: "show_result", parentKind: "branch", branchLabel: "All checks passed"},
		"done":                {kind: "end"},
	}

	steps := app.GetRawSteps()
	got := map[string]tui.StepView{}
	for _, s := range steps {
		got[s.ID] = s
	}

	for id, w := range expected {
		s, ok := got[id]
		if !ok {
			t.Errorf("step %q: missing from steps", id)
			continue
		}
		if s.Kind != w.kind {
			t.Errorf("step %q: Kind = %q, want %q", id, s.Kind, w.kind)
		}
		if s.ParentID != w.parentID {
			t.Errorf("step %q: ParentID = %q, want %q", id, s.ParentID, w.parentID)
		}
		if s.ParentKind != w.parentKind {
			t.Errorf("step %q: ParentKind = %q, want %q", id, s.ParentKind, w.parentKind)
		}
		if s.IncludeAlias != w.includeAlias {
			t.Errorf("step %q: IncludeAlias = %q, want %q", id, s.IncludeAlias, w.includeAlias)
		}
		if s.BranchLabel != w.branchLabel {
			t.Errorf("step %q: BranchLabel = %q, want %q", id, s.BranchLabel, w.branchLabel)
		}
	}
}
