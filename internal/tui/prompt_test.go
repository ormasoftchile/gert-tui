package tui_test

import (
	"context"
	"testing"
	"time"

	"github.com/ormasoftchile/gert-tui/internal/tui"
	"github.com/ormasoftchile/gert/pkg/input"
)

func TestTUIPromptProvider_ChoiceSendsKindAndPayload(t *testing.T) {
	provider := tui.NewTUIPromptProvider()
	ctx := context.Background()
	req := input.ChoiceRequest{
		Prompt:  "Choose one",
		Options: []input.Option{{Label: "A", Value: "a"}, {Label: "B", Value: "b"}},
	}

	done := make(chan *input.ChoiceResponse, 1)
	go func() {
		resp, err := provider.PromptChoice(ctx, req)
		if err != nil {
			t.Errorf("unexpected error: %v", err)
		}
		done <- resp
	}()

	var pr tui.PromptRequest
	select {
	case pr = <-provider.Requests():
	case <-time.After(time.Second):
		t.Fatal("timed out waiting for prompt request")
	}

	if pr.Kind != "choice" {
		t.Errorf("want kind=choice, got %q", pr.Kind)
	}
	choiceReq, ok := pr.Payload.(input.ChoiceRequest)
	if !ok {
		t.Fatalf("payload is not input.ChoiceRequest, got %T", pr.Payload)
	}
	if choiceReq.Prompt != "Choose one" {
		t.Errorf("want prompt 'Choose one', got %q", choiceReq.Prompt)
	}

	// Send response back through the channel
	pr.Response <- &input.ChoiceResponse{Selected: []string{"a"}}

	select {
	case resp := <-done:
		if len(resp.Selected) == 0 || resp.Selected[0] != "a" {
			t.Errorf("want selected=[a], got %v", resp.Selected)
		}
	case <-time.After(time.Second):
		t.Fatal("timed out waiting for PromptChoice to return")
	}
}

func TestTUIPromptProvider_DecisionSendsKindAndPayload(t *testing.T) {
	provider := tui.NewTUIPromptProvider()
	ctx := context.Background()
	req := input.DecisionRequest{
		Prompt: "Which path?",
		Routes: []input.Route{{Label: "Left"}, {Label: "Right"}},
	}

	done := make(chan *input.DecisionResponse, 1)
	go func() {
		resp, err := provider.PromptDecision(ctx, req)
		if err != nil {
			t.Errorf("unexpected error: %v", err)
		}
		done <- resp
	}()

	var pr tui.PromptRequest
	select {
	case pr = <-provider.Requests():
	case <-time.After(time.Second):
		t.Fatal("timed out waiting for decision request")
	}

	if pr.Kind != "decision" {
		t.Errorf("want kind=decision, got %q", pr.Kind)
	}
	decReq, ok := pr.Payload.(input.DecisionRequest)
	if !ok {
		t.Fatalf("payload is not input.DecisionRequest, got %T", pr.Payload)
	}
	if decReq.Prompt != "Which path?" {
		t.Errorf("want prompt 'Which path?', got %q", decReq.Prompt)
	}

	pr.Response <- &input.DecisionResponse{Label: "Left"}

	select {
	case resp := <-done:
		if resp.Label != "Left" {
			t.Errorf("want Label=Left, got %q", resp.Label)
		}
	case <-time.After(time.Second):
		t.Fatal("timed out waiting for PromptDecision to return")
	}
}

func TestTUIPromptProvider_FormSendsKindAndPayload(t *testing.T) {
	provider := tui.NewTUIPromptProvider()
	ctx := context.Background()
	req := input.FormRequest{
		Prompt: "Fill this out",
		Fields: []input.FormField{{Name: "name", Label: "Your name"}},
	}

	done := make(chan *input.FormResponse, 1)
	go func() {
		resp, err := provider.PromptForm(ctx, req)
		if err != nil {
			t.Errorf("unexpected error: %v", err)
		}
		done <- resp
	}()

	var pr tui.PromptRequest
	select {
	case pr = <-provider.Requests():
	case <-time.After(time.Second):
		t.Fatal("timed out waiting for form request")
	}

	if pr.Kind != "form" {
		t.Errorf("want kind=form, got %q", pr.Kind)
	}
	formReq, ok := pr.Payload.(input.FormRequest)
	if !ok {
		t.Fatalf("payload is not input.FormRequest, got %T", pr.Payload)
	}
	if formReq.Prompt != "Fill this out" {
		t.Errorf("want prompt 'Fill this out', got %q", formReq.Prompt)
	}

	pr.Response <- &input.FormResponse{Values: map[string]any{"name": "Alice"}}

	select {
	case resp := <-done:
		if resp.Values["name"] != "Alice" {
			t.Errorf("want name=Alice, got %v", resp.Values["name"])
		}
	case <-time.After(time.Second):
		t.Fatal("timed out waiting for PromptForm to return")
	}
}

func TestTUIPromptProvider_ContextCancellationDuringChoice(t *testing.T) {
	provider := tui.NewTUIPromptProvider()
	ctx, cancel := context.WithCancel(context.Background())

	req := input.ChoiceRequest{Prompt: "Choose"}
	errCh := make(chan error, 1)
	go func() {
		_, err := provider.PromptChoice(ctx, req)
		errCh <- err
	}()

	// Drain the request so goroutine proceeds to the select; then cancel.
	select {
	case <-provider.Requests():
		cancel()
	case <-time.After(time.Second):
		cancel()
		t.Fatal("timed out waiting for request to appear")
	}

	select {
	case err := <-errCh:
		if err == nil {
			t.Error("expected non-nil error from cancelled context")
		}
	case <-time.After(time.Second):
		t.Fatal("timed out waiting for PromptChoice to return after cancel")
	}
}
