package tui_test

import (
	"context"
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/ormasoftchile/gert-tui/internal/session"
	"github.com/ormasoftchile/gert-tui/internal/tui"
)

// fakeSession is a no-op session.Session: the preview-mode tests only need
// the TUI model wired up; they do not drive the message loop.
type fakeSession struct{ msgs chan tea.Msg }

func newFakeSession() *fakeSession                           { return &fakeSession{msgs: make(chan tea.Msg)} }
func (f *fakeSession) Start(_ context.Context)               {}
func (f *fakeSession) Msgs() <-chan tea.Msg                  { return f.msgs }
func (f *fakeSession) Respond(_ session.InteractionResponse) {}

const collectHealthRunbook = "/Volumes/Projects/gert/examples/collect-health/collect-health.runbook.yaml"

// TestPreviewMode_TogglesAndShowsTree drives a TUIApp configured with a
// runbook path, sends a 'p' key, and asserts the rendered view shows the
// asciigraph tree. Mirrors the gert-tui copilot-instructions checklist:
// uses app.GetView() for the assertion.
func TestPreviewMode_TogglesAndShowsTree(t *testing.T) {
	sess := newFakeSession()
	app := tui.NewTUIAppWithRunbookPath(sess, "collect-health", collectHealthRunbook)

	m, _ := app.Update(tea.WindowSizeMsg{Width: 120, Height: 40})
	app = m.(*tui.TUIApp)

	if strings.Contains(app.GetView(), "Runbook Tree") {
		t.Fatalf("preview shown before toggle:\n%s", app.GetView())
	}

	// Press 1: off -> ascii tree
	m, _ = app.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'p'}})
	app = m.(*tui.TUIApp)

	view := app.GetView()
	for _, want := range []string{
		"Runbook Tree",
		"collect-health",
		"check_loop",
		"if All checks passed",
	} {
		if !strings.Contains(view, want) {
			t.Errorf("ascii preview pane missing %q in:\n%s", want, view)
		}
	}

	// Press 2: ascii -> prose
	m, _ = app.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'p'}})
	app = m.(*tui.TUIApp)
	view = app.GetView()
	if !strings.Contains(view, "Runbook Prose") {
		t.Errorf("prose mode header missing in:\n%s", view)
	}

	// Press 3: prose -> off
	m, _ = app.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'p'}})
	app = m.(*tui.TUIApp)
	view = app.GetView()
	if strings.Contains(view, "Runbook Tree") || strings.Contains(view, "Runbook Prose") {
		t.Errorf("preview pane still shown after cycling back to off:\n%s", view)
	}
}

// TestPreviewMode_NoRunbookPathDoesNotToggle verifies that 'p' is a no-op
// when the app was constructed without a runbook path.
func TestPreviewMode_NoRunbookPathDoesNotToggle(t *testing.T) {
	sess := newFakeSession()
	app := tui.NewTUIApp(sess, "no-path")
	m, _ := app.Update(tea.WindowSizeMsg{Width: 120, Height: 40})
	app = m.(*tui.TUIApp)
	m, _ = app.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'p'}})
	app = m.(*tui.TUIApp)

	if strings.Contains(app.GetView(), "Runbook Tree") || strings.Contains(app.GetView(), "Runbook Prose") {
		t.Errorf("preview should not toggle without a runbook path")
	}
}

// TestPreviewMode_ShowsRegions verifies a kit-declared region from the
// runbook manifest is rendered as a labelled block in the asciigraph
// preview pane.
func TestPreviewMode_ShowsRegions(t *testing.T) {
	const driChangeRequest = "/Volumes/Projects/gert-domain-dri/pkg/compiler/testdata/change-request.golden.yaml"
	sess := newFakeSession()
	app := tui.NewTUIAppWithRunbookPath(sess, "deploy-change", driChangeRequest)
	m, _ := app.Update(tea.WindowSizeMsg{Width: 160, Height: 50})
	app = m.(*tui.TUIApp)
	// Toggle into ascii preview.
	m, _ = app.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'p'}})
	app = m.(*tui.TUIApp)
	view := app.GetView()
	for _, want := range []string{
		"ops.change-request",
		"Deploy service",
		"pre-approval",
		"rollback-branch",
	} {
		if !strings.Contains(view, want) {
			t.Errorf("region preview missing %q in:\n%s", want, view)
		}
	}
	t.Logf("rendered TUI view:\n%s", view)
}
