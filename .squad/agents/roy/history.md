# Roy — History

## Core Context
Project: gert-tui — standalone TUI diagnostic runner
Stack: Go, bubbletea, lipgloss, go:embed, YAML runbooks
User: Cristian
Design reference: /Volumes/Projects/gert/.squad/tmp/brainstorm-ken-tui.md

Key decisions (bootstrapped 2026-04-28):
- bubbletea for TUI event loop
- lipgloss for styling
- go:embed for runbooks + scripts
- YAML runbook format (same as gert v2)
- Interactive prompts (choices + free-text) are v0
- Branching via branch: key on prompt steps
- include: splices sub-runbook steps inline
