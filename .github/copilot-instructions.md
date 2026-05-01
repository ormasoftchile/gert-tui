# gert-tui Copilot Instructions

## MANDATORY CHECKLIST — before ANY declaration of success

Every time. No exceptions. Do these in order:

1. **Rebuild the binary first**
   ```
   cd /Volumes/Projects/gert-tui && go build -o gert-tui ./cmd/gert-tui/
   ```
   Show the build timestamp. If build fails, fix it before anything else.

2. **Run E2E harness and capture GetView()**
   ```
   go test ./internal/e2e/ -timeout 300s -v -run TestE2E_<relevant_test>
   ```
   Use `app.GetView()` to assert on rendered output, not just pass/fail counts.

3. **Show the rendered view** — paste `GetView()` output or assert on it in the test.

4. **For rendering/display bugs: run the actual TUI** — tests cannot catch
   terminal rendering artifacts (cascading text, overflow, raw stdout writes).
   Tell the user to run:
   ```
   ./gert-tui --runbook /Volumes/Projects/gert/examples/collect-health/collect-health.runbook.yaml
   ```
   and ask them to confirm what they see. Do NOT declare rendering fixed
   based on code analysis alone.

5. Only after steps 1-4 declare success.

## Why

The user has caught repeated violations of this rule:
- Fixes committed without rebuilding the binary
- Declaring tests "pass" without verifying what the user actually sees
- Declaring rendering fixed without running the TUI
- `app.GetView()` exists for this purpose — use it

## Test harness location
`/Volumes/Projects/gert-tui/internal/e2e/tui_e2e_test.go`
`app.GetView()` — `/Volumes/Projects/gert-tui/internal/tui/testing.go`
