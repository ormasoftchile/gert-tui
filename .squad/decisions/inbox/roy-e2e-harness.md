# Decision: E2E Test Harness Architecture

**Date:** 2026-04-30  
**By:** Roy (Go Developer)  
**Status:** IMPLEMENTED

## Context

Pris needs to write E2E test scenarios that validate the full TUI stack (gert engine → session layer → TUIApp → interaction models) against real runbooks. Previous test architecture used mock sessions, which didn't catch integration bugs.

## Decision

Build `internal/e2e/TUITestRunner` that:
1. Starts a real gert v2 engine via `pkg/run.Start()`
2. Wires it through `session.LiveSession` and `tui.TUIApp`
3. Auto-answers prompts via scriptable queue instead of simulating keypresses
4. Returns final TUIApp state for assertions

## Implementation

**Core Components:**

1. **TUITestRunner**:
   - Fluent API: `AnswerChoice()`, `AnswerForm()`, `AnswerAck()`, `WithTimeout()`
   - `Run()`: synchronous message loop that drains `sess.Msgs()` and executes Cmds
   - `autoAnswer()`: pops scripted answer from queue when `HasActiveInteraction()` triggers

2. **ForceRespond()** (new TUIApp method):
   - Bypasses interaction model UI (no keypress simulation)
   - Calls `sess.Respond(resp)` to unblock engine
   - Clears `activeInteraction` slot for UI cleanup

3. **GetSteps()** (new TUIApp method):
   - Exposes `[]StepView` for test assertions on step status/count

## Rationale

### Why real engine, not mocks?
Integration bugs (event ordering, prompt blocking, context cancellation) only surface with real engine behavior. Mock sessions would give false confidence.

### Why scripted answers, not keypress simulation?
- Interaction models are black boxes (cursor position, field navigation)
- Keypress simulation is brittle (tests break when UI changes)
- `ForceRespond()` bypasses UI entirely — tests don't care HOW prompts are rendered

### Why synchronous message loop?
- Tests need deterministic execution (no race conditions)
- bubbletea's `tea.NewProgram()` is async and owns the goroutine
- Custom loop gives tests full control over message timing

## Alternatives Considered

1. **Mock Session + Fake Events**: Rejected — doesn't test real engine integration
2. **Keypress Simulation**: Rejected — too brittle, couples tests to UI implementation
3. **Async test runner**: Rejected — race conditions make assertions flaky

## Impact

**For Pris:**
- Can write declarative test scenarios: runbook path + scripted answers → assertions
- Tests catch real integration bugs (not just unit-level logic)
- Test code is simple (no bubbletea internals, no goroutine wrangling)

**For Roy:**
- `ForceRespond()` is test-only API (not exposed to production code)
- No changes to TUIApp production logic (clean separation of concerns)
- E2E package has zero dependencies on internal/tui implementation details

**For Future:**
- E2E harness is extensible (can add `AnswerDecision()`, custom timeout per prompt, etc.)
- Can be reused for benchmarking (measure TUI render performance on real runbooks)

## Example Usage

```go
func TestNetDiagDNSFailPath(t *testing.T) {
    runner := e2e.NewTUITestRunner(t, "../../cmd/gert-tui/runbooks/net-diag.yaml")
    runner.
        AnswerChoice("DNS failed").           // branch to DNS diagnostics
        AnswerForm(map[string]any{            // dns-evidence collector
            "dns_config": "nameserver 8.8.8.8",
            "alt_dns_result": "resolved",
        }).
        AnswerForm(map[string]any{            // final-certification collector
            "certification_notes": "DNS fixed with alternate resolver",
            "deployment_approved": true,
            "certifier_name": "Test Engineer",
        })
    
    app := runner.Run()
    
    require.Equal(t, "completed", app.GetRunStatus())
    
    // Assert DNS diagnostics branch was taken
    steps := app.GetSteps()
    require.Contains(t, stepIDs(steps), "dns-resolver-check")
    require.Contains(t, stepIDs(steps), "alt-dns-test")
}
```

## Risks

1. **Timeout tuning**: Default 30s might be too short for slow CI. Mitigation: tests can override with `WithTimeout()`.

2. **Answer queue mismatch**: If test doesn't queue enough answers, runner fails with clear error. Mitigation: error message shows how many answers were used.

3. **Cmd execution ordering**: bubbletea Cmds must be executed synchronously. Mitigation: `Run()` loop explicitly executes each Cmd before next message.

## Follow-up Work

- [ ] Pris: Write happy path test for net-diag.yaml
- [ ] Pris: Write failure path tests (DNS fail, routing fail, TLS fail)
- [ ] Pris: Add edge case tests (timeout, malformed YAML, engine crash)
- [ ] Pris: Document E2E testing patterns in `.squad/testing-guide.md`

## References

- `internal/e2e/runner.go` — TUITestRunner implementation
- `internal/tui/testing.go` — ForceRespond, GetSteps helpers
- `.squad/agents/roy/history.md` — Phase 5 session notes
