# Orchestration: Roy — Filesystem-First Runbook Loading

**Agent:** Roy (claude-sonnet-4.5)
**Timestamp:** 2026-04-29T02:23:09Z
**Decision Document:** .squad/decisions/inbox/roy-fs-runbook-loading.md

## Routing Evidence

**Request:** Implement filesystem-first runbook resolution to enable custom runbooks without recompiling.

**Resolution Delivered:**
- `resolveRunbook()` function in `cmd/gert-tui/main.go`
- Priority chain: explicit path → cwd → ~/.config/gert-tui/runbooks/ → embedded FS
- Default changed from `example` to `net-diag`
- Tests pass; binary builds

**Commit:** b615506

**Status:** READY FOR MERGE
