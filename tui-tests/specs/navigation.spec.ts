import { test, expect } from "@microsoft/tui-test";
import path from "path";

const BINARY = path.resolve(process.cwd(), "../gert-tui");

test.use({
  program: {
    file: BINARY,
    args: ["--runbook", "net-diag"],
  },
});

test.describe("TUI Navigation", () => {
  test("q quits the TUI", async ({ terminal }) => {
    // Wait for initial render
    await expect(terminal.getByText("Runbook: net-diag", { full: true })).toBeVisible();
    
    // Press 'q' to quit
    terminal.write("q");
    
    // Wait for terminal to exit
    await new Promise<void>((resolve) => {
      terminal.onExit(() => resolve());
    });
    
    // Verify exit happened
    expect(terminal.exitResult).not.toBeNull();
  });

  test("handles arrow key navigation", async ({ terminal }) => {
    // Wait for initial render
    await expect(terminal.getByText("Runbook: net-diag", { full: true })).toBeVisible();
    
    // Send down arrow - TUI should handle it gracefully
    terminal.keyDown();
    
    // Terminal should still be responsive
    const buffer = terminal.getViewableBuffer();
    const hasContent = buffer.some((row) => row.some((cell) => cell.trim() !== ""));
    expect(hasContent).toBe(true);
  });
});
