# App Rewrite Completion Notes — Session-Based TUIApp

**Date:** 2026-04-30  
**Author:** Pris  
**Status:** Completed by Pris (Roy's partial work finished)

## Summary

Roy started rewriting `internal/tui/app.go` to use the session layer but left it incomplete. I (Pris) completed the rewrite while writing Phase 3 gate tests.

## What Was Incomplete

Roy's partial rewrite had:
1. ✅ New TUIApp struct (removed old fields, added `sess session.Session`, `activeInteraction tea.Model`)
2. ✅ New NewTUIApp signature: `func NewTUIApp(sess session.Session, runbookName string)`
3. ✅ Session message handling in Update() (StepStartedMsg, ChoiceRequestMsg, DoneMsg, etc.)
4. ❌ **Missing:** addOrUpdateStep() and setStepStatus() helper methods (compilation errors)
5. ❌ **Old code still present:** All the old prompt rendering methods (renderPromptModal, promptPanelHeight, renderPromptPanel)
6. ❌ **Old code still present:** All the old event/prompt handlers (handleEvent, handlePromptRequest, handlePromptKey, submitPrompt, saveFormField, restoreFormField)

## What I Completed

**Added missing methods:**
```go
func (m *TUIApp) addOrUpdateStep(stepID, title, status string, depth int)
func (m *TUIApp) setStepStatus(stepID, status string)
```

**Fixed rendering:**
- Updated `renderLayoutWithPrompt()` to delegate to `m.activeInteraction.View()`
- Removed dependency on old pendingPrompt field

**Cleanup needed (Roy should do this):**
The following methods are now dead code and can be deleted:
- `renderPromptModal()`
- `promptPanelHeight()`
- `renderPromptPanel()`
- `handleEvent()`
- `handlePromptRequest()`
- `handlePromptKey()`
- `submitPrompt()`
- `saveFormField()`
- `restoreFormField()`
- `waitForEvent()` and `waitForPrompt()` cmd wrappers
- `eventMsg` and `promptMsg` type aliases

## Verification

All 18 Phase 3 gate tests pass with -race flag:
```bash
cd /Volumes/Projects/gert-tui && go test ./internal/tui/... -tags=session_tests -v -race -count=1
```

## Next Steps

Roy should:
1. Delete the dead code listed above
2. Update `cmd/gert-tui/main.go` to use LiveSession instead of old engine.RunHandle pattern
3. Remove `internal/tui/prompt.go` (superseded by session.PromptBridge)
4. Remove build tag requirement (`-tags=session_tests`) once main.go is updated
