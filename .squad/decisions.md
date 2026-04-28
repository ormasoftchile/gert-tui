# Decisions

## 2026-04-28: Project bootstrapped
- gert-tui is a standalone single-binary TUI diagnostic runner built on gert v2.
- Design reference: /Volumes/Projects/gert/.squad/tmp/brainstorm-ken-tui.md
- Packaging: go:embed for all assets (runbooks, scripts, optional kit YAML)
- TUI: bubbletea + lipgloss, 3-panel layout (step list 30% | output 70% | status bar)
- Interactive prompts: v0 scope — choices + free-text evidence, both supported
- Branching: user answer activates downstream steps; left panel updates dynamically
- Sub-runbook composition: include: clause in branch steps (NOT a launch menu)
- Entry point: one fixed runbook per binary; sub-runbooks composed via include:
- Multi-runbook: achieved via include: composition, not a chooser UI
- Tool model v0: system CLI + gert built-ins + embedded scripts; no MCP/extensions
