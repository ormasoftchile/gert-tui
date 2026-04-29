### 2026-04-28: Correct architectural premise

**By:** Deckard  
**What:** gert-tui is a gert client, not a product. It implements gert's PromptProvider and RunHandle interfaces with bubbletea TUI. No new step types, no custom format.
If anything is missing from gert, gert grows first.  
**Why:** User fundamental correction. Previous spec had wrong premise.  
**Impact:** Complete spec rewrite. gert-tui is now a pure interface layer to gert's engine + runbook format. Three interface gaps identified (step output streaming, ExecutionPlan access, run failure event) — all have v0 workarounds. If gaps block core TUI value, propose gert enhancements.  
**References:** `specs/gert-tui-v0.md` (rewritten), `.squad/agents/deckard/history.md` (updated)
