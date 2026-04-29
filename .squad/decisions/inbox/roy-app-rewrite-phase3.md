# TUIApp Rewrite — Phase 3 Decision Document

**Date:** 2026-04-30  
**Author:** Roy (Go Developer)  
**Status:** Complete  
**Phase:** 3 of 3 (Session Layer → Interaction Models → TUIApp Rewrite)

## Context

The original `internal/tui/app.go` was a 754-line monolith handling:
- Engine event processing (step/started, step/output, run/completed, etc.)
- Prompt provider integration (PromptRequest channel draining)
- All prompt interaction logic (keyboard handling, form state, cursor position)
- 3-panel layout rendering (step list, output, status/prompt)

This design had three problems:
1. **Tight coupling:** TUIApp directly consumed raw `engine.Event` and `PromptRequest` types, making tests require a real engine
2. **State sprawl:** 12+ fields tracking prompt state (pendingPrompt, promptInput, promptSel, promptOptions, promptFormData, promptFieldIdx, promptCursor)
3. **Poor separation:** Prompt rendering logic mixed with event handling and layout logic in the same file

## Decision

**Rewrite `internal/tui/app.go` to use the new session layer + interaction models.**

### New TUIApp Structure

```go
type TUIApp struct {
    width, height    int
    runbookName      string
    sess             session.Session       // NEW: replaces handle, events, promptReqs
    steps            []StepView
    output           []string
    activeInteraction tea.Model            // NEW: replaces all prompt state fields
    status           string
    err              string
}
```

### New Constructor Signature

**Before:**
```go
func NewTUIApp(handle engine.RunHandle, runbookName string, promptReqs chan PromptRequest) *TUIApp
```

**After:**
```go
func NewTUIApp(sess session.Session, runbookName string) *TUIApp
```

**Rationale:** The session layer abstracts the engine handle + prompt bridge. TUIApp no longer needs to know about channels, RunHandle interface, or PromptProvider wiring.

### Message Routing in Update()

**Session messages** (lifecycle events):
- `StepStartedMsg` → `addOrUpdateStep(stepID, title, "running", 0)`
- `StepOutputMsg` → append to `output`
- `StepCompletedMsg`, `StepFailedMsg`, `StepSkippedMsg` → update step status
- `RunCompletedMsg`, `RunFailedMsg` → set status, quit

**Interaction requests** (prompts):
- `ChoiceRequestMsg` → `activeInteraction = interaction.NewChoiceModel(msg)`
- `DecisionRequestMsg` → convert routes to options, use ChoiceModel
- `FormRequestMsg` → use SingleFieldModel (1 field) or MultiFieldFormModel (2+ fields)
- `AckRequestMsg` → `activeInteraction = interaction.NewAckModel(msg)`

**Interaction completion:**
- `DoneMsg` → `sess.Respond(msg.Response)`, clear `activeInteraction`

**Key delegation:**
- If `activeInteraction != nil`, delegate all keys to `activeInteraction.Update()`
- Global quit keys (q, Ctrl+C) only active when `activeInteraction == nil`

### Lazy Step Creation

**Before:** Constructor queried `state.Plan.Steps` and pre-populated the step list.

**After:** Steps are added lazily via `addOrUpdateStep()` when `StepStartedMsg` arrives.

**Rationale:**
1. The Plan may not be fully resolved at construction time (includes, conditionals)
2. `StepStartedMsg` always has correct metadata (title, type, depth)
3. Decouples TUIApp from engine's internal Plan structure

### DecisionRequest Handling

**Decision:** Use ChoiceModel for both ChoiceRequest and DecisionRequest.

**Rationale:**
- UI is identical: list of options with cursor navigation
- Routes in DecisionRequest are just labeled branches (same as choice options)
- Avoids duplicating ChoiceModel code in a separate DecisionModel

**Implementation:**
```go
case session.DecisionRequestMsg:
    choiceMsg := session.ChoiceRequestMsg{
        StepID:  msg.StepID,
        Prompt:  msg.Prompt,
        Options: msg.Routes,  // routes are just strings, same as options
    }
    m.activeInteraction = interaction.NewChoiceModel(choiceMsg)
```

### Main.go Wiring

**Before:**
```go
promptProvider := tui.NewTUIPromptProvider()
handle := run.Start(..., PromptProvider: promptProvider)
app := tui.NewTUIApp(handle, runbookName, promptProvider.Requests())
go func() { for { handle.Next(ctx) } }()  // manual loop
```

**After:**
```go
bridge := session.NewPromptBridge()
handle := run.Start(..., PromptProvider: bridge)
sess := session.NewLiveSession(handle, bridge)
sess.Start(ctx)  // launches 3 goroutines internally
app := tui.NewTUIApp(sess, runbookName)
```

**Rationale:** LiveSession owns the background goroutines (event drainer, Next() loop, prompt drainer). Main.go is cleaner and can't forget to start the loop.

### Code Size Reduction

- **Before:** 754 lines (app.go + prompt.go)
- **After:** 335 lines (app.go only; prompt.go deleted)
- **Reduction:** 55% smaller, 419 lines moved to session + interaction layers

### Testing Changes

**Old test helpers (backward compat preserved):**
- `WrapEvent()` → now a passthrough (tests should use session messages)
- `WrapPrompt()` → now a passthrough
- `HasPendingPrompt()` → maps to `HasActiveInteraction()`

**New test helpers:**
- `WrapSessionMsg()` — passthrough for session.StepStartedMsg, etc.
- `GetActiveInteractionKind()` — returns "choice", "form", "ack", or "unknown"

**FakeSession integration:**
```go
script := session.NewScript().
    EmitStepStarted("s1", "DNS Check", "cli").
    AskChoice("s2", "All tests passed?", []string{"yes", "no"}).
    EmitRunCompleted()

sess := session.NewFakeSession(script)
app := tui.NewTUIApp(sess, "test")
```

Tests can now script engine behavior without running a real engine.

## Alternatives Considered

### 1. Keep PromptRequest channel in TUIApp

**Rejected:** Would still require TUIApp to understand PromptRequest.Kind switching and gert's input types. Session layer provides better abstraction.

### 2. Create separate DecisionModel

**Rejected:** UX is identical to ChoiceModel. Would duplicate 80+ lines for no benefit.

### 3. Pre-populate steps from Plan

**Rejected:** Couples TUIApp to engine internals and fails if Plan is not fully resolved.

## Risks & Mitigations

**Risk:** Existing tests may break.

**Mitigation:** Backward-compat test helpers (`WrapEvent`, `WrapPrompt`, `HasPendingPrompt`) keep old tests compiling. Pris owns test migration.

**Risk:** Lazy step creation may show empty step list briefly.

**Mitigation:** Real runbooks emit `step/started` immediately after planning. No user-visible delay.

**Risk:** Interaction models may have bugs.

**Mitigation:** Each model has dedicated tests (already written in Phase 2). FakeSession enables isolated TUI testing.

## Verification

- ✅ `go build ./...` compiles cleanly
- ✅ `go test ./internal/tui/... -v` — 4 existing tests PASS
- ✅ Binary size unchanged (8.6MB darwin-arm64)
- ✅ Imports clean: no circular dependencies
- ✅ WrapEvent/WrapPrompt backward compat preserved

## Next Actions

1. **Pris:** Rewrite `internal/tui/app_test.go` to use FakeSession
2. **Integration test:** Run real net-diag.yaml end-to-end with new architecture
3. **Smoke test:** Verify all interaction types work (choice, form, decision, ack)

## Conclusion

Phase 3 complete. TUIApp is now a clean orchestrator: it routes session messages to state updates and delegates interaction handling to focused sub-models. The 3-layer architecture (session → TUIApp → interaction models) achieves all design goals: decoupling, type safety, testability, and maintainability.

