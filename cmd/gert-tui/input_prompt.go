package main

import (
	"context"
	"fmt"

	tea "github.com/charmbracelet/bubbletea"

	"github.com/ormasoftchile/gert/pkg/preview"
	"github.com/ormasoftchile/gert/pkg/preview/graphdoc"

	"github.com/ormasoftchile/gert-tui/internal/enumui"
	"github.com/ormasoftchile/gert-tui/internal/interaction"
	"github.com/ormasoftchile/gert-tui/internal/session"
)

// collectDeclaredEnumInputs prompts the operator for declared top-level
// enum-constrained runbook inputs.<name> values that are not already bound
// via -var, using the TUI's existing multi-field form widget
// (internal/interaction.MultiFieldFormModel -- the same widget collector
// steps use inside TUIApp) run as a standalone program.
//
// This is deliberately a pre-run-start step (F-6,
// barbara-client-enum-parity-gate-review.md B-4/F-6): once
// run.StartWithWarnings builds the ExecutionPlan, its RunOptions.Vars are
// fixed for the life of the run, so interactive collection has to happen
// here, before that call is made, not inside the already-running TUIApp.
// Non-enum inputs are left untouched (still -var only, no forced prompt) --
// this only widens coverage to enum-constrained inputs.<name>.enum members
// (selector, declared order) and redaction-safe free text (AR-CE-6 §4),
// matching the web GUI's InputsForm behaviour (F-4) on a different surface.
//
// runbookPath must be a real filesystem path; embedded/FS-backed runbooks
// have no source file to parse for input declarations here and are
// skipped, fail-open (a client's inability to discover declared inputs
// must never block a run that -var/engine defaults can otherwise satisfy --
// client prevalidation is advisory-only, AR-CE-1).
func collectDeclaredEnumInputs(ctx context.Context, runbookPath string, existing map[string]string) map[string]string {
	merged := make(map[string]string, len(existing))
	for k, v := range existing {
		merged[k] = v
	}
	if runbookPath == "" {
		return merged
	}

	doc, err := preview.BuildDocument(ctx, runbookPath, false)
	if err != nil {
		// Fail-open: run.StartWithWarnings will surface any real parse
		// error itself; a preview-only parse failure here must not block
		// or duplicate that error.
		return merged
	}

	fields := declaredEnumInputFields(doc, merged)
	if len(fields) == 0 {
		return merged
	}

	values, err := runInputForm(fields)
	if err != nil {
		// A form-hosting failure (e.g. no TTY) must not block the run;
		// proceed with whatever bindings already exist.
		return merged
	}
	for k, v := range values {
		if v == "" {
			continue // unset affordance: never submit an empty-string binding
		}
		merged[k] = v
	}
	return merged
}

// declaredEnumInputFields derives the session.FormField list for a preview
// document's declared top-level enum-constrained inputs, in declared
// order, skipping any input already bound in existing. This is the pure,
// TTY-free half of collectDeclaredEnumInputs: it is exercised directly by
// input_prompt_test.go against the real pkg/preview.BuildDocument output
// (no test-only mock of graphdoc.Document), while the interactive
// tea.Program half (runInputForm) is thin wiring left untested at the unit
// level, matching this repo's existing pattern for other Bubbletea entry
// points.
func declaredEnumInputFields(doc *graphdoc.Document, existing map[string]string) []session.FormField {
	var missing []graphdoc.InputDecl
	for _, d := range doc.Inputs {
		if len(d.Enum) == 0 && !d.EnumRedacted {
			continue // not enum-constrained; unchanged -var-only behaviour
		}
		if _, bound := existing[d.Name]; bound {
			continue // already supplied via -var
		}
		missing = append(missing, d)
	}
	fields := make([]session.FormField, len(missing))
	for i, d := range missing {
		fields[i] = enumui.BuildFieldFromDecl(d)
	}
	return fields
}

// inputFormWrapper adapts interaction.MultiFieldFormModel (which never
// quits itself -- TUIApp normally owns that decision) into a standalone
// tea.Program: it forwards every message to the embedded form and quits
// once the form emits interaction.DoneMsg, capturing the submitted values.
// Ctrl+C exits the form without collecting a value, matching the ruling's
// no-forced-interaction posture: the run still proceeds afterwards with
// whatever -var bindings already exist.
type inputFormWrapper struct {
	form   tea.Model
	done   bool
	values map[string]any
}

func (w inputFormWrapper) Init() tea.Cmd { return nil }

func (w inputFormWrapper) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	if km, ok := msg.(tea.KeyMsg); ok && km.String() == "ctrl+c" {
		w.done = true
		return w, tea.Quit
	}
	next, cmd := w.form.Update(msg)
	w.form = next
	if dm, ok := msg.(interaction.DoneMsg); ok {
		w.done = true
		w.values = dm.Response.Values
		return w, tea.Quit
	}
	return w, cmd
}

func (w inputFormWrapper) View() string {
	return w.form.View() + "\n\n(declared enum inputs -- Enter to submit and start the run, Ctrl+C to skip)"
}

// runInputForm runs a standalone bubbletea program hosting the multi-field
// form widget until the operator submits it or interrupts with Ctrl+C.
func runInputForm(fields []session.FormField) (map[string]string, error) {
	msg := session.FormRequestMsg{
		Prompt: "This runbook declares enum-constrained inputs. Provide values before the run starts:",
		Fields: fields,
	}
	form := interaction.NewMultiFieldFormModel(msg)
	p := tea.NewProgram(inputFormWrapper{form: form})
	finalModel, err := p.Run()
	if err != nil {
		return nil, fmt.Errorf("input form: %w", err)
	}
	fm, ok := finalModel.(inputFormWrapper)
	if !ok || !fm.done || fm.values == nil {
		return map[string]string{}, nil
	}
	out := make(map[string]string, len(fm.values))
	for k, v := range fm.values {
		if s, ok := v.(string); ok {
			out[k] = s
		}
	}
	return out, nil
}
