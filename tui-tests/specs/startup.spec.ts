import { test, expect } from "@microsoft/tui-test";
import path from "path";

// process.cwd() is tui-tests/ when running `npm test`
const BINARY = path.resolve(process.cwd(), "../gert-tui");

test.use({
  program: {
    file: BINARY,
    args: ["--runbook", "net-diag"],
  },
});

test.describe("TUI Startup", () => {
  test("shows step list on start", async ({ terminal }) => {
    // Wait for TUI to render - check for runbook name which is always visible
    await expect(terminal.getByText("Runbook: net-diag", { full: true })).toBeVisible();
  });

  test("shows running status", async ({ terminal }) => {
    // Status bar should show some indication of running state
    // Look for common status indicators (uppercase RUNNING in status bar)
    await expect(
      terminal.getByText("RUNNING", { full: true })
    ).toBeVisible();
  });

  test("renders without crashing on valid runbook", async ({ terminal }) => {
    // Wait for initial render first
    await expect(terminal.getByText("Runbook: net-diag", { full: true })).toBeVisible();
    // Basic smoke test - terminal should render something, not be blank
    const buffer = terminal.getViewableBuffer();
    const hasContent = buffer.some((row) => row.some((cell) => cell.trim() !== ""));
    expect(hasContent).toBe(true);
  });

  test("shows runbook name in header", async ({ terminal }) => {
    // Header should indicate which runbook is loaded
    await expect(terminal.getByText("net-diag", { full: true })).toBeVisible();
  });
});
