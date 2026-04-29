# Decision: Boolean Field Rendering as Yes/No Toggle

**Date:** 2026-04-30  
**Author:** Roy  
**Status:** Implemented

## Context

The `net-diag.yaml` runbook's `final-certification` collector step has a `deployment_approved` field with `type: boolean`. Previously, the TUI rendered all collector fields as free-text inputs, ignoring the `type` attribute.

## Decision

Boolean fields render as an inline Yes/No toggle within `MultiFieldFormModel`.

### Key Design Choices

1. **Key bindings within boolean field:**
   - `Up` / `Left` → selects **Yes** (`"true"`)
   - `Down` / `Right` → selects **No** (`"false"`)
   - `Space` → toggles
   - `Tab` / `ShiftTab` → navigates to next/previous field
   - `Enter` → submits the whole form

2. **Default value:** Boolean fields initialize to `"true"` (Yes), matching the most common approval workflow pattern.

3. **Submitted value:** String `"true"` or `"false"` stored in `FormResponse.Values` map (consistent with existing string-typed values map).

4. **Routing:** When any field in a form has `type: "boolean"`, the form always uses `MultiFieldFormModel` even if it's a single-field form. `SingleFieldModel` does not handle toggle semantics.

5. **`session.FormField.Type` field added:** The gert engine's `input.FormField` already had a `Type string` field; this was not being mapped into gert-tui's `session.FormField`. Fixed by adding `Type string` to the struct and mapping it in `live.go`.

## Alternatives Considered

- **Separate `BooleanFieldModel`:** Would be cleaner but adds complexity. Inline toggle within `MultiFieldFormModel` is simpler and sufficient for v0.
- **Up/Down navigate, Space/Left/Right toggle:** Rejected because single-boolean-field forms would have no way to navigate _out_ with Up/Down. Tab is the correct inter-field navigation key.

## Files Changed

- `internal/session/session.go` — Added `Type string` to `FormField`
- `internal/session/live.go` — Map `Type` from gert engine's `FormField`
- `internal/interaction/multiform.go` — Boolean handling in Update + View
- `internal/tui/app.go` — Route boolean-containing forms to `MultiFieldFormModel`
- `cmd/gert-tui/runbooks/net-diag.yaml` — `certification_notes.required: false`
