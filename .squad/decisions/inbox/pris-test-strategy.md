# Test Strategy for gert-tui

**Author:** Pris  
**Date:** 2026-04-28  
**Status:** Proposed

## Summary

This document outlines the test strategy for gert-tui v0, covering what's tested, what's deferred, and rationale.

## What's Tested (v0)

### 1. TUIPromptProvider (internal/tui/prompt_test.go)

**Coverage:**
- Channel-based request/response bridge between gert engine and bubbletea
- Each prompt method (PromptChoice, PromptDecision, PromptForm) sends correct request type
- Methods block until response is received
- Context cancellation propagates correctly

**Why:** This is the core integration point between gert's synchronous prompt API and bubbletea's async event loop. Broken bridge = broken UX.

**Pattern:** Goroutine-based tests that verify channel communication without requiring a real terminal.

### 2. TUIApp Event Handling (internal/tui/app_test.go)

**Coverage:**
- Window resize updates app dimensions
- Engine events update internal state correctly:
  - step/started → status="running"
  - step/completed → status="completed"
  - step/failed → status="failed"
  - step/skipped → status="skipped"
  - step/output → captured in output buffer
  - run/failed → run status="failed"
  - run/completed → run status="completed"

**Why:** Event handling drives the entire TUI rendering. Broken event handling = TUI shows stale/wrong data.

**Pattern:** Call Update() directly with event messages, inspect returned model state. No terminal I/O required.

### 3. Embedded Assets (internal/embed/embed_test.go)

**Coverage:**
- Runbook YAML files are embedded in binary
- Files are readable from embed.FS
- YAML is syntactically valid
- Required schema fields (version, name, steps) are present

**Why:** go:embed is compile-time — if it breaks, the binary won't run. These tests catch that early.

**Pattern:** fs.ReadDir, fs.ReadFile, yaml.Unmarshal.

## What's NOT Tested (v0)

### 1. Full rendering output
**Why deferred:** Bubbletea rendering is integration-tested in bubbletea itself. We test state updates, not lipgloss string output. Visual regressions would require golden files or snapshot testing, which is overkill for v0.

**Alternative:** Manual QA in a real terminal during development.

### 2. Keyboard input handling
**Why deferred:** Requires simulating tea.KeyMsg sequences (arrow keys, enter, etc.). This is brittle and hard to maintain. The logic is simple enough to verify manually.

**Alternative:** Manual QA for prompt navigation, field input, etc.

### 3. RunHandle.Next() goroutine coordination
**Why deferred:** Testing goroutine coordination requires careful synchronization and is prone to flakes. The pattern (channel-based event loop) is well-established in bubbletea apps.

**Alternative:** Integration tests in gert-tui e2e tests (future).

### 4. gert engine integration
**Why deferred:** gert has its own test suite. We test the *interface* (PromptProvider, Event handling), not the engine itself.

**Alternative:** E2E tests with real runbooks (future).

### 5. Cross-compilation and binary size
**Why deferred:** CI/CD concern, not unit test concern.

**Alternative:** Build matrix in CI (future).

## Test Helpers

- **testhelper_test.go**: Fake RunHandle for isolated TUIApp testing
- **testing.go**: IsImplemented() flag + test-only accessor methods
- **Skip guards**: Tests skip if IsImplemented() returns false

## Running Tests

```bash
# All tests
go test ./...

# Specific package
go test ./internal/tui
go test ./internal/embed

# With coverage
go test -cover ./...
```

## Future Improvements

1. **E2E tests**: Run gert-tui binary against test runbooks, verify output
2. **Golden file tests**: Capture rendered output for regression detection
3. **Performance tests**: Ensure TUI handles large step lists (100+ steps) without lag
4. **Integration with gert test suite**: Verify gert-tui works with all gert step types

## Decision Rationale

**Why focus on unit tests?**
- Fast, deterministic, no flakes
- Easy to debug failures
- Can run in CI without terminal emulation
- Cover the critical integration points (prompt bridge, event handling)

**Why skip rendering tests?**
- High maintenance burden (golden files break on lipgloss updates)
- Low signal-to-noise ratio (most rendering bugs are visual, not logic bugs)
- Manual QA is more effective for UX validation

**Why test embedded assets?**
- go:embed failures are silent at compile time if files are missing
- Broken embeds = binary doesn't run
- Fast, deterministic, high signal
