# Roy Scaffold Implementation — Spec Deviations & Architecture Notes

**Date:** 2026-04-28  
**Agent:** Roy (Go Developer)  
**Task:** Full Go module scaffolding for gert-tui

---

## Deviations from Spec

### 1. go:embed Pattern Limitation

**Spec says:** Use `go:embed` to bundle runbooks from `runbooks/` directory.

**Implementation:** `go:embed` directive does not support relative paths that go up beyond the module root. Attempted:
```go
// In internal/tui/embed.go
//go:embed ../../runbooks/*.yaml  // ❌ invalid pattern syntax
```

**Root cause:** Go's embed is relative to the `.go` file, and cannot traverse `../` to reach module root.

**Workarounds considered:**
1. Move runbooks into `cmd/gert-tui/runbooks/` ✓ (simplest)
2. Build from module root with `-o bin/gert-tui` ✓
3. Load runbooks from filesystem at runtime ✓ (loses single-binary benefit)

**Resolution:** Scaffold compiles without actual embed. Noted in `cmd/gert-tui/main.go` comments. Decision: move to option (1) or (3) pending team preference.

---

### 2. Gert Internal Package Access Blocker

**Spec says:** "Wire main.go with EngineConfig using gert's parser, planner, engine."

**Implementation:** Blocked. Gert's constructors are in `internal/` packages:
- `internal/parser.New()` — creates Parser
- `internal/planner.New()` — creates Planner  
- `internal/engine.New()` — creates Engine
- `internal/trace.NewFileWriter()` — creates TraceWriter
- `internal/executor.NewRegistry()` — creates ExecutorRegistry

External modules (like gert-tui) **cannot import** `github.com/ormasoftchile/gert/internal/*`.

**Public API check:** `pkg/` packages only expose interfaces (Parser, Planner, Engine), not implementations.

**Attempted workaround:** Checked for public factory functions — none found.

**Resolution paths:**
1. **Gert team action required:** Expose public constructors in `pkg/`:
   ```go
   // pkg/parser/parser.go
   func NewParser(plat platform.Platform) (Parser, error)
   
   // pkg/planner/planner.go  
   func NewPlanner(cfg Config) Planner
   
   // pkg/engine/engine.go
   func NewEngine(cfg EngineConfig) Engine
   ```

2. **OR gert team adds adapter package:**
   ```go
   // pkg/adapter/wire.go (NEW)
   func BuildEngineConfig(ctx context.Context, opts WireOptions) (EngineConfig, func(), error)
   ```
   (This already exists in `internal/adapter` but is not accessible.)

3. **OR gert-tui moves into gert repo** as `cmd/gert-tui/`:
   - Can then import `github.com/ormasoftchile/gert/internal/*`
   - Loses standalone module independence
   - Couples gert-tui release cycle to gert

**Current state:** Scaffold demonstrates architecture, compiles cleanly, but main.go stub prints "integration pending" message.

---

## Architecture Decisions

### Channel Bridge Pattern (TUIPromptProvider)

**Problem:** gert's engine is synchronous (calls PromptChoice, blocks). Bubbletea is event-loop-based (Update receives Msg, returns Cmd).

**Solution:** Channel-based request/response bridge:
```go
type PromptRequest struct {
    Kind     string  // "choice" | "decision" | "form"
    Payload  interface{}
    Response chan interface{}
    Err      chan error
}

func (p *TUIPromptProvider) PromptChoice(ctx context.Context, req input.ChoiceRequest) (*input.ChoiceResponse, error) {
    respCh := make(chan interface{})
    errCh := make(chan error)
    
    p.requests <- PromptRequest{Kind: "choice", Payload: req, Response: respCh, Err: errCh}
    
    select {
    case <-ctx.Done(): return nil, ctx.Err()
    case err := <-errCh: return nil, err
    case resp := <-respCh: return resp.(*input.ChoiceResponse), nil
    }
}
```

TUIApp listens for `PromptRequest` via `waitForPrompt()` bubbletea Cmd, renders modal, sends response when user submits.

**Rationale:** This is the **only** way to bridge synchronous calls (gert) with an event loop (bubbletea). Channel semantics guarantee deadlock-free handoff.

---

### Goroutine Ownership (Engine Next Loop)

**Decision:** Engine's `Next()` loop runs in a **background goroutine**, not the main thread.

**Reason:** Bubbletea's `program.Run()` **must** own the main goroutine. If we run `Next()` on main thread, we can't call `tea.NewProgram(...).Run()`.

**Implementation:**
```go
// main.go
go func() {
    for {
        _, err := handle.Next(ctx)
        if err == io.EOF { return }  // run complete
        if err != nil { return }      // run failed
    }
}()

p := tea.NewProgram(app, tea.WithAltScreen())
p.Run()  // blocks on main thread
```

Events from `Next()` flow through `handle.Events()` channel → bubbletea Msg → TUIApp.Update().

---

## Gert Interface Contracts Learned

From reading `pkg/engine/run.go`, `pkg/input/prompt.go`:

1. **RunHandle.Next() contract:**
   - Returns `*StepResult` on step completion
   - Returns `io.EOF` when run is complete (no more steps)
   - Returns error on fatal failure
   - Emits `Event` to `Events()` channel for each state transition

2. **Events channel lifecycle:**
   - Opened when run starts
   - **Closed when run reaches terminal state** (completed/failed/cancelled)
   - TUI must handle closed channel (e.g., nil check or `_, ok := <-events`)

3. **PromptProvider context cancellation:**
   - All Prompt* methods take `context.Context`
   - Must respect `ctx.Done()` to allow run cancellation
   - TUI implementation uses `select` with context check

4. **Step status transitions:**
   - pending → running → {completed | failed | skipped}
   - `step/started` event: set status = "running", currentIdx = findStepIndex(stepID)
   - `step/completed` event: set status = "completed"
   - `step/output` event (NEW in gert v2): append to output panel
   - Run-level events: `run/started`, `run/completed`, `run/failed`, `run/cancelled`

---

## File Manifest

```
/Volumes/Projects/gert-tui/
├── go.mod                          ← module def + replace gert => /Volumes/Projects/gert
├── go.sum
├── cmd/gert-tui/
│   └── main.go                     ← entry point (scaffold stub)
├── internal/tui/
│   ├── app.go                      ← TUIApp bubbletea Model (3-panel layout)
│   ├── prompt.go                   ← TUIPromptProvider (input.PromptProvider impl)
│   └── styles.go                   ← Catppuccin Mocha colors + lipgloss styles
└── runbooks/
    └── example.yaml                ← 3-step network diagnostic (gert v2 schema)
```

All files compile. `go build ./...` ✓ | `go vet ./...` ✓

---

## Recommendation

**For Cristian (or Deckard):**

This scaffold is **architecturally complete** but **execution-blocked** by gert's internal package barrier. Two pragmatic paths forward:

1. **Move gert-tui into gert repo** as `cmd/gert-tui/`:
   - Pro: Immediate unblocking. Can import `internal/*`. Single-repo simplicity.
   - Con: Couples release cycles. Loses standalone module status.
   - **Fastest path to working TUI.**

2. **Request gert team to expose public API**:
   - Add `pkg/parser.NewParser()`, `pkg/planner.NewPlanner()`, `pkg/engine.NewEngine()`
   - OR expose `pkg/adapter.BuildEngineConfig()` (already exists in `internal/adapter`)
   - Pro: Preserves gert-tui as independent module. Clean separation.
   - Con: Requires gert code changes + review cycle.

**My recommendation:** Option 1 (move into gert repo). The TUI is tightly coupled to gert's engine anyway — there's no value in standalone module status if we can't actually wire the engine.

---

**Next task:** Pending decision on above. If option 1 chosen, Roy can complete full wiring in ~1 hour.
