import { test, expect } from "@microsoft/tui-test";
import path from "path";

const BINARY = path.resolve(process.cwd(), "../gert-tui");
const RUNBOOKS_DIR = path.resolve(process.cwd(), "../cmd/gert-tui/runbooks");

test.describe("Runbook Loading › net-diag (embedded)", () => {
  test.use({ program: { file: BINARY, args: ["--runbook", "net-diag"] } });

  test("loads net-diag runbook", async ({ terminal }) => {
    await expect(terminal.getByText("net-diag", { full: true })).toBeVisible();
  });
});

test.describe("Runbook Loading › ssl-check (embedded)", () => {
  test.use({ program: { file: BINARY, args: ["--runbook", "ssl-check"] } });

  test("loads ssl-check runbook", async ({ terminal }) => {
    // ssl-check step list is always visible once TUI starts
    await expect(terminal.getByText("ssl-check", { full: true, strict: false })).toBeVisible({ timeout: 10000 });
  });
});

test.describe("Runbook Loading › missing runbook", () => {
  test.use({ program: { file: BINARY, args: ["--runbook", "nonexistent"] } });

  test("shows error for missing runbook", async ({ terminal }) => {
    // Binary prints error to output and exits - look for the actual error text
    await expect(
      terminal.getByText("runbook not found", { full: true })
    ).toBeVisible();
  });
});

test.describe("Runbook Loading › filesystem path", () => {
  test.use({
    program: {
      file: BINARY,
      args: ["--runbook", path.join(RUNBOOKS_DIR, "net-diag.yaml")],
    },
  });

  test("loads runbook from filesystem path", async ({ terminal }) => {
    // Check that the TUI loaded and is running - look for status or runbook-specific content
    await expect(terminal.getByText("RUNNING", { full: true })).toBeVisible();
  });
});

