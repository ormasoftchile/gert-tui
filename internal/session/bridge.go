package session

import (
	"context"

	"github.com/ormasoftchile/gert/pkg/input"
)

// PromptBridge implements input.PromptProvider and bridges synchronous
// prompt calls from the engine into async messages for the session layer.
// It is wired into the engine as the PromptProvider and also passed to LiveSession.
type PromptBridge struct {
	requests chan PromptRequest
}

// NewPromptBridge creates a new prompt bridge with a buffered request channel.
func NewPromptBridge() *PromptBridge {
	return &PromptBridge{
		requests: make(chan PromptRequest, 1),
	}
}

// Requests returns the channel for receiving prompt requests.
// LiveSession drains this channel and translates requests into tea.Msg values.
func (p *PromptBridge) Requests() <-chan PromptRequest {
	return p.requests
}

// PromptRequest is an internal type used to bridge prompt calls.
type PromptRequest struct {
	Kind     string      // "choice", "decision", "form"
	Payload  interface{} // the actual request (ChoiceRequest, DecisionRequest, FormRequest)
	Response chan interface{}
	Err      chan error
}

// PromptChoice implements input.PromptProvider.
func (p *PromptBridge) PromptChoice(ctx context.Context, req input.ChoiceRequest) (*input.ChoiceResponse, error) {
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
func (p *PromptBridge) PromptDecision(ctx context.Context, req input.DecisionRequest) (*input.DecisionResponse, error) {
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
func (p *PromptBridge) PromptForm(ctx context.Context, req input.FormRequest) (*input.FormResponse, error) {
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
