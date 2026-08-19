package main

// F-6 (barbara-client-enum-parity-gate-review.md B-4): the TUI must wire
// enumui's field-building into a real production path, not a test-only
// helper. This test exercises the real pkg/preview.BuildDocument parser
// (the same call cmd/gert-tui/input_prompt.go makes before run.StartWithWarnings)
// against an actual runbook file on disk, then asserts
// declaredEnumInputFields (the pure half of collectDeclaredEnumInputs)
// derives the correct session.FormField set: declared order, no
// auto-select, redaction-safe free text, -var bindings skipped, and plain
// (non-enum) inputs left alone.

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"

	"github.com/ormasoftchile/gert/pkg/preview"

	"github.com/ormasoftchile/gert-tui/internal/interaction"
	"github.com/ormasoftchile/gert-tui/internal/session"
)

const enumTUIFixture = `apiVersion: runbook/v1
id: tui-enum-fixture
name: tui-enum-fixture
governance:
  redact:
    - pattern: "inputs\\.secret_env"
      replace: "<redacted>"
inputs:
  env_name:
    type: string
    required: true
    enum: ["staging", "prod"]
  secret_env:
    type: string
    required: true
    default: prod
    enum: ["prod", "staging", "canary"]
  free_text:
    type: string
    required: false
flow:
  - step:
      id: end
      type: end
      outcome: {category: success, code: ok}
`

func writeEnumTUIFixture(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	path := filepath.Join(dir, "tui-enum.runbook.yaml")
	if err := os.WriteFile(path, []byte(enumTUIFixture), 0o644); err != nil {
		t.Fatalf("write fixture: %v", err)
	}
	return path
}

// CE-R-01/CE-R-02/CE-U-06 analogue: the real declared inputs.env_name.enum
// reaches a "select" FormField in declared order, with no member
// preselected (NoAutoSelect).
func TestDeclaredEnumInputFields_SelectorInDeclaredOrder(t *testing.T) {
	path := writeEnumTUIFixture(t)
	doc, err := preview.BuildDocument(context.Background(), path, false)
	if err != nil {
		t.Fatalf("preview.BuildDocument: %v", err)
	}

	fields := declaredEnumInputFields(doc, map[string]string{})

	var gotEnv, gotSecret bool
	for _, f := range fields {
		if f.Name == "free_text" {
			t.Fatalf("free_text (no enum) must not be prompted for, got field: %+v", f)
		}
		if f.Name == "env_name" {
			gotEnv = true
			if f.Type != "select" {
				t.Fatalf("env_name.Type = %q, want select", f.Type)
			}
			if !f.NoAutoSelect {
				t.Fatalf("env_name field must have NoAutoSelect set (AR-CE-3 rule 5)")
			}
			if len(f.Options) != 2 || f.Options[0].Value != "staging" || f.Options[1].Value != "prod" {
				t.Fatalf("env_name.Options = %+v, want declared order [staging, prod]", f.Options)
			}
			if f.InitialValue != "" {
				t.Fatalf("env_name.InitialValue = %q, want empty (no declared default)", f.InitialValue)
			}
		}
		if f.Name == "secret_env" {
			gotSecret = true
			if f.Type != "text" || !f.EnumRedacted {
				t.Fatalf("secret_env field must be redaction-safe free text, got: %+v", f)
			}
			if len(f.Options) != 0 {
				t.Fatalf("secret_env.Options must be empty when redacted, got: %+v", f.Options)
			}
		}
	}
	if !gotEnv {
		t.Fatalf("env_name field missing from declaredEnumInputFields output: %+v", fields)
	}
	if !gotSecret {
		t.Fatalf("secret_env field missing from declaredEnumInputFields output: %+v", fields)
	}
}

// CE-R-05 analogue: an input already bound via -var must not be re-prompted.
func TestDeclaredEnumInputFields_SkipsAlreadyBoundVar(t *testing.T) {
	path := writeEnumTUIFixture(t)
	doc, err := preview.BuildDocument(context.Background(), path, false)
	if err != nil {
		t.Fatalf("preview.BuildDocument: %v", err)
	}

	fields := declaredEnumInputFields(doc, map[string]string{"env_name": "prod"})

	for _, f := range fields {
		if f.Name == "env_name" {
			t.Fatalf("env_name is already bound via -var and must not be re-prompted, got field: %+v", f)
		}
	}
	// secret_env is still unbound and must still be prompted.
	found := false
	for _, f := range fields {
		if f.Name == "secret_env" {
			found = true
		}
	}
	if !found {
		t.Fatalf("secret_env should still be prompted when only env_name is bound: %+v", fields)
	}
}

// No enum-constrained inputs at all -> no prompt, no fields, no error.
func TestDeclaredEnumInputFields_NoEnumInputs_NoPrompt(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "plain.runbook.yaml")
	if err := os.WriteFile(path, []byte(`apiVersion: runbook/v1
id: plain-fixture
name: plain-fixture
inputs:
  free_text:
    type: string
    required: false
flow:
  - step:
      id: end
      type: end
      outcome: {category: success, code: ok}
`), 0o644); err != nil {
		t.Fatalf("write fixture: %v", err)
	}

	doc, err := preview.BuildDocument(context.Background(), path, false)
	if err != nil {
		t.Fatalf("preview.BuildDocument: %v", err)
	}
	fields := declaredEnumInputFields(doc, map[string]string{})
	if len(fields) != 0 {
		t.Fatalf("expected no fields for a runbook with no enum-constrained inputs, got: %+v", fields)
	}
}

// collectDeclaredEnumInputs must fail-open (return existing unchanged, no
// panic/error) for an embedded/FS-backed runbook (no filesystem path to
// parse).
func TestCollectDeclaredEnumInputs_NoRunbookPath_FailsOpen(t *testing.T) {
	existing := map[string]string{"a": "b"}
	got := collectDeclaredEnumInputs(context.Background(), "", existing)
	if got["a"] != "b" || len(got) != 1 {
		t.Fatalf("expected existing vars returned unchanged, got: %+v", got)
	}
}

// TestAppLevel_EnumFieldRendersAndSubmitsVerbatim drives the real
// interaction.MultiFieldFormModel (the exact widget cmd/gert-tui's
// runInputForm hosts) with the field produced from a real parsed
// declaration (declaredEnumInputFields over preview.BuildDocument's real
// output). This is the "drive the app, not the helper" evidence F-6
// requires: it asserts the rendered View() shows both declared members
// with nothing preselected (CE-R-01), then simulates navigating to and
// submitting the second member, and asserts the emitted
// interaction.DoneMsg carries that member back byte-verbatim (CE-V-06).
func TestAppLevel_EnumFieldRendersAndSubmitsVerbatim(t *testing.T) {
	path := writeEnumTUIFixture(t)
	doc, err := preview.BuildDocument(context.Background(), path, false)
	if err != nil {
		t.Fatalf("preview.BuildDocument: %v", err)
	}
	fields := declaredEnumInputFields(doc, map[string]string{})

	var envField session.FormField
	found := false
	for _, f := range fields {
		if f.Name == "env_name" {
			envField = f
			found = true
		}
	}
	if !found {
		t.Fatalf("env_name field not found in declaredEnumInputFields output: %+v", fields)
	}

	var m tea.Model = interaction.NewMultiFieldFormModel(session.FormRequestMsg{
		StepID: "declared-inputs",
		Prompt: "Provide values",
		Fields: []session.FormField{envField},
	})

	view := m.View()
	if !strings.Contains(view, "staging") || !strings.Contains(view, "prod") {
		t.Fatalf("rendered view must show both declared members, got: %s", view)
	}
	if strings.Index(view, "staging") > strings.Index(view, "prod") {
		t.Fatalf("declared order (staging before prod) not preserved in rendered view: %s", view)
	}
	if strings.Contains(view, "▸ staging") || strings.Contains(view, "▸ prod") {
		t.Fatalf("no member must be preselected (CE-R-01, NoAutoSelect), got: %s", view)
	}

	// Move the cursor down twice: from unselected (-1) to index 0
	// (staging), then to index 1 (prod) -- matching NoAutoSelect's start
	// state, not the legacy default-to-first-option behaviour.
	m, _ = m.Update(tea.KeyMsg{Type: tea.KeyDown})
	m, _ = m.Update(tea.KeyMsg{Type: tea.KeyDown})

	view = m.View()
	if !strings.Contains(view, "▸ prod") {
		t.Fatalf("expected prod selected after two down-presses, got: %s", view)
	}

	_, cmd := m.Update(tea.KeyMsg{Type: tea.KeyEnter})
	if cmd == nil {
		t.Fatalf("expected a submit command after Enter with a value selected")
	}
	msg := cmd()
	done, ok := msg.(interaction.DoneMsg)
	if !ok {
		t.Fatalf("expected interaction.DoneMsg, got %T: %+v", msg, msg)
	}
	got, ok := done.Response.Values["env_name"].(string)
	if !ok || got != "prod" {
		t.Fatalf("submitted value = %#v, want exact member \"prod\" (CE-V-06 byte-verbatim)", done.Response.Values["env_name"])
	}
}
