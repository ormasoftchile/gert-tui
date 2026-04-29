# Decision: Branch Execution Test Coverage

**Date:** 2026-04-30  
**Author:** Pris (Tester)  
**Status:** Proposed  
**Context:** Critical branch execution bug was not caught by existing test suite

## Problem

The team had a critical bug that went undetected:

```yaml
# net-diag.yaml (BROKEN)
branches:
  - condition: "vars.all_passed == 'dns_fail'"  # ❌ vars.all_passed doesn't exist
```

**What happened:**
- The branch condition failed at compile time in the expr evaluator
- The branch executor errored silently
- The engine quit
- The TUI exited
- **Every choice selection led to "runbook finishes" regardless of user input**

**What existing tests checked:**
- ✓ Does the choice prompt appear?
- ✓ Can you navigate the choices with arrow keys?
- ✓ Is the step list visible while prompt is shown?

**What NO test checked:**
- ✗ Does selecting a choice actually run the correct branch steps?
- ✗ Do branch steps appear as completed in the step list?
- ✗ Do unselected branches NOT run?

## Decision

**All future runbooks with branch steps MUST have tests that verify:**

1. **Correct branch runs** — After selecting a choice, the correct branch steps execute and appear as completed
2. **Wrong branches don't run** — Unselected branch steps do NOT appear in the step list
3. **Branch convergence** — Steps after the branch execute for all paths

## Implementation

### Files Created

1. **`tui-tests/specs/branch-execution.spec.ts`** (14 tests)
   - Tests against real net-diag.yaml with actual CLI commands
   - Verifies all 4 branch arms: dns_fail, all_pass, routing_fail, tls_fail
   - Includes negative tests (wrong branches don't run)
   - Performance smoke test (branch completes in under 30s)

2. **`tui-tests/fixtures/branch-test.yaml`**
   - Minimal fixture for fast, deterministic testing
   - 3 branches with simple echo commands (<1s each)
   - No network dependencies

3. **`tui-tests/specs/branch-fixture.spec.ts`** (11 tests)
   - Fast feedback loop for TDD (completes in <10s)
   - Tests branch execution logic in isolation
   - Verifies correct/wrong branch behavior for all 3 paths

### Test Patterns

**Critical assertion:** Always verify branch steps appear in the step list after selection:

```typescript
// ❌ INSUFFICIENT (existing tests)
await expect(
  terminal.getByText("Did all three checks pass?", { full: true })
).toBeVisible();

// ✅ REQUIRED (new tests)
terminal.keyDown(); // Navigate to "DNS failed"
terminal.submit();  // Select choice

// VERIFY THE BRANCH STEP ACTUALLY RUNS
await expect(
  terminal.getByText("dns-resolver-check", { full: true, strict: false })
).toBeVisible({ timeout: 10000 });
```

**Negative assertion:** Verify wrong branches don't run:

```typescript
// Select all_pass
terminal.submit();

// Wait for final form (proof we advanced)
await expect(
  terminal.getByText("Network diagnostic certification", { full: true })
).toBeVisible({ timeout: 25000 });

// dns-resolver-check should NOT appear (it's in dns_fail branch)
const buffer = terminal.getViewableBuffer();
const hasDnsResolver = buffer.some((row: string[]) =>
  row.join("").includes("dns-resolver-check")
);
expect(hasDnsResolver).toBe(false);
```

## Rationale

1. **User impact:** When branches fail silently, users think the runbook is broken
2. **Debugging cost:** Without these tests, branch bugs require manual TUI testing
3. **Regression prevention:** If branch conditions break again, tests FAIL immediately
4. **Fast feedback:** Fixture tests complete in <10s for rapid iteration
5. **Real-world validation:** net-diag tests verify actual CLI behavior

## Constraints

**Timeouts:** Real CLI steps (dns, traceroute) need generous timeouts:
- Choice prompt appearance: 20s (waits for 3 CLI steps to complete)
- Branch step execution: 10-15s (most CLI commands)
- Slow commands (traceroute): 25-30s

**Fixture vs Real:** Use BOTH for comprehensive coverage:
- Fixture tests: Fast feedback, TDD workflow, branch logic verification
- net-diag tests: Real-world behavior, integration coverage, full user journey

## Consequences

**Positive:**
- Branch execution bugs caught immediately by CI
- Developers can confidently modify branch conditions
- Test suite exercises actual user workflows (choice → branch → form)

**Negative:**
- net-diag tests take 30-60s to run (real network commands)
- Tests may be flaky if network is unreliable (use retries in CI)

**Mitigation:**
- Run fixture tests first for fast feedback (10s)
- Run net-diag tests in CI only or with retries
- Consider adding `--offline` mode to net-diag for deterministic testing

## Alternatives Considered

1. **Unit test the branch executor in Go**
   - ✓ Fast, deterministic
   - ✗ Doesn't verify TUI rendering of branch steps
   - ✗ Doesn't catch integration issues between engine + TUI

2. **Manual testing only**
   - ✓ No test maintenance cost
   - ✗ Slow, requires human tester for every change
   - ✗ Doesn't prevent regressions

3. **Only test one branch arm**
   - ✓ Faster test suite
   - ✗ Doesn't catch condition typos in unselected branches
   - ✗ Insufficient coverage for critical runbooks

**Decision:** Use all three approaches — unit tests (existing), fixture e2e tests (fast), real runbook e2e tests (thorough)

## Review Notes

**For Roy (fixing the bug):**
- These tests will FAIL until branch conditions are fixed
- After fix, all 25 branch tests (14 net-diag + 11 fixture) should PASS

**For future runbook authors:**
- If your runbook has a branch step, copy the test pattern from branch-execution.spec.ts
- At minimum, test one branch arm end-to-end (choice → branch step → next step)
- For critical runbooks, test all branch arms + negative cases

## TypeScript Validation

Ran `npx tsc --noEmit` from tui-tests/:
- ✅ branch-execution.spec.ts passes type checking
- ✅ branch-fixture.spec.ts passes type checking
- ⚠️  2 pre-existing errors in prompt-interaction.spec.ts (lines 103, 107) — unrelated to this work

## Related Decisions

- 2026-04-29: Layer 6 tui-test framework choice
- 2026-04-29: TUI-Test fixes (case sensitivity, async timing)
- 2026-04-30: Happy-path & interaction spec suite
