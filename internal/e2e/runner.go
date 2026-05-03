package e2e

import (
	"context"
	"testing"
	"time"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/ormasoftchile/gert/pkg/engine"
	"github.com/ormasoftchile/gert-tui/internal/session"
	"github.com/ormasoftchile/gert-tui/internal/tui"
	"github.com/ormasoftchile/gert/pkg/run"
)

// PromptAnswer is a scripted answer for one prompt
type PromptAnswer struct {
	Kind     string         // "choice", "decision", "form", "ack"
	Selected []string       // for choice/decision: the values to select
	Values   map[string]any // for form: field name → value
}

// TUITestRunner runs a full TUI session against a real runbook
type TUITestRunner struct {
	t           *testing.T
	runbookPath string
	answers     []PromptAnswer // queue of scripted answers
	answerIdx   int
	timeout     time.Duration
	width       int
	height      int
	variables   map[string]string
}

// NewTUITestRunner creates a new E2E test runner for the given runbook
func NewTUITestRunner(t *testing.T, runbookPath string) *TUITestRunner {
	return &TUITestRunner{
		t:           t,
		runbookPath: runbookPath,
		timeout:     30 * time.Second,
		width:       120,
		height:      40,
	}
}

// WithSize sets the terminal size for the test run.
func (r *TUITestRunner) WithSize(w, h int) *TUITestRunner {
	r.width = w
	r.height = h
	return r
}

// WithTimeout sets the overall test timeout
func (r *TUITestRunner) WithTimeout(d time.Duration) *TUITestRunner {
	r.timeout = d
	return r
}

// WithVariables sets initial variable bindings for the runbook (e.g. for inputs with from:prompt).
func (r *TUITestRunner) WithVariables(vars map[string]string) *TUITestRunner {
	r.variables = vars
	return r
}

// Answer queues one scripted answer for a prompt
func (r *TUITestRunner) Answer(a PromptAnswer) *TUITestRunner {
	r.answers = append(r.answers, a)
	return r
}

// AnswerChoice queues a choice answer
func (r *TUITestRunner) AnswerChoice(values ...string) *TUITestRunner {
	return r.Answer(PromptAnswer{Kind: "choice", Selected: values})
}

// AnswerForm queues a form answer
func (r *TUITestRunner) AnswerForm(values map[string]any) *TUITestRunner {
	return r.Answer(PromptAnswer{Kind: "form", Values: values})
}

// AnswerAck queues an ack answer
func (r *TUITestRunner) AnswerAck() *TUITestRunner {
	return r.Answer(PromptAnswer{Kind: "ack"})
}

// Run executes the full runbook and returns the final TUIApp state
func (r *TUITestRunner) Run() *tui.TUIApp {
	ctx, cancel := context.WithTimeout(context.Background(), r.timeout)
	defer cancel()

	// 1. Create prompt bridge
	bridge := session.NewPromptBridge()

	// 2. Sub-engine event channel: receives step events from branch/iterate sub-engines
	subEventsCh := make(chan engine.Event, 256)

	// 3. Start real engine
	handle, err := run.Start(ctx, run.Config{
		RunbookPath:    r.runbookPath,
		Client:         "e2e-test",
		PromptProvider: bridge,
		Variables:      r.variables,
		OnSubEvent: func(evt engine.Event) {
			select {
			case subEventsCh <- evt:
			default:
			}
		},
	})
	if err != nil {
		r.t.Fatalf("run.Start failed: %v", err)
	}

	// 4. Create live session + TUIApp (with sub-events wired in)
	sess := session.NewLiveSession(handle, bridge, subEventsCh)
	app := tui.NewTUIApp(sess, "e2e-test")

	// Size it (standard terminal size for testing)
	m, _ := app.Update(tea.WindowSizeMsg{Width: r.width, Height: r.height})
	app = m.(*tui.TUIApp)

	// 4. Start the session (kicks off engine goroutines)
	sess.Start(ctx)

	// 5. Drive the message loop
	deadline := time.After(r.timeout)
	for {
		select {
		case <-deadline:
			r.t.Fatalf("E2E test timed out after %v\nFinal state: %s", r.timeout, app.GetRunStatus())
			return app

		case <-ctx.Done():
			r.t.Fatalf("Context cancelled: %v\nFinal state: %s", ctx.Err(), app.GetRunStatus())
			return app

		case msg, ok := <-sess.Msgs():
			if !ok {
				// Channel closed — session ended
				return app
			}

			// Update the app with the message
			m2, _ := app.Update(msg)
			app = m2.(*tui.TUIApp)

			// If an interaction became active, auto-answer it
			if app.HasActiveInteraction() {
				r.autoAnswer(app, sess)
			}

			// Check if run finished
			status := app.GetRunStatus()
			if status == "completed" || status == "failed" {
				// The run/completed event may arrive before late step/completed
				// events from sub-engines (branch/iterate) that publish via
				// subEventsCh. Drain the message channel for a short grace
				// period so per-step statuses settle before the test asserts.
				drainDeadline := time.After(500 * time.Millisecond)
				for {
					select {
					case <-drainDeadline:
						return app
					case msg, ok := <-sess.Msgs():
						if !ok {
							return app
						}
						m3, _ := app.Update(msg)
						app = m3.(*tui.TUIApp)
					}
				}
			}
		}
	}
}

// autoAnswer handles automatic answering of prompts based on the scripted answers
func (r *TUITestRunner) autoAnswer(app *tui.TUIApp, sess session.Session) {
	if r.answerIdx >= len(r.answers) {
		r.t.Fatalf("unexpected prompt: no scripted answer available (used %d answers already)", r.answerIdx)
		return
	}

	answer := r.answers[r.answerIdx]
	r.answerIdx++

	kind := app.GetActiveInteractionKind()

	// Build the response
	resp := session.InteractionResponse{
		Kind:     answer.Kind,
		StepID:   "", // Will be set by ForceRespond if needed
		Selected: answer.Selected,
		Values:   answer.Values,
	}

	// For decision, map to choice kind
	if kind == "decision" && answer.Kind == "choice" {
		resp.Kind = "decision"
		if len(answer.Selected) > 0 {
			resp.Label = answer.Selected[0]
			resp.Selected = nil
		}
	}

	// Validate kind matches (allow some flexibility)
	if kind != answer.Kind {
		if !(kind == "choice" && answer.Kind == "decision") && !(kind == "decision" && answer.Kind == "choice") {
			r.t.Logf("WARNING: expected interaction kind %q, got %q — answering anyway", answer.Kind, kind)
		}
	}

	// Use ForceRespond to bypass the interaction UI and directly respond
	app.ForceRespond(resp)
}
