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
