# Decision: TUI Integration Test Pattern — drainUntil and No ForceRespond

**Date:** 2026-05-XX  
**Author:** Roy (Go Developer)  
**Status:** Adopted

---

## Context

After the `ChoiceOption{Label, Value}` refactor (Zhora's work), we needed integration tests
that prove the TUI actually submits the correct Value to the engine — not the display Label.
E2E tests using `ForceRespond()` cannot catch this class of bug.

---

## The `drainUntil` Pattern

Integration tests must drive the real `TUIApp.Update()` loop with `tea.KeyMsg` events.
The session channel is read directly in tests using this helper:

```go
func drainUntil(t *testing.T, app *tui.TUIApp, sess *session.FakeSession,
    cond func(*tui.TUIApp) bool, timeout time.Duration) *tui.TUIApp {
    t.Helper()
    deadline := time.After(timeout)
    for {
        if cond(app) {
            return app
        }
        select {
        case <-deadline:
            t.Fatal("timeout waiting for condition")
            return app
        case msg, ok := <-sess.Msgs():
            if !ok {
                return app
            }
            // CRITICAL: Discard the returned cmd — it's waitForSessionMsg which blocks.
            m, _ := app.Update(msg)
            app = m.(*tui.TUIApp)
        }
    }
}
```

### CRITICAL: Never execute cmds from session message processing

When `app.Update(sessionMsg)` is called with a session message (e.g., `ChoiceRequestMsg`),
the returned `tea.Cmd` is `waitForSessionMsg` — a function that blocks on `<-ch` waiting
for the next message from the session channel.

If you call `cmd()` in test code, it will block forever when the session channel is empty
(all scripted messages consumed). Always **discard** cmds returned from session message updates.

**Only execute cmds returned from key event updates**, because those produce `DoneMsg`
(the interaction completion signal), which must be fed back into `app.Update()` to clear
the active interaction and call `sess.Respond()`.

```go
// Key sends: DO execute the cmd — it may produce a DoneMsg
m, cmd := app.Update(tea.KeyMsg{Type: tea.KeyEnter})
app = m.(*tui.TUIApp)
if cmd != nil {
    result := cmd()
    if dm, ok := result.(interaction.DoneMsg); ok {
        m2, _ := app.Update(dm)
        app = m2.(*tui.TUIApp)
    }
}
```

---

## Why `ForceRespond()` MUST NOT be used for gating purposes

`ForceRespond()` (defined in `internal/tui/testing.go`) calls `sess.Respond()` directly
and sets `activeInteraction = nil`. This completely bypasses:

- `ChoiceModel.Update()` — the code that maps `options[sel].Value` to `Selected[0]`
- `MultiFieldFormModel.Update()` — the code that collects typed text into `Values`
- `SingleFieldModel.Update()` — single-field text collection

Tests using `ForceRespond()` prove the engine responds to answers. They prove **nothing**
about what the UI actually sends. The label/value bug (`opts.Label` submitted instead of
`opts.Value`) survived undetected for multiple sessions precisely because all tests
used `ForceRespond()`.

**Rule:** Integration and unit tests for interaction correctness MUST use real key events.
`ForceRespond()` is acceptable only in E2E tests that intentionally skip interaction UI
and focus purely on engine-level behavior.

---

## Test Structure Template

```go
func TestTUI_SomeInteraction(t *testing.T) {
    script := session.NewScript().
        AskChoice("step1", "Select:", []session.ChoiceOption{
            {Label: "Display Name", Value: "engine_value"},
        })

    fake := session.NewFakeSession(script)
    app := tui.NewTUIApp(fake, "test-runbook")
    m, _ := app.Update(tea.WindowSizeMsg{Width: 120, Height: 40})
    app = m.(*tui.TUIApp)
    fake.Start(context.Background())

    // 1. Drain until condition (reads session channel)
    app = drainUntil(t, app, fake, func(a *tui.TUIApp) bool {
        return a.HasActiveInteraction()
    }, 5*time.Second)

    // 2. Send key events (these may produce DoneMsg)
    app, cmd := sendKey(app, tea.KeyMsg{Type: tea.KeyEnter})
    if cmd != nil {
        if dm, ok := cmd().(interaction.DoneMsg); ok {
            m2, _ := app.Update(dm)
            app = m2.(*tui.TUIApp)
        }
    }

    // 3. Assert Value (not Label) was submitted
    responses := fake.Responses()
    if responses[0].Selected[0] != "engine_value" {
        t.Errorf("got %q, want engine_value", responses[0].Selected[0])
    }
}
```
