# Branch Condition Syntax Fix

**Date:** 2026-04-30  
**Author:** Roy (Go Developer)  
**Status:** Implemented  
**Related Files:**
- `/Volumes/Projects/gert-tui/cmd/gert-tui/runbooks/net-diag.yaml`
- `/Volumes/Projects/gert/internal/expr/condition.go`
- `/Volumes/Projects/gert/internal/expr/condition_test.go`

## Problem

Branch conditions in `net-diag.yaml` used incorrect syntax:
```yaml
condition: "vars.all_passed == 'dns_fail'"
```

The gert expr evaluator builds a **flat environment** from the vars map:
```go
env := make(map[string]any, len(vars))
for key, value := range vars {
    env[key] = value  // key is "all_passed", not "vars"
}
```

When `exprlang.Compile("vars.all_passed == 'dns_fail'", ...)` was called, it failed with **"undefined: vars"** because `vars` is not in the environment — only the individual keys are.

This error propagated through the branch executor, triggering a `run/failed` event, causing the TUI to exit immediately after the user made their choice.

## Root Cause

**Incorrect assumption:** The runbook author assumed `vars` would be available as a namespace in expressions (similar to template syntax like `{{ vars.foo }}`).

**Reality:** The expr evaluator flattens the vars map into the environment, so variables are accessed directly by name (`all_passed`, not `vars.all_passed`).

## Solution

### 1. Fixed net-diag.yaml (4 conditions)
Changed all branch conditions from `vars.variable` to `variable`:
- `vars.all_passed == 'dns_fail'` → `all_passed == 'dns_fail'`
- `vars.all_passed == 'routing_fail'` → `all_passed == 'routing_fail'`
- `vars.all_passed == 'tls_fail'` → `all_passed == 'tls_fail'`
- `vars.all_passed == 'all_pass'` → `all_passed == 'all_pass'`

### 2. Defensive fix in expr evaluator (backward compatibility)
Modified `/Volumes/Projects/gert/internal/expr/condition.go`:
```go
env := make(map[string]any, len(vars)+1)
for key, value := range vars {
    env[key] = value
}
env["vars"] = vars  // Support vars.foo syntax too
```

This change allows **both** syntaxes to work:
- Direct access: `all_passed == 'dns_fail'` ✓ (canonical)
- Qualified access: `vars.all_passed == 'dns_fail'` ✓ (backward compat)

### 3. Added test coverage
Three new test cases in `condition_test.go`:
- `vars.field syntax (backward compat)` — validates `vars.all_passed == "dns_fail"`
- `vars.field numeric` — validates `vars.count > 40`
- `mixed direct and vars. syntax` — validates `vars.status == "ok" && count > 10`

All tests PASS ✓

## Decision

**Canonical syntax for branch conditions:** Use direct variable names.

✅ **Correct:**
```yaml
condition: "all_passed == 'dns_fail'"
```

⚠️ **Supported but discouraged:**
```yaml
condition: "vars.all_passed == 'dns_fail'"
```

**Rationale:**
- Direct access is cleaner, shorter, and matches how the evaluator actually works
- The `vars.` prefix adds no value and creates confusion with template syntax
- The defensive fix ensures existing runbooks won't break, but new runbooks should use direct access

## Verification

1. ✅ Scanned all YAML files — only net-diag.yaml had the issue
2. ✅ `go build ./...` and `go vet ./...` pass in both `gert` and `gert-tui`
3. ✅ All expr tests pass (16 tests, including 3 new backward-compat tests)
4. ✅ All gert-tui tests pass (2 packages)
5. ✅ Zero impact on existing tests — defensive fix is fully backward compatible

## Impact

- **User-visible:** Branch steps in net-diag.yaml will now work correctly instead of failing
- **Developer-visible:** Expression syntax is now documented and tested
- **Backward compat:** Old runbooks using `vars.` syntax will continue to work
- **Forward compat:** Runbook authors can use either syntax (but should prefer direct)

## Lessons Learned

1. **Expression syntax != Template syntax:** Templates use `{{ vars.foo }}`, but expressions use `foo` directly
2. **Defensive design matters:** Adding `env["vars"]` as a fallback prevents future breakage without complexity
3. **Test both syntaxes:** When supporting legacy syntax, always add test coverage for both forms
4. **Scan before fix:** Always grep for similar issues across the codebase before declaring a fix complete
