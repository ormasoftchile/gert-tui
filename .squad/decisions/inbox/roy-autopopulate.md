# Decision: Auto-Populate Collector Form Fields from CLI Step Output

**Date:** 2026-05-XX  
**Author:** Roy (Go Developer)  
**Status:** Implemented

## Context

In `net-diag.yaml`, collector steps following CLI steps asked the user to manually paste CLI output into form fields. This was redundant since the TUI had already displayed that output.

## Decision

Add a `from_step` annotation to collector field definitions that instructs the TUI to pre-populate the field with the accumulated stdout of the named CLI step. The engine ignores this annotation; it is a TUI-only concern.

## Approach

**Engine layer (minimal change):**
- Added `FromStep string` (yaml: `from_step`) to `schema.CollectorField` — annotation only, engine does not act on it
- Added `FromStep string` to `input.FormField` — pass-through for PromptProvider implementations
- `collector.go` threads `FromStep` when building `input.FormField`

**TUI layer (main logic):**
- `session.FormField` carries `FromStep string`
- `TUIApp` accumulates stdout per step ID in `stepOutputs map[string]string` via `StepOutputMsg`
- When `FormRequestMsg` arrives, pre-fill `initialValues` map from `stepOutputs` for any field with `FromStep` set
- `NewMultiFieldFormModelWithValues` accepts the initial values map; fields without a match start empty

## Alternatives Considered

1. **Use `hint` field to encode `from_step`** — rejected; overloads semantic meaning of `hint`, fragile parsing
2. **Handle entirely in TUI without touching engine** — not feasible because YAML parsing happens in the engine's schema layer; the `from_step` YAML key must be parsed there
3. **Add annotations map to CollectorField** — more general but higher complexity; single `FromStep` field is sufficient for the use case

## Consequences

- Users see CLI output pre-filled in collector form fields; they can edit before submitting ("confirm/edit" UX)
- `from_step` is safely ignored by the terminal/non-TUI `PromptProvider` implementations
- The pattern is extensible: other fields (e.g. `from_var`) can be added using the same approach
- `SingleFieldModel` (single-field forms) was not updated as it is not used in the auto-populate pattern; can be added if needed
