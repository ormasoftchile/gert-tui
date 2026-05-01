# Decision: Focus navigation test approach

**Date:** 2026-05-xx  
**Author:** Pris  
**Status:** Proposed

## Context

Roy is adding `FocusStep`, `UnfocusStep`, `GetFocusedOutput` to `TUIApp` in `internal/tui/testing.go`. Pris owns the tests that call those methods.

## Decision

Tests are written ahead of Roy's implementation (compile-gated). This is intentional — it lets both work in parallel and the test file acts as a contract specification for Roy's API surface.

## Consequences

- `TestE2E_PostCompletionNavigation` will not compile until Roy's `testing.go` changes land.
- Once Roy's changes land, run `go test ./internal/e2e/... -run TestE2E_PostCompletionNavigation` to validate the full flow.
- The nav-test runbook (`/Volumes/Projects/gert/examples/nav-test/nav-test.runbook.yaml`) is a shared fixture — do not modify it without updating the E2E test expectations.
