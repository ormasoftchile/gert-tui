# Prompt Interaction Redesign
**Author:** Rachael (TUI/UX Designer)  
**Date:** 2026-04-29  
**Requested by:** Cristian  
**Bug:** Modal overlay hides CLI output; user cannot see evidence to answer a choice prompt.

---

## 1. Chosen Design: Option A — Inline Prompt Panel Below Output

**Why Option A over B and C:**

- **Option B (split output panel vertically)** adds a divider *inside* the output panel. This requires tracking scroll position independently for two regions of the same panel — implementation complexity for Roy with no UX gain.
- **Option C (right sidebar)** shrinks the output horizontally to 60%. On an 80-column terminal, that gives ~55 characters of output — not enough for `nslookup` or `ping` output which is ~70 chars wide.
- **Option A (bottom prompt panel)** preserves the full output *width*, only sacrifices some height. At 80x24, a prompt panel of 10 lines leaves 14 lines of output — still enough to see the last several CLI results. The step list stays at full height.

Additional reasons for Option A:
- Natural reading order: top = evidence (output), bottom = action (prompt). Matches F-pattern scanning.
- Prompt panel stretches full width = more room for 4+ option labels without truncation.
- Status bar is already at the bottom; replacing it with the prompt panel is a familiar-feeling substitution.
- Simplest change in `render3PanelLayout()` — add a conditional height adjustment and a new panel.

---

## 2. Layout Diagrams

### 2a. Normal layout (no active prompt), any terminal ≥ 80x24

```
┌──────────────────────┬──────────────────────────────────────────────────────┐
│ Runbook: net-diag    │ $ nslookup github.com                                │  ← line 1
│                      │ Server: 8.8.8.8                                      │
│ ✓ 1. dns-check       │ Address: 8.8.8.8#53                                  │
│ ✓ 2. internet-check  │                                                      │
│ ✓ 3. https-check     │ Non-authoritative answer:                            │
│ ▶ 4. check-status    │ Name: github.com                                     │
│ · 5. branch-diag     │ Address: 140.82.114.4                                │
│                      │                                                      │
│                      │ PING 8.8.8.8 (8.8.8.8): 56 data bytes               │
│                      │ 64 bytes from 8.8.8.8: icmp_seq=0 ttl=118 time=9ms  │  ← line 22
├──────────────────────┴──────────────────────────────────────────────────────┤
│  RUNNING  │  Step 4 of 7  │  Status: running                                │  ← line 23
│  q: quit  │  ↑↓: scroll   │  ?: help                                       │  ← line 24
└─────────────────────────────────────────────────────────────────────────────┘
```

- Top panels height: `m.height - 2` (same as today)
- Status bar: 2 lines (same as today)

---

### 2b. Prompt active (choice step), 80x24

```
┌──────────────────────┬──────────────────────────────────────────────────────┐
│ Runbook: net-diag    │ $ nslookup github.com                                │  ← line 1
│                      │ Server: 8.8.8.8                                      │
│ ✓ 1. dns-check       │ Non-authoritative answer:                            │
│ ✓ 2. internet-check  │ Name: github.com                                     │
│ ✓ 3. https-check     │                                                      │
│ ▶ 4. check-status    │ PING 8.8.8.8: 64 bytes from 8.8.8.8 ttl=118         │
│ · 5. branch-diag     │ 64 bytes from 8.8.8.8: icmp_seq=1                   │
│                      │ 64 bytes from 8.8.8.8: icmp_seq=2                   │
│                      │                                                      │
│                      │ HTTP/2 200                                           │  ← line 14 (last visible)
╰──────────────────────┴──────────────────────────────────────────────────────╯
╭─ Your input needed ─────────────────────────────────────────────────────────╮  ← line 15
│ Did all three checks pass?                                                   │  ← line 16
│                                                                              │
│ ▶ Yes, all passed                                                            │  ← line 18
│   DNS failed                                                                 │
│   Ping failed but DNS worked                                                 │
│   HTTPS failed but ping worked                                               │  ← line 21
│                                                                              │
│ ↑↓ navigate · Enter to select                                               │  ← line 23
╰─────────────────────────────────────────────────────────────────────────────╯  ← line 24
```

- Top panels height: `m.height - promptPanelHeight`
- Status bar: **hidden** when prompt is active (those 2 lines go to the prompt panel)
- Prompt panel height: dynamically calculated (see §3)

---

### 2c. Prompt active (form step), 80x24

```
┌──────────────────────┬──────────────────────────────────────────────────────┐
│ Runbook: net-diag    │ [last N lines of output visible]                     │
│                      │ ...                                                  │
│ · dns-check          │                                                      │
│ · internet-check     │                                                      │
│ ▶ dns-evidence       │                                                      │  ← line 14
╰──────────────────────┴──────────────────────────────────────────────────────╯
╭─ Your input needed ─────────────────────────────────────────────────────────╮  ← line 15
│ DNS troubleshooting evidence                                                 │
│                                                                              │
│ DNS resolver config from /etc/resolv.conf *                                  │
│ ┌───────────────────────────────────────────────────────────────────────┐   │
│ │ nameserver 8.8.8.8█                                                   │   │
│ └───────────────────────────────────────────────────────────────────────┘   │
│                                                                              │
│ Type your answer · Enter to submit · Tab for next field                     │
╰─────────────────────────────────────────────────────────────────────────────╯
```

---

## 3. Exact Dimensions

### Panel height calculation

```
contentHeight (normal) = m.height - statusBarHeight
statusBarHeight        = 2

contentHeight (prompt) = m.height - promptPanelHeight
promptPanelHeight      = 2 (rounded border top+bottom)
                       + 1 (prompt question/title line)
                       + 1 (blank line)
                       + N (one line per option, or per form field pair: label + input)
                       + 1 (blank line)
                       + 1 (hint/instruction line)
                       = 6 + N

Where N:
  choice/decision: number of options (net-diag has 4 → N=4, promptPanelHeight=10)
  form:            number of fields × 2 (label + input box each 1 line) → e.g., 2 fields → N=4, promptPanelHeight=10
```

### Minimum / maximum prompt panel heights

| Scenario            | N | promptPanelHeight | contentHeight @ 24 |
|---------------------|---|-------------------|--------------------|
| 1-option choice     | 1 | 7                 | 17                 |
| 4-option choice     | 4 | 10                | 14 ✓ (minimum OK)  |
| 8-option choice     | 8 | 14                | 10 (tight but ok)  |
| 2-field form        | 4 | 10                | 14 ✓               |
| 3-field form        | 6 | 12                | 12 ✓               |

**Floor rule:** `contentHeight` must never fall below 8. If `promptPanelHeight > m.height - 8`, cap it at `m.height - 8` and truncate displayed options with a scroll indicator: `(↑ more above)` / `(↓ more below)`.

### Panel widths

Widths **do not change** when prompt is active:
- Step list: `m.width * 30 / 100`
- Output panel: `m.width - stepListWidth - 1`
- Prompt panel: full `m.width` (spans entire bottom)

---

## 4. Prompt Panel Content

### 4a. Choice and Decision prompts

```
╭─ Your input needed ──────────────────────────────────────... width-2 chars ─╮
│ {req.Prompt}                                                                 │
│                                                                              │
│ ▶ {selected option label}           ← PromptOptionSelectedStyle (blue bold) │
│   {other option label}              ← PromptOptionStyle (text, indent 2)    │
│   {other option label}                                                       │
│   {other option label}                                                       │
│                                                                              │
│ ↑↓ navigate · Enter to select                                               │
╰─────────────────────────────────────────────────────────────────────────────╯
```

- Title bar text: `"─ Your input needed "` rendered as part of the RoundedBorder top line using `lipgloss.Border` with `Top: "─"`. Roy should use a custom border definition (see §6) with the title embedded.
- Alternatively (simpler): first interior line is a `PromptSectionTitleStyle` line, no custom border text.

**Simpler approach for Roy:** use the standard rounded border from `PromptModalStyle`, and make the first interior content line the header:

```
╭──────────────────────────────────────────────────────────────────────────────╮
│ ─── Your input needed                                                        │  ← PromptSectionTitleStyle (mauve, bold)
│ Did all three checks pass?                                                   │  ← PromptTitleStyle (mauve, bold)
│                                                                              │
│ ▶ Yes, all passed                                                            │
│   DNS failed                                                                 │
│   Ping failed but DNS worked                                                 │
│   HTTPS failed but ping worked                                               │
│                                                                              │
│ ↑↓ navigate · Enter to select                                               │
╰──────────────────────────────────────────────────────────────────────────────╯
```

### 4b. Form prompts

```
╭──────────────────────────────────────────────────────────────────────────────╮
│ ─── Your input needed                                                        │
│ {req.Prompt}                                                                 │
│                                                                              │
│ {field.Label} *                     ← label line (subtext color, * if reqd) │
│ ┌──────────────────────────────────────────────────────────────────────┐    │
│ │ {m.promptInput}█                                                     │    │
│ └──────────────────────────────────────────────────────────────────────┘    │
│                                                                              │
│ Type your answer · Enter to submit                                          │
╰──────────────────────────────────────────────────────────────────────────────╯
```

- v0 scope: only the **focused field** is shown at a time (one field visible in the panel)
- Tab or Enter advances to the next field; submits when last field is done
- `█` is the cursor character: a block appended to `m.promptInput` to simulate a text cursor
- Input box width: `m.width - 8` (accounts for border + padding + inner border)
- If the current field has a `hint`, show it as a dimmed line below the input box

---

## 5. Transition Behavior

### Prompt appears

When `pendingPrompt` becomes non-nil:

1. The output panel **snaps** to the reduced height immediately (no animation — bubbletea redraws synchronously)
2. The prompt panel renders at the bottom in place of the status bar
3. The output panel scrolls so the **last line of output is visible** (already the current scroll behavior)
4. The cursor (`▶`) starts on option 0 (or the first form field)

**No fade-in, no slide-in.** Terminal UX should be instant. Users on slow connections already see jank from TTY rendering; adding animation makes it worse.

### Prompt dismissed (user submits)

1. `pendingPrompt` becomes nil
2. Layout **snaps** back to 3-panel with status bar
3. Output panel returns to its normal height — the output lines haven't changed, so last output is still visible
4. Status bar shows updated step progress

### Prompt during long-running CLI step

This won't happen — the engine serializes steps. A `choice` step only fires after all preceding CLI steps are `completed`. The output panel will be fully populated before the prompt appears.

---

## 6. Style Spec

### New styles needed in `styles.go`

```go
// PromptPanelStyle — the bottom panel replacing the status bar when prompt is active.
// Full width, rounded border in mauve (matches existing PromptModalStyle).
PromptPanelStyle = lipgloss.NewStyle().
    Border(lipgloss.RoundedBorder()).
    BorderForeground(ColorMauve).
    Padding(0, 2).
    Background(ColorBase).
    Foreground(ColorText)

// PromptSectionTitleStyle — "─── Your input needed" header line inside prompt panel.
PromptSectionTitleStyle = lipgloss.NewStyle().
    Foreground(ColorMauve).
    Bold(true)

// PromptInputBoxStyle — the text input field box within a form prompt.
// Inner border to visually separate input area from surrounding content.
PromptInputBoxStyle = lipgloss.NewStyle().
    Border(lipgloss.NormalBorder()).
    BorderForeground(ColorBlue).
    Padding(0, 1).
    Foreground(ColorText).
    Background(ColorSurface0)

// PromptHintStyle — hint text below form field or below instruction line.
PromptHintStyle = lipgloss.NewStyle().
    Foreground(ColorOverlay0).
    Italic(true)
```

### Existing styles that do NOT change

- `PromptTitleStyle` — reused for the question/prompt text
- `PromptOptionStyle` — reused for unselected options
- `PromptOptionSelectedStyle` — reused for `▶` selected option
- `PromptModalStyle` — **no longer used** (the floating modal is gone; replaced by PromptPanelStyle)

### Colors summary

| Element                   | Color        | Style modifier |
|---------------------------|--------------|----------------|
| Panel border              | ColorMauve   | —              |
| "Your input needed" title | ColorMauve   | Bold           |
| Question/prompt text      | ColorMauve   | Bold           |
| Unselected option         | ColorText    | PaddingLeft 2  |
| Selected option (▶)       | ColorBlue    | Bold, no indent|
| Form field label          | ColorSubtext0| —              |
| Form field label (* reqd) | ColorSubtext0| —              |
| Input box border          | ColorBlue    | NormalBorder   |
| Input text                | ColorText    | —              |
| Cursor (█)                | ColorBlue    | —              |
| Hint text                 | ColorOverlay0| Italic         |
| Instruction line          | ColorSubtext0| —              |

---

## 7. Roy's Implementation Notes

### 7a. Changes to `View()` — `app.go:130`

**Current:**
```go
func (m *TUIApp) View() string {
    if m.pendingPrompt != nil {
        promptView := m.renderPromptModal()
        return lipgloss.Place(m.width, m.height, lipgloss.Center, lipgloss.Center, promptView, ...)
    }
    return m.render3PanelLayout()
}
```

**New:**
```go
func (m *TUIApp) View() string {
    if m.width < 80 || m.height < 24 {
        return fmt.Sprintf("\nTerminal too small (%dx%d).\nResize to at least 80x24 to continue.\n", m.width, m.height)
    }
    if m.pendingPrompt != nil {
        return m.renderLayoutWithPrompt()
    }
    return m.render3PanelLayout()
}
```

The modal overlay and `lipgloss.Place` are **entirely removed**. No `renderPromptModal()` call here anymore.

---

### 7b. New method: `promptPanelHeight()` — `app.go`

Calculates the height the prompt panel needs, including its border lines.

```
Logic:
  base = 2 (rounded border top + bottom)
       + 1 ("─── Your input needed" header)
       + 1 (prompt question)
       + 1 (blank after question)
       + contentLines
       + 1 (blank before hint)
       + 1 (hint/instruction)

  For choice/decision: contentLines = len(options)
  For form (v0 single-field-visible): contentLines = 1 (label) + 1 (blank) + 1 (input box) = 3

  Cap: if (m.height - base) < 8, reduce contentLines (truncate options list) until floor is met.
       If even 0 contentLines would violate floor, return m.height - 8.
```

---

### 7c. New method: `renderLayoutWithPrompt()` — `app.go`

```
Logic:
  promptH      = m.promptPanelHeight()
  contentH     = m.height - promptH   // status bar is GONE; prompt replaces it
  stepListW    = m.width * 30 / 100
  outputW      = m.width - stepListW - 1

  stepList     = m.renderStepList(stepListW, contentH)
  output       = m.renderOutput(outputW, contentH)
  topRow       = lipgloss.JoinHorizontal(lipgloss.Top, stepList, output)

  promptPanel  = m.renderPromptPanel(m.width, promptH)

  return lipgloss.JoinVertical(lipgloss.Left, topRow, promptPanel)
```

---

### 7d. New method: `renderPromptPanel(width, height int)` — `app.go`

Replaces `renderPromptModal()`. Does NOT use `lipgloss.Place`.

```
Inner content height = height - 2 (border lines)
Inner content width  = width - 2 (border sides) - 4 (padding 0,2)

Build content lines:
  1. PromptSectionTitleStyle.Render("─── Your input needed")
  2. PromptTitleStyle.Render(req.Prompt)
  3. "" (blank)
  4–N. option lines (choice/decision) or field lines (form) — same logic as current renderPromptModal()
  N+1. "" (blank)
  N+2. SubtextStyle.Render("↑↓ navigate · Enter to select")  OR  "Type · Enter to submit"

Apply PromptPanelStyle.Width(width - 2).Height(height - 2).Render(...)
  Note: lipgloss Width/Height apply to the *inner* content area; border adds 2 to each dimension.
  So pass Width = width-2, Height = height-2 to get outer dimension = width × height.
```

**Important gotcha for Roy:** lipgloss `.Width(w).Height(h)` sizes the *content box* (inside padding, inside border). The rendered string will be `w + 2*paddingH + 2*borderW` wide. To get a panel that exactly fills `m.width` columns, pass `.Width(m.width - 2 - 4)` (subtracting 2 for border, 4 for padding of 0,2). Double-check with the actual lipgloss version in use — some versions differ.

---

### 7e. Changes to `render3PanelLayout()` — `app.go:145`

**No change.** This method is only called when `pendingPrompt == nil` and continues to work exactly as today.

---

### 7f. `renderPromptModal()` — `app.go:215`

**Delete this method** after implementing `renderPromptPanel()`. All its logic (switch on `req.Kind`, building content lines) migrates to `renderPromptPanel()`.

---

### 7g. `renderOutput()` — `app.go:184`

**No change to the function signature or logic.** It already accepts `height` as a parameter. When called from `renderLayoutWithPrompt()` with a smaller `contentH`, it will automatically show fewer (most-recent) lines. This is correct behavior.

---

### 7h. `styles.go` changes

Add `PromptPanelStyle`, `PromptSectionTitleStyle`, `PromptInputBoxStyle`, `PromptHintStyle` (see §6).

`PromptModalStyle` can be **kept but unused** in v0 to avoid a breaking change; delete it in a follow-up cleanup.

---

### 7i. Scroll indicator for truncated option lists

If `len(options) > displayableOptions` (because of the height floor), render:
```
  (↓ N more options)
```
as the last visible line, styled with `PromptHintStyle`. Roy does NOT need to implement scrollable option lists for v0 — just the indicator. The floor at 8 visible content lines means ≤8 options will always fully render at 24-line terminals; only extreme cases (9+ options) need the indicator.

---

## Summary

The core change is **one line in `View()`**: instead of `lipgloss.Place(modal)`, call `renderLayoutWithPrompt()` which stacks the 2-panel top row and a new bottom prompt panel. The 3-panel layout remains fully visible. Status bar hides during prompt interaction (its lines are donated to the prompt panel). The step list is never affected. Output panel shrinks vertically but keeps full width.
