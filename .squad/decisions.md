# Decisions

## 2026-04-28: Project bootstrapped
- gert-tui is a standalone single-binary TUI diagnostic runner built on gert v2.
- Design reference: /Volumes/Projects/gert/.squad/tmp/brainstorm-ken-tui.md
- Packaging: go:embed for all assets (runbooks, scripts, optional kit YAML)
- TUI: bubbletea + lipgloss, 3-panel layout (step list 30% | output 70% | status bar)
- Interactive prompts: v0 scope — choices + free-text evidence, both supported
- Branching: user answer activates downstream steps; left panel updates dynamically
- Sub-runbook composition: include: clause in branch steps (NOT a launch menu)
- Entry point: one fixed runbook per binary; sub-runbooks composed via include:
- Multi-runbook: achieved via include: composition, not a chooser UI
- Tool model v0: system CLI + gert built-ins + embedded scripts; no MCP/extensions

## 2026-04-28: Correct architectural premise

**By:** Deckard  
**What:** gert-tui is a gert client, not a product. It implements gert's PromptProvider and RunHandle interfaces with bubbletea TUI. No new step types, no custom format. If anything is missing from gert, gert grows first.  
**Why:** User fundamental correction. Previous spec had wrong premise.  
**Impact:** Complete spec rewrite. gert-tui is now a pure interface layer to gert's engine + runbook format. Three interface gaps identified (step output streaming, ExecutionPlan access, run failure event) — all have v0 workarounds. If gaps block core TUI value, propose gert enhancements.  
**References:** `specs/gert-tui-v0.md` (rewritten), `.squad/agents/deckard/history.md` (updated)

## 2026-04-28: Engine Interface Contract

**By:** Deckard  
**What:** gert-tui implements input.PromptProvider for all interactive prompt modals. The TUI drives execution via RunHandle.Next() + Events() channel. RunOptions.Client = "tui".  
**Why:** User requirement — gert-tui must adhere to gert v2 interface contracts, not diverge.

## 2026-04-28: Use gert v2 runbook format natively

**By:** Deckard  
**What:** gert-tui uses gert v2 runbook YAML format unchanged. No custom schema, no compiler. gert v2 already has choice, decision, collector, branch, and include step types. Runbooks are portable between gert-tui and regular gert CLI.  
**Why:** gert v2 pkg/schema already covers all required step types. No duplication needed.  
**Impact:** §4 Runbook Format rewritten. §3.5 deviation note corrected.

## 2026-04-28: Tool Model — Three Categories

**By:** Deckard  
**Decision:** v0 tool model is three-category: (1) gert v2 built-in inline tools, (2) system CLI tools via PATH discovery with fallback chains, (3) embedded scripts extracted to `~/.cache/gert-tui/{sha256}/`.  
**Rationale:** Supports richer diagnostics (traceroute, dig, etc.) while maintaining distributable-binary model. Pre-flight check enforces fail-fast if system tools absent.  
**Impact:** Roy must implement `tools/syscli.go` (PATH discovery + fallback chains) and `tools/scripts.go` (extraction + sha256 verification).

## 2026-04-28: Go Module Structure

**By:** Deckard  
**Decision:** Module is `github.com/ormasoftchile/gert-tui`. Packages: `tui/`, `engine/`, `prompt/`, `tools/`, `kit/`, `bundler/`. Bundler lives under `cmd/bundler/` as separate binary entry point.  
**Rationale:** Clean separation of concerns. TUI layer owns bubbletea model/view/update. Engine owns runbook execution. Prompt system handles branching logic. Tools registry independently testable. Kit parser isolated.  
**Impact:** Roy follows this layout from start. No refactoring needed if we expand to multiple binaries later.

## 2026-04-28: CLI Flags and Exit Codes

**By:** Deckard  
**Decision:** Flags: `--runbook`, `--list`, `--dry-run`, `--kit`, `--no-kit`, `--version`. Exit codes: 0=SUCCESS, 1=FAILURE, 2=PRE-FLIGHT, 3=KIT ERROR, 4=RUNBOOK ERROR, 5=DEGRADED.  
**Rationale:** Exit codes enable CI integration. Callers can distinguish "tool not installed" (2) from "runbook logic failed" (1) from "some steps skipped" (5).  
**Impact:** All flag parsing in `main.go`. Exit code constants in shared package or main const block.

## 2026-04-28: Embedded Scripts Extraction

**By:** Deckard  
**Decision:** Embedded scripts extracted to `~/.cache/gert-tui/{sha256}/` on first use, chmod'd 0700, SHA256-verified before every invocation.  
**Rationale:** Scripts cannot exec from memory on POSIX. `~/.cache` is XDG location for generated files. Per-hash subdirectory allows multiple script versions to coexist. Hash verification on each invocation prevents tampered execution.  
**Impact:** Roy implements extraction in `tools/scripts.go`. Cache directory created if absent. Hash verification failure → exit code 1.

## 2026-04-28: include: Cycle Detection

**By:** Deckard  
**Decision:** Bundler detects `include:` cycles at build time (static graph traversal) and rejects the build. Runtime cycle detection deferred to v0.1.  
**Rationale:** Build-time detection prevents broken binary distribution. Runtime detection adds executor complexity.  
**Impact:** Roy's bundler implements DFS cycle detector on `include:` graph. Error message names cycle path.

## 2026-04-28: Run Outcome Model

**By:** Deckard  
**Decision:** Three run outcomes: SUCCESS (exit 0, all steps completed), DEGRADED (exit 5, ≥1 skipped steps), FAILURE (exit 1, aborted or critical step failed without skip).  
**Rationale:** Binary distinction between "all passed" and "some skipped" important for use case. CI job checking "is runner ready?" must fail if step skipped.  
**Impact:** `engine/state.go` tracks skip count. `tui/report.go` renders outcome prominently in final report.

## 2026-04-28: Domain Kit Handling

**By:** Deckard  
**Decision:** Domain kit YAML parsed from embedded FS directly into memory. Never written to disk. `--kit` reads external file; does not extract embedded kit.  
**Rationale:** Kits may contain org-specific config. Extracting to disk creates unnecessary artifacts and exposure vectors.  
**Impact:** `kit/parser.go` reads from `[]byte` (embedded) or `io.Reader` (--kit file). No file I/O for embedded path.

## 2026-04-28: Go Module Scaffolding Complete

**By:** Roy  
**Status:** Clean build: `go build ./...` ✓ | `go vet ./...` ✓  
**Deliverables:** go.mod/go.sum, TUIApp, TUIPromptProvider, lipgloss styles, cmd/gert-tui/main.go, example.yaml  
**Blockers:** (1) go:embed pattern — cannot traverse to parent directory; (2) gert internal package access — engine constructors in internal/ packages  
**References:** `.squad/orchestration-log/2026-04-29T01:00:25Z-roy.md`

## 2026-04-28: go:embed Runbooks Location Fix

**By:** Deckard + Roy  
**Decision:** Move runbooks from module-root `runbooks/` to `cmd/gert-tui/runbooks/` to work with go:embed pattern.  
**Rationale:** go:embed is relative to .go file and cannot traverse `../`. Placing runbooks under cmd/ makes embed pattern work natively.  
**Impact:** Runbooks remain embedded in single binary. Location change only.

## 2026-04-28: Gert Internal Package Blocker — Pending Team Decision

**By:** Deckard  
**Issue:** Gert's engine, parser, planner constructors are in internal/ packages. External modules cannot import.  
**Options:**  
- **Option A:** Gert team exposes public constructors or wire adapter in pkg/  
- **Option B:** Move gert-tui into gert repo as `cmd/gert-tui/` (faster path, tighter coupling)  
**Status:** Roy's main.go stub cannot wire engine until resolved. Awaiting team decision.  
**References:** `.squad/orchestration-log/2026-04-29T01:00:25Z-deckard.md`

## 2026-04-28: Test Strategy for gert-tui v0

**By:** Pris  
**What tested (v0):** TUIPromptProvider (5/5 coverage), Embedded assets (5/6), TUIApp event handling (1/5 — Roy blocker)  
**What deferred:** Full rendering output, keyboard input, RunHandle goroutines, gert integration, cross-compilation  
**Rationale:** Focus on critical integration points (prompt bridge, event handling). Visual regressions tested manually. Goroutine coordination deferred due to flake risk.  
**Test execution:** `go test ./...` | `go test -cover ./...`  
**References:** `.squad/orchestration-log/2026-04-29T01:00:25Z-pris.md`

## 2026-04-28: Catppuccin Mocha Color Palette

**By:** Rachael  
**Decision:** Catppuccin Mocha hex values for terminal palette (#1E1E2E base, #CDD6F4 text, #A6E3A1 green, #F38BA8 red, #F9E2AF yellow, #89B4FA blue, #89DCEB cyan, #CBA6F7 purple).  
**Rationale:** Well-known, accessible dark palette with sufficient contrast. Widely used in terminal tooling (k9s, bat, delta). Covers all semantic states without color conflicts.  
**Alternatives considered:** Dracula, Nord. Mocha chosen for community recognition and warm/cool balance.

## 2026-04-28: Modal Overlay for All Prompts

**By:** Rachael  
**Decision:** Prompt steps render centered modal overlay; they do not replace output panel inline.  
**Rationale:** Modal keeps layout stable — user sees step list and prior output behind dimmed overlay. Modal clearly signals "you must act" affordance. Prevents context loss.  
**Boundary:** Step list and output panel visible but `Faint(true)` dimmed.

## 2026-04-28: Required Evidence Field Validation

**By:** Rachael  
**Decision:** If `required: true` on evidence field and field empty, `Enter` produces no action. Hint changes to `⚠  Type your observation above`.  
**Rationale:** Provides clear feedback that field is required. Prevents accidental skip.  
**UX impact:** Disables submission until required field filled.

## 2026-04-28: main.go Engine Integration Complete

**By:** Roy  
**Status:** ✅ COMPLETE  
**What:** main.go fully wired to gert's `pkg/run` public API. Binary builds successfully (12MB arm64).  
**Implementation:** `run.Config{ RunbookFS, RunbookName, Client: "tui", PromptProvider }`. TUIPromptProvider bridges sync prompts → async bubbletea. Engine.Next() loop in background; TUI owns main thread.  
**Test Status:** cmd/gert-tui tests PASS; 4 internal/tui pre-existing failures (async test harness required).  
**Blockers Resolved:** go:embed (runbooks relocated to cmd/gert-tui/runbooks/), gert internal packages (Brian's pkg/run public API).  
**Commit:** 17a37f2 — "feat: wire main.go to pkg/run — complete engine integration"  
**Next:** Integration testing, async test harness (Pris), future enhancements (Variables, TraceWriter).

## 2026-04-29: Production Runbooks and Distribution Pipeline — v0 Ready

**By:** Roy  
**Status:** ✅ COMPLETE  
**What:** net-diag.yaml (network diagnostics), ssl-check.yaml (SSL validation), and cross-compile Makefile shipped. All runbooks embedded; 8.6–8.9MB binaries ready.  
**Schema Coverage:** All 5 required step types verified (cli, choice, collector, branch, include). No gert v2 schema gaps. Runbooks portable to standard gert CLI.  
**Makefile Targets:** `make build` (local), `make dist` (all 4 platforms: darwin/linux × arm64/amd64), `make test`, `make vet`.  
**Key Finding:** Zero workarounds needed. gert v2 natively supports full diagnostic workflow.  
**Commit:** 6d4f548 — "feat: net-diag.yaml, ssl-check.yaml, Makefile distribution pipeline"  
**Future Enhancements (NOT v0):** Dynamic DNS targets, platform-specific CLI variants, explicit timeout handling.

## 2026-04-29: Comprehensive Runbook Validation and Distribution Tests

**By:** Pris  
**Status:** ✅ COMPLETE (24/24 PASS, 0 FAIL)  
**What:** Added 14 new tests: embedded asset verification (3), runbook schema validation (6), distribution smoke tests (3), plus 2 pre-existing integration tests.  
**Test Results:** All tests green on first run. Roy's runbooks were production-ready.  
**Coverage:** net-diag.yaml + ssl-check.yaml asset loading, YAML parsing, schema field validation, include: composition, binary build, embed.FS readability, TUI integration.  
**Implementation:** Map-based YAML parsing to avoid internal package dependencies; test helpers (runbookDoc, hasStep, hasIncludeReference) for deep schema traversal; build test respects security constraints (no /tmp).  
**Files:** cmd/gert-tui/runbooks_test.go, runbook_schema_test.go, distribution_test.go (new).  
**Commit:** 305b0b8 — "test: add runbook schema validation and distribution smoke tests"  
**Ready for:** Real-world TUI testing and gert engine integration.

## 2026-04-29: TUI Snapshot Testing with teatest

**By:** Pris  
**Date:** 2026-04-29  
**Status:** Implemented  

### What

Added automated snapshot testing for TUI rendering using `github.com/charmbracelet/x/exp/teatest` and golden files. Six test cases cover initial render, step lifecycle, prompt modals, narrow terminal degradation, and run completion.

### Why

- **Automated visual regression testing**: Existing tests only verified internal state (step status, run status), not what users actually see rendered in the terminal
- **Headless verification**: Cristian requested automated TUI rendering tests without manual testing
- **Complements state tests**: State machine tests verify logic; snapshot tests verify presentation
- **Human-readable diffs**: Golden files are plain text ANSI renders, making failures easy to debug

### Implementation

**Files created:**
- `internal/tui/snapshot_test.go` (6 test cases)
- `internal/tui/testdata/*.golden` (6 golden files)

**Dependencies added:**
- `github.com/charmbracelet/x/exp/teatest` (official bubbletea testing library)

**Test helpers added:**
- `WrapPrompt(PromptRequest) promptMsg` in `testing.go`

**Golden file workflow:**
1. Generate: `go test ./internal/tui/... -run TestSnapshot -update`
2. Verify: `go test ./internal/tui/... -run TestSnapshot`
3. Regenerate when layout intentionally changes

### Test Coverage

1. **TestSnapshot_InitialRender**: 3-panel layout, all steps pending (·), status bar
2. **TestSnapshot_StepRunning**: Step icon changes to ▶ when running
3. **TestSnapshot_StepCompleted**: Step icon changes to ✓ when done
4. **TestSnapshot_PromptModal**: Centered modal overlay with choice options
5. **TestSnapshot_NarrowTerminal**: Graceful degradation message for 40×20 terminal
6. **TestSnapshot_RunComplete**: All steps ✓, status "COMPLETED"

### Impact

**Positive:**
- Catches layout bugs, icon rendering issues, color changes automatically
- Reduces manual TUI testing burden
- Provides baseline for future UI changes

**Limitations:**
- Golden files tied to terminal size (80×24 for normal tests)
- ANSI color codes in golden files may be verbose
- Layout changes require regenerating golden files

### Alternatives Considered

1. **Manual testing only**: Rejected — too time-consuming, error-prone
2. **State-only tests**: Existing approach — insufficient for rendering verification
3. **Screenshot-based tests**: Rejected — requires actual terminal, brittle across platforms
4. **teatest.TestModel()**: Available but overkill — direct `View()` calls simpler for current needs

### Next Steps

- Consider snapshot tests for keyboard navigation (cursor position, scroll offset)
- Add output panel scrolling tests (requires step/output event injection)
- Document golden file regeneration process in README or CONTRIBUTING

### References

- Test file: `internal/tui/snapshot_test.go`
- Golden files: `internal/tui/testdata/*.golden`
- teatest docs: https://github.com/charmbracelet/x/tree/main/exp/teatest
- Pris history: `.squad/agents/pris/history.md` (2026-04-29 entry)

## 2026-04-30: Filesystem-First Runbook Loading

**By:** Roy  
**Date:** 2026-04-30  
**Status:** Implemented

### Context

`gert-tui` only loaded runbooks from the embedded FS. Users had no way to run custom runbooks without modifying the binary. This was a usability gap for anyone wanting to author their own runbooks.

### Decision

Implement filesystem-first runbook resolution with a clear priority chain:

1. **Explicit path** (contains `/` or ends in `.yaml`) → direct filesystem load, no fallback
2. **Name-based lookup:**
   - Current directory: `{name}.yaml`
   - User config dir: `~/.config/gert-tui/runbooks/{name}.yaml`
   - Embedded FS: `runbooks/{name}.yaml`
   - Error if not found anywhere

### Rationale

- Explicit paths are unambiguous — no lookup needed, no surprises
- Current directory first matches `git`/`docker` idiom (run from project root)
- `~/.config/gert-tui/` follows XDG convention for user-installed runbooks
- Embedded FS as final fallback preserves the zero-config experience for bundled runbooks

### Implementation

`resolveRunbook(name string) (runbookPath string, embeddedFS fs.FS, embeddedName string, err error)` in `cmd/gert-tui/main.go`.

`run.Config.RunbookPath` is set for filesystem loads; `RunbookFS + RunbookName` for embedded loads (mutually exclusive as per `pkg/run/run.go`).

### Side Effects

- Default runbook changed from `example` to `net-diag` (the production runbook)
- `--runbook` flag usage string updated

### Commit

`b615506` — feat: filesystem-first runbook loading
