# Decision: Step Focus Navigation Pattern

**By:** Roy  
**Date:** 2026-04-30  
**Status:** Proposed

## Decision

When `status == "completed"` and no active interaction is open:
- ↑/k and ↓/j navigate focus through `m.graph.Nodes()` in insertion order, wrapping at boundaries
- Esc clears focus (shows aggregate output)
- `focusedStepIdx == -1` means "unfocused" (aggregate view)

Navigation updates both `m.focusedStepIdx` (for UI highlight) and `m.graph.Focus()/Unfocus()` (for output routing).

## Rationale

Users completing a run need to inspect individual step outputs. Keyboard-only navigation keeps the TUI interaction model consistent (no mouse). Wrapping at boundaries is conventional for list navigation in TUIs.

## Impact

- `renderOutput()` no longer reads `m.output` — it delegates entirely to `m.graph.FocusedOutput()`
- `m.output` is kept as a backward-compat flat buffer for `GetStepOutput()` test accessor
- Any future scroll-within-step feature should extend this pattern (add a `scrollOffset int` per focused step)
