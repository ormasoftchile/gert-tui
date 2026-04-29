# Session Log: Filesystem-First Runbook Loading

**Date:** 2026-04-29T02:23:09Z
**Topic:** Custom runbook loading without recompilation
**Agent:** Roy

## Summary

gert-tui now supports user-authored runbooks without binary recompilation. The `resolveRunbook()` function implements a clear filesystem-first priority chain:

1. **Explicit path** (contains `/` or ends `.yaml`) → direct load, no fallback
2. **Named lookup:**
   - Current directory: `{name}.yaml`
   - User config: `~/.config/gert-tui/runbooks/{name}.yaml`
   - Embedded: `runbooks/{name}.yaml`

This matches idioms used by git and docker: project-local configuration takes precedence over user-global, falling back to bundled defaults.

## Key Changes

- **New function:** `resolveRunbook(name string)` returns (path, embeddedFS, embeddedName, error)
- **Default:** Changed from `example` to `net-diag` (production runbook)
- **Flag docs:** Updated `--runbook` usage string
- **Mutually exclusive:** RunbookPath XOR (RunbookFS + RunbookName) in run.Config

## Build Status

✅ `go build ./cmd/gert-tui/`
✅ `go test ./... -count=1`

## Related Decision

.squad/decisions.md :: Decision: Filesystem-First Runbook Loading

## Deliverable

Commit b615506 — "feat: filesystem-first runbook loading"
