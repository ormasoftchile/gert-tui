# Pris — History

## Core Context
Project: gert-tui — standalone TUI diagnostic runner
Stack: Go, bubbletea, lipgloss, go:embed, YAML runbooks
User: Cristian
Design reference: /Volumes/Projects/gert/.squad/tmp/brainstorm-ken-tui.md

Key testing priorities (bootstrapped 2026-04-28):
- Runbook engine: step sequencing, branching, include: composition
- Prompt system: choices + evidence, required vs optional
- Embedded asset integrity: SHA256 verification
- Distribution: binary runs without installation on macOS + Linux
- Terminal resize handling
