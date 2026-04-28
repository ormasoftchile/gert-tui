# Deckard — Spec Decisions
**Date**: 2026-04-28  
**Context**: Formal spec authoring for gert-tui v0 (`specs/gert-tui-v0.md`)

---

## Decision 1: Tool Model — Three Categories, Not Option C Pure Inline

**Decision**: v0 tool model is three-category: (1) gert v2 built-in inline tools, (2) system CLI tools via PATH discovery with fallback chains, (3) embedded scripts extracted to `~/.cache/gert-tui/{sha256}/`.

**Rationale**: Ken's brainstorm recommended Option C (inline tools only) as the safest v0 choice, but Cristian's spec requirements explicitly include system CLI tools and embedded scripts. This is a reasonable expansion — it supports richer diagnostics (traceroute, dig, etc.) while maintaining the distributable-binary model. Pre-flight check enforces fail-fast behavior if system tools are absent.

**Impact**: Roy must implement `tools/syscli.go` (PATH discovery + fallback chains) and `tools/scripts.go` (extraction + sha256 verification) in addition to built-in tool wiring.

---

## Decision 2: Go Module Structure

**Decision**: Module is `github.com/ormasoftchile/gert-tui`. Packages: `tui/`, `engine/`, `prompt/`, `tools/`, `kit/`, `bundler/`. Bundler lives under `cmd/bundler/` as a separate binary entry point.

**Rationale**: Clean separation of concerns. TUI layer owns bubbletea model/view/update. Engine owns runbook execution. Prompt system handles branching logic. Tools registry is independently testable. Kit parser is isolated.

**Impact**: Roy follows this layout from the start. No refactoring needed if we expand to multiple binaries (e.g., a headless runner) later.

---

## Decision 3: CLI Flags and Exit Codes

**Decision**: Flags: `--runbook`, `--list`, `--dry-run`, `--kit`, `--no-kit`, `--version`. Exit codes: 0=SUCCESS, 1=FAILURE, 2=PRE-FLIGHT, 3=KIT ERROR, 4=RUNBOOK ERROR, 5=DEGRADED.

**Rationale**: Exit codes enable CI integration — callers can distinguish "tool not installed" (2) from "runbook logic failed" (1) from "some steps were skipped" (5). DEGRADED as exit code 5 (not 0) is intentional: skipped steps in a diagnostic runbook are never silent.

**Impact**: All flag parsing in `main.go`. Exit code constants defined in a shared `exitcodes/` package or `main.go` const block.

---

## Decision 4: Embedded Scripts — Extract to ~/.cache/gert-tui/{sha256}

**Decision**: Embedded scripts are extracted to `~/.cache/gert-tui/{sha256}/` on first use, chmod'd 0700, and SHA256-verified before every invocation.

**Rationale**: Scripts cannot be exec'd directly from memory on POSIX. `~/.cache` is the correct XDG location for generated files. Per-hash subdirectory allows multiple versions of the same script name to coexist without conflict. Hash verification on each invocation prevents tampered-script execution.

**Impact**: Roy implements extraction in `tools/scripts.go`. The cache directory must be created if absent. If hash verification fails, exit code 1 with a clear error message.

---

## Decision 5: include: Cycle Detection — Bundler Enforces, Runtime is v0.1

**Decision**: The bundler detects `include:` cycles at build time (static graph traversal) and rejects the build. Runtime cycle detection (depth limit) is deferred to v0.1.

**Rationale**: Build-time detection is the right place to catch this — it prevents the broken binary from being distributed. Runtime detection adds complexity to the executor's call stack. For v0, the builder is the gatekeeper.

**Impact**: Roy's bundler must implement a DFS cycle detector on the `include:` graph. Error message must name the cycle path so the runbook author can fix it.

---

## Decision 6: Run Outcome — SUCCESS / DEGRADED / FAILURE

**Decision**: Three run outcomes: SUCCESS (exit 0, all steps completed), DEGRADED (exit 5, runbook completed with ≥1 skipped steps), FAILURE (exit 1, runbook aborted or a critical step failed without skip).

**Rationale**: Binary distinction between "all passed" and "some skipped" is important for the use case — a CI job checking "is this runner ready?" must fail if a step was skipped, not silently succeed. DEGRADED gives operators visibility into incomplete runs without conflating them with hard failures.

**Impact**: `engine/state.go` must track skip count. `tui/report.go` must render outcome prominently in final report.

---

## Decision 7: Domain Kit — In-Memory Only, Never Extracted

**Decision**: Domain kit YAML is parsed from embedded FS directly into memory. It is never written to disk. `--kit` reads from an external file provided by the user; it does not extract the embedded kit.

**Rationale**: Kits may contain org-specific endpoint addresses and config. Extracting to disk creates unnecessary file artifacts and potential exposure vectors. In-memory parsing is safe and sufficient.

**Impact**: `kit/parser.go` reads from `[]byte` (embedded) or `io.Reader` (--kit file). No file I/O for the embedded path.

---

## Open Questions Escalated to Team

1. **Branch variable scoping**: Can branch steps reference `{{ evidence }}` from parent prompt? Needs resolution before engine implementation.
2. **Kit versioning policy**: Confirm pinned-at-build-time is acceptable; document rebuild-and-redistribute update process explicitly.
3. **DEGRADED exit code acceptance**: Confirm exit code 5 for skipped steps is acceptable for CI callers.
4. **Output report verbosity**: Confirm `.txt` summary + `.log` full output is the desired split (raised for Rachael to confirm UX treatment of final screen).
