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
