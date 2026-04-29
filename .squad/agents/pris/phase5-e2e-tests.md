# Phase 5 E2E Test Implementation Notes

## Overview
Created the Phase 5 E2E test infrastructure for gert-tui. Tests validate full runbook execution against net-diag.yaml with auto-answered prompts.

## Test Files Created

### 1. `internal/e2e/runner.go` (TUITestRunner harness)
```go
// Fluent API for E2E testing
runner := e2e.NewTUITestRunner(t, "path/to/runbook.yaml").
    AnswerChoice("all_pass").
    AnswerForm(map[string]any{
        "certification_notes": "All checks passed",
        "deployment_approved": "yes",
        "certifier_name": "Pris",
    })
app := runner.Run()
```

**Current Status:** STUB IMPLEMENTATION
- `autoAnswerSession.runEngine()` emits `RunCompletedMsg` after 100ms
- Does NOT run the real gert engine
- Tests pass but don't validate actual runbook execution

**Roy's Integration Tasks:**
1. Import `github.com/ormasoftchile/gert/pkg/run`
2. Replace `runEngine()` stub with real engine:
   ```go
   handle, err := run.Start(ctx, s.runbookPath)
   if err != nil {
       s.msgs <- session.RunFailedMsg{Reason: err.Error()}
       return
   }
   ```
3. Drain `handle.Events()` channel
4. Translate `engine.Event` → `session.*Msg` (copy pattern from `internal/session/live.go`)
5. Implement `Respond()` method to auto-answer prompts:
   - Choice: `{Kind: "choice", Selected: []string{s.choiceAnswer}}`
   - Form: pop from `s.formAnswers`, send `{Kind: "form", Values: formMap}`

### 2. `internal/e2e/tui_e2e_test.go` (5 test scenarios)

| Test | Branch Path | Forms | Description |
|------|-------------|-------|-------------|
| `TestE2E_NetDiag_AllPass` | all_pass | 1 | Happy path: all checks pass → final-certification |
| `TestE2E_NetDiag_DnsFail` | dns_fail | 2 | DNS diagnostics → dns-evidence + final-certification |
| `TestE2E_NetDiag_RoutingFail` | routing_fail | 2 | Routing diagnostics → routing-evidence + final-certification |
| `TestE2E_NetDiag_TlsFail` | tls_fail | 2 | TLS/proxy diagnostics → tls-evidence + final-certification |
| `TestE2E_NetDiag_FinalCertification` | all_pass | 1 | Validates final certification form capture |

## Runbook Branch Mapping

From `cmd/gert-tui/runbooks/net-diag.yaml`:

### Common Path (all branches)
1. `dns-check` (cli) — nslookup github.com
2. `internet-check` (cli) — ping -c 3 8.8.8.8
3. `https-check` (cli) — curl -sI https://github.com
4. `check-status` (choice) — 4 options: all_pass, dns_fail, routing_fail, tls_fail

### Branch: all_pass
```
→ port-check (cli) — netstat -an | grep LISTEN | head -10
→ final-certification (collector) — 3 fields
```

### Branch: dns_fail
```
→ dns-resolver-check (cli) — cat /etc/resolv.conf
→ alt-dns-test (cli) — nslookup github.com 1.1.1.1
→ dns-evidence (collector) — 2 fields:
   - dns_config (text, required, multiline)
   - alt_dns_result (text, required, multiline)
→ final-certification (collector) — 3 fields
```

### Branch: routing_fail
```
→ traceroute-check (cli) — traceroute -m 10 -w 2 8.8.8.8
→ default-gateway (cli) — netstat -nr | grep default
→ routing-evidence (collector) — 2 fields:
   - traceroute_output (text, required, multiline)
   - gateway_config (text, required)
→ final-certification (collector) — 3 fields
```

### Branch: tls_fail
```
→ ssl-check-include (include) — include: ssl-check.yaml
→ proxy-check (cli) — env | grep -i proxy
→ tls-evidence (collector) — 1 field:
   - proxy_config (text, optional, multiline)
→ final-certification (collector) — 3 fields
```

### Final Certification Form (all branches end here)
```yaml
id: final-certification
type: collector
fields:
  - name: certification_notes  # text, required, multiline
  - name: deployment_approved  # boolean, required
  - name: certifier_name       # text, required
```

## Critical Implementation Details

### Form Field Names Must Match YAML Exactly
```go
// ✅ CORRECT — uses YAML field.name values
AnswerForm(map[string]any{
    "dns_config":     "nameserver 192.168.1.1",
    "alt_dns_result": "Server: 1.1.1.1\n...",
})

// ❌ WRONG — uses field.label values (will fail validation)
AnswerForm(map[string]any{
    "DNS resolver config": "nameserver 192.168.1.1",
    "Result from alternate DNS test": "Server: 1.1.1.1\n...",
})
```

### Choice Values Must Match YAML Exactly
```yaml
# From net-diag.yaml check-status step
options:
  - label: "Yes, all passed"
    value: "all_pass"    # ← Use THIS in AnswerChoice()
```

```go
// ✅ CORRECT
AnswerChoice("all_pass")

// ❌ WRONG
AnswerChoice("Yes, all passed")  // This is the label, not the value
```

### Tests Tolerate CLI Step Failures
- CLI tools (`nslookup`, `ping`, `curl`, `traceroute`) may not be available in test environments
- Engine emits `step/failed` events gracefully (non-zero exit codes are expected)
- Tests verify runbook COMPLETES, not that CLI steps SUCCEED
- Branch logic handles failures (user selects appropriate branch via choice prompt)

### Auto-Answer Queue for Multiple Forms
Some branches have 2 forms:
```go
// dns_fail branch: 2 forms (dns-evidence + final-certification)
runner.
    AnswerChoice("dns_fail").
    AnswerForm(/* dns-evidence fields */).
    AnswerForm(/* final-certification fields */)
```

Auto-answer session must maintain a FIFO queue:
1. First `FormRequestMsg` → pop form answer #1
2. Second `FormRequestMsg` → pop form answer #2

## Test Execution

### Run All E2E Tests
```bash
cd /Volumes/Projects/gert-tui
go test ./internal/e2e/... -v -race -count=1 -timeout 120s 2>&1
```

### Expected Output (with stub)
```
=== RUN   TestE2E_NetDiag_AllPass
--- PASS: TestE2E_NetDiag_AllPass (0.10s)
=== RUN   TestE2E_NetDiag_DnsFail
--- PASS: TestE2E_NetDiag_DnsFail (0.11s)
=== RUN   TestE2E_NetDiag_RoutingFail
--- PASS: TestE2E_NetDiag_RoutingFail (0.11s)
=== RUN   TestE2E_NetDiag_TlsFail
--- PASS: TestE2E_NetDiag_TlsFail (0.10s)
=== RUN   TestE2E_NetDiag_FinalCertification
--- PASS: TestE2E_NetDiag_FinalCertification (0.10s)
PASS
ok      github.com/ormasoftchile/gert-tui/internal/e2e  1.710s
```

### After Roy's Integration (with real engine)
- Tests will take 5-15 seconds each (real CLI execution)
- CLI steps may fail (tools missing) — tests should still pass
- Run status should be "completed" for all paths
- No infrastructure errors (panics, type mismatches)

## Phase 5 Gate Criteria

- ✅ 5 E2E test scenarios written
- ✅ All 5 tests compile and pass with stub harness
- ⏳ Tests validate actual runbook execution (blocked on Roy)
- ⏳ Tests handle all 4 branch paths (blocked on Roy)

## Next Steps for Roy

1. **Review harness API**: Ensure `TUITestRunner` API meets your needs
2. **Integrate real engine**: Replace `runEngine()` stub with `run.Start()` call
3. **Test against real runbook**: Verify all 5 tests pass with actual engine execution
4. **Handle edge cases**: Missing CLI tools, context cancellation, invalid form values
5. **Document findings**: Update `internal/e2e/README.md` with integration notes

## Questions for Roy

1. Should `autoAnswerSession` use `internal/session/live.go` event translation logic directly, or duplicate it?
2. How should the harness handle missing CLI tools (nslookup, ping, curl)? Gracefully skip or fail test?
3. Should we add more E2E tests for edge cases (invalid choice values, missing form fields, context timeout)?
4. Should `AnswerForm()` validate field names against the runbook schema, or let the engine fail?

---
**Author:** Pris (Tester)
**Date:** 2026-04-30
**Status:** STUB IMPLEMENTATION — Tests pass, real engine integration pending
