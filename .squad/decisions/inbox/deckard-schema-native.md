### 2026-04-28: Use gert v2 runbook format natively
**By:** Deckard
**What:** gert-tui uses gert v2 runbook YAML format unchanged. No custom schema, no compiler.
gert v2 already has choice, decision, collector, branch, and include step types.
Runbooks are portable between gert-tui and regular gert CLI.
**Why:** gert v2 pkg/schema already covers all required step types. No duplication needed.
**Impact:** §4 Runbook Format rewritten. §3.5 deviation note corrected.
