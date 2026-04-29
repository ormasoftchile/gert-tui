# Pris — History

## Core Context
Project: gert-tui — standalone TUI diagnostic runner
Stack: Go, bubbletea, lipgloss, go:embed, YAML runbooks
User: Cristian
Design reference: /Volumes/Projects/gert/.squad/tmp/brainstorm-ken-tui.md

Key testing priorities (bootstrapped 2026-04-28):
- Runbook engine: step sequencing, branching, include: composition
- Prompt system: choices + evidence, required vs optional
- Embedded asset integrity: SHA256 verification
- Distribution: binary runs without installation on macOS + Linux
- Terminal resize handling

## Learnings

### 2026-04-28: Test scaffold for TUI components

**Test patterns used:**
1. **Channel bridge testing**: TUIPromptProvider implements input.PromptProvider by bridging gert's synchronous calls to bubbletea's async event loop via channels. Tests verify:
   - Request is sent on the channel
   - Method blocks until response arrives
   - Context cancellation works correctly
   - Each method (PromptChoice, PromptDecision, PromptForm) sends the right request type

2. **Bubbletea model testing**: TUIApp.Update() can be tested without running the full terminal:
   - Call Update() directly with tea.Msg types
   - Inspect the returned model state
   - No need for actual terminal I/O during tests
   - Events from gert engine are also tea.Msg types

3. **Embedded FS testing**: Verify go:embed integrity:
   - Directory structure is correct
   - Files are readable
   - YAML is parsable
   - Required schema fields are present

**Roy's implementation notes:**
- TUIPromptProvider uses separate Response and Err channels (not just one response channel)
- TUIApp constructor takes (handle, runbookName, promptReqs chan) — not just handle
- TUIApp is a pointer receiver (*TUIApp) not value (TUIApp)
- Step output is stored globally in TUIApp.output, not per-step
- Step status is tracked in steps[] slice with StepView structs

**Gert interface details:**
- input.PromptProvider has 3 methods: PromptChoice, PromptDecision, PromptForm
- All take context.Context as first param
- All return (*Response, error)
- Request types have Payload fields with type-specific data (Options, Routes, Fields)
- engine.Event has Kind string and Payload map[string]any
- Event kinds: "step/started", "step/completed", "step/failed", "step/skipped", "step/output", "run/failed", "run/completed"
- RunHandle.State() returns RunState which includes Plan *ExecutionPlan (since gert v2)
- Events() returns <-chan engine.Event

**Test skip guards:**
- IsImplemented() function allows gradual implementation
- Tests are written against intended API even if not fully implemented
- Compiles cleanly with Roy's partial implementation
