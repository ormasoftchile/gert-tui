package session

import (
	"context"
	"sync"

	tea "github.com/charmbracelet/bubbletea"
)

// Script builds a scripted sequence of messages for FakeSession.
// Use this in tests to simulate engine behavior without running a real engine.
type Script struct {
	entries []tea.Msg
}

// NewScript creates a new empty script.
func NewScript() *Script {
	return &Script{
		entries: []tea.Msg{},
	}
}

// EmitStepStarted adds a StepStartedMsg to the script.
func (s *Script) EmitStepStarted(stepID, title, stepType string) *Script {
	s.entries = append(s.entries, StepStartedMsg{
		StepID: stepID,
		Title:  title,
		Type:   stepType,
	})
	return s
}

// EmitStepOutput adds a StepOutputMsg to the script.
func (s *Script) EmitStepOutput(stepID, text string) *Script {
	s.entries = append(s.entries, StepOutputMsg{
		StepID: stepID,
		Text:   text,
	})
	return s
}

// EmitStepCompleted adds a StepCompletedMsg to the script.
func (s *Script) EmitStepCompleted(stepID string) *Script {
	s.entries = append(s.entries, StepCompletedMsg{StepID: stepID})
	return s
}

// EmitStepFailed adds a StepFailedMsg to the script.
func (s *Script) EmitStepFailed(stepID, reason string) *Script {
	s.entries = append(s.entries, StepFailedMsg{
		StepID: stepID,
		Reason: reason,
	})
	return s
}

// EmitStepSkipped adds a StepSkippedMsg to the script.
func (s *Script) EmitStepSkipped(stepID string) *Script {
	s.entries = append(s.entries, StepSkippedMsg{StepID: stepID})
	return s
}

// EmitRunCompleted adds a RunCompletedMsg to the script.
func (s *Script) EmitRunCompleted() *Script {
	s.entries = append(s.entries, RunCompletedMsg{})
	return s
}

// EmitRunFailed adds a RunFailedMsg to the script.
func (s *Script) EmitRunFailed(reason string) *Script {
	s.entries = append(s.entries, RunFailedMsg{Reason: reason})
	return s
}

// AskChoice adds a ChoiceRequestMsg to the script.
// The test must call session.Respond() to simulate the user's choice.
func (s *Script) AskChoice(stepID, prompt string, options []string) *Script {
	s.entries = append(s.entries, ChoiceRequestMsg{
		StepID:  stepID,
		Prompt:  prompt,
		Options: options,
	})
	return s
}

// AskDecision adds a DecisionRequestMsg to the script.
// The test must call session.Respond() to simulate the user's decision.
func (s *Script) AskDecision(stepID, prompt string, routes []string) *Script {
	s.entries = append(s.entries, DecisionRequestMsg{
		StepID:  stepID,
		Prompt:  prompt,
		Routes:  routes,
	})
	return s
}

// AskForm adds a FormRequestMsg to the script.
// The test must call session.Respond() to simulate the user's form submission.
func (s *Script) AskForm(stepID, prompt string, fields []FormField) *Script {
	s.entries = append(s.entries, FormRequestMsg{
		StepID: stepID,
		Prompt: prompt,
		Fields: fields,
	})
	return s
}

// FakeSession replays a scripted message sequence.
// Used in tests to drive the TUI model without a real engine.
type FakeSession struct {
	script    *Script
	msgs      chan tea.Msg
	responses []InteractionResponse
	mu        sync.Mutex
}

// NewFakeSession creates a new FakeSession from a script.
func NewFakeSession(s *Script) *FakeSession {
	return &FakeSession{
		script: s,
		msgs:   make(chan tea.Msg, len(s.entries)+4),
	}
}

// Start implements Session.Start.
// It replays all messages from the script into the msgs channel.
func (f *FakeSession) Start(_ context.Context) {
	go func() {
		for _, msg := range f.script.entries {
			f.msgs <- msg
		}
	}()
}

// Msgs implements Session.Msgs.
func (f *FakeSession) Msgs() <-chan tea.Msg {
	return f.msgs
}

// Respond implements Session.Respond.
// It records the response for test assertions via Responses().
func (f *FakeSession) Respond(r InteractionResponse) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.responses = append(f.responses, r)
}

// Responses returns all responses that have been sent to this session.
// Used in tests to assert that the TUI responded correctly to prompts.
func (f *FakeSession) Responses() []InteractionResponse {
	f.mu.Lock()
	defer f.mu.Unlock()
	result := make([]InteractionResponse, len(f.responses))
	copy(result, f.responses)
	return result
}
