package session

import (
	"context"
	"io"
	"testing"
	"time"

	"github.com/ormasoftchile/gert/pkg/engine"
	parserpkg "github.com/ormasoftchile/gert/pkg/parser"
)

// fakeHandle is a minimal engine.RunHandle stub with no warnings surface --
// matching the real engine.RunHandle shape, which exposes no warnings
// accessor. Warning delivery is driven entirely by SetParseWarnings (F-5),
// fed from run.StartWithWarnings's returned Result.Warnings, not from
// anything the handle itself exposes.
type fakeHandle struct {
	events chan engine.Event
}

func newFakeHandle() *fakeHandle {
	ch := make(chan engine.Event)
	close(ch)
	return &fakeHandle{events: ch}
}

func (f *fakeHandle) Next(ctx context.Context) (*engine.StepResult, error) { return nil, io.EOF }
func (f *fakeHandle) Approve(ctx context.Context, decision engine.ApprovalDecision) error {
	return nil
}
func (f *fakeHandle) SubmitEvidence(ctx context.Context, stepID string, ev map[string]*engine.EvidenceValue) error {
	return nil
}
func (f *fakeHandle) Cancel(ctx context.Context, reason string) error { return nil }
func (f *fakeHandle) State() engine.RunState                         { return engine.RunState{} }
func (f *fakeHandle) Events() <-chan engine.Event                    { return f.events }

// TestLiveSession_EmitWarnings_TranslatesCodedWarnings is the F-5
// regression test (barbara-client-enum-parity-gate-review.md, B-5/CE-W-01):
// warnings recorded via SetParseWarnings (the shape run.StartWithWarnings
// returns, T-RUN-WARNINGS) must be translated into WarningMsg with the
// engine's own code split out -- never invented client-side -- without
// blocking Start or failing the run.
func TestLiveSession_EmitWarnings_TranslatesCodedWarnings(t *testing.T) {
	handle := newFakeHandle()
	bridge := NewPromptBridge()
	sess := NewLiveSession(handle, bridge)
	sess.SetParseWarnings([]parserpkg.ParseWarning{
		{Field: "inputs.env_name.enum", Message: "[ENUM-W001] enum members \"Prod\" and \"prod\" are case-only-distinct"},
	})

	sess.Start(context.Background())

	select {
	case msg := <-sess.Msgs():
		w, ok := msg.(WarningMsg)
		if !ok {
			t.Fatalf("expected WarningMsg, got %T", msg)
		}
		if w.Code != "ENUM-W001" {
			t.Errorf("Code = %q, want ENUM-W001", w.Code)
		}
		if w.Message == "" {
			t.Error("Message must not be empty")
		}
	case <-time.After(2 * time.Second):
		t.Fatal("timed out waiting for WarningMsg")
	}
}

// TestLiveSession_EmitWarnings_NoOpWithoutWarnings verifies Start() returns
// promptly (never blocks) when SetParseWarnings was never called, i.e. the
// zero-value case for a runbook with no enum-related or other parse
// warnings.
func TestLiveSession_EmitWarnings_NoOpWithoutWarnings(t *testing.T) {
	handle := newFakeHandle()
	bridge := NewPromptBridge()
	sess := NewLiveSession(handle, bridge)

	done := make(chan struct{})
	go func() {
		sess.Start(context.Background())
		close(done)
	}()

	select {
	case <-done:
	case <-time.After(2 * time.Second):
		t.Fatal("Start() did not return promptly with no parse warnings set")
	}
}
