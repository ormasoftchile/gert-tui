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

## 2026-04-28: Formal Spec Written

- Wrote formal engineering spec at `specs/gert-tui-v0.md`
- Key architectural decisions made:
  - Module structure: `github.com/ormasoftchile/gert-tui`, packages: tui/, engine/, prompt/, tools/, kit/, bundler/
  - Tool model v0 confirmed as three-category: built-in inline tools + system CLI (PATH discovery + fallback chains) + embedded scripts (extracted to ~/.cache/gert-tui/{sha256}, hash-verified)
  - CLI flags defined: --runbook, --list, --dry-run, --kit, --no-kit, --version
  - Exit codes defined: 0=SUCCESS, 1=FAILURE, 2=PRE-FLIGHT, 3=KIT ERROR, 4=RUNBOOK ERROR, 5=DEGRADED
  - Binary size estimate: 15–20 MB (stripped with -ldflags="-s -w")
  - Build targets: darwin/arm64, darwin/amd64, linux/amd64, linux/arm64
  - Embedded manifest struct defined (EmbeddedManifest)
  - Runbook suitability guidelines written (§9)
  - Full v0 scope table written (§10)
  - Placeholder left for Rachael's UX section (§11)
  - Open questions documented in Appendix A (branch variable scoping, kit versioning, failure semantics)

## Engine Interface Contract (2026-04-28)
- Added §3.5 Engine Interface Contract to specs/gert-tui-v0.md
- Documents TUIPromptProvider binding to input.PromptProvider
- Documents RunHandle driving loop and event channel
- Documents EngineConfig wiring for gert-tui
- Documents evidence model alignment with SubmitEvidence/EvidenceHook

## Schema Revision (2026-04-28)
- Revised §4: gert-tui uses gert v2 runbook format natively
- gert v2 already has: choice, decision, collector, branch, include step types
- No custom YAML parser or compiler needed
- Updated §3.5 to remove incorrect "TUI compiler" note
- gert modification: NONE required
