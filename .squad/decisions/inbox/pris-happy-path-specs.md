# Decision: Happy-Path Spec Strategy for Modal-Over-Output Bug

**Author:** Pris  
**Date:** 2026-04-30  
**Status:** Proposed  

## Context

Cristian discovered that the `check-status` choice prompt renders as a full-screen modal overlay (via `lipgloss.Place()` in `app.go:View()`), completely hiding the step list and output panel. Rachael is fixing the underlying UX bug. We need specs that:

1. Cover the full interactive user journey (not just binary startup)
2. Will **fail** on the current code to surface the bug in CI
3. Will **pass** after Rachael's fix

## Decision: Write Bug-Catching Tests as Normal Failing Assertions

Bug-catching tests are written as ordinary `test()` cases (not `test.fail()`). They assert the **desired post-fix state** — that the step list / status bar content is co-visible with the prompt. On the current code they will time out and fail in CI.

Rationale:
- `test.fail()` marks a test as "expected to fail" — it passes in CI when broken and fails when fixed. That's backwards for our goal of tracking Rachael's fix.
- Normal assertions that fail show up as CI failures, creating a clear signal that the bug exists.
- When Rachael's fix lands, the tests naturally turn green.

## Decision: 3-Second Timeout on Co-Visibility Assertions

Bug-catching assertions use `{ timeout: 3000 }` instead of the global 30s default. Rationale: once the choice modal is active the step list will never reappear (under current code), so waiting 30s is wasteful and slows CI.

## Decision: Test Fixture for Failed-Step Coverage

`tui-tests/fixtures/fail-first-step.yaml` provides a minimal runbook with `run: "false"` to reliably trigger the ✗ icon without depending on network conditions (which could cause non-determinism in the net-diag runbook).

## Files Created

- `tui-tests/specs/happy-path.spec.ts` — 7 tests, 1 expected to fail
- `tui-tests/specs/prompt-interaction.spec.ts` — 9 tests, 1 expected to fail  
- `tui-tests/specs/step-tracking.spec.ts` — 7 tests, 1 expected to fail
- `tui-tests/fixtures/fail-first-step.yaml` — test fixture runbook

**Total new tests:** 23 (3 expected to fail until Rachael's fix)
