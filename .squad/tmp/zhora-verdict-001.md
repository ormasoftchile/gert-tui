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
