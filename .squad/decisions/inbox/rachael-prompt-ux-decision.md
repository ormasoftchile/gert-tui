# Design Decision: Prompt Interaction Redesign

**Author:** Rachael  
**Date:** 2026-04-29  
**Status:** Proposed — ready for team review  
**Spec:** `.squad/tmp/rachael-prompt-redesign.md`

---

## Problem

The current `View()` renders a full-screen modal overlay (`lipgloss.Place` centered) when `pendingPrompt != nil`. This completely hides the 3-panel layout, including the output panel containing the CLI evidence the user needs to answer the prompt.

Cristian reported: output disappears, a confusing dropdown appears, user cannot answer intelligently.

---

## Decision

Replace the full-screen modal overlay with an **inline bottom prompt panel** (Option A).

When a prompt is active:
- The step list and output panels remain visible at the top
- The status bar is hidden (its 2 lines donated to the prompt panel)
- A new full-width prompt panel renders at the bottom
- The output panel height shrinks from `height-2` to `height-promptPanelHeight`

When the prompt is dismissed:
- Layout snaps back to normal 3-panel with status bar
- No animation; instant redraw

---

## Rationale

- Option B (vertical split inside output) reduces output width to ~55 chars on 80-col terminal — too narrow for `ping`/`nslookup` output
- Option C (right sidebar) same width problem
- Option A preserves full output width; only sacrifices some height (22→14 lines at 80x24 with 4 options)
- Natural reading order: top = evidence, bottom = action
- Simplest code change: one branch in `View()`, no `lipgloss.Place`, no modal overlay

---

## Implementation Owner

Roy — implementation spec is in `.squad/tmp/rachael-prompt-redesign.md` §7.

---

## Affected Files

- `internal/tui/app.go` — `View()`, add `renderLayoutWithPrompt()`, `renderPromptPanel()`, `promptPanelHeight()`, delete `renderPromptModal()`
- `internal/tui/styles.go` — add `PromptPanelStyle`, `PromptSectionTitleStyle`, `PromptInputBoxStyle`, `PromptHintStyle`
