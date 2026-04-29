# Decision: Interaction Models Architecture (Phase 2)

**Date:** 2026-04-30  
**Author:** Roy  
**Status:** Implemented  

## Context

Phase 2 of the TUI redesign required extracting interaction logic from the monolithic `TUIApp.Update()` into standalone bubbletea models. Each interaction type (choice, ack, form, checklist) needed its own model with isolated key handling and view rendering.

## Decision

Created 5 interaction models in `internal/interaction/` package:

1. **ChoiceModel** — list selection with cursor
2. **AckModel** — "press Enter to continue"
3. **SingleFieldModel** — single text input with validation
4. **MultiFieldFormModel** — multi-field form with focus navigation
5. **ChecklistModel** — per-item yes/no checklist

### Key Architectural Choices

#### 1. DoneMsg as Completion Signal

All models emit `DoneMsg` when the user completes the interaction. The parent TUIApp doesn't poll model state or inspect internal fields — it just waits for DoneMsg, then calls `session.Respond()`.

**Rationale:** Clean separation of concerns. Models own their completion logic. Parent just bridges completion to session.

#### 2. No Shared State Between Models

Each model is instantiated fresh from a `session.*RequestMsg`, handles its own lifecycle, and emits one DoneMsg. No global state, no shared buffers, no cross-model dependencies.

**Rationale:** Simplifies testing, prevents state pollution, enables parallel model development.

#### 3. MultiFieldFormModel: No Separate Buffer

The critical design decision in `MultiFieldFormModel` is that the active field value lives directly in `values[fields[activeIdx].Name]`. There is NO separate input buffer.

**Old buggy pattern:**
```go
// DON'T DO THIS
buffer string  // separate buffer for active field
values map[string]string

// On Tab press:
values[oldFieldName] = buffer  // sync buffer back to map
buffer = values[newFieldName]  // load new field into buffer
```

**New correct pattern:**
```go
// DO THIS
values map[string]string  // the map IS the state

// On keypress:
values[fields[activeIdx].Name] += string(msg.Runes)  // edit map directly

// On Tab press:
activeIdx = (activeIdx + 1) % len(fields)  // just move focus, value already saved
```

**Rationale:** Eliminates sync bugs. The map is the source of truth. No duplication, no sync, no bugs.

#### 4. Rune-Safe Text Editing

All text input models use `[]rune()` conversion for backspace:

```go
if len(m.value) > 0 {
    runes := []rune(m.value)
    m.value = string(runes[:len(runes)-1])
}
```

**Rationale:** Handles multi-byte unicode correctly. A string with emoji or non-ASCII chars needs rune-based slicing, not byte-based.

#### 5. Minimal Styling, Catppuccin Palette

Reused colors from `internal/tui/styles.go`:
- Blue (#89b4fa) for active/selected elements
- Grey (#585b70) for inactive elements
- Green (#a6e3a1) for "yes" in checklist
- Red (#f38ba8) for "no" in checklist and errors

Lipgloss usage limited to:
- `Border(lipgloss.RoundedBorder())` on form fields
- `Foreground()` for color styling
- No complex layouts, no centering, no Width/Height calculations

**Rationale:** Focus on correctness, not beauty. Rachael will polish UI later if needed.

#### 6. Key Handling: No-Op for Unknown Keys

All models follow this pattern:

```go
func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
    switch msg := msg.(type) {
    case tea.KeyMsg:
        switch msg.String() {
        case "enter":
            // handle
        case "up":
            // handle
        }
    }
    return m, nil  // all other keys → no-op
}
```

**Rationale:** Models only handle their own keys. Unknown keys are ignored, not errors. Prevents conflicts with global keybindings (ctrl+c, q for quit, etc).

## Alternatives Considered

### Alternative 1: Single PromptModel with Type Switch

Could have created one `PromptModel` with a `kind` field and type-switch logic in `Update()` and `View()`.

**Rejected:** Violates single responsibility. One model should do one thing. Type-switch quickly becomes spaghetti as interaction types grow.

### Alternative 2: Separate Buffer in MultiFieldFormModel

Could have maintained `buffer string` field and synced it to `values` map on Tab press.

**Rejected:** This is the bug pattern that caused problems in old code. Sync is error-prone. Direct map editing is simpler and correct.

### Alternative 3: Models Emit Raw session.InteractionResponse

Could have had models emit `session.InteractionResponse` directly instead of wrapping in `DoneMsg`.

**Rejected:** DoneMsg provides type safety and semantic clarity. "This interaction is done" is clearer than raw response struct. Also allows future extension (e.g., CancelMsg, ErrorMsg).

## Consequences

### Positive

- **Isolated models:** Each interaction type is self-contained, testable, and modifiable without affecting others
- **No sync bugs:** MultiFieldFormModel eliminates the buffer-sync pattern entirely
- **Rune-safe text:** Handles unicode correctly
- **Clean completion signal:** DoneMsg makes the contract explicit
- **Parallel development:** Pris can write tests, Rachael can style, Roy can add new interaction types — no conflicts

### Negative

- **Code duplication:** Some key handling logic (Up/Down navigation) is duplicated across models
  - **Mitigation:** Acceptable for v0. If it becomes a problem, extract shared navigation helpers later
- **No visual consistency enforcement:** Each model owns its View() rendering
  - **Mitigation:** All models use the same Catppuccin palette from styles.go. Rachael can enforce consistency in Phase 3 review.

## Verification

Build verification:
```bash
cd /Volumes/Projects/gert-tui && go build ./internal/interaction/...
```
✅ Zero errors

Full project build:
```bash
cd /Volumes/Projects/gert-tui && go build ./...
```
✅ Zero errors

## Next Steps

Phase 3: Rewrite `TUIApp` to use session layer + interaction models. Replace `pendingPrompt` field with typed interaction model, delegate `Update()` and `View()` to active model.

## References

- `/Volumes/Projects/gert-tui/internal/interaction/*.go` (implementation)
- `/Volumes/Projects/gert-tui/internal/session/session.go` (message types)
- `/Volumes/Projects/gert-tui/internal/tui/styles.go` (color palette)
- `.squad/agents/roy/history.md` (session log)

