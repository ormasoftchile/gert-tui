# TUI Tests — Layer 6 E2E Testing

This directory contains end-to-end tests for the gert-tui TUI application using `@microsoft/tui-test`.

## Overview

tui-test runs the actual `gert-tui` binary in a real PTY and makes assertions on what's rendered in the terminal. This tests the complete user experience, including:

- TUI layout and rendering
- Keyboard navigation
- Terminal size handling
- Runbook loading
- Error states

## Prerequisites

**IMPORTANT**: The gert-tui binary must be built before running tests.

```bash
# From repo root
make build
```

This creates `./gert-tui` which the tests launch.

## Running Tests

```bash
# From repo root
make test-e2e

# Or from this directory
cd tui-tests
npm test
```

## Running with Trace

Traces capture a replay of everything the terminal received, useful for debugging:

```bash
npm run test:trace
```

Traces are saved to `tui-traces/` and can be replayed with:

```bash
npx tui-test show-trace tui-traces/<trace-file>
```

## Test Structure

- **startup.spec.ts** — Tests TUI startup and initial rendering
- **navigation.spec.ts** — Tests keyboard navigation and quit behavior
- **narrow-terminal.spec.ts** — Tests terminal size handling and graceful degradation
- **runbook-loading.spec.ts** — Tests runbook loading from various sources

## Architecture

- **Layer 1-5**: Go unit tests (testing pure logic)
- **Layer 6**: tui-test (testing what users see)

The two layers are complementary:
- Go tests verify the engine logic is correct
- tui-test verifies the TUI renders correctly and responds to user input

## Configuration

See `tui-test.config.ts` for configuration options:
- Test timeout: 30s
- Retries: 2
- Workers: 1 (serial execution for PTY stability)
- Trace: on-first-retry

## Adding New Tests

1. Create a new `.spec.ts` file in `specs/`
2. Import test fixtures:
   ```ts
   import { test, expect } from "@microsoft/tui-test";
   ```
3. Configure the program to test:
   ```ts
   test.use({
     program: {
       file: path.resolve(__dirname, "../../gert-tui"),
       args: ["--runbook", "net-diag"],
     },
   });
   ```
4. Write test assertions using terminal locators:
   ```ts
   test("my test", async ({ terminal }) => {
     await expect(terminal.getByText("some text")).toBeVisible();
   });
   ```

## API Reference

### Terminal Methods

- `terminal.write(text)` — Type text
- `terminal.submit(text?)` — Type text and press Enter
- `terminal.keyDown()`, `terminal.keyUp()` — Arrow keys
- `terminal.keyPress(key)` — Press arbitrary key
- `terminal.resize(cols, rows)` — Resize terminal
- `terminal.getByText(text|regex)` — Find text in terminal
- `terminal.getViewableBuffer()` — Get visible terminal buffer

### Assertions

- `expect(locator).toBeVisible()` — Assert text is visible
- `expect(terminal).toMatchSnapshot()` — Snapshot test

For full API docs, see `node_modules/@microsoft/tui-test/README.md`.
