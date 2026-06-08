# Agent: rachael-tui-test (⚛️ Rachael) — Layer 6 E2E Suite Scaffolding

**Session:** 2026-04-28 → 2026-04-29  
**Status:** ✅ COMPLETE (scaffolding + 13 specs, 2/13 initially passing)  
**Outcome:** Layer 6 e2e framework established, specs drafted

## Deliverables

### Framework Setup
- `tui-tests/` directory structure
- `package.json` (ESM config, @microsoft/tui-test dependency)
- `tsconfig.json` (TypeScript for ESM)
- `tui-test.config.ts` (test configuration: 1 worker, 2 retries, 30s timeout)
- `README.md` (test running guide)
- Makefile `test-e2e` target

### Test Specs (13 total, 4 files)
- **startup.spec.ts** (4 tests): initial render, status bar, header, crash detection
- **navigation.spec.ts** (2 tests): q quit, arrow key handling
- **narrow-terminal.spec.ts** (3 tests): 40 cols, 80 cols, 160 cols degradation
- **runbook-loading.spec.ts** (4 tests): net-diag, ssl-check, filesystem path, missing error

### Test Pattern Established
```typescript
test.use({
  program: {
    file: path.resolve(__dirname, "../../gert-tui"),
    args: ["--runbook", "net-diag"],
  },
});

test("shows step list on start", async ({ terminal }) => {
  await expect(terminal.getByText("runbook header")).toBeVisible();
});
```

### Configuration
- Workers: 1 (serial for PTY stability)
- Retries: 2 (timing-sensitive PTY operations)
- Timeout: 30s per test
- Trace: on-first-retry for debugging

## Known Issues at Handoff

1. **Path resolution in specs**: Tests could not locate gert-tui binary consistently
2. **Timing sensitivity**: Async TUI execution causes flaky assertions on dynamic content
3. **Text search targets**: Initial assertions used lowercase strings, ANSI rendering quirks

Status: Passed to `pris-fix-tui-test` for stabilization.

## Layer Separation

- **Layers 1-5 (Go unit tests)**: Pure logic, state machine, event handling
- **Layer 6 (tui-test e2e)**: User experience, rendering, keyboard interaction, full binary execution

## References

- Decision: `.squad/decisions/inbox/rachael-tui-test-layer6.md`
- Agent History: `.squad/agents/rachael/history.md`
