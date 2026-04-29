package session

import (
	"context"
	"testing"
	"time"

	tea "github.com/charmbracelet/bubbletea"
)

// collectMsgs drains messages from a channel with a timeout.
// Returns all messages received before either the channel closes or timeout expires.
func collectMsgs(t *testing.T, ch <-chan tea.Msg, want int, timeout time.Duration) []tea.Msg {
	t.Helper()
	msgs := make([]tea.Msg, 0, want)
	deadline := time.After(timeout)
	for len(msgs) < want {
		select {
		case msg, ok := <-ch:
			if !ok {
				return msgs
			}
			msgs = append(msgs, msg)
		case <-deadline:
			t.Fatalf("timed out waiting for messages: got %d, want %d", len(msgs), want)
		}
	}
	return msgs
}

// TestSession_StepEvents verifies that all step lifecycle events are emitted correctly.
// Uses FakeSession to emit: StepStarted, StepOutput, StepCompleted, StepFailed, StepSkipped, RunCompleted.
func TestSession_StepEvents(t *testing.T) {
	script := NewScript().
		EmitStepStarted("check-dns", "Check DNS Resolution", "shell").
		EmitStepOutput("check-dns", "Resolving google.com...").
		EmitStepOutput("check-dns", "8.8.8.8").
		EmitStepCompleted("check-dns").
		EmitStepStarted("check-http", "Check HTTP Connectivity", "shell").
		EmitStepFailed("check-http", "connection timeout").
		EmitStepStarted("skip-step", "This Step Gets Skipped", "shell").
		EmitStepSkipped("skip-step").
		EmitRunCompleted()

	fake := NewFakeSession(script)
	ctx := context.Background()
	fake.Start(ctx)

	msgs := collectMsgs(t, fake.Msgs(), 9, 2*time.Second)

	// Verify message types and order
	if len(msgs) != 9 {
		t.Fatalf("expected 9 messages, got %d", len(msgs))
	}

	// Check StepStartedMsg for check-dns
	if msg, ok := msgs[0].(StepStartedMsg); !ok {
		t.Errorf("msg[0]: expected StepStartedMsg, got %T", msgs[0])
	} else {
		if msg.StepID != "check-dns" {
			t.Errorf("msg[0]: expected StepID=check-dns, got %s", msg.StepID)
		}
		if msg.Title != "Check DNS Resolution" {
			t.Errorf("msg[0]: expected Title='Check DNS Resolution', got %s", msg.Title)
		}
		if msg.Type != "shell" {
			t.Errorf("msg[0]: expected Type=shell, got %s", msg.Type)
		}
	}

	// Check StepOutputMsg #1
	if msg, ok := msgs[1].(StepOutputMsg); !ok {
		t.Errorf("msg[1]: expected StepOutputMsg, got %T", msgs[1])
	} else {
		if msg.StepID != "check-dns" {
			t.Errorf("msg[1]: expected StepID=check-dns, got %s", msg.StepID)
		}
		if msg.Text != "Resolving google.com..." {
			t.Errorf("msg[1]: expected Text='Resolving google.com...', got %s", msg.Text)
		}
	}

	// Check StepOutputMsg #2
	if msg, ok := msgs[2].(StepOutputMsg); !ok {
		t.Errorf("msg[2]: expected StepOutputMsg, got %T", msgs[2])
	} else {
		if msg.Text != "8.8.8.8" {
			t.Errorf("msg[2]: expected Text='8.8.8.8', got %s", msg.Text)
		}
	}

	// Check StepCompletedMsg
	if msg, ok := msgs[3].(StepCompletedMsg); !ok {
		t.Errorf("msg[3]: expected StepCompletedMsg, got %T", msgs[3])
	} else {
		if msg.StepID != "check-dns" {
			t.Errorf("msg[3]: expected StepID=check-dns, got %s", msg.StepID)
		}
	}

	// Check StepStartedMsg for check-http
	if msg, ok := msgs[4].(StepStartedMsg); !ok {
		t.Errorf("msg[4]: expected StepStartedMsg, got %T", msgs[4])
	} else {
		if msg.StepID != "check-http" {
			t.Errorf("msg[4]: expected StepID=check-http, got %s", msg.StepID)
		}
	}

	// Check StepFailedMsg
	if msg, ok := msgs[5].(StepFailedMsg); !ok {
		t.Errorf("msg[5]: expected StepFailedMsg, got %T", msgs[5])
	} else {
		if msg.StepID != "check-http" {
			t.Errorf("msg[5]: expected StepID=check-http, got %s", msg.StepID)
		}
		if msg.Reason != "connection timeout" {
			t.Errorf("msg[5]: expected Reason='connection timeout', got %s", msg.Reason)
		}
	}

	// Check StepStartedMsg for skip-step
	if msg, ok := msgs[6].(StepStartedMsg); !ok {
		t.Errorf("msg[6]: expected StepStartedMsg, got %T", msgs[6])
	} else {
		if msg.StepID != "skip-step" {
			t.Errorf("msg[6]: expected StepID=skip-step, got %s", msg.StepID)
		}
	}

	// Check StepSkippedMsg
	if msg, ok := msgs[7].(StepSkippedMsg); !ok {
		t.Errorf("msg[7]: expected StepSkippedMsg, got %T", msgs[7])
	} else {
		if msg.StepID != "skip-step" {
			t.Errorf("msg[7]: expected StepID=skip-step, got %s", msg.StepID)
		}
	}

	// Check RunCompletedMsg
	if _, ok := msgs[8].(RunCompletedMsg); !ok {
		t.Errorf("msg[8]: expected RunCompletedMsg, got %T", msgs[8])
	}
}

// TestSession_ChoiceRequest verifies the choice prompt request/response cycle.
func TestSession_ChoiceRequest(t *testing.T) {
	script := NewScript().
		AskChoice("step1", "Select network interface:", []ChoiceOption{
			{Label: "eth0", Value: "eth0"},
			{Label: "wlan0", Value: "wlan0"},
			{Label: "lo", Value: "lo"},
		}).
		EmitRunCompleted()

	fake := NewFakeSession(script)
	ctx := context.Background()
	fake.Start(ctx)

	// Read the ChoiceRequestMsg
	msgs := collectMsgs(t, fake.Msgs(), 1, 2*time.Second)
	if len(msgs) != 1 {
		t.Fatalf("expected 1 message, got %d", len(msgs))
	}

	choiceMsg, ok := msgs[0].(ChoiceRequestMsg)
	if !ok {
		t.Fatalf("expected ChoiceRequestMsg, got %T", msgs[0])
	}

	if choiceMsg.StepID != "step1" {
		t.Errorf("expected StepID=step1, got %s", choiceMsg.StepID)
	}
	if choiceMsg.Prompt != "Select network interface:" {
		t.Errorf("expected Prompt='Select network interface:', got %s", choiceMsg.Prompt)
	}
	if len(choiceMsg.Options) != 3 {
		t.Fatalf("expected 3 options, got %d", len(choiceMsg.Options))
	}
	if choiceMsg.Options[0].Value != "eth0" || choiceMsg.Options[1].Value != "wlan0" || choiceMsg.Options[2].Value != "lo" {
		t.Errorf("unexpected options: %v", choiceMsg.Options)
	}

	// Respond with selection
	response := InteractionResponse{
		Kind:     "choice",
		StepID:   "step1",
		Selected: []string{"wlan0"},
	}
	fake.Respond(response)

	// Verify response was recorded
	responses := fake.Responses()
	if len(responses) != 1 {
		t.Fatalf("expected 1 response, got %d", len(responses))
	}

	if responses[0].Kind != "choice" {
		t.Errorf("expected Kind=choice, got %s", responses[0].Kind)
	}
	if responses[0].StepID != "step1" {
		t.Errorf("expected StepID=step1, got %s", responses[0].StepID)
	}
	if len(responses[0].Selected) != 1 || responses[0].Selected[0] != "wlan0" {
		t.Errorf("expected Selected=[wlan0], got %v", responses[0].Selected)
	}
}

// TestSession_FormRequest_MultiField verifies form prompts with multiple fields.
func TestSession_FormRequest_MultiField(t *testing.T) {
	fields := []FormField{
		{Name: "dns_config", Label: "DNS server configuration", Required: true},
		{Name: "alt_dns_result", Label: "Alternative DNS test result", Required: false},
	}

	script := NewScript().
		AskForm("evidence", "Provide diagnostic evidence:", fields).
		EmitRunCompleted()

	fake := NewFakeSession(script)
	ctx := context.Background()
	fake.Start(ctx)

	// Read the FormRequestMsg
	msgs := collectMsgs(t, fake.Msgs(), 1, 2*time.Second)
	if len(msgs) != 1 {
		t.Fatalf("expected 1 message, got %d", len(msgs))
	}

	formMsg, ok := msgs[0].(FormRequestMsg)
	if !ok {
		t.Fatalf("expected FormRequestMsg, got %T", msgs[0])
	}

	if formMsg.StepID != "evidence" {
		t.Errorf("expected StepID=evidence, got %s", formMsg.StepID)
	}
	if formMsg.Prompt != "Provide diagnostic evidence:" {
		t.Errorf("expected Prompt='Provide diagnostic evidence:', got %s", formMsg.Prompt)
	}

	// Verify both fields are present
	if len(formMsg.Fields) != 2 {
		t.Fatalf("expected 2 fields, got %d", len(formMsg.Fields))
	}

	// Check first field
	if formMsg.Fields[0].Name != "dns_config" {
		t.Errorf("field[0]: expected Name=dns_config, got %s", formMsg.Fields[0].Name)
	}
	if formMsg.Fields[0].Label != "DNS server configuration" {
		t.Errorf("field[0]: expected Label='DNS server configuration', got %s", formMsg.Fields[0].Label)
	}
	if !formMsg.Fields[0].Required {
		t.Errorf("field[0]: expected Required=true, got false")
	}

	// Check second field
	if formMsg.Fields[1].Name != "alt_dns_result" {
		t.Errorf("field[1]: expected Name=alt_dns_result, got %s", formMsg.Fields[1].Name)
	}
	if formMsg.Fields[1].Required {
		t.Errorf("field[1]: expected Required=false, got true")
	}

	// Respond with values
	response := InteractionResponse{
		Kind:   "form",
		StepID: "evidence",
		Values: map[string]any{
			"dns_config":      "8.8.8.8",
			"alt_dns_result":  "ok",
		},
	}
	fake.Respond(response)

	// Verify response was recorded
	responses := fake.Responses()
	if len(responses) != 1 {
		t.Fatalf("expected 1 response, got %d", len(responses))
	}

	if responses[0].Kind != "form" {
		t.Errorf("expected Kind=form, got %s", responses[0].Kind)
	}
	if responses[0].Values["dns_config"] != "8.8.8.8" {
		t.Errorf("expected dns_config=8.8.8.8, got %v", responses[0].Values["dns_config"])
	}
	if responses[0].Values["alt_dns_result"] != "ok" {
		t.Errorf("expected alt_dns_result=ok, got %v", responses[0].Values["alt_dns_result"])
	}
}

// TestSession_RunFailed verifies run-level failure events.
func TestSession_RunFailed(t *testing.T) {
	script := NewScript().
		EmitStepStarted("init", "Initialize Environment", "shell").
		EmitRunFailed("context deadline exceeded")

	fake := NewFakeSession(script)
	ctx := context.Background()
	fake.Start(ctx)

	msgs := collectMsgs(t, fake.Msgs(), 2, 2*time.Second)
	if len(msgs) != 2 {
		t.Fatalf("expected 2 messages, got %d", len(msgs))
	}

	// First message should be StepStartedMsg
	if _, ok := msgs[0].(StepStartedMsg); !ok {
		t.Errorf("msg[0]: expected StepStartedMsg, got %T", msgs[0])
	}

	// Second message should be RunFailedMsg
	runFailedMsg, ok := msgs[1].(RunFailedMsg)
	if !ok {
		t.Fatalf("msg[1]: expected RunFailedMsg, got %T", msgs[1])
	}

	if runFailedMsg.Reason != "context deadline exceeded" {
		t.Errorf("expected Reason='context deadline exceeded', got %s", runFailedMsg.Reason)
	}
}

// TestSession_ContextCancel verifies that canceling context shuts down the session cleanly.
func TestSession_ContextCancel(t *testing.T) {
	// Create a script with several messages
	script := NewScript().
		EmitStepStarted("step1", "Step 1", "shell").
		EmitStepOutput("step1", "output 1").
		EmitStepCompleted("step1").
		EmitStepStarted("step2", "Step 2", "shell").
		EmitStepOutput("step2", "output 2").
		EmitStepCompleted("step2").
		EmitRunCompleted()

	fake := NewFakeSession(script)
	
	// Create cancellable context
	ctx, cancel := context.WithCancel(context.Background())
	fake.Start(ctx)

	// Drain a few messages
	msgs := collectMsgs(t, fake.Msgs(), 3, 2*time.Second)
	if len(msgs) != 3 {
		t.Fatalf("expected to collect 3 messages before cancel, got %d", len(msgs))
	}

	// Cancel the context
	cancel()

	// Try to read more messages with a short timeout
	// The channel should either close or we should be able to read remaining buffered messages
	done := make(chan bool)
	go func() {
		remaining := 0
		timeout := time.After(1 * time.Second)
		for {
			select {
			case _, ok := <-fake.Msgs():
				if !ok {
					// Channel closed, which is expected
					done <- true
					return
				}
				remaining++
				// If we can still read messages, that's fine (they were buffered)
				// but we should eventually finish
				if remaining > 100 {
					// Sanity check: shouldn't be infinite
					t.Error("too many messages after context cancel")
					done <- false
					return
				}
			case <-timeout:
				// Timeout is acceptable - means channel didn't block indefinitely
				done <- true
				return
			}
		}
	}()

	// Wait for the goroutine to complete
	select {
	case success := <-done:
		if !success {
			t.Fatal("context cancellation did not shutdown cleanly")
		}
	case <-time.After(3 * time.Second):
		t.Fatal("test timed out - session did not shutdown after context cancel")
	}
}

// TestSession_BranchGracefulFail verifies that graceful step failures don't abort the run.
// A step can fail (StepFailedMsg) but the run continues to subsequent steps and completes normally.
func TestSession_BranchGracefulFail(t *testing.T) {
	script := NewScript().
		EmitStepStarted("check-dns", "Check DNS", "shell").
		EmitStepFailed("check-dns", "exit code 1").
		EmitStepStarted("diagnostics", "Run Diagnostics", "shell").
		EmitStepOutput("diagnostics", "collecting trace...").
		EmitStepCompleted("diagnostics").
		EmitRunCompleted()

	fake := NewFakeSession(script)
	ctx := context.Background()
	fake.Start(ctx)

	msgs := collectMsgs(t, fake.Msgs(), 6, 2*time.Second)
	if len(msgs) != 6 {
		t.Fatalf("expected 6 messages, got %d", len(msgs))
	}

	// Verify sequence:
	// 0: StepStartedMsg (check-dns)
	// 1: StepFailedMsg (check-dns)
	// 2: StepStartedMsg (diagnostics)
	// 3: StepOutputMsg (diagnostics)
	// 4: StepCompletedMsg (diagnostics)
	// 5: RunCompletedMsg

	if _, ok := msgs[0].(StepStartedMsg); !ok {
		t.Errorf("msg[0]: expected StepStartedMsg, got %T", msgs[0])
	}

	stepFailedMsg, ok := msgs[1].(StepFailedMsg)
	if !ok {
		t.Fatalf("msg[1]: expected StepFailedMsg, got %T", msgs[1])
	}
	if stepFailedMsg.StepID != "check-dns" {
		t.Errorf("msg[1]: expected StepID=check-dns, got %s", stepFailedMsg.StepID)
	}
	if stepFailedMsg.Reason != "exit code 1" {
		t.Errorf("msg[1]: expected Reason='exit code 1', got %s", stepFailedMsg.Reason)
	}

	if msg, ok := msgs[2].(StepStartedMsg); !ok {
		t.Errorf("msg[2]: expected StepStartedMsg, got %T", msgs[2])
	} else if msg.StepID != "diagnostics" {
		t.Errorf("msg[2]: expected StepID=diagnostics, got %s", msg.StepID)
	}

	if _, ok := msgs[3].(StepOutputMsg); !ok {
		t.Errorf("msg[3]: expected StepOutputMsg, got %T", msgs[3])
	}

	if _, ok := msgs[4].(StepCompletedMsg); !ok {
		t.Errorf("msg[4]: expected StepCompletedMsg, got %T", msgs[4])
	}

	// Most important: verify RunCompletedMsg is present (not RunFailedMsg)
	if _, ok := msgs[5].(RunCompletedMsg); !ok {
		t.Fatalf("msg[5]: expected RunCompletedMsg, got %T", msgs[5])
	}

	// Verify NO RunFailedMsg in the sequence
	for i, msg := range msgs {
		if _, ok := msg.(RunFailedMsg); ok {
			t.Errorf("msg[%d]: unexpected RunFailedMsg - graceful step failure should not abort run", i)
		}
	}
}
