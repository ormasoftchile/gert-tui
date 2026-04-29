# gert-tui v0 Engineering Specification

**Status:** AUTHORITATIVE  
**Authors:** Deckard (Lead), Rachael (UX)  
**Revised:** 2026-04-28 — Full rewrite. Previous spec discarded.

## §1 What gert-tui Is

gert-tui is a **TUI client for gert**. It is not a separate product. It does not define new runbook formats, new step types, or new engine behavior. It is a thin implementation layer that:

- Implements gert's `input.PromptProvider` interface with a bubbletea terminal UI
- Drives a gert engine run via `RunHandle.Next()` + `RunHandle.Events()`  
- Packages the result as a distributable single binary via `go:embed`

Everything gert-tui can do is a **strict subset** of what gert defines. If gert-tui needs something that gert's interfaces don't provide, the correct action is to **grow gert's interfaces**, not add to gert-tui.

## §2 Scope — v0

What IS in scope (concrete, bounded):
- Implement `input.PromptProvider` with bubbletea modals (choice, decision, form)
- 3-panel TUI layout: step list | output | status bar (Rachael owns the UX spec — see §9)
- Drive execution via `RunHandle.Next()` goroutine + `Events()` channel for rendering
- `go:embed` packaging: bundle runbook YAML files + optional kit YAML into the binary
- `RunOptions.Client = "tui"` for all runs
- Cross-compilation targets: macOS arm64, macOS amd64, Linux amd64, Linux arm64
- Pre-flight: fail fast if required system tools are missing (gert's existing validation)

What is explicitly OUT of scope for v0:
- No new step types (use gert's existing: choice, decision, collector, branch, include, cli, parallel, etc.)
- No custom runbook YAML format or parser
- No custom engine modifications
- No MCP or extension tools
- No server mode, no REST API
- No approval gates (gert has `ApprovalGate` — not wired in v0)
- No Windows builds

## §3 Architecture

### §3.1 Relationship to gert

```
┌─────────────────────────────────────────────┐
│                  gert-tui                    │
│                                             │
│  TUIApp (bubbletea)                         │
│    ├── TUIPromptProvider  ←── implements ──► input.PromptProvider
│    ├── Event loop         ←── reads ───────► RunHandle.Events()
│    └── Step list panel    ←── reads ───────► RunHandle.State() + ExecutionPlan
│                                             │
│  main.go                                    │
│    ├── Loads runbook via gert pkg/parser    │
│    ├── Builds ExecutionPlan via gert planner│
│    └── Wires EngineConfig                   │
│         ├── PromptProvider: TUIPromptProvider│
│         ├── OnEvent: TUIApp.HandleEvent     │
│         └── (all other fields: gert stdlib) │
└─────────────────────────────────────────────┘
         │ uses as library
         ▼
┌─────────────────────────────────────────────┐
│                   gert v2                    │
│  pkg/parser   pkg/planner   pkg/engine      │
│  pkg/input    pkg/schema    pkg/trace       │
│  pkg/tool     pkg/platform  pkg/governance  │
└─────────────────────────────────────────────┘
```

### §3.2 Module Structure

```
gert-tui/
  cmd/gert-tui/
    main.go              # entry point: wire EngineConfig, start TUIApp
  internal/
    tui/
      app.go             # bubbletea Model: 3-panel layout
      prompt.go          # TUIPromptProvider: implements input.PromptProvider
      panels/
        steps.go         # left panel: step list + state
        output.go        # right panel: step stdout/stderr
        statusbar.go     # bottom: run status + key hints
      styles/
        styles.go        # lipgloss style definitions (Catppuccin Mocha)
  runbooks/              # go:embed target — runbook YAML files
  kit/                   # go:embed target (optional) — kit YAML
  go.mod                 # requires github.com/ormasoftchile/gert
```

### §3.3 Interface Implementation — TUIPromptProvider

gert-tui implements `input.PromptProvider` (defined in `github.com/ormasoftchile/gert/pkg/input`):

```go
type TUIPromptProvider struct {
    app *TUIApp
}

func (p *TUIPromptProvider) PromptChoice(ctx context.Context, req input.ChoiceRequest) (*input.ChoiceResponse, error)
func (p *TUIPromptProvider) PromptDecision(ctx context.Context, req input.DecisionRequest) (*input.DecisionResponse, error)
func (p *TUIPromptProvider) PromptForm(ctx context.Context, req input.FormRequest) (*input.FormResponse, error)
```

**Blocking semantics:** Each method blocks the calling goroutine (which is the engine's step execution goroutine) until the user confirms in the TUI. The TUI sends the result over a Go channel.

**Choice modal:** Renders `req.Options` as a radio list. Respects `req.Multiple`, `req.Min`, `req.Max`. Returns `ChoiceResponse{Selected: []string{...}}`.

**Decision modal:** Renders `req.Routes` as a labeled list. Returns `DecisionResponse{Label: selectedRoute}`. The gert engine uses this to resolve the route's `Goto` or `Runbook`.

**Form modal:** Renders `req.Fields` as a multi-field form. Each field renders according to its `Type` (`text`, `select`, `boolean`, `number`, etc.). Required fields block submission until filled. Returns `FormResponse{Values: map[string]any}`.

### §3.4 Execution Loop

```go
func (app *TUIApp) Run(ctx context.Context, plan *engine.ExecutionPlan, opts engine.RunOptions) error {
    opts.Client = "tui"
    opts.OnEvent = app.handleEvent  // drives TUI rendering

    handle, err := app.engine.Start(ctx, plan, opts)
    // ...

    go func() {
        for {
            result, err := handle.Next(ctx)
            if errors.Is(err, io.EOF) {
                app.send(RunCompleteMsg{})
                return
            }
            // result and events handled via opts.OnEvent
        }
    }()

    return app.bubbletea.Run()
}
```

Events from `RunHandle.Events()` drive panel updates:
- `step/started` → mark step as active in step list panel
- `step/completed` → mark step as done; show ✓
- `step/failed` → mark step as failed; show ✗
- `step/skipped` → mark step as skipped; show —
- `run/completed` → show summary screen
- `run/cancelled` → show cancellation screen

### §3.5 Interface Gap Analysis

After reading gert's interfaces, the following gaps have been identified:

#### Gap 1: Step Output Streaming

**What's missing:** There is no `step/output` event kind in gert's trace events (`pkg/trace/event.go`). The TUI needs real-time stdout/stderr streaming to populate the Output panel.

**Current state:** gert emits `step/started`, `step/completed`, `step/failed`, `step/skipped`, but no output streaming events.

**What gert should add:** Add `EventKindStepOutput EventKind = "step/output"` to `pkg/trace/event.go`. The payload should include:
```go
{
  "step_id": string,
  "stream": "stdout" | "stderr",
  "line": string,
  "sequence": int64
}
```

Executors (especially the CLI executor) should emit `step/output` events for each line written to stdout/stderr during step execution.

**Impact if not added:** The TUI Output panel cannot show real-time step execution — it can only show the final result after `step/completed`. This is a significant UX degradation for long-running CLI steps.

**Workaround for v0:** The TUI can display a generic "Step running..." message in the Output panel during execution, then show the final `Output` map from `StepResult` after completion. This is acceptable for v0 but should be flagged as a known limitation.

#### Gap 2: Access to Execution Plan from RunHandle

**What's missing:** `RunHandle.State()` returns `RunState`, which contains `CurrentStep` and `CurrentStepIndex`, but the TUI also needs the **full list of steps** to populate the Step List panel.

**Current state:** The `ExecutionPlan` is available at `engine.Start()` time but is not exposed via `RunHandle`.

**What gert should add (option A):** Add `Plan() *ExecutionPlan` method to `RunHandle` interface.

**What gert should add (option B):** Add `Plan *ExecutionPlan` field to `RunState` struct.

**Impact if not added:** The TUI cannot render the Step List panel without separately storing the plan passed to `engine.Start()`.

**Workaround for v0:** The TUI stores a reference to the `ExecutionPlan` passed to `engine.Start()`. This is the plan that the run is executing, so it's safe to reference. No gert change required for v0, but option B (adding Plan to RunState) is the cleaner long-term solution.

#### Gap 3: Run Failure Event

**What's missing:** There is no `EventKindRunFailed EventKind = "run/failed"` in gert's event kinds. The TUI needs to distinguish between normal completion, cancellation, and failure.

**Current state:** gert has `run/started`, `run/completed`, `run/cancelled`, but not `run/failed`.

**What gert should add:** Add `EventKindRunFailed EventKind = "run/failed"` to `pkg/trace/event.go`. Emit this when `RunHandle.Next()` returns a non-EOF error that causes the run to enter `RunStatusFailed`.

**Impact if not added:** The TUI cannot distinguish between "run completed with some skipped steps" and "run failed". The Status Bar cannot show the ERROR state correctly.

**Workaround for v0:** The TUI checks `RunHandle.State().Status` after `Next()` returns an error. If `Status == RunStatusFailed`, the TUI treats it as a failure. This works but is less event-driven than the rest of the TUI.

### §3.6 go:embed Packaging

The distribution model is orthogonal to the architecture — it's purely about bundling:

```go
//go:embed runbooks/*.yaml
var runbookFS embed.FS

//go:embed kit/kit.yaml
var kitFS embed.FS
```

The binary loads runbooks from the embedded FS at startup. Users can override with `--runbook-dir` (filesystem path) for development.

## §4 CLI Interface

```
gert-tui [flags] [runbook-id]

Flags:
  --list              List embedded runbooks and exit
  --dry-run           Walk all steps without executing (uses gert's RunModeDryRun)
  --kit path          Override embedded kit with filesystem path
  --no-kit            Disable kit even if embedded
  --runbook-dir path  Override embedded runbooks with filesystem directory (dev mode)
  -h, --help          Show help
```

`RunMode` values come from gert: `RunModeReal`, `RunModeDryRun`, `RunModeReplay` — gert-tui does not define its own modes.

## §5 Distribution

- Cross-compile targets: `darwin/arm64`, `darwin/amd64`, `linux/amd64`, `linux/arm64`
- Binary size: ~20–30MB (gert engine + bubbletea + embedded runbooks)
- Ship via internal artifact server, GitHub Releases, direct copy
- No installer required

## §6 Runbook Suitability

gert-tui runs ANY gert v2 runbook. The question is which runbooks make good TUI use cases:

✅ Good fits:
- Multi-step network diagnostics with choice prompts
- Machine health certification (sequential checks, evidence collection)
- Pre-deploy checklists with approval gates (v0.1)
- Incident triage runbooks with branching paths

❌ Poor fits:
- Runbooks requiring web OAuth mid-execution
- Long-running daemons or watch loops
- Runbooks requiring human approval from a remote approver (no network in v0)

## §7 v0 Scope Table

| Feature | In v0? | Notes |
|---------|--------|-------|
| PromptProvider (choice/decision/form) | ✅ | Core TUI value |
| 3-panel TUI layout | ✅ | Rachael's spec (§9) |
| RunHandle.Next() driving loop | ✅ | Engine integration |
| Events() channel rendering | ✅ | Step status updates |
| go:embed runbook packaging | ✅ | Distribution model |
| gert v2 runbook format | ✅ | Unchanged — no custom format |
| dry-run mode | ✅ | Via gert RunModeDryRun |
| Kit YAML support | ✅ | Via gert's existing kit handling |
| Real-time step output streaming | ⚠️ | Limited (see §3.5 Gap 1) |
| ApprovalGate | ❌ | v0.1 |
| MCP/extension tools | ❌ | v0.1+ |
| Replay mode | ❌ | v0.1 |
| Windows builds | ❌ | On demand |
| Watch/daemon mode | ❌ | Not a TUI use case |

## §8 Open Questions

**Q1:** Should gert-tui bundle a default set of runbooks, or should the binary be empty and load runbooks from a well-known path (e.g., `~/.gert/runbooks/`)?

**Decision deferred to:** User (Cristian) + Deckard after v0 prototype. For v0, embed a small set of example runbooks for demonstration.

**Q2:** What is the exact mechanism for "branch step injection" in the Step List panel? Does the engine emit events that indicate "branch activated, here are the steps", or does the TUI infer this from the ExecutionPlan?

**Decision:** The TUI infers branch activation from `input/received` event (user selected a route via PromptDecision). The TUI then looks up the route's steps from the ExecutionPlan and renders them in the Step List panel. No new gert event needed — this is pure TUI rendering logic.

**Q3:** How does the TUI handle `include` steps that dynamically load sub-runbooks?

**Decision:** `include` steps are resolved by the gert planner at plan-time. The `ExecutionPlan.Steps` list already contains the flattened, resolved steps from all included runbooks. The TUI renders them with `Depth` field to determine indentation level. The TUI header shows the runbook path via the `Origin` field on `ResolvedStep`. No TUI-specific logic needed — gert already handles this.

## §9 UX & Layout

**Author**: Rachael (TUI/UX Designer)  
**Date**: 2026-04-28  
**Status**: AUTHORITATIVE — implementation-ready spec  
**Implements**: Ken's TUI Architecture Brainstorm (§2–§4)  
**Consumed by**: Roy (Go/TUI implementation)

---

### §9.1 Layout Model

#### Overview

The gert-tui interface is a three-panel terminal layout:

| Panel | Position | Default Width |
|---|---|---|
| **Step List** | Left column | 30% of terminal width |
| **Output** | Right column | 70% of terminal width |
| **Status Bar** | Bottom, full width | 2 rows |

The Step List and Output panels occupy all rows above the Status Bar. The Status Bar is always pinned to the bottom two lines of the terminal.

#### Minimum Terminal Size

**Minimum**: 80 columns × 24 rows.

Below this threshold: clear the screen and display a single centered warning message, then pause (do not proceed with execution):

```
Terminal too small (72×20).
Resize to at least 80×24 to continue.
```

The TUI polls `terminal.GetSize()` on `WindowSizeMsg` events and re-evaluates the warning each time.

#### Reference Layout — 120 cols × 40 rows

```
┌──────────────────────────────────┬─────────────────────────────────────────────────────────────────────────────────────┐
│ Runbook: net-diag                │ Step 3/7: check-dns · run                                                           │
├──────────────────────────────────┼─────────────────────────────────────────────────────────────────────────────────────┤
│                                  │                                                                                     │
│  ✓  1. verify-connectivity       │  $ nslookup google.com 8.8.8.8                                                      │
│  ✓  2. check-routing-table       │  Server:    8.8.8.8                                                                 │
│  ▶  3. check-dns                 │  Address:   8.8.8.8#53                                                              │
│  ·  4. test-https-endpoints      │                                                                                     │
│  ·  5. validate-proxy-config     │  Non-authoritative answer:                                                          │
│  ·  6. check-firewall-rules      │  Name:     google.com                                                               │
│  ·  7. generate-report           │  Address:  142.250.80.46                                                            │
│                                  │                                                                                     │
│                                  │  ✓  DNS resolution successful                                                       │
│                                  │                                                                                     │
│                                  │                                                                                     │
│                                  │                                                                                     │
│                                  │                                                                                     │
│                                  │                                                                                     │
│                                  │                                                                                     │
│                                  │                                                                                     │
│                                  │                                                                                     │
│                                  │                                                                                     │
│                                  │                                                                                     │
│                                  │                                                                                     │
│                                  │                                                                                     │
│                                  │                                                                                     │
│                                  │                                                                                     │
│                                  │                                                                                     │
│                                  │                                                                                     │
│                                  │                                                                                     │
│                                  │                                                                                     │
│                                  │                                                                                     │
│                                  │                                                                                     │
│                                  │                                                                                     │
│                                  │                                                                                     │
│                                  │                                                                                     │
│                                  │                                                                                     │
│                                  │                                                                                     │
│                                  │                                                                                     │
├──────────────────────────────────┴─────────────────────────────────────────────────────────────────────────────────────┤
│  RUNNING  │  Step 3 of 7  │  Elapsed: 14s                                                                              │
│  q: quit  │  ↑↓: scroll   │  r: retry  │  s: skip  │  a: abort  │  ?: help                                            │
└────────────────────────────────────────────────────────────────────────────────────────────────────────────────────────┘
```

**Column boundary**: `floor(termWidth * 0.30)`. Rounded down to nearest integer. At 120 cols, the Step List is 36 cols wide; the Output panel is 84 cols wide.

**Row budget**: `termHeight - 2` rows for the two content panels. Status Bar always consumes the last 2 rows.

#### Width Calculation Reference

| Terminal width | Step List width | Output width |
|---|---|---|
| 120 cols | 36 cols | 84 cols |
| 100 cols | 30 cols | 70 cols |
| 80 cols | 24 cols | 56 cols |
| 80–100 (narrow mode) | 25% → 20 cols | 75% → 60 cols |

---

### §9.2 Step List Panel (Left)

#### Header

- **Default**: `Steps`
- **When running entry runbook**: `Runbook: {runbook-name}` where `{runbook-name}` is the `name:` field of the entry runbook YAML (e.g., `Runbook: net-diag`).
- **When inside an `include:` sub-runbook**: Show the full path with `›` separator:
  ```
  Runbook: net-diag › ssl-fail › cert-check
  ```
  Maximum display depth: 3 levels. If deeper, truncate left with `…`:
  ```
  Runbook: … › chain-validator › leaf-check
  ```

#### Step States

Each step is rendered as a single line: `{icon}  {number}. {title}` (2 spaces after icon for alignment).

| State | Icon | Style |
|---|---|---|
| Pending | `·` (middle dot) | Dimmed foreground (#6C7086) |
| Active | `▶` (filled triangle) | Bold, bright white (#CDD6F4), left cursor marker |
| Completed | `✓` | Green (#A6E3A1) |
| Failed | `✗` | Red (#F38BA8) |
| Skipped | `—` (em dash) | Dim blue (#89B4FA), italic |
| Awaiting input | `?` | Cyan (#89DCEB), bold |

Step titles are truncated with `…` if they exceed `panelWidth - 6` characters (icon + number + spacing).

#### Branch Step Injection

When a user confirms a prompt choice, the branch's steps are injected **immediately below** the prompt step in the left panel. Injected steps are displayed with one additional level of indentation (2 spaces per level).

A branch label line appears above the injected steps:

```
  ↳ ssl_fail path
```

Full example after branch activates on step 2:

```
  ✓  1. verify-connectivity
  ✓  2. diagnose-failure
     ↳ ssl_fail path
       ▶  2a. check-cert-expiry
       ·  2b. record-expiry
  ·   3. generate-report
```

Sub-numbering convention: `{parent-number}{letter}` for depth 1 (`2a`, `2b`), `{parent-number}{letter}-{roman}` for depth 2 (`2a-i`, `2a-ii`), `{parent-number}{letter}-{roman}-{greek}` for depth 3 (`2a-i-α`). In practice, runbooks should not exceed depth 2.

#### Completed Branch Steps

After a branch completes, its steps remain visible in the step list with their final state icons (✓, ✗, —) rendered in dimmed style to indicate they are part of a completed sub-path. The cursor moves to the next top-level step.

#### Scrolling

If the total rendered step list exceeds the panel height, the panel scrolls. The active step is always kept visible (auto-scroll follows the active cursor). User can manually scroll with `↑`/`↓` or `j`/`k`. A faint scroll indicator `↓ more` appears at the bottom of the panel when content is clipped below.

---

### §9.3 Output Panel (Right)

#### Header

```
Step {id} · {action-type}
```

Examples:
- `Step check-dns · run`
- `Step verify-portal · prompt`
- `Step record-expiry · prompt`

#### Execution Steps

- Streams stdout and stderr of the running step in real time as lines arrive.
- **Auto-scroll**: Panel auto-scrolls to the latest line while new output is arriving. Auto-scroll is suspended when the user manually scrolls up (scroll-lock mode).
- **Scroll-lock indicator**: When scroll-lock is active, a faint `[scroll-locked · End to resume]` indicator appears at the top-right of the panel border.
- Scroll resumes auto-mode when user presses `End` or `G` (vim-style).
- Manual scroll: `↑`/`↓`, `j`/`k`, `PgUp`/`PgDn`, `Home`/`End`.
- Content is per-step: clears when a new step begins.

#### Prompt Steps

When the active step is a prompt step, the output panel shows the **last tool output** produced before the prompt (if the step was preceded by a `run` step in the same logical group). If there is no prior output, the panel is blank. The modal prompt overlay appears on top (see §9.5).

#### Browser-Confirm Steps

When a step uses `open_url:`, the output panel shows:

```
Opening https://status.corp.example.com in your browser…
```

This line appears immediately when the `open`/`xdg-open` call is made. After it completes, the prompt modal appears automatically (no pause required by the user before the modal opens).

---

### §9.4 Status Bar (Bottom, 2 Lines)

#### Line 1 — State & Progress

```
  {STATE}  │  Step N of M  │  Elapsed: Xs
```

`{STATE}` values and colors:

| Value | Color | Condition |
|---|---|---|
| `RUNNING` | Blue (#89B4FA) | A `run` step is executing |
| `WAITING` | Yellow (#F9E2AF) | A `prompt` step is awaiting user input |
| `DONE` | Green (#A6E3A1) | All steps completed successfully |
| `ERROR` | Red (#F38BA8) | A step has failed and execution is paused |

The state token is rendered with a bold background block style (inverted colors — background is the state color, foreground is the base background #1E1E2E).

#### Line 2 — Key Hints

```
  q: quit  │  ↑↓: scroll  │  enter: confirm  │  r: retry  │  s: skip  │  a: abort  │  ?: help
```

Key hints are context-sensitive. Only show hints relevant to the current state:

| State | Visible hints |
|---|---|
| RUNNING | `q: quit │ ↑↓: scroll` |
| WAITING | `q: quit │ ↑↓: navigate │ tab: switch focus │ enter: confirm` |
| ERROR | `q: quit │ r: retry │ s: skip │ a: abort` |
| DONE | `q: quit` |

Hint text color: dim white (#6C7086). Separator `│` is dim (#45475A).

---

### §9.5 Prompt UX

#### Modal Overlay

When a step has a `prompt:` action, execution pauses and a modal overlay appears centered on the screen. The output panel and step list remain visible but are visually dimmed (overlay effect — 40% brightness).

**Modal dimensions**:
- Width: `floor(termWidth * 0.60)`, minimum 60 cols, maximum 90 cols.
- Height: dynamic based on content, minimum 8 rows.
- Position: horizontally centered, vertically centered (or upper-third if terminal is tall).

#### Modal Border & Chrome

```
╭──────────────────────────────────────────────────────────╮
│                                                          │
│  ? What symptom are you observing?                       │
│                                                          │
│    ● SSL certificate error in browser                    │
│    ○ Site is completely unreachable                      │
│    ○ Site loads but is very slow                         │
│                                                          │
│  ──────────────────────────────────────────────────────  │
│                                                          │
│  Press Enter to confirm                                  │
│                                                          │
╰──────────────────────────────────────────────────────────╯
```

The modal uses a rounded border (`╭ ╮ ╰ ╯` with `─` and `│`). Background: #1E1E2E (base). Border color: #CBA6F7 (mauve/purple — focused accent).

#### A. Choice-Only Prompt

```
╭──────────────────────────────────────────────────────────╮
│                                                          │
│  ? What symptom are you observing?                       │
│                                                          │
│    ● SSL certificate error in browser                    │
│    ○ Site is completely unreachable                      │
│    ○ Site loads but is very slow                         │
│                                                          │
│  Press Enter to confirm                                  │
│                                                          │
╰──────────────────────────────────────────────────────────╯
```

Navigation: `↑`/`↓` moves selection. `Enter` confirms.

#### B. Evidence-Only Prompt

```
╭──────────────────────────────────────────────────────────╮
│                                                          │
│  ? Open the site in your browser.                        │
│    What is the SSL certificate expiry date?              │
│                                                          │
│  Certificate expiry date (e.g. 2026-09-15):             │
│  ▌ 2026-07-01_____________________________              │
│                                                          │
│  Press Enter to submit                                   │
│                                                          │
╰──────────────────────────────────────────────────────────╯
```

Text cursor `▌` appears at the input position. If `required: true` and field is empty, the hint changes to:

```
  ⚠  Type your observation above
```

…and `Enter` is disabled (keypress produces no action). Once the field is non-empty, `Enter` re-enables and the hint reverts to `Press Enter to submit`.

#### C. Combined Prompt (Choice + Evidence)

```
╭──────────────────────────────────────────────────────────╮
│                                                          │
│  ? What does the SSL certificate show?                   │
│                                                          │
│  ┌ Choices ────────────────────────────────────────── ┐  │
│  │  ● Certificate is expired                          │  │
│  │  ○ Certificate is for wrong domain                 │  │
│  │  ○ Self-signed / untrusted CA                      │  │
│  └─────────────────────────────────────────────────── ┘  │
│                                                          │
│  ┌ Certificate expiry date if visible (optional) ──── ┐  │
│  │  ▌ _________________________________               │  │
│  └─────────────────────────────────────────────────── ┘  │
│                                                          │
│  [Tab] Switch focus   Press Enter to confirm             │
│                                                          │
╰──────────────────────────────────────────────────────────╯
```

**Focus model**:
- Initial focus: Choices list.
- `Tab` moves focus between Choices and Evidence field.
- Focused section is highlighted with a brighter border (#CBA6F7 purple). Unfocused section has a dim border (#45475A).
- `↑`/`↓` navigates choices when Choices has focus; types text when Evidence has focus.
- `Enter` submits. Requires: a choice is selected (always required); evidence is non-empty if `required: true`.

#### Data Captured

Both the choice selection and the evidence text are captured:

```json
{
  "step": "cert-check",
  "type": "prompt",
  "answer": {
    "choice_id": "expired",
    "choice_label": "Certificate is expired",
    "evidence": "2026-07-01"
  },
  "timestamp": "2026-05-01T10:23:44Z"
}
```

Both values are passed to the engine for branch resolution and included in the final run report.

---

### §9.6 Branching Visual Model

#### Sequence of Events

1. User presses `Enter` to confirm a prompt choice.
2. The modal closes immediately.
3. The prompt step's icon in the left panel changes to `✓` (completed, with the chosen label briefly shown as a subtitle line for 1 second).
4. The branch label `  ↳ {choice_id} path` is injected below the prompt step.
5. Branch steps are injected one by one, each appearing with a 50ms fade-in (opacity: 0 → 1 in a single tick at 50ms intervals). The step list scrolls to keep new steps visible.
6. The active cursor `▶` moves to the first branch step.
7. Branch steps execute in sequence.
8. After the final branch step completes, the cursor returns to the next top-level step (or the runbook ends if the branch was terminal).
9. Completed branch steps remain in the left panel, rendered in a dimmed style.

#### Animation Detail

Steps appear at 50ms intervals. At each interval, one new step is revealed (rendered at full opacity from the first paint — there is no alpha blending in terminal rendering; the "fade-in" is achieved by the step not being present and then appearing). The interval is implemented via a `time.Sleep(50 * time.Millisecond)` between successive model updates dispatched to bubbletea.

---

### §9.7 Browser-Confirm Pattern

#### Flow

1. Step has `open_url: "https://..."` and a `choices:` list.
2. When the step activates:
   - The output panel immediately displays: `Opening https://… in your browser`
   - The binary calls `open` (macOS) or `xdg-open` (Linux) with the URL.
3. As soon as the `open`/`xdg-open` call returns (it returns immediately after handing off to the OS), the prompt modal appears.
4. The user views the page in their browser and reports back using the choices (and optional evidence field).

#### Output Panel Message

```
Opening https://status.corp.example.com in your browser…
```

Color: dim cyan (#89DCEB). The trailing `…` is literal (not animated).

#### Prompt Message Requirements

The prompt `question:` text for browser-confirm steps should reference what the user is looking for. Example:

```yaml
question: "Check the page that just opened. Does the portal show 'All Systems Operational'?"
```

The spec does not enforce this in the engine — it is a runbook authoring guideline. Roy should ensure the prompt is displayed verbatim from the YAML; Deckard should document this guideline in the runbook authoring reference.

---

### §9.8 Narrow Terminal Degradation

#### Below 80×24 — Hard Floor

Clear the screen and show a centered warning. Halt all execution. Poll `WindowSizeMsg` and remove the warning when the terminal is resized above the floor.

```
┌─────────────────────────────────────┐
│                                     │
│  Terminal too small (72×20).        │
│  Resize to at least 80×24.          │
│                                     │
└─────────────────────────────────────┘
```

#### 80–100 cols — Narrow Mode

Step List collapses to 25% of terminal width; Output expands to 75%.

Step titles in the step list are truncated more aggressively: `panelWidth - 5` characters.

Panel headers use abbreviated forms:
- `Steps` instead of `Runbook: net-diag › ssl-fail › cert-check` (path is truncated to last segment only: `… › cert-check`).

#### < 80 cols — Status Bar Collapse

Status Bar collapses from 2 lines to 1 line. Line 1 content takes priority:

```
RUNNING │ 3/7 │ 14s │ q ↑↓ enter ?
```

Key hints are abbreviated to single characters/symbols.

#### Prompts in Narrow Mode

Prompt modals always appear regardless of terminal size. In narrow mode:
- Modal width: `max(termWidth - 4, 40)` columns (minimum 40 cols).
- Choices are word-wrapped within modal width.
- Evidence field width adapts to modal width.
- The modal is always visible and functional.

---

### §9.9 lipgloss Style Spec

The following pseudocode is written in Go-style lipgloss API calls, suitable for direct implementation by Roy. Color values use the Catppuccin Mocha palette plus ANSI fallbacks.

```go
// ─── Base Colors ───────────────────────────────────────────────────────────────
const (
    ColorBase       = "#1E1E2E"  // panel backgrounds
    ColorSurface    = "#313244"  // modal overlay background
    ColorOverlay    = "#45475A"  // dim separators, unfocused borders
    ColorMuted      = "#6C7086"  // dim text (pending steps, hints)
    ColorText       = "#CDD6F4"  // primary text
    ColorSubtext    = "#BAC2DE"  // secondary text

    ColorGreen      = "#A6E3A1"  // completed ✓
    ColorRed        = "#F38BA8"  // failed ✗
    ColorYellow     = "#F9E2AF"  // WAITING state, running spinner
    ColorBlue       = "#89B4FA"  // RUNNING state, skipped steps
    ColorCyan       = "#89DCEB"  // awaiting input ?, browser-confirm message
    ColorPurple     = "#CBA6F7"  // focused border accent
    ColorPink       = "#F5C2E7"  // unused in v0, reserved
)

// ─── Step States ──────────────────────────────────────────────────────────────
StyleStepPending = lipgloss.NewStyle().
    Foreground(lipgloss.Color(ColorMuted))

StyleStepActive = lipgloss.NewStyle().
    Foreground(lipgloss.Color(ColorText)).
    Bold(true)

StyleStepComplete = lipgloss.NewStyle().
    Foreground(lipgloss.Color(ColorGreen))

StyleStepFailed = lipgloss.NewStyle().
    Foreground(lipgloss.Color(ColorRed)).
    Bold(true)

StyleStepSkipped = lipgloss.NewStyle().
    Foreground(lipgloss.Color(ColorBlue)).
    Italic(true)

StyleStepAwaiting = lipgloss.NewStyle().
    Foreground(lipgloss.Color(ColorCyan)).
    Bold(true)

StyleStepCompletedBranch = lipgloss.NewStyle().  // branch steps after branch ends
    Foreground(lipgloss.Color(ColorMuted)).
    Faint(true)

// ─── Panel Borders ─────────────────────────────────────────────────────────────
StylePanelNormal = lipgloss.NewStyle().
    Border(lipgloss.NormalBorder()).
    BorderForeground(lipgloss.Color(ColorOverlay)).
    Background(lipgloss.Color(ColorBase))

StylePanelFocused = lipgloss.NewStyle().
    Border(lipgloss.NormalBorder()).
    BorderForeground(lipgloss.Color(ColorPurple)).
    Background(lipgloss.Color(ColorBase))

// ─── Panel Headers ─────────────────────────────────────────────────────────────
StylePanelHeader = lipgloss.NewStyle().
    Foreground(lipgloss.Color(ColorText)).
    Bold(true).
    PaddingLeft(1)

// ─── Modal ─────────────────────────────────────────────────────────────────────
StyleModal = lipgloss.NewStyle().
    Border(lipgloss.RoundedBorder()).
    BorderForeground(lipgloss.Color(ColorPurple)).
    Background(lipgloss.Color(ColorBase)).
    PaddingTop(1).
    PaddingBottom(1).
    PaddingLeft(2).
    PaddingRight(2)

StyleModalDimBackground = lipgloss.NewStyle().  // applied to content behind modal
    Foreground(lipgloss.Color(ColorMuted)).
    Faint(true)

StyleModalQuestion = lipgloss.NewStyle().
    Foreground(lipgloss.Color(ColorText)).
    Bold(true).
    PaddingBottom(1)

// ─── Choice List ───────────────────────────────────────────────────────────────
StyleChoiceNormal = lipgloss.NewStyle().
    Foreground(lipgloss.Color(ColorSubtext))

StyleChoiceSelected = lipgloss.NewStyle().
    Foreground(lipgloss.Color(ColorText)).
    Bold(true)

// Radio icons: selected = "●", unselected = "○"
ChoiceIconSelected   = "●"
ChoiceIconUnselected = "○"

StyleChoiceContainer = lipgloss.NewStyle().
    Border(lipgloss.NormalBorder()).
    BorderForeground(lipgloss.Color(ColorOverlay)).  // unfocused
    PaddingLeft(1).
    PaddingRight(1)

StyleChoiceContainerFocused = lipgloss.NewStyle().
    Border(lipgloss.NormalBorder()).
    BorderForeground(lipgloss.Color(ColorPurple)).   // focused
    PaddingLeft(1).
    PaddingRight(1)

// ─── Evidence Field ────────────────────────────────────────────────────────────
StyleEvidenceContainer = lipgloss.NewStyle().
    Border(lipgloss.NormalBorder()).
    BorderForeground(lipgloss.Color(ColorOverlay)).  // unfocused
    PaddingLeft(1).
    PaddingRight(1)

StyleEvidenceContainerFocused = lipgloss.NewStyle().
    Border(lipgloss.NormalBorder()).
    BorderForeground(lipgloss.Color(ColorPurple)).   // focused
    PaddingLeft(1).
    PaddingRight(1)

StyleEvidenceText = lipgloss.NewStyle().
    Foreground(lipgloss.Color(ColorText))

StyleEvidencePlaceholder = lipgloss.NewStyle().
    Foreground(lipgloss.Color(ColorMuted)).
    Italic(true)

StyleEvidenceCursor = lipgloss.NewStyle().
    Foreground(lipgloss.Color(ColorPurple)).
    Bold(true)

// ─── Status Bar ────────────────────────────────────────────────────────────────
StyleStatusBar = lipgloss.NewStyle().
    Background(lipgloss.Color(ColorSurface)).
    Foreground(lipgloss.Color(ColorSubtext)).
    PaddingLeft(2).
    PaddingRight(2)

StyleStatusRunning = lipgloss.NewStyle().
    Background(lipgloss.Color(ColorBlue)).
    Foreground(lipgloss.Color(ColorBase)).
    Bold(true).
    PaddingLeft(1).
    PaddingRight(1)

StyleStatusWaiting = lipgloss.NewStyle().
    Background(lipgloss.Color(ColorYellow)).
    Foreground(lipgloss.Color(ColorBase)).
    Bold(true).
    PaddingLeft(1).
    PaddingRight(1)

StyleStatusDone = lipgloss.NewStyle().
    Background(lipgloss.Color(ColorGreen)).
    Foreground(lipgloss.Color(ColorBase)).
    Bold(true).
    PaddingLeft(1).
    PaddingRight(1)

StyleStatusError = lipgloss.NewStyle().
    Background(lipgloss.Color(ColorRed)).
    Foreground(lipgloss.Color(ColorBase)).
    Bold(true).
    PaddingLeft(1).
    PaddingRight(1)

StyleKeyHint = lipgloss.NewStyle().
    Foreground(lipgloss.Color(ColorMuted))

StyleKeyHintSeparator = lipgloss.NewStyle().
    Foreground(lipgloss.Color(ColorOverlay))

// ─── Branch Label ──────────────────────────────────────────────────────────────
StyleBranchLabel = lipgloss.NewStyle().
    Foreground(lipgloss.Color(ColorCyan)).
    Italic(true)

// ─── Browser-Confirm Output Line ───────────────────────────────────────────────
StyleBrowserOpenMessage = lipgloss.NewStyle().
    Foreground(lipgloss.Color(ColorCyan)).
    Faint(true)

// ─── Warning (too small terminal) ─────────────────────────────────────────────
StyleTooSmallWarning = lipgloss.NewStyle().
    Border(lipgloss.NormalBorder()).
    BorderForeground(lipgloss.Color(ColorRed)).
    Foreground(lipgloss.Color(ColorRed)).
    Bold(true).
    PaddingTop(1).
    PaddingBottom(1).
    PaddingLeft(2).
    PaddingRight(2)
```

---

### §9.10 Keyboard Map

#### Global Keys (available in all states unless noted)

| Key | Context | Action |
|---|---|---|
| `q` | All | Quit (prompt confirmation if mid-run) |
| `?` | All | Show/hide help overlay |
| `Ctrl+C` | All | Force quit (no confirmation) |

#### Step List Navigation

| Key | Context | Action |
|---|---|---|
| `↑` / `k` | Step list focused | Scroll step list up |
| `↓` / `j` | Step list focused | Scroll step list down |
| `Home` / `g` | Step list focused | Scroll to top of step list |
| `End` / `G` | Step list focused | Scroll to bottom / active step |

#### Output Panel Navigation

| Key | Context | Action |
|---|---|---|
| `↑` / `k` | Output focused | Scroll output up (engages scroll-lock) |
| `↓` / `j` | Output focused | Scroll output down |
| `PgUp` | Output focused | Scroll output up one page |
| `PgDn` | Output focused | Scroll output down one page |
| `Home` / `g` | Output focused | Scroll to top of output |
| `End` / `G` | Output focused | Scroll to bottom; resume auto-scroll |
| `Tab` | Two-panel mode | Toggle focus between Step List and Output |

#### Error State Keys

| Key | Context | Action |
|---|---|---|
| `r` | ERROR state | Retry current failed step |
| `s` | ERROR state | Skip current failed step |
| `a` | ERROR state | Abort runbook |

#### Prompt Modal Keys

| Key | Context | Action |
|---|---|---|
| `↑` / `k` | Choice list focused | Move selection up |
| `↓` / `j` | Choice list focused | Move selection down |
| `Tab` | Combined prompt | Switch focus: choices → evidence → choices |
| `Shift+Tab` | Combined prompt | Switch focus in reverse: evidence → choices |
| `Enter` | Prompt modal | Confirm selection (if valid) |
| `Backspace` | Evidence field focused | Delete last character |
| Any printable char | Evidence field focused | Append to evidence text |
| `Esc` | Prompt modal | No-op (prompt cannot be dismissed without answering) |

#### Quit Confirmation (if mid-run)

| Key | Context | Action |
|---|---|---|
| `y` | Quit confirmation overlay | Confirm quit |
| `n` / `Esc` | Quit confirmation overlay | Cancel quit, resume |

---

*End of gert-tui v0 Engineering Specification*
