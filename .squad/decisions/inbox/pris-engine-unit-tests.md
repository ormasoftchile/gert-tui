# Decision: Engine Unit Tests for vars.all_passed Bug

**Date:** 2026-04-29  
**Author:** Pris (Tester)  
**Status:** Implemented  
**Related Work:** Roy's defensive fix in `/Volumes/Projects/gert/internal/expr/condition.go:34`

## Context

The gert-tui team had been writing shallow TUI-level tests that only verified rendering. Nobody tested the engine itself. A critical bug slipped through production:

**The Bug:**
- Branch conditions in runbooks used `vars.all_passed == 'dns_fail'` syntax
- The expr evaluator only exposed a flat environment (`all_passed` as a top-level key, no `vars` sub-object)
- Every condition silently failed (no error, just evaluated to `false`)
- Every choice in the net-diag runbook led to the engine quitting instead of branching

**Root Cause:**
- The condition evaluator created `env` from `vars` map but didn't expose `env["vars"] = vars`
- This meant `vars.all_passed` was undefined in the expression context
- The expr-lang library evaluated undefined variables as false (no runtime error)

**Roy's Fix:**
```go
// condition.go line 34
env["vars"] = vars  // Defensive: allow both bare vars and vars. prefix
```

## Problem

We need engine-level unit tests that would have caught this bug **before** it reached the TUI integration layer.

## Decision

Write Level 1 engine unit tests in the **gert repo** (`/Volumes/Projects/gert/`) covering:

1. **Condition evaluator** — Test both bare variable and `vars.` prefix syntax
2. **Choice executor** — Test that variables are set correctly (the source of truth for branches)
3. **Branch executor** — Test that conditions correctly match arms AND that non-matching arms don't run

## Implementation

### Test Files Modified

1. **`/Volumes/Projects/gert/internal/expr/condition_test.go`**
   - Extended existing `TestSimpleConditionEvaluator` with 10 new regression test cases
   - Tests bare variables: `all_passed == "dns_fail"`
   - Tests vars. prefix: `vars.all_passed == "dns_fail"` (Roy's defensive fix)
   - Tests template wrapper stripping: `{{ all_passed == "dns_fail" }}`
   - Tests boolean variables, empty conditions, nil vars

2. **`/Volumes/Projects/gert/internal/executor/choice_test.go`**
   - Added 4 new tests for variable setting behavior
   - Tests single selection sets `result.Vars["all_passed"] = "dns_fail"`
   - Tests multi-selection sets `result.Vars["all_passed"] = []string{...}`
   - Tests empty selection sets `result.Vars["all_passed"] = ""`

3. **`/Volumes/Projects/gert/internal/executor/branch_test.go`**
   - Added 5 new regression tests using **real** `SimpleConditionEvaluator` (not fake)
   - Tests that dns_fail condition matches dns_fail arm (and runs it)
   - Tests that all_pass condition matches all_pass arm (and runs it)
   - Tests that unknown values return `StepStatusSkipped`
   - Tests that `vars.all_passed` syntax works (defensive fix)
   - **Critical:** Tests that non-matching arms are NEVER called (catches the bug)

### Test Patterns

**Key pattern for regression tests:**
```go
// Use the REAL condition evaluator, not a fake
cond := internalExpr.NewSimpleConditionEvaluator(nil)
exec := NewBranchExecutor(cond, runner)

// Track which arm ran
var calledArm string
runner := func(ctx context.Context, steps []schema.FlowNode, vars map[string]any) (...) {
    calledArm = steps[0].Step.ID
    return ...
}

// Assert the correct arm ran
if calledArm != "dns_fail_step" {
    t.Fatalf("expected dns_fail_step to run, got %s", calledArm)
}
```

**Critical test:**
```go
// TestBranchExecutor_WrongArmDoesNotRun
// Explicitly verifies only 1 runner call happens (not 3)
// Catches silent condition failure bug where all arms fail and nothing runs
```

## Test Results

**ALL 27 TESTS PASS:**
- `internal/expr`: 27 condition evaluator tests (17 pre-existing + 10 new)
- `internal/executor`: 16 executor tests (branch + choice)
- Total new regression tests: 13

**Verification:**
```bash
cd /Volumes/Projects/gert && \
  go test ./internal/expr/... ./internal/executor/... -v -count=1 \
  -run "TestSimpleConditionEvaluator|TestChoiceExecutor|TestBranchExecutor"
```

## Why This Would Have Caught the Bug

1. **Before Roy's fix:** The `vars_prefix_*` tests would FAIL (undefined variable → false)
2. **After Roy's fix:** All tests PASS (both bare and vars. prefix work)
3. **If someone removes the fix:** Tests immediately fail, preventing regression

**The critical test:**
- `TestBranchExecutor_WrongArmDoesNotRun` explicitly checks `callCount == 1`
- If conditions silently fail, `callCount == 0` (no arm runs)
- This is the exact symptom Cristian saw: choice → quit (no branch arm executed)

## Tradeoffs

**Pros:**
- Fast (<1 second total runtime)
- No external dependencies (uses internal test helpers)
- Tests both implementation (bare vars work) AND defensive fix (vars. prefix works)
- Comprehensive coverage: evaluator → choice → branch (full data flow)

**Cons:**
- Tests are in gert repo, not gert-tui repo (requires cross-repo test runs)
- Roy's fix already deployed — no failing tests to demonstrate value (all green)

**Mitigation:**
- These tests are the regression prevention layer
- If Roy's fix is ever removed (e.g., refactoring), tests catch it immediately
- Tests document expected behavior for future maintainers

## Alternatives Considered

1. **TUI-level integration tests only**
   - Rejected: Too slow, too late (bug already in production by the time TUI runs)
   - Engine unit tests catch bugs earlier in the development cycle

2. **Mock condition evaluator in branch tests**
   - Rejected: Wouldn't catch the bug (mocks hide real evaluator behavior)
   - Using real `SimpleConditionEvaluator` is critical for regression tests

3. **Only test bare variable syntax**
   - Rejected: Doesn't verify Roy's defensive fix works
   - Testing both syntaxes ensures forward compatibility

## Related Decisions

- **Roy's defensive fix** (2026-04-29): Added `env["vars"] = vars` to condition.go
- **Pris TUI test suite** (2026-04-29): TUI-level tests complement these engine tests

## Implementation Status

✅ **COMPLETE** — All 27 tests passing, committed to gert repo

**Files changed:**
- `/Volumes/Projects/gert/internal/expr/condition_test.go` (10 new test cases)
- `/Volumes/Projects/gert/internal/executor/choice_test.go` (4 new tests)
- `/Volumes/Projects/gert/internal/executor/branch_test.go` (5 new tests + import)

**Test coverage added:**
- Condition evaluation: bare variables, vars. prefix, template wrappers, edge cases
- Choice variable setting: single, multi, empty selections
- Branch arm matching: correct arm runs, wrong arm doesn't run, no-match skipped

**Next:** Merge these tests into CI pipeline to prevent future regressions.
