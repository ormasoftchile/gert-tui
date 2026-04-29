# Zhora — History

## Project Context
- **Repo:** ormasoftchile/gert-tui
- **Description:** Standalone TUI diagnostic runner — bubbletea UI over gert v2 engine
- **Stack:** Go, bubbletea, lipgloss, go:embed, YAML runbooks
- **User:** Cristian

## Critical facts learned on day 1

### The label/value bug (root cause of all prior failures)
`live.go` was storing `opt.Label` in `ChoiceRequestMsg.Options`. The `ChoiceModel` was then submitting that label in `Selected[0]`. The engine received `"DNS failed"` but the branch condition checked `all_passed == 'dns_fail'` — no match, no branch fired.

**The fix:** `ChoiceOption{Label, Value}`. View displays Label. `DoneMsg` sends Value.

**The lesson:** E2E tests using `ForceRespond()` bypass the entire interaction layer and cannot catch this class of bug. Every test must drive through `app.Update(tea.KeyMsg)`.

### The test gap that hid the bug
`internal/e2e/tui_e2e_test.go` used `runner.ForceRespond()` which calls `sess.Respond()` directly, skipping `ChoiceModel`, `MultiFieldFormModel`, and all interaction code. These tests proved the engine works. They proved nothing about the UI.

### Key files
- `internal/interaction/choice.go` — ChoiceModel, must submit Value not Label
- `internal/interaction/multiform.go` — MultiFieldFormModel, Tab navigation
- `internal/session/session.go` — ChoiceOption{Label, Value} type
- `internal/session/live.go` — translates engine prompts to tea.Msg
- `internal/tui/app.go` — routes session msgs to interaction models
- `cmd/gert-tui/runbooks/net-diag.yaml` — primary test runbook, 4 branches

### net-diag.yaml choice values (exact, for assertions)
- `"all_pass"`, `"dns_fail"`, `"routing_fail"`, `"tls_fail"`
- Branch condition: `all_passed == 'dns_fail'` (expr-lang, not Go template)

## Learnings

---

## Zhora Review — 2026-05-01 (Roy's integration_test.go + bug fixes)

### Tests Examined:
**integration_test.go (new):**
- `TestTUI_ChoiceSubmitsValue_NotLabel`
- `TestTUI_FormSubmitsAllFields`
- `TestTUI_ChoiceThenForm_FullFlow`

**app_test.go (existing, `[]string` → `[]session.ChoiceOption` fixes):**
- `TestApp_ShowsChoiceModelWhenPrompted`
- `TestApp_SubmittingInteractionRespondsToSession`
- `TestApp_FullDnsFailFlow`
- (+ 10 other pre-existing tests — all passing)

### Criteria Check:
- [x] Real Update() loop (no ForceRespond bypass) — `drainUntil` discards cmds; all keypresses go through `app.Update(tea.KeyMsg)`; no `ForceRespond()` call found in integration_test.go
- [x] Label/value regression test present and correct — `TestTUI_ChoiceThenForm_FullFlow` uses Down+Enter on options with distinct Label/Value and asserts `Selected[0] == "dns_fail"` (value, not label); `TestTUI_ChoiceSubmitsValue_NotLabel` also asserts this with Enter-only
- [x] Form Name-keyed values test present and correct — `TestTUI_FormSubmitsAllFields` uses `Name: "notes"` / `Label: "Notes"` and asserts `Values["notes"] == "test note"`; `singlefield.go:63` confirmed as `map[string]any{m.name: m.value}` (uses `.name` not `.label`)
- [x] All tests pass (3 runs) — Run 1: all 5 packages OK; Run 2: all 5 OK; Run 3: all 5 OK
- [x] No flakiness — 3/3 clean (race detector enabled, -count=1 each run)

### Findings:
- `drainUntil` correctly discards the cmd returned from `app.Update(sessionMsg)` — the prior hang bug is fixed
- `singlefield.go` now uses `m.name` as the map key (Roy's fix is correct and regression-tested)
- `TestTUI_ChoiceSubmitsValue_NotLabel` only presses Enter (not Down+Enter), but selects index 0 which has a distinct Label≠Value pair — still exercises the regression. `TestTUI_ChoiceThenForm_FullFlow` covers Down+Enter explicitly
- `ForceRespond()` exists in `testing.go` as a helper but is NOT used in `integration_test.go` — clean separation
- No test uses `t.Skip`, no flakes detected across 3 race-enabled runs

### VERDICT: ✅ APPROVED

All three integration tests drive the real `TUIApp.Update()` loop with `tea.KeyMsg` events. The label/value regression is covered by distinct Label/Value pairs with value assertions. The `SingleFieldModel` Name-key fix is correct and regression-tested. Three consecutive race-enabled runs, all packages green. 

**Next step:** Rebuild the binary (`go build ./cmd/gert-tui/`) and commit with message:

```
fix: regression tests for label/value bug + SingleFieldModel Name key fix

- integration_test.go: 3 real Update()-driven tests (no ForceRespond)
- TestTUI_ChoiceSubmitsValue_NotLabel: asserts Selected[0] == value not label
- TestTUI_FormSubmitsAllFields: asserts Values["name"] not Values["label"]
- TestTUI_ChoiceThenForm_FullFlow: full Down+Enter sequence, 2-response assertion
- singlefield.go: use field.Name (not field.Label) as Values map key
- drainUntil: discard cmd from session msgs to prevent goroutine hang

Co-authored-by: Copilot <223556219+Copilot@users.noreply.github.com>
```

---

## Zhora Review — 2026-05-01 (Roy's auto-populate feature)

### Tests Examined:
- `internal/tui/integration_test.go` → `TestTUI_CollectorAutoPopulatesFromStepOutput` (new)
- `internal/tui/app_test.go` → existing suite (13 tests, all passing)
- `internal/tui/testing.go` → `GetActiveFormFieldValue`, `GetStepOutputStr` accessors
- `internal/interaction/multiform.go` → `NewMultiFieldFormModelWithValues`, `FieldValue`
- `internal/tui/app.go` → `FormRequestMsg` handler (lines 170–185)

### Criteria Check:
- [x] Test exists and is real (no ForceRespond bypass) — `TestTUI_CollectorAutoPopulatesFromStepOutput` drives the full `Update()` path; zero `ForceRespond()` calls in `integration_test.go`
- [x] All tests pass (3 runs, race) — All 5 packages green, 3/3 runs clean
- [x] net-diag.yaml has `from_step` annotations — dns-evidence, routing-evidence, tls-evidence all annotated
- [x] No regression — all pre-existing tests pass
- [x] Binary builds — `go build` exits 0

### Findings:
- Auto-populate path correctly wired: `StepOutputMsg → stepOutputs[id]` → `FormRequestMsg → NewMultiFieldFormModelWithValues` → `FieldValue`
- `final-certification` collector has no `from_step` — correct, no preceding CLI step to reference
- Test properly distinguishes pre-filled (`captured`) vs empty (`notes`) fields

### VERDICT: ✅ APPROVED

**Commit message:**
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

---

## Zhora Review — boolean field toggle + certification_notes optional

### Tests Examined:
- `TestTUI_BooleanFieldRendersAsToggle` (integration_test.go:339) — full Update() loop
- `TestTUI_BooleanFieldTogglesWithSpace` (integration_test.go:405) — Space toggle via app.Update()
- `TestMultiForm_BooleanFieldDefaultsTrue` (integration_test.go:441) — model-level default check

### Criteria Check:
- [x] Boolean tests are real (no ForceRespond bypass) — `TestTUI_BooleanFieldRendersAsToggle` drives `WindowSizeMsg → drainUntil → sendKey(Down) → sendKey(Enter) → DoneMsg → app.Update(dm)`; `TestTUI_BooleanFieldTogglesWithSpace` uses `sendKey` through `app.Update()`; `TestMultiForm_BooleanFieldDefaultsTrue` directly tests model (explicitly allowed); zero `ForceRespond()` calls in any test
- [x] Boolean submits correct value assertion — `TestTUI_BooleanFieldRendersAsToggle` line 399 asserts `responses[0].Values["deployment_approved"] == "false"` (exact string, after Down arrow toggle)
- [x] 3 runs pass (race) — Run 1: all 5 packages OK; Run 2: all 5 OK; Run 3: all 5 OK; `-race -count=1 -timeout 60s`
- [x] certification_notes is required: false — confirmed at net-diag.yaml line 162: `required: false`
- [x] Binary builds — `go build -o gert-tui ./cmd/gert-tui/` exits 0

### Findings:
- `multiform.go` boolean toggle: Up/Left → "true", Down/Right → "false", Space → XOR toggle. Correct.
- `renderBoolToggle` renders `● Yes ○ No` / `○ Yes ● No` inline selector. UX correct.
- `TestTUI_BooleanFieldRendersAsToggle` exercises full stack: `tea.KeyMsg → TUIApp.Update() → MultiFieldFormModel.Update() → DoneMsg → sess.Respond() → Values["deployment_approved"] == "false"`.
- `TestTUI_BooleanFieldTogglesWithSpace` verifies double-toggle round-trip (false → true) through app.Update().
- `TestMultiForm_BooleanFieldDefaultsTrue` is a fast sanity check; higher-level tests provide real coverage.
- No flakiness across 3 race-enabled runs.

### VERDICT: ✅ APPROVED

**Commit message:**
```
feat: boolean field toggle + certification_notes optional

- multiform.go: boolean field type renders as inline ● Yes ○ No selector
- boolean fields default to "true"; Up/Left=Yes, Down/Right=No, Space=toggle
- net-diag.yaml: certification_notes set to required: false
- TestTUI_BooleanFieldRendersAsToggle: full Update() loop, asserts Values["deployment_approved"] == "false"
- TestTUI_BooleanFieldTogglesWithSpace: Space toggle round-trip via app.Update()
- TestMultiForm_BooleanFieldDefaultsTrue: model-level default verification

Co-authored-by: Copilot <223556219+Copilot@users.noreply.github.com>
```
