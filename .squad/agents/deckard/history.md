# Deckard — History

## Core Context
Project: gert-tui — standalone TUI diagnostic runner
Stack: Go, bubbletea, lipgloss, go:embed, YAML runbooks
User: Cristian
Design reference: /Volumes/Projects/gert/.squad/tmp/brainstorm-ken-tui.md

Key decisions (bootstrapped 2026-04-28):
- go:embed for all assets
- bubbletea + lipgloss, 3-panel TUI
- Interactive prompts are v0 scope (choices + evidence)
- Branching on user answers, include: for sub-runbook composition
- No launch menu; single entry runbook per binary
- Tool model v0: system CLI + built-ins + embedded scripts only
