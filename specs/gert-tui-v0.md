# gert-tui v0 — Engineering Specification

**Status**: APPROVED  
**Version**: 1.0  
**Author**: Deckard (Lead Architect)  
**Design Reference**: `/Volumes/Projects/gert/.squad/tmp/brainstorm-ken-tui.md` (Ken, 2026-04-28 rev 2.0)  
**Date**: 2026-04-28  

---

## §1 Overview

`gert-tui` is a standalone TUI (terminal user interface) diagnostic runner for guided, interactive runbooks. It is distributed as a **single self-contained binary** — no installation, no runtime dependencies, no gert CLI required on the target machine.

### Problem Statement

Diagnostic and verification workflows are difficult to share across teams and environments. Runbooks in wikis go stale. Shell scripts lack structure and interactivity. Asking engineers to install gert and configure it defeats the purpose of "just run this on the failing machine." gert-tui solves this by packaging the runbook, engine, and any domain-specific configuration into a single executable that anyone can run on any supported platform by copying a file.

### Key Value Proposition

- **Single binary**: one file, no installer, no package manager
- **Interactive**: prompts, branching, evidence capture — the binary guides the user
- **Auditable**: produces a timestamped report with all evidence collected
- **Reproducible**: embedded engine + runbook version = deterministic behavior

### Relationship to gert v2

gert-tui is **not a fork** of gert. It is a packaging and delivery model that embeds the gert v2 execution engine as a Go library. The TUI layer wraps the engine's execution model with a bubbletea-based interactive interface. All engine primitives (inline tools, YAML runbook parser, step executor, kit resolution) are shared code — gert-tui adds only the TUI layer, the embedding scaffolding, and the bundler CLI.

```
gert v2 repo  ─────────────────────────────────────────────
  pkg/engine    → embedded as library in gert-tui binary
  pkg/tools     → inline tool registry
  pkg/kit       → domain kit parser
  pkg/runbook   → YAML runbook loader + schema

gert-tui repo ──────────────────────────────────────────────
  main.go       → entry point, flag parsing
  tui/          → bubbletea TUI layer
  embed/        → go:embed assets (runbooks, scripts, kit)
  bundler/      → gert bundle create CLI
```

---

## §2 Scope — v0

### In Scope for v0

- Single self-contained binary with `go:embed` packaging
- 3-panel bubbletea TUI (step list | output stream | status bar)
- Sequential step execution with live output streaming
- Step failure handling: retry / skip / abort
- **Interactive prompt steps** (radio choice, free-text evidence, combined, browser-confirm)
- **Branching on user prompt answers** — dynamic left-panel update
- **`include:` sub-runbook composition** — arbitrary nesting, resolved against embedded FS
- Domain kit embedding (optional; parsed in memory)
- Template substitution via `{{ asset.X }}` and `{{ zone.Y }}` syntax
- Tool model v0: system CLI tools (PATH discovery), gert v2 built-ins, embedded scripts
- Pre-flight tool check: fail fast at startup if required system tools are absent
- CLI flags: `--runbook`, `--list`, `--dry-run`, `--kit`, `--no-kit`
- Build targets: macOS arm64, macOS amd64, Linux amd64, Linux arm64
- Final report: human-readable `.txt` summary + full `.log` audit trail
- Embedded binary manifest (engine version, runbook version, build date, checksums)
- Startup splash screen with runbook name, engine version, and press-Enter prompt
- Run outcome: SUCCESS / DEGRADED (some skipped) / FAILURE (aborted or critical step failed)

### Explicitly Out of Scope for v0

| Out-of-scope item | Rationale |
|---|---|
| MCP tool delegation | Requires live MCP server; breaks offline execution model |
| Extension / plugin tools | No plugin loader in v0; keep binary surface minimal |
| OAuth or token-based tool authentication | Browser OAuth mid-run is not supportable in TUI |
| Long-running background daemons | TUI blocks on foreground; background orchestration is a different product |
| Parallel step execution | Sequential execution simplifies state machine; add in v0.1 |
| Secret / password prompt fields | Evidence fields are for observable facts; secrets via env vars or CLI args only |
| Remote telemetry / reporting | No network egress from binary in v0 |
| Networked kit catalog / update | Kit is static, embedded at build time |
| Step-level auto-retry with backoff | Manual retry via `r` key; automated retry in v0.1 |
| Runbook selector / launch menu UI | One entry runbook per binary, by design |
| Runbook editor in TUI | Edit in IDE, rebuild binary; no in-TUI editing ever |
| Windows builds | Add when there is demand; POSIX shell assumptions in scripts |
| `include:` cycle detection at runtime | Bundler enforces at build time; runtime detection is v0.1 safety net |

---

## §3 Architecture

### Binary Packaging Model

All assets are embedded at compile time using `go:embed`. The compiled binary contains:

| Asset | go:embed path | Notes |
|---|---|---|
| Entry runbook YAML | `embed/runbooks/entry.yaml` | Required |
| Sub-runbook YAMLs | `embed/runbooks/**/*.yaml` | All files transitively reachable via `include:` |
| Domain kit YAML | `embed/kit.yaml` | Optional; omitted if no kit |
| Embedded scripts | `embed/scripts/*` | Shell/Python scripts for use as inline tools |
| Binary manifest | `embed/manifest.json` | Engine version, runbook version, checksums |

At runtime the embedded FS is mounted in memory. No files are extracted to disk except embedded scripts (see §5).

### Component Diagram

```
┌───────────────────────────────────────────────────────────────────┐
│                        gert-tui binary                            │
│                                                                   │
│  ┌─────────────────────────────────────────────────────────────┐  │
│  │                     CLI Entry Point                         │  │
│  │  main.go: flag parsing, --list, --dry-run, --kit override   │  │
│  └─────────────────────┬───────────────────────────────────────┘  │
│                        │                                          │
│  ┌─────────────────────▼───────────────────────────────────────┐  │
│  │                     TUI Layer (bubbletea)                   │  │
│  │  tui/model.go    — Elm Model (state machine)                │  │
│  │  tui/view.go     — Lipgloss layout (3 panels)               │  │
│  │  tui/update.go   — keyboard events, engine events           │  │
│  │  tui/prompt.go   — radio / free-text / combined widgets     │  │
│  └─────────────────────┬───────────────────────────────────────┘  │
│                        │ tea.Cmd / bubbletea messages              │
│  ┌─────────────────────▼───────────────────────────────────────┐  │
│  │                  Prompt System                              │  │
│  │  prompt/handler.go — captures choice + evidence             │  │
│  │  prompt/branch.go  — resolves branch steps on answer        │  │
│  └─────────────────────┬───────────────────────────────────────┘  │
│                        │                                          │
│  ┌─────────────────────▼───────────────────────────────────────┐  │
│  │                  Runbook Engine (gert v2)                   │  │
│  │  engine/executor.go  — step sequencer, observer events      │  │
│  │  engine/loader.go    — YAML parser, include: resolver       │  │
│  │  engine/state.go     — run record, evidence accumulator     │  │
│  └────────────┬─────────────────────────┬───────────────────────┘  │
│               │                         │                          │
│  ┌────────────▼──────────┐  ┌───────────▼────────────────────┐    │
│  │   Tool Registry       │  │   Kit Resolver                 │    │
│  │  tools/builtin.go     │  │   kit/parser.go                │    │
│  │  tools/syscli.go      │  │   Parses embedded kit.yaml     │    │
│  │  tools/scripts.go     │  │   Template: {{ asset.X }}      │    │
│  └────────────┬──────────┘  └───────────────────────────────-┘    │
│               │                                                    │
│  ┌────────────▼──────────────────────────────────────────────┐    │
│  │                  gert v2 Primitives                       │    │
│  │  Inline tools: http-get, dns-lookup, file-grep, etc.      │    │
│  │  YAML schema types, kit template engine                   │    │
│  └───────────────────────────────────────────────────────────┘    │
│                                                                   │
│  ┌─────────────────────────────────────────────────────────────┐  │
│  │              go:embed Virtual FS                            │  │
│  │  embed/runbooks/  embed/scripts/  embed/kit.yaml            │  │
│  │  embed/manifest.json                                        │  │
│  └─────────────────────────────────────────────────────────────┘  │
└───────────────────────────────────────────────────────────────────┘
```

### Entry Point

The binary has **one entry runbook**. Sub-runbooks are reached only via `include:` in branch steps. There is no runbook selection menu. The binary name is the runbook name.

```
./ssl-diagnostic          # runs embed/runbooks/entry.yaml (ssl-diagnostic)
./cluster-join-check      # runs embed/runbooks/entry.yaml (cluster-join-check)
```

### Proposed Go Module Structure

Module: `github.com/ormasoftchile/gert-tui`

```
gert-tui/
├── main.go                        # CLI entry: flag parsing, starts TUI or --list/--dry-run
├── go.mod
├── go.sum
│
├── cmd/
│   └── bundler/                   # gert bundle create — separate CLI binary
│       └── main.go
│
├── tui/
│   ├── model.go                   # bubbletea Model: full run state
│   ├── view.go                    # lipgloss layout, 3-panel render
│   ├── update.go                  # bubbletea Update: keyboard + engine events
│   ├── prompt.go                  # prompt widget (radio, text, combined)
│   ├── steplist.go                # left panel: step list + branch injection
│   └── report.go                  # final report writer (.txt + .log)
│
├── engine/
│   ├── executor.go                # step sequencer, goroutine per step
│   ├── loader.go                  # YAML parser, include: graph resolver
│   ├── state.go                   # RunRecord: steps, answers, evidence, outcome
│   └── observer.go                # event types: StepStarted, StepDone, PromptReady, etc.
│
├── prompt/
│   ├── handler.go                 # captures user answer, emits AnswerEvent
│   └── branch.go                  # resolves next steps from branch map on answer
│
├── tools/
│   ├── registry.go                # tool registry: lookup by name
│   ├── builtin.go                 # gert v2 inline tools (http-get, dns-lookup, etc.)
│   ├── syscli.go                  # system CLI discovery + fallback chains
│   └── scripts.go                 # embedded script extraction + execution
│
├── kit/
│   ├── parser.go                  # parses kit YAML from embed.FS
│   └── template.go                # {{ asset.X }}, {{ zone.Y }} resolution
│
├── bundler/
│   ├── resolver.go                # static include: graph traversal
│   ├── embed_gen.go               # generates embed.go with go:embed directives
│   └── manifest.go                # EmbeddedManifest struct + JSON serialization
│
└── embed/                         # embed assets — populated by bundler, NOT committed directly
    ├── runbooks/
    │   ├── entry.yaml
    │   └── ...                    # all sub-runbooks
    ├── scripts/                   # embedded shell/python scripts
    ├── kit.yaml                   # optional domain kit
    └── manifest.json
```

---

## §3.5 Engine Interface Contract

### Contract Statement

gert-tui **adheres to the gert v2 engine interface contracts** defined in `github.com/ormasoftchile/gert/pkg/`. gert-tui is a **consumer** of the gert v2 engine, not a fork. All interactive behavior is implemented via the standard gert v2 interfaces.

### TUIPromptProvider — The Critical Binding

The TUI modal prompt system implements `input.PromptProvider` from `github.com/ormasoftchile/gert/pkg/input/prompt.go`:

```go
type PromptProvider interface {
    PromptChoice(ctx context.Context, req ChoiceRequest) (*ChoiceResponse, error)
    PromptDecision(ctx context.Context, req DecisionRequest) (*DecisionResponse, error)
    PromptForm(ctx context.Context, req FormRequest) (*FormResponse, error)
}
```

#### Method Mappings to TUI Behavior

| Method | TUI Behavior |
|--------|-------------|
| `PromptChoice` | Renders choice list modal. User navigates with arrow keys. Single selection (default) or multi-selection (when `Multiple: true`). Enforces `Min`/`Max` bounds before allowing confirmation. Returns `ChoiceResponse{Selected: []string{...}}`. |
| `PromptDecision` | Renders route selection modal. User navigates routes with arrow keys, selects one. Drives branching logic in the execution plan. Returns `DecisionResponse{Label: "..."}`. |
| `PromptForm` | Renders multi-field form modal. User tabs between fields. Enforces `Required` constraints before allowing Enter to submit. Each `FormField.Type` maps to a TUI input widget (`"text"` → text input, `"choice"` → dropdown, etc.). Returns `FormResponse{Values: map[string]any{...}}`. |

**Blocking Semantics:** All three methods **BLOCK** the engine goroutine until the user confirms the modal. The TUI renders the modal via Bubble Tea and waits on a Go channel (`tea.Cmd`). When the user presses Enter, the channel unblocks and the method returns the response to the engine.

**Evidence Text Fields:** Free-text evidence capture is implemented as a `FormField` with `Type: "text"`, not a separate concept. The TUI renders it as a text area modal.

### RunHandle Driving Loop

gert-tui drives execution via `engine.RunHandle` (from `github.com/ormasoftchile/gert/pkg/engine/run.go`):

```go
type RunHandle interface {
    Next(ctx context.Context) (*StepResult, error)
    Approve(ctx context.Context, decision ApprovalDecision) error
    SubmitEvidence(ctx context.Context, stepID string, ev map[string]*EvidenceValue) error
    Cancel(ctx context.Context, reason string) error
    State() RunState
    Events() <-chan Event
}
```

#### Execution Pattern

1. **Goroutine-driven execution:** gert-tui calls `RunHandle.Next()` in a background goroutine. Each call returns the next `*StepResult` or blocks until the step completes.

2. **Event channel for TUI updates:** `Events() <-chan Event` provides a channel of engine events. The TUI subscribes to this channel and updates the step list UI accordingly.

3. **Event kinds the TUI consumes:**
   - `step/started` → Update step status to "running"
   - `step/completed` → Update step status to "done", show output/duration
   - `step/failed` → Update step status to "failed", show error
   - `run/completed` → Mark entire runbook as complete
   - `run/failed` → Mark entire runbook as failed

4. **Evidence submission:** After `PromptForm` returns, the TUI calls `RunHandle.SubmitEvidence(stepID, evidence)` to persist the form values as evidence records.

5. **Client identifier:** `RunOptions.Client` is set to `"tui"` for all gert-tui runs (vs. `"cli"`, `"server"`, `"mobile-ios"`, `"mobile-android"`).

### EngineConfig Wiring for gert-tui

gert-tui constructs an `engine.EngineConfig` when starting a run:

#### Required Fields (gert-tui MUST supply)

- **`Executors`**: `ExecutorRegistry` with all built-in executors (`shell`, `http`, `assert`, etc.)
- **`Dispatcher`**: `eventbus.EventDispatcher` for event routing
- **`TraceWriter`**: `trace.TraceWriter` for OpenTelemetry traces
- **`Platform`**: `platform.Platform` for OS detection

#### gert-tui Supplies (v0 scope)

- **`PromptProvider`**: `TUIPromptProvider` (implements `input.PromptProvider`)
- **`EvidenceHook`**: `TUIEvidenceHook` (captures form responses as evidence records)
- **`OnEvent`**: Bridge function that forwards engine events to the TUI's Bubble Tea update loop

#### gert-tui Does NOT Supply (v0)

- **`ExtensionHost`**: Extension system not implemented in v0
- **`ApprovalGate`**: Approval flows not implemented in v0
- **`GovernanceEvaluator`**: Policy evaluation not implemented in v0

#### Pseudocode Construction

```go
func (tui *GertTUI) buildEngineConfig() engine.EngineConfig {
    return engine.EngineConfig{
        Executors:      executor.NewBuiltinRegistry(),
        Dispatcher:     eventbus.NewDispatcher(),
        TraceWriter:    trace.NewFileWriter(tui.runDir),
        Platform:       platform.Detect(),
        PromptProvider: tui.promptProvider,  // TUIPromptProvider
        EvidenceHook:   tui.evidenceHook,    // TUIEvidenceHook
        OnEvent:        tui.forwardEventToUI, // func(Event) { tui.eventCh <- evt }
    }
}
```

### Runbook Format

gert-tui uses the **gert v2 runbook format natively**. No translation layer exists. The TUI loads runbooks directly via `pkg/parser` from gert v2. All step types are defined in `github.com/ormasoftchile/gert/pkg/schema`. The `PromptProvider` interface is the ONLY new implementation — it handles `choice`, `decision`, and `collector` steps with the TUI modal UX.

### Evidence Model Alignment

gert-tui aligns evidence capture with the gert v2 evidence model:

#### Submission Mechanism

`RunHandle.SubmitEvidence(stepID string, ev map[string]*EvidenceValue)` is the mechanism for recording evidence after a step completes.

```go
type EvidenceValue struct {
    Type  string
    Value any
}
```

#### TUI Mappings

- **Choice selections** → `EvidenceValue{Type: "choice", Value: []string{"option1", "option2"}}`
- **Free-text evidence** → `EvidenceValue{Type: "text", Value: "User entered this text"}`
- **Form responses** → `map[string]*EvidenceValue` where each key is the `FormField.Name`

#### Evidence Hook

`EvidenceHook.Collect()` runs **post-step** and persists evidence records to the run directory:

```go
type EvidenceHook interface {
    Collect(ctx context.Context, step ResolvedStep, result *StepResult, runDir string) ([]evidence.EvidenceRecord, error)
}
```

The TUI's `TUIEvidenceHook` captures:
- Screenshot evidence (if terminal supports ANSI screenshot capture)
- Form field values as structured evidence
- Step execution metadata (duration, timestamp, etc.)

---

## §4 Runbook Format

### §4.1 Native Format

**gert-tui uses gert v2 runbooks unchanged.** No custom YAML parser. No compiler step.

- Runbooks authored for gert-tui are **fully portable** to the regular gert CLI.
- All step types are defined in `github.com/ormasoftchile/gert/pkg/schema`.
- Reference: `github.com/ormasoftchile/gert/pkg/schema/steps.go` and `step.go`

### §4.2 Interactive Step Types (Relevant to TUI)

gert v2 provides five step types that drive interactive TUI behavior:

#### `choice` — User Selects from Options

User selects one or more options. Selection is stored in a variable for use in later steps.

```yaml
- id: verify-ssl
  type: choice
  prompt: "What did you see when you opened the site?"
  options:
    - label: "Padlock is green and 'Secure' is shown"
      value: ssl_ok
    - label: "Browser shows 'Not Secure' or certificate warning"
      value: ssl_fail
    - label: "Site didn't load at all"
      value: unreachable
  variable: ssl_result      # Stores the selected value ("ssl_ok", "ssl_fail", or "unreachable")
  multiple: false           # Single selection (default: false)
  required: true            # Must select at least one (default: true)
```

**Key fields:**
- `prompt` (string): Question presented to the user
- `options[]` (array): List of choice options
  - `label` (string): Human-readable text shown in TUI
  - `value` (string): Machine identifier stored in the variable
- `variable` (string): Name of the variable to store the selection
- `multiple` (bool): Allow multi-select (default: false)
- `min_selections` (int): Minimum selections required (only when `multiple: true`)
- `max_selections` (int): Maximum selections allowed (only when `multiple: true`)

#### `decision` — User Selects a Route

User selects one route from a list. Each route can jump to a step, load a sub-runbook, or continue inline.

```yaml
- id: triage-ssl
  type: decision
  prompt: "Select the next action based on what you observed"
  routes:
    - label: "SSL certificate is valid — continue normal checks"
      goto: check-performance        # Jump to step ID
      hint: "No certificate issues detected"
    - label: "SSL certificate is invalid — run SSL diagnostic"
      runbook: runbooks/ssl-check.yaml   # Load sub-runbook
      hint: "Certificate expired, untrusted, or domain mismatch"
    - label: "Site is completely unreachable"
      runbook: runbooks/network-diag.yaml
      hint: "DNS or network connectivity issue"
  variable: triage_decision       # Optional: stores selected route's label
```

**Key fields:**
- `prompt` (string): Question presented to the user
- `routes[]` (array): List of route options
  - `label` (string): Human-readable text shown in TUI
  - `goto` (string): Step ID to jump to after selection
  - `runbook` (string): Path to sub-runbook to load and execute
  - `hint` (string): Optional help text shown below the label
- `variable` (string): Optional variable to store the selected route's label

**Note:** Each route must have either `goto` OR `runbook` (mutually exclusive).

#### `collector` — Multi-Field Form

Presents a multi-field form. User fills in fields and submits. All fields are stored as variables.

```yaml
- id: collect-ssl-details
  type: collector
  prompt: "Provide details about the SSL error you saw"
  fields:
    - name: error_message
      type: text
      label: "Error message shown by the browser"
      required: true
      hint: "Copy the exact text from the browser warning"
      multiline: true         # Text area instead of single-line input

    - name: certificate_issuer
      type: text
      label: "Certificate issuer (if shown)"
      required: false

    - name: browser_used
      type: select
      label: "Which browser are you using?"
      required: true
      options:
        - label: "Chrome"
          value: chrome
        - label: "Firefox"
          value: firefox
        - label: "Safari"
          value: safari
        - label: "Edge"
          value: edge
      multiple: false

    - name: accessed_via_vpn
      type: boolean
      label: "Are you connected via VPN?"
      required: true
      default: false

    - name: observed_at
      type: timestamp
      label: "When did you first observe this?"
      required: false
```

**Key fields:**
- `prompt` (string): Instructions shown above the form
- `fields[]` (array): List of form fields
  - `name` (string): Variable name to store the value
  - `type` (string): Field type (`text`, `select`, `boolean`, `number`, `timestamp`)
  - `label` (string): Human-readable field label
  - `required` (bool): Must be filled before submit
  - `hint` (string): Optional help text below the field
  - `default` (any): Default value
  - `multiline` (bool): For `text` type — use text area (default: false)
  - `options[]` (array): For `select` type — list of choices
  - `multiple` (bool): For `select` type — allow multi-select

#### `branch` — Conditional Flow

Evaluates conditions and executes the first matching branch's steps.

```yaml
- id: ssl-branch
  type: branch
  branches:
    - condition: ssl_result == "ssl_fail"
      label: "SSL failure detected"
      steps:
        - id: ssl-check
          type: include
          include:
            runbook: runbooks/ssl-check.yaml

    - condition: ssl_result == "unreachable"
      label: "Site unreachable"
      steps:
        - id: network-check
          type: include
          include:
            runbook: runbooks/network-diag.yaml

    - else: true
      label: "SSL is valid — continue"
      steps:
        - id: check-performance
          type: cli
          command: curl -o /dev/null -s -w "%{time_total}\n" https://{{ target }}
```

**Key fields:**
- `branches[]` (array): List of conditional branches (evaluated in order)
  - `condition` (string): Expression evaluated using expr-lang (e.g., `variable == "value"`)
  - `else` (bool): Catch-all branch (default: false; use `else: true` for the final branch)
  - `label` (string): Human-readable description of the branch
  - `steps[]` (array): Steps to execute if condition is true

**Expression language:** Conditions use the gert v2 expression evaluator. Variables set by prior `choice`, `decision`, or `collector` steps are available.

#### `include` — Splice Sub-Runbook Inline

Loads a sub-runbook from the embedded filesystem and executes its steps inline at this point.

```yaml
- id: ssl-fix
  type: include
  include:
    runbook: runbooks/ssl-check.yaml
    with:                     # Optional: pass variables to sub-runbook
      target: "{{ asset.hostname }}"
      severity: critical
    when: "{{ always }}"      # Optional: condition expression (default: always execute)
```

**Key fields:**
- `include.runbook` (string): Path to sub-runbook YAML file (relative to embedded FS root)
- `include.with` (map): Optional variable overrides passed to the sub-runbook
- `include.when` (string): Optional condition expression (default: always)

Sub-runbooks may themselves contain `include` steps (arbitrary nesting supported).

---

### §4.3 Complete Worked Example: SSL Verification Runbook

This example demonstrates the `choice` + `collector` + `branch` + `include` pattern for a realistic SSL diagnostic workflow.

```yaml
apiVersion: gert/v1
kind: Runbook
id: ssl-diagnostic
name: "SSL Certificate Diagnostic"
version: "1.0"
description: "Guided SSL certificate failure diagnostic for web endpoints"

metadata:
  tui:
    entry: true               # Entry runbook for the binary
    requires_kit: false       # Does not require a kit
    description: "Diagnose SSL certificate failures"

vars:
  target: "portal.corp.example.com"

steps:
  # Step 1: Check internet connectivity
  - id: check-internet
    type: cli
    title: "Verify internet connectivity"
    command: curl -I --max-time 5 https://1.1.1.1
    on_failure: pause

  # Step 2: Check DNS resolution
  - id: check-dns
    type: cli
    title: "Resolve target hostname"
    command: nslookup {{ target }}

  # Step 3: Attempt HTTPS connection
  - id: check-https
    type: cli
    title: "HTTPS endpoint reachable"
    command: curl -I --max-time 10 https://{{ target }}
    on_failure: continue      # Don't stop execution — we'll diagnose the failure

  # Step 4: User selects what they observed
  - id: verify-ssl-choice
    type: choice
    prompt: "What did you see when you opened https://{{ target }} in your browser?"
    options:
      - label: "Padlock is green and 'Secure' is shown"
        value: ssl_ok
      - label: "Browser shows 'Not Secure' or certificate warning"
        value: ssl_fail
      - label: "Site didn't load at all (connection timeout or refused)"
        value: unreachable
    variable: ssl_result

  # Step 5: Collect evidence (free-text observation notes)
  - id: verify-ssl-notes
    type: collector
    prompt: "Provide additional details about what you observed"
    fields:
      - name: observation
        type: text
        label: "Describe what you saw (error messages, browser behavior, etc.)"
        required: false
        multiline: true
        hint: "Include any error codes, certificate issuer names, or other details"

      - name: browser
        type: select
        label: "Which browser did you use?"
        required: true
        options:
          - label: "Chrome"
            value: chrome
          - label: "Firefox"
            value: firefox
          - label: "Safari"
            value: safari
          - label: "Edge"
            value: edge

  # Step 6: Branch based on the user's selection
  - id: ssl-branch
    type: branch
    branches:
      # Branch 1: SSL failure → load SSL diagnostic sub-runbook
      - condition: ssl_result == "ssl_fail"
        label: "SSL failure detected — run SSL diagnostic"
        steps:
          - id: ssl-fix
            type: include
            include:
              runbook: runbooks/ssl-check.yaml
              with:
                target: "{{ target }}"

      # Branch 2: Site unreachable → load network diagnostic sub-runbook
      - condition: ssl_result == "unreachable"
        label: "Site unreachable — run network diagnostic"
        steps:
          - id: network-check
            type: include
            include:
              runbook: runbooks/network-diag.yaml
              with:
                target: "{{ target }}"

      # Branch 3: SSL is OK → continue with performance check
      - else: true
        label: "SSL is valid — check site performance"
        steps:
          - id: check-performance
            type: cli
            title: "Measure HTTPS response time"
            command: curl -o /dev/null -s -w "Total time: %{time_total}s\n" https://{{ target }}

  # Step 7: Generate final report
  - id: report
    type: cli
    title: "Generate diagnostic summary"
    command: echo "SSL diagnostic complete. Run ID: {{ run_id }}"
```

**Pattern breakdown:**
1. `choice` step collects user's observation → stores in `ssl_result` variable
2. `collector` step gathers free-text evidence → stores in `observation` and `browser` variables
3. `branch` step evaluates `ssl_result` variable → routes to one of three branches
4. `include` steps inside branches load sub-runbooks for SSL or network diagnostics

---

### §4.4 Recommended Patterns

#### Pattern 1: Choice-Driven Branching

Use `choice` to set a variable, then `branch` on that variable:

```yaml
- id: symptom-choice
  type: choice
  prompt: "What symptom are you observing?"
  options:
    - label: "Site is slow"
      value: slow
    - label: "Site is down"
      value: down
  variable: symptom

- id: symptom-branch
  type: branch
  branches:
    - condition: symptom == "slow"
      steps: [...]
    - condition: symptom == "down"
      steps: [...]
```

#### Pattern 2: Combined Choice + Evidence

Use `choice` for structured selection + `collector` for free-text notes:

```yaml
- id: choose-symptom
  type: choice
  prompt: "Select the issue"
  options: [...]
  variable: issue_type

- id: collect-details
  type: collector
  prompt: "Provide additional context"
  fields:
    - name: notes
      type: text
      label: "What else did you observe?"
      multiline: true
```

#### Pattern 3: Route to Sub-Runbook

Use `decision` to present routes, each loading a different sub-runbook:

```yaml
- id: triage
  type: decision
  prompt: "Select the diagnostic to run"
  routes:
    - label: "SSL diagnostic"
      runbook: runbooks/ssl-check.yaml
    - label: "Network diagnostic"
      runbook: runbooks/network-diag.yaml
    - label: "Performance diagnostic"
      runbook: runbooks/perf-check.yaml
```

#### Pattern 4: Inline Sub-Runbook in Branch

Use `include` inside a `branch` arm's `steps:`:

```yaml
- id: conditional-include
  type: branch
  branches:
    - condition: issue_type == "ssl"
      steps:
        - type: include
          include:
            runbook: runbooks/ssl-check.yaml
```

---

### §4.5 What gert-tui Does NOT Need

- ❌ No custom YAML parser
- ❌ No compiler from simplified syntax to gert v2 primitives
- ❌ No new step type definitions

The `pkg/schema` package from gert v2 **is** the runbook schema.

---

### §4.6 TUI-Specific Runbook Metadata

The only gert-tui-specific additions are in the runbook header (not new step types):

```yaml
apiVersion: gert/v1
kind: Runbook
id: net-diag
name: "Network Diagnostic"
metadata:
  tui:
    entry: true          # Marks this as the entry runbook for the binary
    requires_kit: true   # Fails fast if no kit is provided
    description: "Diagnose network connectivity issues"
```

These are standard gert v2 `metadata:` fields — **no schema changes needed**. The `metadata.tui` namespace is available for any gert v2 consumer to use for custom metadata

---

## §5 Tool Model

### v0 Tool Categories

gert-tui v0 supports three categories of tools. All tools are declared in the runbook by name and resolved at startup (pre-flight check).

#### Category 1: gert v2 Built-in Inline Tools

Go-native tools compiled into the gert v2 engine. Zero external dependencies. Available on all platforms.

| Tool name | Description |
|---|---|
| `http-get` | HTTP/HTTPS GET with status check, timeout, header support |
| `dns-lookup` | DNS A/CNAME/MX resolution |
| `tcp-check` | TCP port connectivity check |
| `tls-check` | TLS handshake, certificate chain inspection |
| `file-grep` | Grep a local file path for a pattern |
| `env-check` | Verify an environment variable is set and non-empty |
| `json-query` | JQ-style query against JSON output from previous step |
| `generate-report` | Writes run record to `.txt` + `.log` files |

#### Category 2: System CLI Tools

Shell out to tools found on `$PATH`. Resolved at pre-flight. Supports fallback chains.

```yaml
- id: trace-path
  type: action
  run: sys-cli
  args:
    cmd: traceroute          # primary tool
    fallback: tracepath      # tried if primary not found
    target: "{{ target }}"
```

**Discovery process**:
1. At binary startup, scan all `sys-cli` references in the full runbook graph
2. For each, check `$PATH` for `cmd`; if not found, check `fallback`
3. If neither found, print a pre-flight error listing all missing tools and exit with code 2

**Fallback chain examples**:

| Primary | Fallback | Context |
|---|---|---|
| `traceroute` | `tracepath` | Linux distributions vary |
| `ip` | `ifconfig` | `ip` missing on older macOS |
| `ss` | `netstat` | Socket statistics |
| `dig` | `nslookup` | DNS query |
| `open` | `xdg-open` | Browser launch (macOS vs Linux) |

#### Category 3: Embedded Scripts

Shell or Python scripts embedded via `go:embed` as plain text. Extracted to `~/.cache/gert-tui/{sha256}/` on first use, made executable, and hash-verified before each invocation.

```go
//go:embed embed/scripts/*
var embeddedScripts embed.FS
```

**Extraction and verification flow**:

```
startup:
  hash = sha256(script bytes from embeddedFS)
  dest = ~/.cache/gert-tui/{hash}/{script-name}
  if dest not exists:
    write bytes to dest
    chmod 0700

before each invocation:
  recompute sha256 of dest bytes
  if hash mismatch: refuse to run, print error, exit 1
```

**Declaring an embedded script as a tool**:

```yaml
# In runbook step:
- id: check-ssl-chain
  type: action
  run: script:ssl-chain-check.sh
  args:
    host: "{{ target }}"
```

The `script:` prefix tells the tool registry to look in the embedded scripts FS rather than PATH.

### Pre-flight Check

At startup (before TUI renders), gert-tui validates all tool references in the full runbook + sub-runbook graph:

```
Checking required tools...
  ✅ http-get   (built-in)
  ✅ dns-lookup (built-in)
  ✅ traceroute (system: /usr/sbin/traceroute)
  ❌ dig        (not found — install dnsutils or bind-utils)
  ✅ ssl-chain-check.sh (embedded script)

1 required tool is missing. Install it and retry.
```

Exit code 2 on pre-flight failure.

### Tools NOT Supported in v0

- **MCP tools**: Require live MCP server; breaks offline model
- **Extension / plugin tools**: No plugin loader
- **OAuth-gated tools**: No browser auth mid-run
- **Arbitrary shell commands without sys-cli**: Steps cannot run raw shell strings; all tools must be declared and type-checked

---

## §6 Kit Support

### Overview

A domain kit is an optional YAML file that provides environment-specific configuration — tool aliases, endpoint URLs, resource identifiers — that runbooks reference via template variables. Kits allow the same runbook logic to work across different org environments without hardcoding values.

### Embedding

```go
//go:embed embed/kit.yaml
var embeddedKit []byte
```

The kit is parsed into memory at startup. No disk extraction.

### Template Syntax

```yaml
# In kit.yaml:
assets:
  hostname: portal.corp.example.com
  registry: registry.corp.example.com

zones:
  primary: us-east-1
  secondary: eu-west-1
```

```yaml
# In runbook step:
args:
  url: "https://{{ asset.hostname }}/health"
  region: "{{ zone.primary }}"
```

Template variables `{{ asset.X }}` and `{{ zone.Y }}` are resolved by the kit template engine at runbook load time (before execution begins). Unresolved references are a startup error.

### Startup Validation

```
requires_kit: true  →  startup fails with code 3 if no kit is present
requires_kit: false →  unresolved {{ asset.X }} references are startup errors if kit absent
requires_kit: false →  missing kit is not an error if no template variables are used
```

### Kit Override Flags

```
--kit /path/to/custom.yaml    Load kit from filesystem path instead of embedded
--no-kit                      Ignore embedded kit; any {{ asset.X }} references → error
```

When `--kit` is provided, the embedded kit YAML is ignored entirely. The provided file is read from disk, parsed in memory, and used for all template resolution.

### Kit Not on Disk

The kit YAML is **never extracted to disk** by default. `--kit` reads from an external path you provide; it does not extract the embedded kit.

---

## §7 CLI Interface

### Binary Usage

```
gert-tui [flags]
```

The binary name is expected to reflect its purpose (e.g., `ssl-diagnostic`, `cluster-join-check`). When invoked with no flags, the entry runbook runs immediately.

### Flags

| Flag | Type | Description |
|---|---|---|
| `--runbook <id>` | string | Run a specific embedded runbook by ID instead of the default entry. Must match a runbook ID in the embedded FS. |
| `--list` | bool | Print all embedded runbook IDs and descriptions, then exit 0. |
| `--dry-run` | bool | Walk the full step graph (all branches) without executing any tools. Prints the resolved step tree. |
| `--kit <path>` | string | Load kit from filesystem path instead of embedded kit. |
| `--no-kit` | bool | Ignore embedded kit. Any template variable references in the runbook become errors. |
| `--version` | bool | Print engine version, runbook version, build date, and binary checksum, then exit 0. |

Flags `--kit` and `--no-kit` are mutually exclusive.

### `--list` Output

```
Embedded runbooks:
  ssl-diagnostic       SSL Certificate Diagnostic (entry)
  network-diag         Network path diagnostic (sub-runbook)
  ssl-check            SSL certificate chain checker (sub-runbook)
```

Runbooks reachable via `include:` are listed as sub-runbooks. The entry runbook is marked `(entry)`.

### `--dry-run` Output

```
Dry run: ssl-diagnostic
─────────────────────────────────────────────
1. check-connectivity     [action: http-get]
2. check-dns              [action: dns-lookup]
3. check-https            [action: http-get]
4. triage                 [prompt]
   ├── ssl_error → include: runbooks/ssl-check.yaml
   │     1. tls-handshake     [action: tls-check]
   │     2. check-cert-expiry [action: tls-check]
   │     3. record-expiry     [prompt]
   ├── connection_refused
   │     1. traceroute    [action: sys-cli: traceroute]
   │     2. record-hop    [prompt]
   └── auth_error
         1. check-env-token [action: env-check]
         2. terminal        [terminal]
5. report                 [action: generate-report]

Tools required: http-get (built-in), dns-lookup (built-in), tls-check (built-in),
                sys-cli:traceroute (system), env-check (built-in), generate-report (built-in)
```

### Default Behavior (no flags)

1. Pre-flight check: verify all required tools; fail fast if any missing
2. Display startup splash (runbook name, engine version, runbook version, build date)
3. Wait for user to press Enter
4. Start TUI, execute entry runbook
5. On completion, write report files and display final summary

### Exit Codes

| Code | Meaning |
|---|---|
| 0 | SUCCESS — all steps completed |
| 1 | FAILURE — runbook aborted or critical step failed |
| 2 | PRE-FLIGHT FAILURE — required tools missing |
| 3 | KIT ERROR — `requires_kit: true` but no kit present |
| 4 | RUNBOOK ERROR — YAML parse error, broken include: reference, cycle detected |
| 5 | DEGRADED — runbook completed with skipped steps |

---

## §8 Distribution

### Build Targets

gert-tui v0 ships pre-built binaries for four platforms:

| GOOS | GOARCH | Binary suffix |
|---|---|---|
| `darwin` | `arm64` | `-darwin-arm64` |
| `darwin` | `amd64` | `-darwin-amd64` |
| `linux` | `amd64` | `-linux-amd64` |
| `linux` | `arm64` | `-linux-arm64` |

Build command:
```bash
GOOS=linux GOARCH=amd64 go build -ldflags="-s -w" \
  -o ssl-diagnostic-linux-amd64 ./main.go
```

`-ldflags="-s -w"` strips debug symbols, reducing binary size.

### Binary Size Estimate

| Component | Estimated size |
|---|---|
| gert v2 engine + inline tools | ~10–12 MB |
| bubbletea + lipgloss TUI | ~3–5 MB |
| Embedded runbooks (YAML) | <1 MB |
| Embedded scripts | <500 KB |
| Domain kit (if present) | <100 KB |
| **Total** | **~15–20 MB** |

Stripped binary (`-ldflags="-s -w"`) is expected to be in the 15–20 MB range. Absolute upper bound with a large kit and script bundle is ~30 MB.

### Bundler Build Process

```bash
# Build a gert-tui binary from a runbook entry point
gert bundle create ssl-diagnostic/entry.yaml \
  --kit company-infra.yaml \
  --output ssl-diagnostic \
  --platform linux-amd64

# Cross-compile for all targets
gert bundle create ssl-diagnostic/entry.yaml \
  --kit company-infra.yaml \
  --output ssl-diagnostic \
  --all-platforms
```

The bundler:
1. Statically resolves the full `include:` graph from the entry runbook
2. Detects `include:` cycles — exits with error if found
3. Verifies all referenced runbook files and scripts exist
4. Generates `embed/embed.go` with appropriate `go:embed` directives
5. Calls `go build` for each target platform
6. Writes SHA256 checksums alongside each binary (`ssl-diagnostic-linux-amd64.sha256`)

### Embedded Manifest

```go
type EmbeddedManifest struct {
    EngineVersion  string   `json:"engine_version"`   // "2.3.1"
    EntryRunbook   string   `json:"entry_runbook"`    // "ssl-diagnostic/entry.yaml"
    RunbookVersion string   `json:"runbook_version"`  // "ssl-diagnostic-v4"
    BuildDate      string   `json:"build_date"`       // "2026-04-28T14:32:00Z"
    EmbeddedFiles  []string `json:"embedded_files"`   // all embedded paths
    Checksum       string   `json:"checksum"`         // SHA256 of all embedded YAMLs concatenated
}
```

`--version` prints this manifest in human-readable form.

### Distribution Channels

1. **Internal artifact server** (S3, Artifactory, Nexus): automated builds on runbook commits, versioned releases, authenticated download
2. **GitHub Releases**: public runbooks attach binaries to releases
3. **Direct file transfer**: email, Slack, USB, shared drive — the binary is the artefact
4. **No installer required**: `chmod +x ssl-diagnostic && ./ssl-diagnostic`

### Checksums and Signing

Every release must include a SHA256 checksum file. Code signing via platform-native tools (macOS Gatekeeper notarisation, GPG detached signature for Linux) is recommended for externally distributed binaries but is not a v0 blocker.

---

## §9 Runbook Suitability

### ✅ Appropriate Use Cases

**1. Sequential diagnostics**
- Network connectivity checks (ping, DNS, HTTP, TLS handshake)
- Disk health checks (space, mount points)
- Process checks (is service X running? listening on port Y?)
- *Why*: Fixed sequence, predictable tool output, no external mutable state

**2. Prerequisite validators**
- Pre-install checks (OS version, disk space, CPU, RAM)
- Dependency verification (Docker installed? Python 3.9+?)
- Config validation (required env vars set? Files readable?)
- *Why*: Gate-keeping step before expensive operations; deterministic pass/fail

**3. Machine health certifications**
- "Is this CI runner ready for builds?"
- "Can this server join the k8s cluster?"
- Produces a pass/fail report with evidence trail
- *Why*: Auditable, repeatable, standardized

**4. Low-risk idempotent remediation**
- Restart a service that is not running
- Clear a temp directory if disk is >90% full
- Apply a config file from embedded template
- *Why*: Simple, reversible, safe to retry
- ⚠️ Do not automate destructive operations (no `rm -rf /data`, no schema migrations)

**5. Interactive guided diagnostics**
- "What symptom are you seeing?" → branches into SSL, network, or auth path
- Browser-assisted checks ("Open this URL and confirm what you see")
- Evidence collection (certificate dates, error codes, version strings observed on screen)
- *Why*: Users have information the machine cannot detect; prompts capture it

**6. Composed multi-path diagnostics**
- A single binary that routes to different sub-runbooks based on user input
- Shared sub-runbook logic reused across entry-point runbooks via `include:`
- *Why*: Modular, maintainable runbook libraries with clean reuse model

### ❌ Inappropriate Use Cases

**1. Long-running background processes**
- Servers, daemons, polling loops
- *Why*: TUI blocks on foreground; background tasks require different orchestration

**2. Browser-automated interactions**
- OAuth flows driven by the binary, scraping, Electron-style UI
- *Note*: A step can *open* a URL for the user to inspect manually — but the binary does not drive browser automation

**3. Secret input**
- Password prompts, API key entry
- *Why*: Use `--token` CLI arg or env vars; evidence fields are for observable facts, not credentials

**4. Workflows requiring evolving external state**
- "Deploy service X, wait for health, deploy Y"
- Stateful workflows dependent on previous run history
- *Why*: Embedded binary has no persistent state; kits are static snapshots

**5. Collaborative / multi-user runbooks**
- "User A approves, then User B executes"
- Workflows requiring distributed coordination
- *Why*: Single-user, single-machine execution model

---

## §10 v0 Scope Table

| Feature | In v0? | Notes |
|---|---|---|
| 3-panel bubbletea TUI (steps / output / status bar) | ✅ | Core UI |
| Sequential step execution | ✅ | No parallelism in v0 |
| Live output streaming in right panel | ✅ | Per-step, clearable |
| Failure handling (retry / skip / abort) | ✅ | Max 3 retries then force skip/abort |
| go:embed packaging (runbooks, scripts, kit) | ✅ | All assets embedded at build time |
| gert v2 built-in inline tools | ✅ | http-get, dns-lookup, tls-check, etc. |
| System CLI tool discovery (PATH + fallback chains) | ✅ | Pre-flight check required |
| Embedded scripts (extract to ~/.cache/gert-tui/{sha256}) | ✅ | Hash-verified before each invocation |
| Pre-flight tool validation at startup | ✅ | Fail fast before TUI renders |
| Domain kit embedding (optional) | ✅ | Parsed in memory; no disk extraction |
| {{ asset.X }} / {{ zone.Y }} template resolution | ✅ | Via kit |
| --kit / --no-kit override flags | ✅ | |
| Interactive prompt steps (radio choice) | ✅ | Keyboard navigation, Enter to confirm |
| Interactive prompt steps (free-text evidence) | ✅ | required: true/false |
| Interactive prompt steps (combined: choice + evidence) | ✅ | Tab to switch focus |
| Browser-confirm prompt (open_url:) | ✅ | Calls open / xdg-open |
| Branching on user answers (dynamic left-panel update) | ✅ | Branch steps injected inline |
| include: sub-runbook composition | ✅ | Arbitrary nesting; all files embedded |
| include: cycle detection | ✅ at build | Bundler rejects cycles; runtime detection v0.1 |
| terminal step type | ✅ | Stops execution, shows report |
| Startup splash screen (name, engine version, Enter prompt) | ✅ | |
| --list flag (print embedded runbook IDs) | ✅ | Exits 0 |
| --dry-run flag (full branch graph, no execution) | ✅ | |
| --version flag (embedded manifest) | ✅ | |
| --runbook flag (select non-default runbook) | ✅ | |
| Embedded manifest (engine version, checksum, build date) | ✅ | |
| Final report (.txt summary + .log full output) | ✅ | |
| Run outcome: SUCCESS / DEGRADED / FAILURE | ✅ | |
| Build targets: macOS arm64/amd64, Linux amd64/arm64 | ✅ | Cross-compiled |
| Binary size ~15–20 MB (stripped) | ✅ estimate | |
| SHA256 checksum alongside binary | ✅ | |
| MCP tool delegation | ❌ | v1+ |
| Extension / plugin tools | ❌ | v1+ |
| OAuth-gated tools | ❌ | Never in TUI |
| Parallel step execution | ❌ | v0.1+ |
| Remote telemetry / reporting | ❌ | v0.1+ |
| Networked kit catalog / update | ❌ | v0.1+ |
| Step-level auto-retry with backoff | ❌ | v0.1+ |
| Secret / password prompt fields | ❌ | Never — use CLI args/env vars |
| Runbook selector / launch menu at startup | ❌ | By design |
| In-TUI runbook editor | ❌ | Never |
| Windows builds | ❌ | On demand |
| Syntax highlighting in output panel | ❌ | v0.1 |

---

# §11 UX & Layout

**Author**: Rachael (TUI/UX Designer)  
**Date**: 2026-04-28  
**Status**: AUTHORITATIVE — implementation-ready spec  
**Implements**: Ken's TUI Architecture Brainstorm (§2–§4)  
**Consumed by**: Roy (Go/TUI implementation)

---

## §11.1 Layout Model

### Overview

The gert-tui interface is a three-panel terminal layout:

| Panel | Position | Default Width |
|---|---|---|
| **Step List** | Left column | 30% of terminal width |
| **Output** | Right column | 70% of terminal width |
| **Status Bar** | Bottom, full width | 2 rows |

The Step List and Output panels occupy all rows above the Status Bar. The Status Bar is always pinned to the bottom two lines of the terminal.

### Minimum Terminal Size

**Minimum**: 80 columns × 24 rows.

Below this threshold: clear the screen and display a single centered warning message, then pause (do not proceed with execution):

```
Terminal too small (72×20).
Resize to at least 80×24 to continue.
```

The TUI polls `terminal.GetSize()` on `WindowSizeMsg` events and re-evaluates the warning each time.

### Reference Layout — 120 cols × 40 rows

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

### Width Calculation Reference

| Terminal width | Step List width | Output width |
|---|---|---|
| 120 cols | 36 cols | 84 cols |
| 100 cols | 30 cols | 70 cols |
| 80 cols | 24 cols | 56 cols |
| 80–100 (narrow mode) | 25% → 20 cols | 75% → 60 cols |

---

## §11.2 Step List Panel (Left)

### Header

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

### Step States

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

### Branch Step Injection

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

### Completed Branch Steps

After a branch completes, its steps remain visible in the step list with their final state icons (✓, ✗, —) rendered in dimmed style to indicate they are part of a completed sub-path. The cursor moves to the next top-level step.

### Scrolling

If the total rendered step list exceeds the panel height, the panel scrolls. The active step is always kept visible (auto-scroll follows the active cursor). User can manually scroll with `↑`/`↓` or `j`/`k`. A faint scroll indicator `↓ more` appears at the bottom of the panel when content is clipped below.

---

## §11.3 Output Panel (Right)

### Header

```
Step {id} · {action-type}
```

Examples:
- `Step check-dns · run`
- `Step verify-portal · prompt`
- `Step record-expiry · prompt`

### Execution Steps

- Streams stdout and stderr of the running step in real time as lines arrive.
- **Auto-scroll**: Panel auto-scrolls to the latest line while new output is arriving. Auto-scroll is suspended when the user manually scrolls up (scroll-lock mode).
- **Scroll-lock indicator**: When scroll-lock is active, a faint `[scroll-locked · End to resume]` indicator appears at the top-right of the panel border.
- Scroll resumes auto-mode when user presses `End` or `G` (vim-style).
- Manual scroll: `↑`/`↓`, `j`/`k`, `PgUp`/`PgDn`, `Home`/`End`.
- Content is per-step: clears when a new step begins.

### Prompt Steps

When the active step is a prompt step, the output panel shows the **last tool output** produced before the prompt (if the step was preceded by a `run` step in the same logical group). If there is no prior output, the panel is blank. The modal prompt overlay appears on top (see §11.5).

### Browser-Confirm Steps

When a step uses `open_url:`, the output panel shows:

```
Opening https://status.corp.example.com in your browser…
```

This line appears immediately when the `open`/`xdg-open` call is made. After it completes, the prompt modal appears automatically (no pause required by the user before the modal opens).

---

## §11.4 Status Bar (Bottom, 2 Lines)

### Line 1 — State & Progress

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

### Line 2 — Key Hints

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

## §11.5 Prompt UX

### Modal Overlay

When a step has a `prompt:` action, execution pauses and a modal overlay appears centered on the screen. The output panel and step list remain visible but are visually dimmed (overlay effect — 40% brightness).

**Modal dimensions**:
- Width: `floor(termWidth * 0.60)`, minimum 60 cols, maximum 90 cols.
- Height: dynamic based on content, minimum 8 rows.
- Position: horizontally centered, vertically centered (or upper-third if terminal is tall).

### Modal Border & Chrome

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

### A. Choice-Only Prompt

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

### B. Evidence-Only Prompt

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

### C. Combined Prompt (Choice + Evidence)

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

### Data Captured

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

## §11.6 Branching Visual Model

### Sequence of Events

1. User presses `Enter` to confirm a prompt choice.
2. The modal closes immediately.
3. The prompt step's icon in the left panel changes to `✓` (completed, with the chosen label briefly shown as a subtitle line for 1 second).
4. The branch label `  ↳ {choice_id} path` is injected below the prompt step.
5. Branch steps are injected one by one, each appearing with a 50ms fade-in (opacity: 0 → 1 in a single tick at 50ms intervals). The step list scrolls to keep new steps visible.
6. The active cursor `▶` moves to the first branch step.
7. Branch steps execute in sequence.
8. After the final branch step completes, the cursor returns to the next top-level step (or the runbook ends if the branch was terminal).
9. Completed branch steps remain in the left panel, rendered in a dimmed style.

### Animation Detail

Steps appear at 50ms intervals. At each interval, one new step is revealed (rendered at full opacity from the first paint — there is no alpha blending in terminal rendering; the "fade-in" is achieved by the step not being present and then appearing). The interval is implemented via a `time.Sleep(50 * time.Millisecond)` between successive model updates dispatched to bubbletea.

---

## §11.7 Browser-Confirm Pattern

### Flow

1. Step has `open_url: "https://..."` and a `choices:` list.
2. When the step activates:
   - The output panel immediately displays: `Opening https://… in your browser`
   - The binary calls `open` (macOS) or `xdg-open` (Linux) with the URL.
3. As soon as the `open`/`xdg-open` call returns (it returns immediately after handing off to the OS), the prompt modal appears.
4. The user views the page in their browser and reports back using the choices (and optional evidence field).

### Output Panel Message

```
Opening https://status.corp.example.com in your browser…
```

Color: dim cyan (#89DCEB). The trailing `…` is literal (not animated).

### Prompt Message Requirements

The prompt `question:` text for browser-confirm steps should reference what the user is looking for. Example:

```yaml
question: "Check the page that just opened. Does the portal show 'All Systems Operational'?"
```

The spec does not enforce this in the engine — it is a runbook authoring guideline. Roy should ensure the prompt is displayed verbatim from the YAML; Deckard should document this guideline in the runbook authoring reference.

---

## §11.8 Narrow Terminal Degradation

### Below 80×24 — Hard Floor

Clear the screen and show a centered warning. Halt all execution. Poll `WindowSizeMsg` and remove the warning when the terminal is resized above the floor.

```
┌─────────────────────────────────────┐
│                                     │
│  Terminal too small (72×20).        │
│  Resize to at least 80×24.          │
│                                     │
└─────────────────────────────────────┘
```

### 80–100 cols — Narrow Mode

Step List collapses to 25% of terminal width; Output expands to 75%.

Step titles in the step list are truncated more aggressively: `panelWidth - 5` characters.

Panel headers use abbreviated forms:
- `Steps` instead of `Runbook: net-diag › ssl-fail › cert-check` (path is truncated to last segment only: `… › cert-check`).

### < 80 cols — Status Bar Collapse

Status Bar collapses from 2 lines to 1 line. Line 1 content takes priority:

```
RUNNING │ 3/7 │ 14s │ q ↑↓ enter ?
```

Key hints are abbreviated to single characters/symbols.

### Prompts in Narrow Mode

Prompt modals always appear regardless of terminal size. In narrow mode:
- Modal width: `max(termWidth - 4, 40)` columns (minimum 40 cols).
- Choices are word-wrapped within modal width.
- Evidence field width adapts to modal width.
- The modal is always visible and functional.

---

## §11.9 lipgloss Style Spec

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

## §11.10 Keyboard Map

### Global Keys (available in all states unless noted)

| Key | Context | Action |
|---|---|---|
| `q` | All | Quit (prompt confirmation if mid-run) |
| `?` | All | Show/hide help overlay |
| `Ctrl+C` | All | Force quit (no confirmation) |

### Step List Navigation

| Key | Context | Action |
|---|---|---|
| `↑` / `k` | Step list focused | Scroll step list up |
| `↓` / `j` | Step list focused | Scroll step list down |
| `Home` / `g` | Step list focused | Scroll to top of step list |
| `End` / `G` | Step list focused | Scroll to bottom / active step |

### Output Panel Navigation

| Key | Context | Action |
|---|---|---|
| `↑` / `k` | Output focused | Scroll output up (engages scroll-lock) |
| `↓` / `j` | Output focused | Scroll output down |
| `PgUp` | Output focused | Scroll output up one page |
| `PgDn` | Output focused | Scroll output down one page |
| `Home` / `g` | Output focused | Scroll to top of output |
| `End` / `G` | Output focused | Scroll to bottom; resume auto-scroll |
| `Tab` | Two-panel mode | Toggle focus between Step List and Output |

### Error State Keys

| Key | Context | Action |
|---|---|---|
| `r` | ERROR state | Retry current failed step |
| `s` | ERROR state | Skip current failed step |
| `a` | ERROR state | Abort runbook |

### Prompt Modal Keys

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

### Quit Confirmation (if mid-run)

| Key | Context | Action |
|---|---|---|
| `y` | Quit confirmation overlay | Confirm quit |
| `n` / `Esc` | Quit confirmation overlay | Cancel quit, resume |


---

## Appendix A — Open Questions

The following questions were identified during spec authoring and require resolution before or during implementation:

1. **Binary size tolerance** — Is 15–20 MB per binary acceptable? If not, revisit excluding system CLI tools and restricting to built-ins only.

2. **Branch variable scoping** — Can a branch step reference `{{ evidence }}` captured in a parent prompt step? Define the variable scope rules before engine implementation begins.

3. **Domain kit versioning** — If embedded kit is v2.1.0 and org updates to v2.2.0: binary continues to use v2.1.0 (pinned, predictable). Document explicit rebuild-and-redistribute update policy.

4. **Failure semantics — "skip" outcome** — DEGRADED (exit code 5) is the recommended outcome when steps are skipped. Confirm this is acceptable for callers parsing exit codes in CI.

5. **Output capture — report verbosity** — Recommendation: save full step output to `.log` file (audit trail) and human-readable summary to `.txt` (for ticket/Slack sharing). Confirm with Rachael how report generation integrates with TUI final-screen UX.

6. **`include:` runtime cycle detection** — Bundler enforces at build time. For v0.1, add a runtime depth limit (e.g., 10 levels) as a safety net.

---

*End of gert-tui v0 Engineering Specification*
