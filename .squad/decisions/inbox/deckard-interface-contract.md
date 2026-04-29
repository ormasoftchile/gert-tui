### 2026-04-28: Engine Interface Contract
**By:** Deckard
**What:** gert-tui implements input.PromptProvider for all interactive prompt modals.
The TUI drives execution via RunHandle.Next() + Events() channel. RunOptions.Client = "tui".
**Why:** User requirement — gert-tui must adhere to gert v2 interface contracts, not diverge.
