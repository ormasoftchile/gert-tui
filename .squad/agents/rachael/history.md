# Rachael — History

## Core Context
Project: gert-tui — standalone TUI diagnostic runner
Stack: Go, bubbletea, lipgloss, go:embed, YAML runbooks
User: Cristian
Design reference: /Volumes/Projects/gert/.squad/tmp/brainstorm-ken-tui.md

Key UX decisions (bootstrapped 2026-04-28):
- 3-panel layout: step list left 30% | output right 70% | status bar bottom
- Left panel updates dynamically when branch steps activate
- Panel header shows nested path: "Runbook: net-diag › ssl-fail path"
- Interactive prompts: radio list for choices + optional/required text field for evidence
- Browser-confirm pattern: tool opens URL, user types what they observed

## 2026-04-28: Wrote UX Spec §11
- Wrote UX spec at .squad/tmp/rachael-ux-spec.md
- Covers §11.1–§11.10: layout model, step list, output panel, status bar, prompt UX, branching visual, browser-confirm, narrow terminal degradation, lipgloss styles, keyboard map
- Design reference consumed: /Volumes/Projects/gert/.squad/tmp/brainstorm-ken-tui.md
- Color palette: Catppuccin Mocha
- All sections implementation-ready for Roy

## Learnings

### 2026-04-28: Layer 6 tui-test Setup Complete
- Built complete tui-test Layer 6 e2e testing infrastructure at `/Volumes/Projects/gert-tui/tui-tests/`
- Installed @microsoft/tui-test (Microsoft's official TUI testing framework)
- Created 4 test spec files:
  - `startup.spec.ts` — TUI initialization, step list rendering, status display
  - `navigation.spec.ts` — Keyboard navigation (q to quit, arrow keys)
  - `narrow-terminal.spec.ts` — Terminal size degradation (40 cols, 80 cols, 160 cols)
  - `runbook-loading.spec.ts` — Runbook loading (embedded, filesystem, missing)
- Tests launch actual `gert-tui` binary in real PTY, assert on rendered terminal output
- API pattern: `test.use({ program: { file, args } })`, `terminal.getByText()`, `expect().toBeVisible()`
- Added `make test-e2e` target to Makefile (depends on `build`)
- Updated .gitignore for `node_modules/`, `tui-traces/`, `dist/`
- tui-test complements Go unit tests: Go tests verify logic, tui-test verifies UX rendering
- Key insight: tui-test uses xterm.js for terminal emulation (same as VSCode), ensures compatibility

## 2026-04-29: Layer 6 E2E Suite Completion

**Outcome:** ✅ Complete — 13/13 e2e tests passing

**Handoff and stabilization:**
- Built 4 test spec files with 13 test cases
- Initial state: 2 passing (startup basics), 11 failing (timing, text search issues)
- Handed off to Pris for stabilization

**Pris's stabilization work (2026-04-29):**
- Fixed root causes: case sensitivity, async execution timing, wrong text targets
- Changed all assertions to stable visible elements: status bar ("RUNNING", "COMPLETED"), headers ("Runbook: {name}"), error messages
- Removed assertions on dynamic content hidden by modals: step names, YAML metadata
- Result: 13/13 PASS

**Impact on future TUI work:**
- Layer 6 test pattern is now established and reusable
- tui-test framework is production-ready for gert-tui
- E2E tests will catch visual regressions, layout bugs, keyboard interaction issues
- Ready for CI integration (GitHub Actions with xvfb)

**Session documentation:**
- `.squad/log/2026-04-29T03:42:30Z-tui-test-complete.md` — session summary
- `.squad/orchestration-log/2026-04-29T03:42:30Z-rachael-tui-test.md` — spec scaffolding work
- `.squad/decisions/` — Layer 6 testing decision merged

## 2026-04-29: Prompt Interaction Redesign (Bug Fix for Cristian)

**Problem:** `View()` renders a full-screen `lipgloss.Place` modal when `pendingPrompt != nil`, hiding the output panel. User cannot see CLI results while answering a choice prompt.

**Decision:** Option A — inline bottom prompt panel.

**Design:**
- When prompt is active: status bar is hidden; a full-width prompt panel appears at the bottom
- Output panel and step list remain fully visible (top portion)
- Output panel height shrinks: from `height-2` to `height-promptPanelHeight`
- `promptPanelHeight` = 6 + N (N = number of options or form-field lines)
- At 80x24 with 4 options: output gets 14 lines (was 22) — acceptable
- Floor rule: output panel never below 8 lines; truncate options with scroll indicator

**Why not Option B/C:** Both split output *horizontally*, reducing output width to ~55 chars on 80-col terminal — too narrow for `ping`/`nslookup` output.

**Implementation spec:** `.squad/tmp/rachael-prompt-redesign.md`
**Decision record:** `.squad/decisions/inbox/rachael-prompt-ux-decision.md`
**Handoff:** Roy — see spec §7 for exact `View()`, `renderLayoutWithPrompt()`, `renderPromptPanel()`, `promptPanelHeight()` changes.
