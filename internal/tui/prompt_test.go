package tui_test

import (
	"context"
	"testing"
	"time"

	"github.com/ormasoftchile/gert-tui/internal/tui"
	"github.com/ormasoftchile/gert/pkg/input"
)

func TestTUIPromptProviderChoice_SendsRequest(t *testing.T) {
	if !tui.IsImplemented() {
		t.Skip("TUIPromptProvider implementation pending")
	}

	p := tui.NewTUIPromptProvider()
	ctx := context.Background()

	req := input.ChoiceRequest{
		StepID:  "step-1",
		Prompt:  "Select an option",
		Options: []input.Option{
			{Label: "Option A", Value: "a"},
			{Label: "Option B", Value: "b"},
		},
		Multiple: false,
	}

	// Start PromptChoice in a goroutine (it blocks)
	done := make(chan *input.ChoiceResponse)
	go func() {
		resp, err := p.PromptChoice(ctx, req)
		if err != nil {
			t.Errorf("PromptChoice failed: %v", err)
			done <- nil
			return
		}
		done <- resp
	}()

	// Verify request is sent on the requests channel
	select {
	case promptReq := <-p.Requests():
		if promptReq.Kind != "choice" {
			t.Errorf("expected kind=choice, got %s", promptReq.Kind)
		}

		// Verify payload is a ChoiceRequest
		choiceReq, ok := promptReq.Payload.(input.ChoiceRequest)
		if !ok {
			t.Fatal("expected payload to be ChoiceRequest")
		}
		if choiceReq.StepID != "step-1" {
			t.Errorf("expected stepID=step-1, got %s", choiceReq.StepID)
		}

		// Send response
		promptReq.Response <- &input.ChoiceResponse{
			Selected: []string{"a"},
		}

	case <-time.After(1 * time.Second):
		t.Fatal("timeout waiting for prompt request")
	}

	// Verify PromptChoice returns the response
	select {
	case resp := <-done:
		if resp == nil {
			t.Fatal("PromptChoice returned error")
		}
		if len(resp.Selected) != 1 || resp.Selected[0] != "a" {
			t.Errorf("expected selected=[a], got %v", resp.Selected)
		}
	case <-time.After(1 * time.Second):
		t.Fatal("timeout waiting for PromptChoice to return")
	}
}

func TestTUIPromptProviderChoice_BlocksUntilResponse(t *testing.T) {
	if !tui.IsImplemented() {
		t.Skip("TUIPromptProvider implementation pending")
	}

	p := tui.NewTUIPromptProvider()
	ctx := context.Background()

	req := input.ChoiceRequest{
		StepID:  "step-2",
		Prompt:  "Select multiple",
		Options: []input.Option{
			{Label: "Option 1", Value: "1"},
			{Label: "Option 2", Value: "2"},
			{Label: "Option 3", Value: "3"},
		},
		Multiple: true,
		Min:      1,
		Max:      2,
	}

	// Track timing - PromptChoice should block until response is sent
	responseSent := false
	done := make(chan *input.ChoiceResponse)

	go func() {
		resp, err := p.PromptChoice(ctx, req)
		if err != nil {
			t.Errorf("PromptChoice failed: %v", err)
			done <- nil
			return
		}
		// This should only happen AFTER we send the response
		if !responseSent {
			t.Error("PromptChoice returned before response was sent")
		}
		done <- resp
	}()

	// Wait a bit to ensure PromptChoice is blocking
	time.Sleep(100 * time.Millisecond)

	// Now consume the request and send response
	select {
	case promptReq := <-p.Requests():
		// Verify it's the right request
		choiceReq, ok := promptReq.Payload.(input.ChoiceRequest)
		if !ok {
			t.Fatal("expected payload to be ChoiceRequest")
		}
		if choiceReq.StepID != "step-2" {
			t.Errorf("expected stepID=step-2, got %s", choiceReq.StepID)
		}

		responseSent = true
		promptReq.Response <- &input.ChoiceResponse{
			Selected: []string{"1", "2"},
		}
	case <-time.After(1 * time.Second):
		t.Fatal("timeout waiting for prompt request")
	}

	// Verify PromptChoice returns
	select {
	case resp := <-done:
		if resp == nil {
			t.Fatal("PromptChoice returned error")
		}
		if len(resp.Selected) != 2 {
			t.Errorf("expected 2 selections, got %d", len(resp.Selected))
		}
	case <-time.After(1 * time.Second):
		t.Fatal("timeout waiting for PromptChoice to return")
	}
}

func TestTUIPromptProviderDecision_SendsRequest(t *testing.T) {
	if !tui.IsImplemented() {
		t.Skip("TUIPromptProvider implementation pending")
	}

	p := tui.NewTUIPromptProvider()
	ctx := context.Background()

	req := input.DecisionRequest{
		StepID: "step-3",
		Prompt: "Choose a route",
		Routes: []input.Route{
			{Label: "continue", Hint: "Continue to next step"},
			{Label: "abort", Hint: "Abort the run"},
		},
	}

	done := make(chan *input.DecisionResponse)
	go func() {
		resp, err := p.PromptDecision(ctx, req)
		if err != nil {
			t.Errorf("PromptDecision failed: %v", err)
			done <- nil
			return
		}
		done <- resp
	}()

	// Verify request is sent
	select {
	case promptReq := <-p.Requests():
		if promptReq.Kind != "decision" {
			t.Errorf("expected kind=decision, got %s", promptReq.Kind)
		}

		decisionReq, ok := promptReq.Payload.(input.DecisionRequest)
		if !ok {
			t.Fatal("expected payload to be DecisionRequest")
		}
		if decisionReq.StepID != "step-3" {
			t.Errorf("expected stepID=step-3, got %s", decisionReq.StepID)
		}

		promptReq.Response <- &input.DecisionResponse{
			Label: "continue",
		}

	case <-time.After(1 * time.Second):
		t.Fatal("timeout waiting for prompt request")
	}

	// Verify response
	select {
	case resp := <-done:
		if resp == nil {
			t.Fatal("PromptDecision returned error")
		}
		if resp.Label != "continue" {
			t.Errorf("expected label=continue, got %s", resp.Label)
		}
	case <-time.After(1 * time.Second):
		t.Fatal("timeout waiting for PromptDecision to return")
	}
}

func TestTUIPromptProviderForm_SendsRequest(t *testing.T) {
	if !tui.IsImplemented() {
		t.Skip("TUIPromptProvider implementation pending")
	}

	p := tui.NewTUIPromptProvider()
	ctx := context.Background()

	req := input.FormRequest{
		StepID: "step-4",
		Prompt: "Enter user details",
		Fields: []input.FormField{
			{
				Name:     "username",
				Type:     "text",
				Label:    "Username",
				Required: true,
			},
			{
				Name:     "email",
				Type:     "text",
				Label:    "Email",
				Required: true,
			},
			{
				Name:     "role",
				Type:     "select",
				Label:    "Role",
				Required: false,
				Default:  "user",
				Options: []input.Option{
					{Label: "User", Value: "user"},
					{Label: "Admin", Value: "admin"},
				},
			},
		},
	}

	done := make(chan *input.FormResponse)
	go func() {
		resp, err := p.PromptForm(ctx, req)
		if err != nil {
			t.Errorf("PromptForm failed: %v", err)
			done <- nil
			return
		}
		done <- resp
	}()

	// Verify request is sent
	select {
	case promptReq := <-p.Requests():
		if promptReq.Kind != "form" {
			t.Errorf("expected kind=form, got %s", promptReq.Kind)
		}

		formReq, ok := promptReq.Payload.(input.FormRequest)
		if !ok {
			t.Fatal("expected payload to be FormRequest")
		}
		if formReq.StepID != "step-4" {
			t.Errorf("expected stepID=step-4, got %s", formReq.StepID)
		}

		promptReq.Response <- &input.FormResponse{
			Values: map[string]any{
				"username": "testuser",
				"email":    "test@example.com",
				"role":     "admin",
			},
		}

	case <-time.After(1 * time.Second):
		t.Fatal("timeout waiting for prompt request")
	}

	// Verify response
	select {
	case resp := <-done:
		if resp == nil {
			t.Fatal("PromptForm returned error")
		}
		if resp.Values["username"] != "testuser" {
			t.Errorf("expected username=testuser, got %v", resp.Values["username"])
		}
		if resp.Values["email"] != "test@example.com" {
			t.Errorf("expected email=test@example.com, got %v", resp.Values["email"])
		}
		if resp.Values["role"] != "admin" {
			t.Errorf("expected role=admin, got %v", resp.Values["role"])
		}
	case <-time.After(1 * time.Second):
		t.Fatal("timeout waiting for PromptForm to return")
	}
}

func TestTUIPromptProviderContextCancellation(t *testing.T) {
	if !tui.IsImplemented() {
		t.Skip("TUIPromptProvider implementation pending")
	}

	p := tui.NewTUIPromptProvider()
	ctx, cancel := context.WithCancel(context.Background())

	req := input.ChoiceRequest{
		StepID:  "step-cancel",
		Prompt:  "This will be cancelled",
		Options: []input.Option{{Label: "Option", Value: "opt"}},
	}

	done := make(chan error)
	go func() {
		_, err := p.PromptChoice(ctx, req)
		done <- err
	}()

	// Cancel the context
	time.Sleep(50 * time.Millisecond)
	cancel()

	// Verify PromptChoice returns with context error
	select {
	case err := <-done:
		if err == nil {
			t.Error("expected error due to context cancellation, got nil")
		}
		if err != context.Canceled && !context.Cause(ctx).Error() != "" {
			t.Errorf("expected context.Canceled, got %v", err)
		}
	case <-time.After(1 * time.Second):
		t.Fatal("timeout waiting for PromptChoice to return after cancellation")
	}
}
