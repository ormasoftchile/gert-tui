## Zhora Review — auto-populate feature

**Date:** 2026-05-01 (session 2)
**Feature:** Auto-populate collector form fields from preceding CLI step output (`from_step`)

### Tests Examined:
- `internal/tui/integration_test.go` → `TestTUI_CollectorAutoPopulatesFromStepOutput` (new)
- `internal/tui/app_test.go` → existing suite (13 tests, all passing)
- `internal/tui/testing.go` → `GetActiveFormFieldValue`, `GetStepOutputStr` accessors
- `internal/interaction/multiform.go` → `NewMultiFieldFormModelWithValues`, `FieldValue`
- `internal/tui/app.go` → `FormRequestMsg` handler (lines 170–185)

### Criteria Check:
- [x] **Test exists and is real (no ForceRespond bypass)** — `TestTUI_CollectorAutoPopulatesFromStepOutput` exists at line 288 of `integration_test.go`. No `ForceRespond()` call anywhere in `integration_test.go`. Drives `drainUntil` → `app.Update(msg)` → `GetActiveFormFieldValue` through the real `MultiFieldFormModel.FieldValue()` accessor. Full path: `FakeSession.Msgs()` → `app.Update(StepOutputMsg)` → `app.Update(FormRequestMsg)` → `NewMultiFieldFormModelWithValues` → `FieldValue`.
- [x] **All tests pass (3 runs, race)** — All 5 packages green across 3 consecutive `-race -count=1` runs. No flakes, no data races detected.
- [x] **net-diag.yaml has `from_step` annotations** — `dns-evidence` fields annotated (`dns_config → dns-resolver-check`, `alt_dns_result → alt-dns-test`). `routing-evidence` annotated (`traceroute_output → traceroute-check`, `gateway_config → default-gateway`). `tls-evidence` annotated (`proxy_config → proxy-check`). All three evidence collectors covered.
- [x] **No regression** — Pre-existing `app_test.go` tests (13 tests) all pass across 3 runs. `internal/e2e`, `internal/interaction`, `internal/session`, `cmd/gert-tui` packages all clean.
- [x] **Binary builds** — `go build -o gert-tui-bin ./cmd/gert-tui/` exits 0.

### Findings:
- The auto-populate path in `app.go` (lines 170–185) correctly accumulates `StepOutputMsg` into `m.stepOutputs[msg.StepID]` and passes the map into `NewMultiFieldFormModelWithValues` at form creation time. Fields without `FromStep` correctly receive no initial value.
- `GetActiveFormFieldValue` goes through the real `interaction.MultiFieldFormModel.FieldValue()` — not a stub. The test assertion at line 319 directly probes the live form state.
- `final-certification` collector has no `from_step` annotations (it's a post-branch summary). This is correct — there's no preceding CLI step to reference for it.

### VERDICT: ✅ APPROVED

All five criteria satisfied. The auto-populate feature is correctly threaded from YAML → engine → session → TUIApp → form pre-fill, with a real `Update()`-driven test that catches the full stack without any `ForceRespond()` shortcuts.

**Commit message to use:**

```
feat: auto-populate collector form fields from preceding CLI step output

- YAML parser: FromStep field on FormField struct
- Engine: threads FromStep through Field into FormRequestMsg
- TUIApp: accumulates StepOutputMsg per StepID in stepOutputs map
- FormRequestMsg handler: builds initialValues from FromStep annotations
- NewMultiFieldFormModelWithValues: pre-fills fields from initialValues
- net-diag.yaml: from_step annotations on dns-evidence, routing-evidence, tls-evidence
- TestTUI_CollectorAutoPopulatesFromStepOutput: real Update()-driven test, no ForceRespond

Co-authored-by: Copilot <223556219+Copilot@users.noreply.github.com>
```
