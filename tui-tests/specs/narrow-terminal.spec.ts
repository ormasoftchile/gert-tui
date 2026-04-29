import { test, expect } from "@microsoft/tui-test";
import path from "path";

const BINARY = path.resolve(process.cwd(), "../gert-tui");

test.describe("Narrow Terminal › 40 cols", () => {
  test.use({
    program: { file: BINARY, args: ["--runbook", "net-diag"] },
    columns: 40,
    rows: 24,
  });

  test("shows error or warning on very narrow terminal", async ({ terminal }) => {
    // gert-tui shows "Terminal too small" below a minimum width (80x24)
    await expect(terminal.getByText("Terminal too small", { full: true })).toBeVisible();
  });
});

test.describe("Narrow Terminal › 80 cols (standard)", () => {
  test.use({
    program: { file: BINARY, args: ["--runbook", "net-diag"] },
    columns: 80,
    rows: 24,
  });

  test("renders on minimum viable width", async ({ terminal }) => {
    // At 80x24, TUI should render normally (check for status bar)
    await expect(terminal.getByText("RUNNING", { full: true })).toBeVisible();
  });
});

test.describe("Narrow Terminal › 160 cols (wide)", () => {
  test.use({
    program: { file: BINARY, args: ["--runbook", "net-diag"] },
    columns: 160,
    rows: 40,
  });

  test("handles wide terminal gracefully", async ({ terminal }) => {
    await expect(terminal.getByText("Runbook: net-diag", { full: true })).toBeVisible();
  });
});

