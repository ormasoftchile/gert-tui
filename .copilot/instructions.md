# Copilot instructions for gert-tui

## MANDATORY: No declaration of success without harness verification

Before declaring ANY TUI fix or feature complete, you MUST:

1. **Rebuild the binary**: `cd /Volumes/Projects/gert-tui && go build -o gert-tui ./cmd/gert-tui/`
2. Run the E2E view snapshot to capture `app.GetView()` and verify the rendered output
3. Confirm the relevant content is actually visible in the rendered view
4. Only then declare success

The pattern:

```go
view := app.GetView()
t.Logf("=== RENDERED VIEW ===\n%s\n=== END ===", view)
if !strings.Contains(view, "expected content") {
    t.Errorf("expected content not visible in rendered view")
}
```

Unit test pass counts alone are NOT sufficient. The harness shows what the user actually sees.
