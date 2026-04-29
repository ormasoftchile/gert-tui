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
- `cmd/gert-tui` tests: PASS ✓
- `internal/tui` tests: 4 pre-existing failures (async test harness required — not main.go related)

**Architecture Verified:**
- ✅ TUIPromptProvider bridges gert's sync prompts to bubbletea async
- ✅ Engine interface contract satisfied: Next(ctx), State(), Events()
- ✅ Execution model: background engine + main TUI thread
- ✅ Event handling: step/started, step/completed, step/failed, run/failed, etc.

**Blockers Resolved:**
- ✅ go:embed blocker (runbooks relocated)
- ✅ Internal package access (Brian's pkg/run API)
- ✅ Main.go wiring (complete end-to-end integration)

**Commit:** `17a37f2` — "feat: wire main.go to pkg/run — complete engine integration"

**Ready For:**
- Integration testing against real runbooks
- End-to-end execution verification
- Event-driven rendering testing
- Binary distribution (12MB with all assets)

**Gaps Remaining (out of v0 scope):**
- Variables support (future Config enhancement)
- TraceWriter for telemetry (future enhancement)
- OnEvent callbacks (handle.Events() sufficient for v0)
- Async test harness for internal/tui (Pris domain)

**Session Summary:**
Integration complete. gert-tui is now a functioning, buildable binary with full engine integration. All three blockers (go:embed, gert internal packages, main.go wiring) have been resolved.

## 2026-04-29: Real Network Diagnostic Runbook + Distribution Pipeline

**Date:** 2026-04-29T04:38:00Z  
**Task:** Create production-ready network diagnostic runbook and cross-compile Makefile

**Runbooks Created:**

1. **net-diag.yaml** (Network Diagnostics) — 5.3KB, 11 steps
   - **Step types used:** `cli`, `choice`, `branch`, `include`, `collector`
   - **Flow:**
     1. DNS check (`nslookup github.com`)
     2. Internet reachability (`ping -c 3 8.8.8.8`)
     3. HTTPS connectivity (`curl -sI`)
     4. User choice: all passed / DNS failed / routing failed / TLS failed
     5. Branch to diagnostic path based on choice:
        - DNS fail → resolver config + alternate DNS test
        - Routing fail → traceroute + gateway config
        - TLS fail → include ssl-check.yaml + proxy check
        - All pass → port listening check
     6. Final certification collector (notes, approval, certifier name)
   
2. **ssl-check.yaml** (SSL Certificate Check) — 1.6KB, 3 steps
   - Sub-runbook demonstrating `include:` composition
   - OpenSSL connection test
   - Certificate validation choice
   - Certificate details collector (subject, issuer, expiry, errors)

**Gert v2 Schema Used:**
- `type: cli` with `run:` field for shell commands
- `type: choice` with `prompt:`, `variable:`, `options:` array (label/value/hint)
- `type: branch` with `branches:` array, each arm has `condition:` (expression), `label:`, `steps:`
- `type: include` with `include: { runbook: "ssl-check.yaml" }`
- `type: collector` with `prompt:`, `fields:` array
  - Field types: `text`, `boolean`
  - Field attributes: `required:`, `multiline:`, `hint:`
- **Branch conditions:** Use `vars.variable_name == 'value'` syntax for evaluation
- **All flow nodes:** Nested under `flow:` array at runbook root

**Cross-Compile Makefile:**
- Targets: `build`, `dist`, `clean`, `test`, `vet`
- Platforms: `darwin-arm64`, `darwin-amd64`, `linux-amd64`, `linux-arm64`
- LDFLAGS: `-X main.Version=$(VERSION) -s -w` (version injection + strip)
- VERSION: `git describe --tags --always --dirty` with "dev" fallback
- Output: `dist/gert-tui-{platform}` binaries
- Build verified: 8.6MB darwin-arm64, 8.9MB linux-amd64

**Build Verification:**
- YAML validation: `python3 -c "import yaml; yaml.safe_load(...)"` ✓
- `go build ./...` ✓
- `go vet ./...` ✓
- `make build` → 8.6MB binary ✓
- `make linux-amd64` → 8.9MB binary ✓

**Commit:** `6d4f548` — "feat: add real net-diag runbook and cross-compile distribution pipeline"

**Schema Learnings:**
- Choice options require both `label` (display) and `value` (stored in variable)
- Branch conditions are expressions, not just variable names
- Include references runbook filename directly (no path prefix for embedded)
- Collector fields support rich validation: `required`, `multiline`, `hint`, `type`
- CLI step `run:` accepts string commands (shell interpretation)

**Distribution Pipeline:**
- Single Makefile handles all cross-compilation
- `make dist` produces 4 binaries in parallel
- Version injection from git tags
- Binary stripping reduces size (~30% smaller)
- dist/.gitkeep tracks directory, binaries gitignored

### 2026-04-29 — Production Runbooks & Cross-Platform Distribution Complete

**Completion Status:** ✅ READY FOR INTEGRATION

**Runbook Implementation (Commit 6d4f548):**
- net-diag.yaml: Full network diagnostic workflow (DNS, routing, connectivity)
- ssl-check.yaml: SSL certificate validation runbook
- Both runbooks embedded in binary via go:embed; portable to gert CLI

**Cross-Compile Makefile Results:**
- darwin-arm64: 8.6MB
- darwin-amd64: 8.8MB
- linux-amd64: 8.9MB
- linux-arm64: 8.8MB
- All include embedded runbooks + TUI assets

**Schema Coverage Validated by Pris:**
- ✅ cli step type (shell command execution)
- ✅ choice step with dynamic branching
- ✅ collector step with evidence fields (text, boolean, required, multiline, hint)
- ✅ branch step with conditional expressions
- ✅ include: sub-runbook composition (static include, inline execution)

**Key Finding:** gert v2 schema is feature-complete. Zero workarounds needed for v0 diagnostics. Runbooks run identically in gert CLI and gert-tui.

**Cross-Agent Coordination:**
- Pris added 14 tests verifying runbook schema, asset embedding, and distribution integrity (24/24 PASS)
- Decisions merged; inbox cleared
- Orchestration logs documented; session log captured
- Ready for real-world TUI testing and gert engine integration

## 2026-04-30: Filesystem-First Runbook Loading

**Date:** 2026-04-30
**Task:** Fix runbook resolution so the binary works as a proper CLI tool (requested by Cristian)

**Problem:** main.go only loaded runbooks from embedded FS — no way to use custom runbooks without recompiling.

**Solution:** Added `resolveRunbook()` function with filesystem-first priority order:
1. Explicit path (contains `/` or ends in `.yaml`) → direct filesystem load, no fallback
2. Name-based search:
   a. `{name}.yaml` in current directory
   b. `~/.config/gert-tui/runbooks/{name}.yaml`
   c. Embedded FS (`runbooks/{name}.yaml`)
   d. Error: "runbook not found: {name}"

**Changes:**
- `cmd/gert-tui/main.go`: Added `resolveRunbook()`, wired into `run.Config` (RunbookPath vs RunbookFS+RunbookName)
- Default runbook changed from `example` to `net-diag`
- `--runbook` flag usage string updated to reflect new behavior

**Imports Added:** `io/fs`, `path/filepath`, `strings`

**Build & Test:** `go build ./cmd/gert-tui/` ✓ | `go test ./... -count=1` ✓ (2 packages)

**Commit:** `b615506` — "feat: filesystem-first runbook loading"

## 2026-04-30: Make resolveRunbook Testable (Signature Refactor)

**Date:** 2026-04-30
**Task:** Add `embedded fs.FS` parameter to `resolveRunbook` so tests can inject a fake FS (requested by Cristian).

**Change:** Signature updated from `resolveRunbook(name string)` to `resolveRunbook(name string, embedded fs.FS)`. Internal reference to global `runbookFS` replaced with `embedded`. Call site in `main()` updated to pass `runbookFS` explicitly.

**Zero logic change** — only parameter threading.

**Build:** `go build ./...` ✓
