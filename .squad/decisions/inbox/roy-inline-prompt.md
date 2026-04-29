# Implementation Decision: Inline Prompt Panel

**Author:** Roy (Go Developer)
**Date:** 2026-04-30
**Related spec:** `.squad/tmp/rachael-prompt-redesign.md`

## Decisions Made

### 1. `strings.Join(lines, "\n")` inside lipgloss — confirmed working
Lipgloss handles embedded newlines in Render() correctly for multi-line content with Width/Height set. No special treatment needed.

### 2. Unicode characters embedded as Go string literals
Used `\u2500` (─), `\u25b6` (▶), `\u2588` (█), `\u2193` (↓), `\u2191` (↑), `\u00b7` (·) as Go Unicode escapes in string literals rather than raw UTF-8 bytes. This avoids any source encoding issues.

### 3. `renderPromptModal()` kept but unused
The old modal render method is still in app.go. It's no longer called from `View()`. Leaving it avoids a large diff and allows easy rollback. Suggest deleting in a future cleanup PR.

### 4. Form prompt: only first field shown (v0 scope)
Rachael's spec noted v0 scope = one field visible at a time. Only `req.Fields[0]` is shown in the panel. Multi-field form support deferred.

### 5. `PromptInputBoxStyle.Width(width - 8)` calculation
- Panel outer = m.width
- Panel border = 2 (1 each side) → content+padding = m.width - 2
- Panel padding = 4 (2 each side) → content = m.width - 6
- Input box border = 2 (1 each side) → input content = m.width - 8
- So `.Width(m.width - 8)` gives input box outer = m.width - 6, filling the panel content area ✓

### 6. Height floor at 8, not 6
Rachael's spec says floor = 8. Even at `promptPanelHeight = 7` (minimum with 0 content lines), `contentH = m.height - 7 = 17` at 24-line terminal — well above 8. The floor only triggers on very small terminals or very long option lists.
