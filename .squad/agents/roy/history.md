# Roy — History

## Core Context
Project: gert-tui — standalone TUI diagnostic runner
Stack: Go, bubbletea, lipgloss, go:embed, YAML runbooks
User: Cristian
Design reference: /Volumes/Projects/gert/.squad/tmp/brainstorm-ken-tui.md

Key decisions (bootstrapped 2026-04-28):
- bubbletea for TUI event loop
- lipgloss for styling
- go:embed for runbooks + scripts
- YAML runbook format (same as gert v2)
- Interactive prompts (choices + free-text) are v0
- Branching via branch: key on prompt steps
- include: splices sub-runbook steps inline

## Learnings

### 2026-04-28 — Full Go Module Scaffold

**Files Created:**
- `go.mod` with replace directive to local gert: `/Volumes/Projects/gert`
- `internal/tui/app.go` — TUIApp bubbletea Model (3-panel: steps | output | status)
- `internal/tui/prompt.go` — TUIPromptProvider implementing `input.PromptProvider`
- `internal/tui/styles.go` — Catppuccin Mocha color palette + lipgloss styles
- `cmd/gert-tui/main.go` — entry point (scaffold only — full wiring blocked)
- `runbooks/example.yaml` — 3-step network health check runbook

**Gert v2 Interface Details:**
- `input.PromptProvider`: PromptChoice, PromptDecision, PromptForm (all take ctx, return typed responses)
- `engine.RunHandle`: Next(ctx) (*StepResult, error), State() RunState, Events() <-chan Event
- `engine.Event`: Kind (string), Payload (map[string]any) — key event kinds:
  - `step/started`, `step/completed`, `step/failed`, `step/skipped`, `step/output`
  - `run/started`, `run/completed`, `run/failed`, `run/cancelled`
- `RunState.Plan`: exposes `*engine.ExecutionPlan` with `Steps []ResolvedStep` for step list rendering

**Architecture:**
- TUIPromptProvider bridges gert's synchronous prompts to bubbletea's event loop via channels
- Prompt methods send `PromptRequest` to channel, block on response channel
- TUIApp receives channel events as bubbletea Msg types (eventMsg, promptMsg)
- Engine runs Next() loop in a goroutine; TUIApp owns main thread for bubbletea.Run()

**Spec Deviations:**
- **go:embed limitation**: Cannot embed from `../../runbooks` when `.go` file is in `internal/` or `cmd/`
  - Go's embed directive does not support relative paths going up beyond module boundary
  - Workaround options: move runbooks into cmd/gert-tui/runbooks/ OR build from root with `-o`
  - For now: scaffold compiles without actual embed, notes limitation in main.go
  
- **Gert internal package access**: Full engine wiring blocked
  - gert's Parser, Planner, Engine constructors are in `/internal/*` (not accessible from external modules)
  - Public `pkg/` packages only expose interfaces, not implementations
  - Cannot call `parser.New()`, `planner.New()`, `engine.New()` from gert-tui module
  - **Resolution required**: Either:
    1. Gert team exposes public constructors in `pkg/`
    2. Gert team adds `pkg/adapter` with `BuildEngineConfig()` helper
    3. gert-tui moves into gert repo as `cmd/gert-tui/` (can then import internal packages)
  
**What Works:**
- Clean Go build: `go build ./...` ✓
- All TUI components compile correctly
- TUIPromptProvider correctly implements `input.PromptProvider` interface
- TUIApp correctly implements `tea.Model` interface
- Catppuccin Mocha styles defined for all UI elements
- Example runbook follows gert v2 schema (apiVersion: v2, flow array, step types)

**Next Steps (Blocked):**
- Wire EngineConfig with TUIPromptProvider + all required fields (Executors, TraceWriter, Platform, Dispatcher)
- Start engine, get RunHandle, pass to TUIApp
- Run engine.Next() loop in goroutine
- Launch bubbletea program with TUIApp
- All blocked pending gert internal package access resolution

## 2026-04-29: Session Complete — Scaffolding Done, Blockers Identified

**Outcome:** Full Go module scaffolding complete. Clean build. Two blockers identified for team.

**Work completed (2026-04-29T01:00:25Z):**
- Module `github.com/ormasoftchile/gert-tui` initialized with replace directive to gert
- All TUI components implemented: TUIApp, TUIPromptProvider, Catppuccin Mocha styles
- Example runbook (3-step network diagnostic)
- Clean build verification: `go build ./...` ✓ | `go vet ./...` ✓
- Scaffolding logs written to `.squad/orchestration-log/`, `.squad/log/`

**Architecture validated:**
- Channel bridge pattern: synchronous gert engine ↔ async bubbletea via channels
- Goroutine ownership: Engine in goroutine, main thread blocks on tea.NewProgram().Run()
- Interface contracts learned: RunHandle.Next(), Events() channel, PromptProvider context cancellation

**Blockers identified:**
1. **go:embed pattern limitation** (DECIDED)
   - Cannot embed from `../../runbooks` when .go file in internal/cmd/
   - Decision: Move runbooks to `cmd/gert-tui/runbooks/`
   - Impact: Requires runbook relocation only

2. **Gert internal package access** (PENDING TEAM DECISION)
   - engine/parser/planner constructors in `/internal/` packages
   - External modules cannot import internal packages
   - Options:
     - **Option A:** Gert team exposes public constructors in `pkg/`
     - **Option B:** Move gert-tui into gert repo as `cmd/gert-tui/` (faster, couples releases)
   - Impact: main.go wiring stub cannot proceed. Decision required.

**If internal package blocker resolved:**
- Full engine wiring in main.go (~1 hour)
- Pris completes app_test.go event coverage (awaiting main.go unblock)
- Ready for integration testing against real gert runbooks

**Cross-agent dependencies:**
- Pris blocked: app_test.go full event coverage (awaiting Roy unblock)
- Deckard decided: go:embed fix (move runbooks) + flagged internal package blocker for team
- Rachael completed: UX decisions (Catppuccin Mocha, modal prompts, field validation)
