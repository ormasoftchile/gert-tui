package tui

import (
	"context"

	"github.com/ormasoftchile/gert/pkg/input"
)

// TUIPromptProvider implements input.PromptProvider for bubbletea.
// It bridges gert's synchronous prompt calls with the TUI's event loop via channels.
type TUIPromptProvider struct {
	requests chan PromptRequest
}

// NewTUIPromptProvider creates a new TUI prompt provider with a buffered request channel.
func NewTUIPromptProvider() *TUIPromptProvider {
	return &TUIPromptProvider{
		requests: make(chan PromptRequest, 1),
	}
}

// Requests returns the channel for receiving prompt requests.
// Used by the TUI to listen for incoming prompts from the engine.
func (p *TUIPromptProvider) Requests() chan PromptRequest {
	return p.requests
}

// PromptRequest is sent from gert's engine to the TUI when a prompt is needed.
type PromptRequest struct {
	Kind     string      // "choice", "decision", "form"
	Payload  interface{} // the actual request (ChoiceRequest, DecisionRequest, FormRequest)
	Response chan interface{}
	Err      chan error
}

// PromptChoice implements input.PromptProvider.
func (p *TUIPromptProvider) PromptChoice(ctx context.Context, req input.ChoiceRequest) (*input.ChoiceResponse, error) {
	respCh := make(chan interface{})
	errCh := make(chan error)

	p.requests <- PromptRequest{
		Kind:     "choice",
		Payload:  req,
		Response: respCh,
		Err:      errCh,
	}

	select {
	case <-ctx.Done():
		return nil, ctx.Err()
	case err := <-errCh:
		return nil, err
	case resp := <-respCh:
		return resp.(*input.ChoiceResponse), nil
	}
}

// PromptDecision implements input.PromptProvider.
func (p *TUIPromptProvider) PromptDecision(ctx context.Context, req input.DecisionRequest) (*input.DecisionResponse, error) {
	respCh := make(chan interface{})
	errCh := make(chan error)

	p.requests <- PromptRequest{
		Kind:     "decision",
		Payload:  req,
		Response: respCh,
		Err:      errCh,
	}

	select {
	case <-ctx.Done():
		return nil, ctx.Err()
	case err := <-errCh:
		return nil, err
	case resp := <-respCh:
		return resp.(*input.DecisionResponse), nil
	}
}

// PromptForm implements input.PromptProvider.
func (p *TUIPromptProvider) PromptForm(ctx context.Context, req input.FormRequest) (*input.FormResponse, error) {
	respCh := make(chan interface{})
	errCh := make(chan error)

	p.requests <- PromptRequest{
		Kind:     "form",
		Payload:  req,
		Response: respCh,
		Err:      errCh,
	}

	select {
	case <-ctx.Done():
		return nil, ctx.Err()
	case err := <-errCh:
		return nil, err
	case resp := <-respCh:
		return resp.(*input.FormResponse), nil
	}
}
