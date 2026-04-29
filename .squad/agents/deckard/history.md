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

## 2026-04-28: Full Spec Rewrite — Correct Premise

**User fundamental correction:** gert-tui is a gert CLIENT, not a separate product. Everything gert-tui can do is a strict subset of what gert defines.

- **Complete spec overwrite:** Discarded previous spec and rewrote from correct architectural foundation
- **Core principle:** gert-tui implements gert's existing interfaces (`input.PromptProvider`, `RunHandle`, `EngineConfig`), never adds new concepts outside gert
- **If gert is missing something:** gert grows first, then gert-tui implements the new interface
- **Gap analysis completed:** Three gaps identified:
  1. **Step output streaming:** gert needs `EventKindStepOutput` for real-time CLI output (workaround for v0: show final output after step completes)
  2. **ExecutionPlan access:** TUI stores plan reference from `engine.Start()` (acceptable for v0; clean solution: add `Plan` to `RunState`)
  3. **Run failure event:** gert needs `EventKindRunFailed` (workaround for v0: poll `RunHandle.State().Status`)
- **Module structure simplified:** No custom engine, no custom parser, no custom step types — just TUI rendering + `PromptProvider` implementation
- **Rachael's UX spec preserved:** Full §9 copied verbatim from `.squad/tmp/rachael-ux-spec.md`
- **Scope clarified:** v0 is purely TUI interface to gert's existing engine + runbook format
- **Distribution model:** `go:embed` for runbooks + kit; cross-compile to darwin/linux arm64/amd64
- **All gert v2 runbooks compatible:** choice, decision, form, branch, include, cli, parallel, iterate, wait_for_event — all work unchanged

**Key decisions:**
- gert-tui has NO custom runbook YAML format — uses gert v2 schema
- gert-tui has NO custom step types — implements gert's existing types via `PromptProvider`
- gert-tui has NO custom engine — wires gert's stdlib engine with `TUIPromptProvider`
- If a feature is missing from gert's interfaces, we flag it as "gert needs to grow" — not as a gert-tui addition

**Next steps:**
- Roy implements TUI rendering (bubbletea app, 3-panel layout, modal prompts)
- Roy implements `TUIPromptProvider` binding to gert's `input.PromptProvider`
- Deckard drafts example runbooks using gert v2 format (embed via `go:embed`)
- Monitor for real interface gaps during implementation — if found, propose gert enhancement first
