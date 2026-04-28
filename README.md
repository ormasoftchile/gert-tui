# gert-tui

Standalone TUI diagnostic runner — a distributable single binary that packs the gert v2 engine, runbooks, and tools into one artifact for organizational triage.

## Concept

`gert-tui` is built on top of the [gert v2](https://github.com/ormasoftchile/gert) engine. It provides:

- A 3-panel TUI (step list | output | status bar) powered by [bubbletea](https://github.com/charmbracelet/bubbletea) + [lipgloss](https://github.com/charmbracelet/lipgloss)
- Embedded runbooks and scripts via `go:embed` — no installation required
- Interactive mid-run prompts (choices + free-text evidence)
- Branching steps activated by user answers
- Sub-runbook composition via `include:` in branch steps
- Optional domain kit support

See [`.squad/tmp/brainstorm-ken-tui.md`](https://github.com/ormasoftchile/gert/.squad/tmp/brainstorm-ken-tui.md) in the `gert` repo for the full design.

## Status

🧠 Design phase — brainstorm complete, formal spec pending.
