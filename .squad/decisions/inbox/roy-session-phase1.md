# Session Layer Architecture — Phase 1 TUI Redesign

**Date:** 2026-04-30  
**Author:** Roy  
**Status:** Implemented

## Decision

Created `internal/session/` package as the adapter layer between gert v2 engine and bubbletea TUI.

## Context

The current TUI architecture tightly couples engine event handling with bubbletea's Update/View cycle:
- `TUIApp.Update()` directly handles `engine.Event` and `PromptRequest` wrapped as tea.Msg types
- Event translation logic is scattered across update handlers
- Tests require a real engine to drive the TUI model
- Prompt handling uses generic `interface{}` response channels

## Solution

Introduce a session layer with:

1. **`Session` interface:** `Start(ctx)`, `Msgs() <-chan tea.Msg`, `Respond(InteractionResponse)`
   - Decouples engine lifecycle from TUI lifecycle
   - Provides typed message streams instead of raw events

2. **`LiveSession`:** Real implementation
   - Three goroutines: event drainer, engine loop, prompt drainer
   - Translates `engine.Event` → typed tea.Msg structs
   - Bridges prompt requests through blocking response pattern

3. **`FakeSession` + `Script`:** Test doubles
   - Pre-scripted message sequences for tests
   - Records responses for assertion
   - No engine dependency

4. **`PromptBridge`:** Implements `input.PromptProvider`
   - Replaces `TUIPromptProvider` from `internal/tui/prompt.go`
   - Lives in session layer (avoids circular import)
   - Bridges sync engine prompts → async messages

## Typed Messages

**Event messages:**
- `StepStartedMsg`, `StepOutputMsg`, `StepCompletedMsg`, `StepFailedMsg`, `StepSkippedMsg`
- `RunCompletedMsg`, `RunFailedMsg`

**Interaction request messages:**
- `ChoiceRequestMsg{Options []string}` (labels only, no Value/Hint)
- `DecisionRequestMsg{Routes []string}` (labels only)
- `FormRequestMsg{Fields []FormField}` (Name, Label, Required, Hint)

**Response type:**
- `InteractionResponse{Kind, StepID, Selected[]string, Label string, Values map[string]any}`

## Files Created

- `internal/session/session.go` (2635 bytes) — types + interface
- `internal/session/bridge.go` (2589 bytes) — PromptBridge
- `internal/session/live.go` (5335 bytes) — LiveSession
- `internal/session/fake.go` (4132 bytes) — FakeSession + Script

## Alternatives Considered

1. **Keep TUIPromptProvider in internal/tui:** Rejected due to circular import (`session` would need to import `tui` for PromptRequest type).

2. **Use raw engine.Event in tea.Msg:** Rejected. Typed messages make TUI code cleaner and allow compile-time safety.

3. **Move PromptRequest to a shared package:** Rejected. PromptRequest is an implementation detail of the session layer; TUI doesn't need to see it.

## Consequences

**Positive:**
- TUI tests can use `FakeSession` without a real engine
- Typed messages improve code clarity and catch errors at compile time
- Session layer can be swapped (e.g., for a headless runner)
- Prompt handling logic is centralized in session layer

**Negative:**
- Additional translation layer (minor perf overhead, negligible in practice)
- `internal/tui/prompt.go` will be deprecated (to be removed in Phase 3)

## Next Steps

- Phase 2: Extract `StepListModel`, `OutputModel`, `PromptModel` from `TUIApp`
- Phase 3: Rewrite `TUIApp.Update()` to consume session messages
- Phase 4: Delete `internal/tui/prompt.go` and update main.go to use session layer

## Verification

Build: `go build ./internal/session/...` ✓  
Compilation: All 4 files compile cleanly  
Dependencies: No circular imports; only imports gert `pkg/` types
