# UX & Layout Decisions — Rachael
**Date**: 2026-04-28  
**Author**: Rachael (TUI/UX Designer)  
**Scope**: §11 of the gert-tui v0 spec

---

## Decision 1: Catppuccin Mocha as the color palette

**Chosen**: Catppuccin Mocha hex values (#1E1E2E base, #CDD6F4 text, #A6E3A1 green, #F38BA8 red, #F9E2AF yellow, #89B4FA blue, #89DCEB cyan, #CBA6F7 purple).

**Rationale**: Catppuccin Mocha is a well-known, accessible, dark-terminal palette with sufficient contrast ratios across all semantic color roles. It is widely used in terminal tooling (k9s, bat, delta) and matches expectations for modern developer tools. The palette covers all required semantic states (running, waiting, done, error, pending, skipped) without color conflicts.

**Alternatives considered**: Dracula, Nord. Mocha chosen for broader community recognition and better warm/cool balance across semantic states.

---

## Decision 2: Modal overlay for all prompts (no inline prompt in output panel)

**Chosen**: Prompt steps render a centered modal overlay; they do not replace the output panel content inline.

**Rationale**: A modal keeps the layout stable — the user can still see the step list on the left and any prior output behind the dimmed overlay. Replacing the output panel entirely would lose context. The modal also clearly signals "you must act before execution continues" which is the correct affordance for a blocking prompt.

**Boundary**: The step list and output panel remain visible but are rendered with `Faint(true)` dimming behind the modal.

---

## Decision 3: `Enter` is disabled when evidence is required and empty

**Chosen**: If `required: true` on an evidence field and the field is empty, pressing `Enter` produces no action. The hint text changes to `⚠  Type your observation above`.

**Rationale**: Silent no-op is better than an error dialog for a single-field constraint. The hint change provides the feedback. This is the standard pattern in browser forms (disabled submit) adapted for terminal UX.

---

## Decision 4: 50ms step injection interval for branch animation

**Chosen**: Branch steps appear in the left panel one by one at 50ms intervals after branch activation.

**Rationale**: Fast enough to feel responsive (total reveal for 5 branch steps = 250ms), slow enough for the user to register that new steps are appearing. Zero-delay injection was considered but felt like a jarring content jump. 100ms was considered but felt slow for a short step list.

---

## Decision 5: Completed branch steps remain visible (dimmed) after branch completes

**Chosen**: Branch steps stay in the left panel after their branch finishes, rendered with `Faint(true)` + muted color.

**Rationale**: Provides audit trail in the UI — the user can see which path was taken without navigating away or opening a report. Removing the steps after the branch would lose that context. The dimming clearly distinguishes completed sub-paths from the active execution path.

---

## Decision 6: Minimum terminal size is 80×24, hard floor

**Chosen**: Below 80×24, halt execution and display a warning. No partial layout is attempted.

**Rationale**: A 3-panel layout with a meaningful step list at 30% width requires at minimum ~24 columns of step list width plus ~56 columns of output. At very narrow terminals, the panels become unreadable. A clean warning is better UX than a broken layout. The `WindowSizeMsg` polling ensures this check re-evaluates on every resize.

---

## Decision 7: Tab switches focus in combined prompts (choice + evidence)

**Chosen**: `Tab` / `Shift+Tab` cycles focus between the Choices container and the Evidence field. `↑`/`↓` keys behave differently in each context (navigate choices vs. text cursor).

**Rationale**: Tab-to-switch-focus is the dominant terminal convention (established by dialog(1), fzf, and other TUI tools). Arrow keys cannot serve double duty (navigate list AND move text cursor) without a focus model — Tab provides the clean separation. `Esc` is not used to switch focus to avoid conflicting with "cancel" semantics.

---

## Decision 8: Status bar is 2 lines; collapses to 1 line below 80 cols

**Chosen**: Normally 2 lines (state/progress line + key hints line). Collapses to 1 abbreviated line when terminal width < 80.

**Rationale**: Key hints at the bottom of the screen are critical for discoverability — this is the primary navigation aid for unfamiliar users. Keeping them on a dedicated line (line 2) avoids visual crowding with the state indicator. The collapse to 1 line at very narrow widths preserves 1 additional row of content area.

---

## Handoff Notes for Roy

- Use `charmbracelet/bubbletea` + `charmbracelet/lipgloss` as specified in Ken's architecture doc.
- `lipgloss.Place()` for modal centering.
- `lipgloss.Width()` + `lipgloss.Height()` for dynamic sizing calculations.
- `tea.WindowSizeMsg` for terminal resize handling.
- `charmbracelet/bubbles/textinput` is suitable for the evidence field component.
- Branch step injection: dispatch a custom `branchActivatedMsg` bubbletea message that carries the branch steps slice; the `Update()` function handles insertion into the step list model.
- `time.AfterFunc(50*time.Millisecond, ...)` or a `tea.Tick` command for step injection animation timing.
