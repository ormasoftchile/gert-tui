package session

import (
	"context"
	"io"
	"sync"
	"time"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/ormasoftchile/gert/pkg/engine"
	"github.com/ormasoftchile/gert/pkg/input"
	parserpkg "github.com/ormasoftchile/gert/pkg/parser"
)

// LiveSession is the real implementation of Session.
// It wraps an engine.RunHandle and PromptBridge to translate engine events
// and prompts into typed bubbletea messages.
type LiveSession struct {
	handle        engine.RunHandle
	bridge        *PromptBridge
	msgs          chan tea.Msg
	pending       *PromptRequest
	mu            sync.Mutex
	subEvents     <-chan engine.Event // optional: events from sub-engines
	stepOutputsMu sync.Mutex
	stepOutputs   map[string]string // accumulated per step ID, protected by stepOutputsMu
	// warnings are the non-fatal parse warnings collected by
	// run.StartWithWarnings while loading the runbook (F-5, barbara-
	// client-enum-parity-gate-review.md B-5/CE-W-01). Set via
	// SetParseWarnings before Start; emitted as WarningMsg values at the
	// start of the session, exactly once.
	warnings []parserpkg.ParseWarning
}

// NewLiveSession creates a new LiveSession.
// The bridge must be the same PromptBridge that was passed to the engine
// as its PromptProvider.
// An optional subEvents channel receives events from branch/iterate sub-engines.
func NewLiveSession(handle engine.RunHandle, bridge *PromptBridge, subEvents ...<-chan engine.Event) *LiveSession {
	s := &LiveSession{
		handle:      handle,
		bridge:      bridge,
		msgs:        make(chan tea.Msg, 32),
		stepOutputs: make(map[string]string),
	}
	if len(subEvents) > 0 {
		s.subEvents = subEvents[0]
	}
	return s
}

// SetParseWarnings records the non-fatal parse warnings returned by
// run.StartWithWarnings (T-RUN-WARNINGS/D-4) for emission once Start
// runs. Call before Start; a nil or empty slice is a safe no-op.
func (s *LiveSession) SetParseWarnings(warnings []parserpkg.ParseWarning) {
	s.warnings = warnings
}

// emitWarnings translates s.warnings (populated via SetParseWarnings) into
// WarningMsg values. Non-blocking with respect to the run: it never fails
// the run and never invents a code for a message that isn't already coded
// (e.g. "[ENUM-W001] ..."), it only splits the code the parser already
// attached (internal/parser's ParseWarning.Message convention).
func (s *LiveSession) emitWarnings() {
	for _, w := range s.warnings {
		code, message := splitWarningCode(w.Message)
		s.msgs <- WarningMsg{Code: code, Message: message}
	}
}

// splitWarningCode extracts a leading "[CODE] " prefix (the shape emitted by
// internal/parser's ParseWarning.Message, e.g. "[ENUM-W001] ...") without
// re-implementing engine warning semantics. If no bracketed prefix is
// present, Code is empty and Message is the full string verbatim.
func splitWarningCode(w string) (code, message string) {
	if len(w) > 1 && w[0] == '[' {
		if idx := indexByte(w, ']'); idx > 0 {
			return w[1:idx], trimLeadingSpace(w[idx+1:])
		}
	}
	return "", w
}

func indexByte(s string, b byte) int {
	for i := 0; i < len(s); i++ {
		if s[i] == b {
			return i
		}
	}
	return -1
}

func trimLeadingSpace(s string) string {
	i := 0
	for i < len(s) && (s[i] == ' ' || s[i] == '\t') {
		i++
	}
	return s[i:]
}

// Start implements Session.Start.
// It spawns goroutines to drain engine events, drive Next(), bridge prompts,
// and (if provided) drain sub-engine events.
func (s *LiveSession) Start(ctx context.Context) {
	// Emit any parse warnings recorded via SetParseWarnings before
	// stepping begins (F-5, CE-W-01): ENUM-W001 and other non-fatal
	// coded warnings must reach the operator, but never gate the run.
	s.emitWarnings()

	// Goroutine 1: drain engine events
	go func() {
		for {
			select {
			case <-ctx.Done():
				return
			case evt, ok := <-s.handle.Events():
				if !ok {
					return
				}
				// Accumulate step output in session map (for form pre-population)
				if evt.Kind == "step/output" {
					if stepID, _ := evt.Payload["step_id"].(string); stepID != "" {
						if line, _ := evt.Payload["line"].(string); line != "" {
							s.stepOutputsMu.Lock()
							s.stepOutputs[stepID] += line
							s.stepOutputsMu.Unlock()
						}
					}
				}
				msg := s.translateEvent(evt)
				if msg != nil {
					s.msgs <- msg
				}
			}
		}
	}()

	// Goroutine 2: engine Next() loop
	go func() {
		for {
			_, err := s.handle.Next(ctx)
			if err != nil {
				// io.EOF means run completed normally
				if err == io.EOF {
					// RunCompletedMsg is sent by event loop when it sees run/completed event
					return
				}
				// Context cancelled is expected on shutdown
				if ctx.Err() != nil {
					return
				}
				// Any other error means run failed
				s.msgs <- RunFailedMsg{Reason: err.Error()}
				return
			}
		}
	}()

	// Goroutine 3: prompt bridging
	go func() {
		for {
			select {
			case <-ctx.Done():
				return
			case req, ok := <-s.bridge.Requests():
				if !ok {
					return
				}
				s.mu.Lock()
				s.pending = &req
				s.mu.Unlock()
				msg := s.translatePromptRequest(req)
				s.msgs <- msg
			}
		}
	}()

	// Goroutine 4: drain sub-engine events (branch/iterate arm steps)
	if s.subEvents != nil {
		go func() {
			for {
				select {
				case <-ctx.Done():
					return
				case evt, ok := <-s.subEvents:
					if !ok {
						return
					}
					// Filter out sub-engine run lifecycle events — only the outer
					// engine's run/completed should trigger RunCompletedMsg.
					// Sub-engines complete on every iterate iteration; letting
					// run/completed through would prematurely end the TUI session.
					if evt.Kind == "run/started" || evt.Kind == "run/completed" || evt.Kind == "run/failed" {
						continue
					}
					// Accumulate step output in session map (for form pre-population)
					if evt.Kind == "step/output" {
						if stepID, _ := evt.Payload["step_id"].(string); stepID != "" {
							if line, _ := evt.Payload["line"].(string); line != "" {
								s.stepOutputsMu.Lock()
								s.stepOutputs[stepID] += line
								s.stepOutputsMu.Unlock()
							}
						}
					}
					msg := s.translateEvent(evt)
					if msg != nil {
						s.msgs <- msg
					}
				}
			}
		}()
	}
}

// Msgs implements Session.Msgs.
func (s *LiveSession) Msgs() <-chan tea.Msg {
	return s.msgs
}

// Respond implements Session.Respond.
// It takes the user's response and sends it back through the pending
// PromptRequest's response channel, unblocking the engine.
func (s *LiveSession) Respond(r InteractionResponse) {
	s.mu.Lock()
	pending := s.pending
	s.pending = nil
	s.mu.Unlock()

	if pending == nil {
		return
	}

	switch r.Kind {
	case "choice":
		resp := &input.ChoiceResponse{
			Selected: r.Selected,
		}
		pending.Response <- resp

	case "decision":
		resp := &input.DecisionResponse{
			Label: r.Label,
		}
		pending.Response <- resp

	case "form":
		resp := &input.FormResponse{
			Values: r.Values,
		}
		pending.Response <- resp
	}
}

// translateEvent converts an engine.Event into a typed tea.Msg.
func (s *LiveSession) translateEvent(evt engine.Event) tea.Msg {
	switch evt.Kind {
	case "step/started":
		stepID, _ := evt.Payload["step_id"].(string)
		title, _ := evt.Payload["name"].(string)
		stepType, _ := evt.Payload["kind"].(string)
		nestDepth := toInt(evt.Payload["nest_depth"])
		displayOrder := toInt(evt.Payload["display_order"])
		parentStepID, _ := evt.Payload["parent_step_id"].(string)
		parentKind, _ := evt.Payload["parent_kind"].(string)
		includeAlias, _ := evt.Payload["include_alias"].(string)
		branchLabel, _ := evt.Payload["branch_label"].(string)
		return StepStartedMsg{
			StepID:       stepID,
			Title:        title,
			Type:         stepType,
			NestDepth:    nestDepth,
			DisplayOrder: displayOrder,
			ParentStepID: parentStepID,
			ParentKind:   parentKind,
			IncludeAlias: includeAlias,
			BranchLabel:  branchLabel,
		}

	case "step/output":
		stepID, _ := evt.Payload["step_id"].(string)
		text, _ := evt.Payload["line"].(string)
		return StepOutputMsg{
			StepID: stepID,
			Text:   text,
		}

	case "step/completed":
		stepID, _ := evt.Payload["step_id"].(string)
		return StepCompletedMsg{StepID: stepID}

	case "step/failed":
		stepID, _ := evt.Payload["step_id"].(string)
		reason, _ := evt.Payload["error"].(string)
		return StepFailedMsg{
			StepID: stepID,
			Reason: reason,
		}

	case "step/skipped":
		stepID, _ := evt.Payload["step_id"].(string)
		return StepSkippedMsg{StepID: stepID}

	case "run/completed":
		return RunCompletedMsg{}

	case "run/failed":
		reason, _ := evt.Payload["error"].(string)
		return RunFailedMsg{Reason: reason}

	case "iterate/iteration_started":
		stepID, _ := evt.Payload["step_id"].(string)
		as, _ := evt.Payload["as"].(string)
		return IterationStartedMsg{
			StepID: stepID,
			Index:  toInt(evt.Payload["iteration_index"]),
			Total:  toInt(evt.Payload["iteration_total"]),
			As:     as,
			Value:  evt.Payload["value"],
		}

	case "iterate/iteration_completed":
		stepID, _ := evt.Payload["step_id"].(string)
		as, _ := evt.Payload["as"].(string)
		status, _ := evt.Payload["status"].(string)
		return IterationCompletedMsg{
			StepID: stepID,
			Index:  toInt(evt.Payload["iteration_index"]),
			Total:  toInt(evt.Payload["iteration_total"]),
			As:     as,
			Value:  evt.Payload["value"],
			Status: status,
		}

	default:
		// Unknown event kind, ignore
		return nil
	}
}

// sessionOutput returns the accumulated output for a step ID.
func (s *LiveSession) sessionOutput(stepID string) string {
	s.stepOutputsMu.Lock()
	defer s.stepOutputsMu.Unlock()
	return s.stepOutputs[stepID]
}

// translatePromptRequest converts a PromptRequest into a typed tea.Msg.
func (s *LiveSession) translatePromptRequest(req PromptRequest) tea.Msg {
	switch req.Kind {
	case "choice":
		choiceReq := req.Payload.(input.ChoiceRequest)
		options := make([]ChoiceOption, len(choiceReq.Options))
		for i, opt := range choiceReq.Options {
			options[i] = ChoiceOption{Label: opt.Label, Value: opt.Value}
		}
		return ChoiceRequestMsg{
			StepID:  choiceReq.StepID,
			Prompt:  choiceReq.Prompt,
			Options: options,
		}

	case "decision":
		decisionReq := req.Payload.(input.DecisionRequest)
		routes := make([]ChoiceOption, len(decisionReq.Routes))
		for i, route := range decisionReq.Routes {
			// input.Route has no Value field — label IS the identifier the engine matches on
			routes[i] = ChoiceOption{Label: route.Label, Value: route.Label}
		}
		return DecisionRequestMsg{
			StepID:  decisionReq.StepID,
			Prompt:  decisionReq.Prompt,
			Routes:  routes,
		}

	case "form":
		formReq := req.Payload.(input.FormRequest)
		
		// Check if any fields need from_step pre-population.
		// If so, yield briefly to let the sub-event goroutine drain any
		// in-flight step/output events from the previous step.
		hasFromStep := false
		for _, f := range formReq.Fields {
			if f.FromStep != "" {
				hasFromStep = true
				break
			}
		}
		if hasFromStep {
			time.Sleep(30 * time.Millisecond)
		}
		
		fields := make([]FormField, len(formReq.Fields))
		for i, f := range formReq.Fields {
			prefill := ""
			if f.FromStep != "" {
				prefill = s.sessionOutput(f.FromStep)
			}
			opts := make([]ChoiceOption, len(f.Options))
			for j, opt := range f.Options {
				opts[j] = ChoiceOption{Label: opt.Label, Value: opt.Value}
			}
			fields[i] = FormField{
				Name:         f.Name,
				Type:         f.Type,
				Label:        f.Label,
				Required:     f.Required,
				Hint:         f.Hint,
				Options:      opts,
				FromStep:     f.FromStep,
				InitialValue: prefill,
			}
		}
		return FormRequestMsg{
			StepID: formReq.StepID,
			Prompt: formReq.Prompt,
			Fields: fields,
		}

	default:
		return nil
	}
}

// toInt extracts an integer from an any value, handling both int and float64
// (the engine stores values as int; JSON deserialization would produce float64).
func toInt(v any) int {
	switch n := v.(type) {
	case int:
		return n
	case float64:
		return int(n)
	case int64:
		return int(n)
	}
	return 0
}
