# Decision: Spinner Animation Architecture

**Date:** 2026-04-29  
**Author:** Roy  
**Status:** Implemented  
**Phase:** 4 — Step metadata + spinner  

## Context

TUIApp needed an animated spinner to indicate when a step is actively running, replacing the static "▶" icon. The spinner should animate smoothly without blocking the bubbletea event loop or creating unnecessary CPU load.

## Decision

Use `tea.Tick` with a 100ms interval to drive spinner animation via a custom `spinTickMsg` type.

### Implementation Details

1. **Spinner State:**
   - `spinnerFrame int` — current frame index (0-9)
   - `spinning bool` — explicit flag for whether spinner should continue
   - `spinnerFrames []string` — braille dot sequence: `⠋⠙⠹⠸⠼⠴⠦⠧⠇⠏`

2. **Lifecycle:**
   - `StepStartedMsg`: Set `spinning = true`, batch `waitForSessionMsg()` + `spinTick()`
   - `StepCompletedMsg`/`StepFailedMsg`: Set `spinning = false`
   - `spinTickMsg`: Advance frame, return `spinTick()` if still spinning, else `nil`

3. **Rendering:**
   - `renderStepList()`: Check `step.Status == "running"`, use `spinnerFrames[m.spinnerFrame]` instead of static icon

## Alternatives Considered

### 1. Goroutine with time.Ticker
**Rejected:** Breaks bubbletea's single-threaded message model. Requires channel coordination and manual cleanup.

### 2. Infer spinning state from step statuses
**Rejected:** Race condition risk between status updates and spinner ticks. Explicit `spinning` bool is clearer and safer.

### 3. Manual animation via Update() calls
**Rejected:** No mechanism to trigger Update() without external events. `tea.Tick` is the idiomatic bubbletea pattern.

### 4. Static icon (no animation)
**Rejected:** User feedback is less engaging. Animation provides visual confirmation that the system is actively working.

## Rationale

- **100ms tick rate:** Balances smooth animation (10 FPS) vs. CPU usage
- **Braille dots:** Visually lightweight, works in all terminals, culturally neutral
- **Explicit `spinning` bool:** Prevents race conditions, makes lifecycle clear
- **`tea.Batch`:** Allows spinner tick and session wait to run simultaneously

## Impact

- TUIApp gains ~30 LOC for spinner logic
- Zero impact on test suite (all tests still pass with race detector)
- Visual feedback improves user experience during long-running steps
- No breaking changes to session interface or message types

## Trade-offs

**Pros:**
- Clean integration with bubbletea event loop
- No goroutines or manual synchronization
- Easy to disable (just don't set `spinning = true`)

**Cons:**
- 10 tick messages per second per running step (negligible overhead)
- Slightly more complex Update() method

## References

- Bubbletea tick example: https://github.com/charmbracelet/bubbletea/tree/master/examples/spinner
- Braille patterns: https://en.wikipedia.org/wiki/Braille_Patterns
- Related files:
  - `internal/tui/app.go` (spinner implementation)
  - `internal/tui/styles.go` (static icons for comparison)
