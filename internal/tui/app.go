package tui

import (
	"fmt"
	"sort"
	"strings"
	"time"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/ormasoftchile/gert-tui/internal/interaction"
	"github.com/ormasoftchile/gert-tui/internal/session"
	"github.com/ormasoftchile/gert/pkg/engine"
	"github.com/ormasoftchile/gert/pkg/preview/graphdoc"
	"github.com/ormasoftchile/gert/pkg/preview/runstate"
)

// TUIApp is the main bubbletea Model for the 3-panel TUI.
type TUIApp struct {
	// Layout
	width  int
	height int

	// Identity
	runbookName string

	// Session — the engine adapter
	sess session.Session

	// RunGraph — surface-agnostic step graph (backing store for harness accessors)
	graph *session.RunGraph

	// Step tracking
	steps []StepView

	// Output
	output []string

	// stepOutputs stores the accumulated stdout per step ID.
	// Used to pre-populate collector form fields that reference a prior CLI step.
	stepOutputs map[string]string

	// Active interaction (nil when idle)
	activeInteraction    tea.Model
	reviewingInteraction bool

	// outputScroll is the number of wrapped lines to view above the output tail.
	outputScroll int

	// Spinner
	spinnerFrame int  // 0-9 cycling through spinner chars
	spinning     bool // true when a step is running

	// Status
	status         string // "running" | "completed" | "failed"
	err            string
	lastFormPrompt string // prompt text of the most recent FormRequestMsg

	// warnings accumulates nonfatal, coded advisories (e.g. ENUM-W001)
	// surfaced via session.WarningMsg (F-5, barbara-client-enum-parity-
	// gate-review.md B-5/CE-W-01): AR-ENUM-12 makes these non-fatal, so
	// they never set m.status or m.err -- they render alongside the
	// normal status bar without blocking the run.
	warnings []session.WarningMsg

	// focusedStepIdx is the index into m.graph.Nodes() of the currently focused step.
	// -1 means no step is focused (show aggregate output).
	focusedStepIdx int

	// activeIteration tracks, per iterate step ID, the 1-based index of the
	// iteration currently running. Updated on iterate/iteration_started and
	// cleared on the matching iterate/iteration_completed (with the trailing
	// value retained so late events from that iteration land on the right row).
	activeIteration map[string]iterationState

	// Preview mode: cycles through previewModeOff, previewModeAscii,
	// previewModeProse using 'p'. Off shows step output (or the metadata
	// detail card); ascii shows the structural tree; prose shows the
	// rendered Markdown narrative.
	previewMode previewModeKind
	// previewDoc is the cached graph document (parsed once on first toggle).
	previewDoc *graphdoc.Document
	// previewErr is set if the document failed to build, so the pane can
	// show the error inline instead of crashing.
	previewErr error
	// runState mirrors session events into runstate.State so preview mode
	// can show live status overlays via asciigraph.RenderWithState.
	runState *runstate.State
	// runbookPath is the absolute path to the runbook file, used to build
	// the preview document on demand. Empty disables preview mode.
	runbookPath string
}

// iterationState records the metadata of an in-flight iterate iteration so
// child step rows can be tagged and grouped.
type iterationState struct {
	Index int
	Total int
	As    string
	Value string
}

// previewModeKind enumerates the right-pane preview modes that 'p' cycles
// through.
type previewModeKind int

const (
	previewModeOff previewModeKind = iota
	previewModeAscii
	previewModeProse
)

// StepView is a display-friendly representation of a step.
type StepView struct {
	ID           string
	Name         string
	Status       string // "pending" | "running" | "done" | "completed" | "failed" | "skipped"
	Kind         string // "cli" | "tool" | "iterate" | "branch" | "include" | ...
	Depth        int
	DisplayOrder int

	// Structural metadata mirrored from the engine's step/started event.
	// Empty when the step is top-level.
	ParentID     string
	ParentKind   string // "iterate" | "branch" | "parallel" | "include" | "compensate"
	IncludeAlias string
	BranchLabel  string

	// Iteration disambiguation: when this step ran inside an iterate body
	// IterationIndex is the 1-based iteration number it belongs to (0 means
	// not part of an iterate). The same step ID will appear once per
	// iteration; rows are keyed by (ID, IterationIndex) instead of just ID.
	IterationIndex int
	// IterationAs and IterationValue carry the loop variable name and the
	// bound value for the iteration that owns this row. Populated for the
	// rendered iteration-header row and for child rows so the right pane
	// can label them.
	IterationAs    string
	IterationValue string
}

// Spinner characters (braille dots)
var spinnerFrames = []string{"⠋", "⠙", "⠹", "⠸", "⠼", "⠴", "⠦", "⠧", "⠇", "⠏"}

// spinTickMsg triggers a spinner animation frame
type spinTickMsg struct{}

// NewTUIApp creates a new TUI application model.
func NewTUIApp(sess session.Session, runbookName string) *TUIApp {
	return &TUIApp{
		sess:              sess,
		runbookName:       runbookName,
		graph:             session.NewRunGraph(),
		steps:             []StepView{},
		output:            []string{},
		stepOutputs:       make(map[string]string),
		activeInteraction: nil,
		status:            "running",
		width:             80,
		height:            24,
		focusedStepIdx:    -1,
		activeIteration:   make(map[string]iterationState),
		runState:          runstate.New(),
	}
}

// NewTUIAppWithRunbookPath constructs a TUIApp like NewTUIApp but also
// records the absolute runbook path so the user can press 'p' to view a
// structural preview of the runbook in the right pane.
func NewTUIAppWithRunbookPath(sess session.Session, runbookName, runbookPath string) *TUIApp {
	app := NewTUIApp(sess, runbookName)
	app.runbookPath = runbookPath
	return app
}

// Init implements tea.Model.
func (m *TUIApp) Init() tea.Cmd {
	return waitForSessionMsg(m.sess.Msgs())
}

// waitForSessionMsg returns a Cmd that blocks on the session channel.
func waitForSessionMsg(ch <-chan tea.Msg) tea.Cmd {
	return func() tea.Msg {
		return <-ch
	}
}

// spinTick returns a Cmd that triggers a spinner animation frame after 100ms
func spinTick() tea.Cmd {
	return tea.Tick(100*time.Millisecond, func(time.Time) tea.Msg {
		return spinTickMsg{}
	})
}

// Update implements tea.Model.
func (m *TUIApp) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.width = msg.Width
		m.height = msg.Height
		return m, nil

	case tea.KeyMsg:
		// Ctrl+C always quits, even during active interactions.
		if msg.Type == tea.KeyCtrlC {
			return m, tea.Quit
		}
		if m.activeInteraction != nil && !m.reviewingInteraction && msg.Type == tea.KeyEsc {
			m.enterInteractionReview()
			return m, nil
		}
		if m.activeInteraction != nil && m.reviewingInteraction {
			switch msg.Type {
			case tea.KeyEsc, tea.KeyEnter:
				m.reviewingInteraction = false
				m.outputScroll = 0
			case tea.KeyUp:
				m.navigateStep(-1)
			case tea.KeyDown:
				m.navigateStep(1)
			case tea.KeyPgUp:
				m.scrollOutput(1)
			case tea.KeyPgDown:
				m.scrollOutput(-1)
			}
			return m, nil
		}
		// q quits only when no interaction is active.
		if m.activeInteraction == nil {
			if msg.Type == tea.KeyRunes && string(msg.Runes) == "q" {
				return m, tea.Quit
			}
			// 'p' cycles preview mode (output → asciigraph → prose → output)
			// in the right pane. Only enabled when we have a runbook path.
			if msg.Type == tea.KeyRunes && string(msg.Runes) == "p" && m.runbookPath != "" {
				switch m.previewMode {
				case previewModeOff:
					m.previewMode = previewModeAscii
				case previewModeAscii:
					m.previewMode = previewModeProse
				default:
					m.previewMode = previewModeOff
				}
				if m.previewMode != previewModeOff {
					m.ensurePreviewDoc()
				}
				return m, nil
			}
			if msg.Type == tea.KeyPgUp {
				m.scrollOutput(1)
				return m, nil
			}
			if msg.Type == tea.KeyPgDown {
				m.scrollOutput(-1)
				return m, nil
			}
		}
		// Step focus navigation — only when run is completed and no interaction is active.
		if m.status == "completed" && m.activeInteraction == nil {
			switch {
			case msg.Type == tea.KeyUp || (msg.Type == tea.KeyRunes && string(msg.Runes) == "k"):
				m.navigateStep(-1)
				return m, nil
			case msg.Type == tea.KeyDown || (msg.Type == tea.KeyRunes && string(msg.Runes) == "j"):
				m.navigateStep(1)
				return m, nil
			case msg.Type == tea.KeyEsc:
				m.focusedStepIdx = -1
				m.graph.Unfocus()
				m.outputScroll = 0
				return m, nil
			}
		}
		// Delegate to active interaction
		if m.activeInteraction != nil {
			next, cmd := m.activeInteraction.Update(msg)
			m.activeInteraction = next
			return m, cmd
		}
		return m, nil

	// --- session messages ---
	case session.StepStartedMsg:
		title := msg.Title
		if title == "" {
			title = msg.StepID
		}
		m.addOrUpdateStep(msg, title, "running")
		m.runState.Apply(engine.Event{Kind: "step/started", Timestamp: time.Now().UTC().Format(time.RFC3339Nano), Payload: map[string]any{"step_id": msg.StepID}})
		if m.graph.Node(msg.StepID) == nil {
			m.graph.AddNode(session.RunNode{
				ID:     msg.StepID,
				Name:   title,
				Kind:   session.NodeKind(msg.Type),
				Status: session.NodeStatusRunning,
				Depth:  0,
			})
		} else {
			m.graph.Apply(session.NodeEvent{NodeID: msg.StepID, Status: session.NodeStatusRunning})
		}
		m.spinning = true
		return m, tea.Batch(waitForSessionMsg(m.sess.Msgs()), spinTick())

	case session.StepOutputMsg:
		lines := strings.Split(msg.Text, "\n")
		if len(lines) > 0 && lines[len(lines)-1] == "" {
			lines = lines[:len(lines)-1]
		}
		m.output = append(m.output, lines...)
		m.stepOutputs[msg.StepID] += msg.Text
		m.graph.Apply(session.NodeEvent{NodeID: msg.StepID, Output: msg.Text})
		return m, waitForSessionMsg(m.sess.Msgs())

	case session.StepCompletedMsg:
		m.setStepStatus(msg.StepID, "completed")
		m.runState.Apply(engine.Event{Kind: "step/completed", Timestamp: time.Now().UTC().Format(time.RFC3339Nano), Payload: map[string]any{"step_id": msg.StepID}})
		m.graph.Apply(session.NodeEvent{NodeID: msg.StepID, Status: session.NodeStatusCompleted})
		m.spinning = false
		return m, waitForSessionMsg(m.sess.Msgs())

	case session.StepFailedMsg:
		m.setStepStatus(msg.StepID, "failed")
		m.runState.Apply(engine.Event{Kind: "step/failed", Timestamp: time.Now().UTC().Format(time.RFC3339Nano), Payload: map[string]any{"step_id": msg.StepID, "error": msg.Reason}})
		m.graph.Apply(session.NodeEvent{NodeID: msg.StepID, Status: session.NodeStatusFailed})
		m.spinning = false
		if msg.Reason != "" {
			m.output = append(m.output, "✗ "+msg.Reason)
		}
		return m, waitForSessionMsg(m.sess.Msgs())

	case session.StepSkippedMsg:
		m.setStepStatus(msg.StepID, "skipped")
		m.runState.Apply(engine.Event{Kind: "step/skipped", Timestamp: time.Now().UTC().Format(time.RFC3339Nano), Payload: map[string]any{"step_id": msg.StepID}})
		m.graph.Apply(session.NodeEvent{NodeID: msg.StepID, Status: session.NodeStatusSkipped})
		m.spinning = false
		return m, waitForSessionMsg(m.sess.Msgs())

	case session.IterationStartedMsg:
		state := iterationState{
			Index: msg.Index,
			Total: msg.Total,
			As:    msg.As,
			Value: fmt.Sprint(msg.Value),
		}
		m.activeIteration[msg.StepID] = state
		m.addIterationHeader(msg.StepID, state)
		return m, waitForSessionMsg(m.sess.Msgs())

	case session.IterationCompletedMsg:
		delete(m.activeIteration, msg.StepID)
		return m, waitForSessionMsg(m.sess.Msgs())

	case session.RunCompletedMsg:
		m.status = "completed"
		m.spinning = false
		return m, nil

	case session.RunFailedMsg:
		m.status = "failed"
		m.err = msg.Reason
		m.spinning = false
		return m, nil

	case session.WarningMsg:
		// Nonfatal (AR-ENUM-12): append and keep waiting for the next
		// message. Never touches m.status/m.err -- CE-W-01 requires the
		// run to proceed, not fail, when a warning is emitted.
		m.warnings = append(m.warnings, msg)
		return m, waitForSessionMsg(m.sess.Msgs())

	// --- interaction requests ---
	case session.ChoiceRequestMsg:
		m.reviewingInteraction = false
		m.outputScroll = 0
		m.activeInteraction = interaction.NewChoiceModel(msg)
		return m, waitForSessionMsg(m.sess.Msgs())

	case session.DecisionRequestMsg:
		m.reviewingInteraction = false
		m.outputScroll = 0
		m.activeInteraction = interaction.NewDecisionModel(msg)
		return m, waitForSessionMsg(m.sess.Msgs())

	case session.FormRequestMsg:
		m.reviewingInteraction = false
		m.outputScroll = 0
		m.lastFormPrompt = msg.Prompt
		// Build initial values from any FromStep annotations.
		initialValues := make(map[string]string)
		for _, field := range msg.Fields {
			if field.InitialValue != "" {
				initialValues[field.Name] = field.InitialValue
			} else if field.FromStep != "" {
				if out, ok := m.stepOutputs[field.FromStep]; ok {
					initialValues[field.Name] = out
				}
			}
		}
		// Use MultiFieldFormModel when: multiple fields, any boolean field, or any select field.
		hasBooleanField := false
		hasSelectField := false
		for _, f := range msg.Fields {
			if f.Type == "boolean" {
				hasBooleanField = true
			}
			if f.Type == "select" {
				hasSelectField = true
			}
		}
		if len(msg.Fields) == 1 && !hasBooleanField && !hasSelectField {
			// PromptPanelStyle: Width(m.width-2) outer, -2 rounded border, -4 Padding(0,2) → inner = m.width-8.
			m.activeInteraction = interaction.NewSingleFieldModel(msg).WithWidth(m.width - 8)
		} else {
			m.activeInteraction = interaction.NewMultiFieldFormModelWithValues(msg, initialValues).WithWidth(m.width - 8)
		}
		return m, waitForSessionMsg(m.sess.Msgs())

	case interaction.AckRequestMsg:
		m.reviewingInteraction = false
		m.outputScroll = 0
		m.activeInteraction = interaction.NewAckModel(msg)
		return m, waitForSessionMsg(m.sess.Msgs())

	// --- interaction completion ---
	case interaction.DoneMsg:
		m.sess.Respond(msg.Response)
		m.activeInteraction = nil
		m.reviewingInteraction = false
		m.outputScroll = 0
		return m, nil

	// --- spinner tick ---
	case spinTickMsg:
		m.spinnerFrame = (m.spinnerFrame + 1) % len(spinnerFrames)
		if m.spinning {
			return m, spinTick()
		}
		return m, nil
	}

	return m, nil
}

// View implements tea.Model.
func (m *TUIApp) View() string {
	if m.width < 80 || m.height < 24 {
		return fmt.Sprintf("\nTerminal too small (%dx%d).\nResize to at least 80x24 to continue.\n", m.width, m.height)
	}
	if m.activeInteraction != nil {
		return m.renderLayoutWithPrompt()
	}
	return m.render3PanelLayout()
}

// render3PanelLayout renders the main 3-panel layout.
func (m *TUIApp) render3PanelLayout() string {
	stepListWidth := m.width * 30 / 100
	outputWidth := m.width - stepListWidth - 1
	contentHeight := m.height - 2

	// Left panel: step list
	stepList := m.renderStepList(stepListWidth, contentHeight)

	// Right panel: output
	output := m.renderOutput(outputWidth, contentHeight)

	// Combine panels
	topRow := lipgloss.JoinHorizontal(lipgloss.Top, stepList, output)

	// Bottom: status bar
	statusBar := m.renderStatusBar()

	return lipgloss.JoinVertical(lipgloss.Left, topRow, statusBar)
}

// renderStepList renders the left panel with the step list.
func (m *TUIApp) renderStepList(width, height int) string {
	// innerW is the usable content width inside the panel (subtract padding of 1 on each side).
	innerW := width - 2
	if innerW < 10 {
		innerW = 10
	}

	// Truncate a raw (unstyled) string to innerW runes, adding ellipsis if needed.
	truncate := func(s string) string {
		runes := []rune(s)
		if len(runes) <= innerW {
			return s
		}
		return string(runes[:innerW-1]) + "…"
	}

	header := []string{
		StepRunningStyle.Render(truncate(fmt.Sprintf("Runbook: %s", m.runbookName))),
		"",
	}

	rows := m.buildStepRows()
	var stepLines []string
	focusedRow := -1
	for i, r := range rows {
		indent := strings.Repeat("  ", r.step.Depth)

		// Iteration headers are rendered as a banner row, not a numbered step.
		if r.step.Kind == "__iteration_header__" {
			banner := fmt.Sprintf("%s── %s ──", indent, r.step.Name)
			stepLines = append(stepLines, lipgloss.NewStyle().Faint(true).Render(truncate(banner)))
			continue
		}

		var icon string
		if r.step.Status == "running" {
			icon = spinnerFrames[m.spinnerFrame]
		} else {
			icon = StepStatusIcon(r.step.Status)
		}
		style := StepStatusStyle(r.step.Status)
		label := r.step.Name
		// Add include alias annotation on synthetic include rows.
		if r.includeAlias != "" {
			label = fmt.Sprintf("%s  (include: %s)", label, r.includeAlias)
		}
		// Annotate branch arm bodies with the arm label (which arm fired).
		if r.step.ParentKind == "branch" && r.step.BranchLabel != "" {
			label = fmt.Sprintf("%s  (taken: %s)", label, r.step.BranchLabel)
		}
		// Annotate iterate steps with their loop variable + total iteration count
		// observed so far.
		if r.step.Kind == "iterate" {
			n, as := m.iterateBadgeFor(r.step.ID)
			if as != "" && n > 0 {
				label = fmt.Sprintf("%s  (iterate over %s, %d×)", label, as, n)
			}
		}
		rawLine := truncate(fmt.Sprintf("%s %s%s %s", icon, indent, r.address, label))
		line := style.Render(rawLine)
		// Highlight the focused step with bold+underline and a ▶ prefix.
		if m.focusedStepIdx >= 0 && r.focusIdx == m.focusedStepIdx {
			line = lipgloss.NewStyle().Bold(true).Underline(true).Render("▶ " + rawLine)
			focusedRow = len(stepLines)
		}
		_ = i
		stepLines = append(stepLines, line)
	}

	// Available rows for step lines: panel height minus header rows minus padding rows.
	// StepListStyle has no top/bottom border (only a right border), so no border rows.
	// Use height - len(header) - 2 as a conservative estimate (matches prior logic).
	maxStepLines := height - len(header) - 2
	if maxStepLines < 1 {
		maxStepLines = 1
	}
	// Scroll to keep the most-recently-added (active) step visible.
	if len(stepLines) > maxStepLines {
		start := len(stepLines) - maxStepLines
		if focusedRow >= 0 && focusedRow < start {
			start = focusedRow
		}
		if start+maxStepLines > len(stepLines) {
			start = len(stepLines) - maxStepLines
		}
		stepLines = stepLines[start : start+maxStepLines]
	}

	content := strings.Join(append(header, stepLines...), "\n")
	// Height() sets minimum height (for JoinHorizontal alignment).
	// MaxHeight() ensures we never exceed the allocated rows even if content
	// somehow wraps (safety net).
	return StepListStyle.Width(width).Height(height).MaxHeight(height).Render(content)
}

// renderOutput renders the right panel with step output.
// Uses the RunGraph's focused output: shows a single step's output when focused,
// or all step outputs aggregated when unfocused.
// Falls back to a detail card when a focused step has no output.
func (m *TUIApp) renderOutput(width, height int) string {
	if m.previewMode != previewModeOff {
		return m.renderPreviewPane(width, height)
	}
	raw := m.graph.FocusedOutput()
	if raw == "" {
		raw = m.stepDetailCard()
	}
	lines := wrapOutputLines(raw, width-2)
	maxStart := len(lines) - height
	if maxStart < 0 {
		maxStart = 0
	}
	if m.outputScroll > maxStart {
		m.outputScroll = maxStart
	}
	startLine := maxStart - m.outputScroll
	endLine := startLine + height
	if endLine > len(lines) {
		endLine = len(lines)
	}
	visibleLines := lines[startLine:endLine]
	content := strings.Join(visibleLines, "\n")

	return OutputPanelStyle.Width(width).Height(height).MaxHeight(height).Render(content)
}

func wrapOutputLines(raw string, width int) []string {
	if width < 1 {
		width = 1
	}
	var wrapped []string
	for _, line := range strings.Split(raw, "\n") {
		runes := []rune(line)
		if len(runes) == 0 {
			wrapped = append(wrapped, "")
			continue
		}
		for len(runes) > width {
			wrapped = append(wrapped, string(runes[:width]))
			runes = runes[width:]
		}
		wrapped = append(wrapped, string(runes))
	}
	return wrapped
}

func (m *TUIApp) scrollOutput(direction int) {
	page := m.height - 4
	if page < 1 {
		page = 1
	}
	m.outputScroll += direction * page
	if m.outputScroll < 0 {
		m.outputScroll = 0
	}
}

func (m *TUIApp) enterInteractionReview() {
	m.reviewingInteraction = true
	m.outputScroll = 0
	for i := len(m.steps) - 1; i >= 0; i-- {
		node := m.graph.Node(m.steps[i].ID)
		if node != nil && node.Output != "" {
			m.focusedStepIdx = i
			m.graph.Focus(node.ID)
			return
		}
	}
}

func (m *TUIApp) navigateStep(delta int) {
	rows := m.buildStepRows()
	nav := make([]int, 0, len(rows))
	for _, row := range rows {
		if row.focusIdx >= 0 && row.step.Kind != "__iteration_header__" {
			nav = append(nav, row.focusIdx)
		}
	}
	if len(nav) == 0 {
		return
	}
	pos := -1
	for i, idx := range nav {
		if idx == m.focusedStepIdx {
			pos = i
			break
		}
	}
	if pos < 0 {
		if delta < 0 {
			pos = len(nav) - 1
		} else {
			pos = 0
		}
	} else {
		pos = (pos + delta + len(nav)) % len(nav)
	}
	m.focusedStepIdx = nav[pos]
	m.graph.Focus(m.steps[m.focusedStepIdx].ID)
	m.outputScroll = 0
}

// stepDetailCard returns metadata about the focused step when it has no output,
// or an aggregate summary when nothing is focused. For structural step kinds
// (iterate, branch, end, noop, include) it produces a kind-specific summary
// instead of the bare "(no output)" placeholder.
func (m *TUIApp) stepDetailCard() string {
	node := m.graph.Focused()
	if node == nil {
		// Nothing focused — show placeholder
		return "(no output)"
	}
	kind := string(node.Kind)
	if kind == "" {
		kind = "—"
	}
	icon := StepStatusIcon(string(node.Status))
	sep := strings.Repeat("─", 24)
	header := fmt.Sprintf("%s  %s\n%s\nID:      %s\nKind:    %s\nStatus:  %s %s",
		icon, node.Name, sep, node.ID, kind, icon, string(node.Status))

	// Append timing + attempt + error from runState when available.
	if m.runState != nil {
		ns := m.runState.Get(node.ID)
		if ns.StartedAt != nil {
			header += "\nStarted: " + ns.StartedAt.Local().Format("15:04:05")
		}
		if ns.FinishedAt != nil {
			header += "\nEnded:   " + ns.FinishedAt.Local().Format("15:04:05")
		}
		if ns.DurationMs > 0 {
			header += "\nElapsed: " + formatDuration(ns.DurationMs)
		}
		if ns.Attempt > 1 {
			header += fmt.Sprintf("\nAttempt: %d", ns.Attempt)
		}
		if ns.Error != "" {
			header += "\nError:   " + ns.Error
		}
	}

	// Look up the matching StepView for richer detail.
	var sv *StepView
	for i := range m.steps {
		if m.steps[i].ID == node.ID {
			sv = &m.steps[i]
			break
		}
	}

	switch session.NodeKind(kind) {
	case session.NodeKindIterate:
		return header + "\n\n" + m.iterateDetail(node.ID)
	case session.NodeKindBranch:
		return header + "\n\n" + m.branchDetail(node.ID)
	}
	if sv != nil {
		switch sv.Kind {
		case "end":
			return header + "\n\n(runbook end marker)"
		case "noop":
			return header + "\n\n(no-op step)"
		case "include":
			return header + "\n\n" + m.includeDetail(node.ID)
		}
	}
	return header + "\n\n(no output)"
}

// formatDuration converts a millisecond duration into a compact human
// label (e.g. "230ms", "1.4s", "1m02s").
func formatDuration(ms int64) string {
	if ms < 1000 {
		return fmt.Sprintf("%dms", ms)
	}
	if ms < 60_000 {
		return fmt.Sprintf("%.1fs", float64(ms)/1000.0)
	}
	mins := ms / 60_000
	secs := (ms % 60_000) / 1000
	return fmt.Sprintf("%dm%02ds", mins, secs)
}

// iterateDetail summarizes an iterate step's iterations, listing each value
// with its iteration's roll-up status.
func (m *TUIApp) iterateDetail(iterateID string) string {
	type iter struct {
		index    int
		as       string
		value    string
		status   string
		hasChild bool
	}
	iters := map[int]*iter{}
	// First gather iteration headers.
	for i := range m.steps {
		s := &m.steps[i]
		if s.Kind == "__iteration_header__" && s.ParentID == iterateID {
			iters[s.IterationIndex] = &iter{
				index:  s.IterationIndex,
				as:     s.IterationAs,
				value:  s.IterationValue,
				status: "running",
			}
		}
	}
	// Roll up child statuses by iteration index.
	for i := range m.steps {
		s := &m.steps[i]
		if s.IterationIndex == 0 || s.Kind == "__iteration_header__" {
			continue
		}
		// Walk parents to find if this descends from iterateID.
		cur := s.ParentID
		for cur != "" {
			if cur == iterateID {
				break
			}
			found := false
			for j := range m.steps {
				if m.steps[j].ID == cur {
					cur = m.steps[j].ParentID
					found = true
					break
				}
			}
			if !found {
				cur = ""
			}
		}
		if cur != iterateID {
			continue
		}
		it := iters[s.IterationIndex]
		if it == nil {
			continue
		}
		it.hasChild = true
		switch s.Status {
		case "failed":
			it.status = "failed"
		case "running":
			if it.status != "failed" {
				it.status = "running"
			}
		case "completed", "skipped":
			if it.status != "failed" && it.status != "running" {
				it.status = "completed"
			}
		}
	}
	if len(iters) == 0 {
		return "(no iterations yet)"
	}
	keys := make([]int, 0, len(iters))
	for k := range iters {
		keys = append(keys, k)
	}
	sort.Ints(keys)
	first := iters[keys[0]]
	lines := []string{fmt.Sprintf("Iterating over `%s`  (%d)", first.as, len(iters))}
	for _, k := range keys {
		it := iters[k]
		// Compute completed iteration status: if no children seen, leave as-is.
		ico := StepStatusIcon(it.status)
		lines = append(lines, fmt.Sprintf("  %s %s = %s", ico, it.as, it.value))
	}
	return strings.Join(lines, "\n")
}

// branchDetail summarizes a branch step by reporting the taken arm.
func (m *TUIApp) branchDetail(branchID string) string {
	for i := range m.steps {
		s := &m.steps[i]
		if s.ParentID == branchID && s.ParentKind == "branch" && s.BranchLabel != "" {
			return fmt.Sprintf("Taken arm: %s\n  → %s", s.BranchLabel, s.Name)
		}
	}
	return "(no arm taken yet)"
}

// includeDetail summarizes an include step by listing its direct children.
func (m *TUIApp) includeDetail(includeID string) string {
	var lines []string
	for i := range m.steps {
		s := &m.steps[i]
		if s.ParentID == includeID {
			ico := StepStatusIcon(s.Status)
			lines = append(lines, fmt.Sprintf("  %s %s", ico, s.Name))
		}
	}
	if len(lines) == 0 {
		return "(no nested steps yet)"
	}
	return "Nested steps:\n" + strings.Join(lines, "\n")
}

// renderStatusBar renders the bottom status bar.
func (m *TUIApp) renderStatusBar() string {
	stepCount := len(m.steps)
	currentStep := 0
	for i, step := range m.steps {
		if step.Status == "running" {
			currentStep = i + 1
			break
		}
	}
	if currentStep == 0 && stepCount > 0 {
		// No running step, count completed steps
		for i, step := range m.steps {
			if step.Status == "pending" {
				currentStep = i + 1
				break
			}
		}
		if currentStep == 0 {
			currentStep = stepCount
		}
	}

	line1 := fmt.Sprintf("  %s  │  Step %d of %d  │  Status: %s",
		strings.ToUpper(m.status),
		currentStep,
		stepCount,
		m.status)

	line2 := "  q: quit  │  PgUp/PgDn: output  │  p: preview  │  ?: help"

	if m.status == "completed" {
		if m.focusedStepIdx >= 0 {
			line2 = "  ✓ Run complete — ↑↓ steps  │  PgUp/PgDn: output  │  Esc: show all  │  q: quit"
		} else {
			line2 = "  ✓ Run complete — ↑↓ steps  │  PgUp/PgDn: output  │  p: preview  │  q: quit"
		}
	} else if m.status == "failed" {
		line2 = "  ✗ Run failed — press q to exit"
	}

	if m.err != "" {
		line1 = StepFailedStyle.Render(fmt.Sprintf("  ERROR: %s", m.err))
	}

	bar := StatusBarStyle.Width(m.width).Render(line1 + "\n" + line2)
	if len(m.warnings) > 0 {
		// Nonfatal advisories (CE-W-01): rendered alongside, never in
		// place of, the normal status bar. Always carries the engine's
		// own code verbatim -- never a client-invented one.
		var wb strings.Builder
		for _, w := range m.warnings {
			code := w.Code
			if code == "" {
				code = "warning"
			}
			wb.WriteString(fmt.Sprintf("  ⚠ %s: %s\n", code, w.Message))
		}
		bar = WarningStyle.Width(m.width).Render(strings.TrimRight(wb.String(), "\n")) + "\n" + bar
	}
	return bar
}

// renderLayoutWithPrompt renders the layout with the inline prompt panel at the bottom.
func (m *TUIApp) renderLayoutWithPrompt() string {
	// Measure the actual height needed for the interaction content:
	//   1 line: "─── Your input needed"
	//   1 line: blank separator
	//   N lines: the interaction's own View()
	//   2 lines: top + bottom border of PromptPanelStyle
	var promptH int
	if m.reviewingInteraction {
		promptH = 3
	} else if m.activeInteraction != nil {
		formView := m.activeInteraction.View()
		formLines := len(strings.Split(formView, "\n"))
		promptH = formLines + 4 // title + blank + borders
	}
	if !m.reviewingInteraction && promptH < 8 {
		promptH = 8
	}
	// Never take more than 70% of the terminal height (keep step list visible).
	maxPromptH := m.height * 70 / 100
	if maxPromptH < 8 {
		maxPromptH = 8
	}
	if promptH > maxPromptH {
		promptH = maxPromptH
	}

	contentH := m.height - promptH
	if contentH < 6 {
		contentH = 6
		promptH = m.height - contentH
	}

	stepListW := m.width * 30 / 100
	outputW := m.width - stepListW - 1

	stepList := m.renderStepList(stepListW, contentH)
	output := m.renderOutput(outputW, contentH)
	topRow := lipgloss.JoinHorizontal(lipgloss.Top, stepList, output)

	promptPanel := m.renderPromptPanel(m.width, promptH)

	return lipgloss.JoinVertical(lipgloss.Left, topRow, promptPanel)
}

// renderPromptPanel renders the inline prompt panel that replaces the status bar.
func (m *TUIApp) renderPromptPanel(width, height int) string {
	if m.activeInteraction == nil {
		return ""
	}

	var lines []string
	title := "─── Your input needed  (Esc: review run output)"
	if m.reviewingInteraction {
		title = "─── Reviewing run output  (↑↓ steps, PgUp/PgDn output, Enter/Esc: return to form)"
	}
	lines = append(lines, PromptSectionTitleStyle.Render(title))
	if !m.reviewingInteraction {
		lines = append(lines, "")
		lines = append(lines, m.activeInteraction.View())
	}

	content := strings.Join(lines, "\n")
	// innerH = height - 2 for the rounded border (top + bottom)
	innerH := height - 2
	if innerH < 2 {
		innerH = 2
	}
	return PromptPanelStyle.Width(width - 2).Height(innerH).Render(content)
}

// Helper methods

// setStepStatus updates the status of a step by ID. When the step ran inside
// an active iterate iteration, the most recently added matching row (i.e. the
// current iteration) is updated.
func (m *TUIApp) setStepStatus(stepID, status string) {
	for i := len(m.steps) - 1; i >= 0; i-- {
		if m.steps[i].ID == stepID {
			m.steps[i].Status = status
			return
		}
	}
}

// iterateBadgeFor counts how many iteration headers exist for the given
// iterate step ID and returns (count, loopVarName). Returns (0, "") when no
// iteration has run yet.
func (m *TUIApp) iterateBadgeFor(iterateStepID string) (int, string) {
	prefix := fmt.Sprintf("__iter__:%s:", iterateStepID)
	n := 0
	as := ""
	for i := range m.steps {
		if strings.HasPrefix(m.steps[i].ID, prefix) {
			n++
			if as == "" {
				as = m.steps[i].IterationAs
			}
		}
	}
	return n, as
}

// stepRow is the rendered form of a step entry, with computed hierarchical
// address and any synthetic include/iteration framing.
type stepRow struct {
	step         StepView
	address      string // e.g. "1.", "1.1", "1.1.1", "2.1✓"
	includeAlias string // when this row is a synthetic include header
	focusIdx     int    // index back into m.steps, or -1 for synthetic rows
}

// buildStepRows walks m.steps and produces a flat list of rendered rows with
// hierarchical addresses, ordered by tree position (DFS pre-order) rather
// than arrival order. This is necessary because the engine emits step/started
// in execution order, which for inlined includes is post-order (children
// fire before their including parent).
//
// Include parents (e.g. `check_host`) never fire their own step/started event,
// but the engine emits two synthetic noop fence steps named
// `<include>__with` and `<include>__capture` whose ParentID points to the
// include's grandparent. We use the __with row to recover that linkage,
// synthesize an include row, and hide the fence noops.
func (m *TUIApp) buildStepRows() []stepRow {
	// Each m.steps entry is uniquely identified by (ID, IterationIndex).
	// We build a tree using internal node-keys derived from this pair.
	nodeKey := func(stepID string, iterIdx int) string {
		if iterIdx == 0 {
			return stepID + "#0"
		}
		return fmt.Sprintf("%s#%d", stepID, iterIdx)
	}
	headerKey := func(iterateID string, iterIdx int) string {
		return fmt.Sprintf("__iter__:%s:%d#%d", iterateID, iterIdx, iterIdx)
	}

	// 1. Index __with fence rows by (includeID, iterationIndex) so we can
	// recover an include's parent linkage and alias for any iteration.
	type includeMeta struct {
		grandparentID   string
		grandparentKind string
		depth           int
		alias           string
		arrivalOrder    int
		iterIndex       int
	}
	includeIdx := map[string]includeMeta{} // key: includeID#iterIdx
	for i, s := range m.steps {
		if strings.HasSuffix(s.ID, "__with") && s.Kind == "noop" {
			incID := strings.TrimSuffix(s.ID, "__with")
			key := nodeKey(incID, s.IterationIndex)
			includeIdx[key] = includeMeta{
				grandparentID:   s.ParentID,
				grandparentKind: s.ParentKind,
				depth:           s.Depth,
				alias:           s.IncludeAlias,
				arrivalOrder:    i,
				iterIndex:       s.IterationIndex,
			}
		}
	}

	// 2. Build the node table.
	type node struct {
		key          string
		parentKey    string
		parentKind   string
		arrivalIdx   int
		focusIdx     int       // index into m.steps, -1 for synthetic
		view         *StepView // pointer into m.steps when focusIdx>=0
		synthetic    bool
		includeAlias string
	}
	nodes := []node{}
	nodeByKey := map[string]int{}
	addNode := func(n node) int {
		idx := len(nodes)
		nodes = append(nodes, n)
		nodeByKey[n.key] = idx
		return idx
	}

	// First pass: register every visible step.
	for i := range m.steps {
		s := &m.steps[i]
		if s.Kind == "noop" && (strings.HasSuffix(s.ID, "__with") || strings.HasSuffix(s.ID, "__capture")) {
			continue
		}
		// Determine this row's parent key.
		var parentKey string
		switch {
		case s.Kind == "__iteration_header__":
			// Iteration headers nest directly under the iterate step.
			parentKey = nodeKey(s.ParentID, 0)
		case s.IterationIndex > 0 && s.ParentKind == "iterate":
			// Direct child of iterate inside an iteration: nest under that
			// iteration's header.
			parentKey = headerKey(s.ParentID, s.IterationIndex)
		case s.IterationIndex > 0:
			// Inside an iteration but parent is non-iterate (e.g. include).
			// Parent's row was created with the same iteration index.
			parentKey = nodeKey(s.ParentID, s.IterationIndex)
		default:
			parentKey = nodeKey(s.ParentID, 0)
		}
		// Top-level rows have ParentID="", so parentKey = "#0" — collapse to "".
		if s.ParentID == "" {
			parentKey = ""
		}
		addNode(node{
			key:          nodeKey(s.ID, s.IterationIndex),
			parentKey:    parentKey,
			parentKind:   s.ParentKind,
			arrivalIdx:   i,
			focusIdx:     i,
			view:         s,
			includeAlias: s.IncludeAlias,
		})
	}

	// Second pass: synthesize include parents whose children are present but
	// the include itself never fired (sub-engine path). One synthetic row
	// per (includeID, iterationIndex).
	type includeNeed struct {
		id        string
		iterIndex int
	}
	needed := []includeNeed{}
	seen := map[string]bool{}
	for i := range m.steps {
		s := &m.steps[i]
		if s.ParentKind != "include" || s.ParentID == "" {
			continue
		}
		key := nodeKey(s.ParentID, s.IterationIndex)
		if seen[key] {
			continue
		}
		if _, exists := nodeByKey[key]; exists {
			continue
		}
		seen[key] = true
		needed = append(needed, includeNeed{id: s.ParentID, iterIndex: s.IterationIndex})
	}
	for _, n := range needed {
		key := nodeKey(n.id, n.iterIndex)
		meta, hasMeta := includeIdx[key]
		if !hasMeta {
			// Best-effort fallback to any iteration's metadata.
			for _, im := range includeIdx {
				if im.alias != "" {
					meta = im
					break
				}
			}
		}
		// Determine the include's parent key (relative to its iteration).
		var parentKey string
		if n.iterIndex > 0 && meta.grandparentKind == "iterate" {
			parentKey = headerKey(meta.grandparentID, n.iterIndex)
		} else {
			parentKey = nodeKey(meta.grandparentID, n.iterIndex)
		}
		if meta.grandparentID == "" {
			parentKey = ""
		}
		addNode(node{
			key:        key,
			parentKey:  parentKey,
			parentKind: meta.grandparentKind,
			arrivalIdx: meta.arrivalOrder,
			focusIdx:   -1,
			view: &StepView{
				ID:             n.id,
				Name:           n.id,
				Status:         "running",
				Kind:           "include",
				Depth:          meta.depth,
				ParentID:       meta.grandparentID,
				ParentKind:     meta.grandparentKind,
				IncludeAlias:   meta.alias,
				IterationIndex: n.iterIndex,
			},
			synthetic:    true,
			includeAlias: meta.alias,
		})
	}

	// 3. Build children adjacency, sorted by arrival index for stable order.
	children := map[string][]int{}
	var roots []int
	for i, n := range nodes {
		if n.parentKey == "" {
			roots = append(roots, i)
		} else if _, ok := nodeByKey[n.parentKey]; ok {
			children[n.parentKey] = append(children[n.parentKey], i)
		} else {
			roots = append(roots, i)
		}
	}
	sortByArrival := func(ids []int) {
		sort.SliceStable(ids, func(a, b int) bool {
			return nodes[ids[a]].arrivalIdx < nodes[ids[b]].arrivalIdx
		})
	}
	sortByArrival(roots)
	for k := range children {
		sortByArrival(children[k])
	}

	// Roll up status onto synthetic include rows: if all visible children
	// are completed/skipped, mark the synthetic parent completed; if any
	// child failed, mark failed. Multiple passes handle nested includes.
	for pass := 0; pass < 5; pass++ {
		changed := false
		for i := range nodes {
			if !nodes[i].synthetic {
				continue
			}
			kids := children[nodes[i].key]
			if len(kids) == 0 {
				continue
			}
			allDone := true
			anyFailed := false
			for _, k := range kids {
				st := nodes[k].view.Status
				if st == "failed" {
					anyFailed = true
					allDone = false
					break
				}
				if st != "completed" && st != "skipped" {
					allDone = false
				}
			}
			newStatus := nodes[i].view.Status
			switch {
			case anyFailed:
				newStatus = "failed"
			case allDone:
				newStatus = "completed"
			}
			if newStatus != nodes[i].view.Status {
				nodes[i].view.Status = newStatus
				changed = true
			}
		}
		if !changed {
			break
		}
	}

	// 4. DFS pre-order, computing hierarchical addresses.
	rows := make([]stepRow, 0, len(nodes))
	var visit func(idx int, parentAddr string, siblingIdx int)
	visit = func(idx int, parentAddr string, siblingIdx int) {
		n := nodes[idx]
		view := *n.view
		var addr string
		switch {
		case view.Kind == "__iteration_header__":
			// Iteration headers don't get an address.
			addr = ""
		case parentAddr == "":
			addr = fmt.Sprintf("%d.", siblingIdx+1)
		default:
			base := strings.TrimSuffix(parentAddr, ".")
			if view.ParentKind == "branch" {
				glyph := "✓"
				if view.Status == "failed" {
					glyph = "✗"
				}
				addr = fmt.Sprintf("%s.%d%s", base, siblingIdx+1, glyph)
			} else {
				addr = fmt.Sprintf("%s.%d", base, siblingIdx+1)
			}
		}
		rows = append(rows, stepRow{
			step:         view,
			address:      addr,
			includeAlias: n.includeAlias,
			focusIdx:     n.focusIdx,
		})
		// For iteration headers, addresses for children should number from 1
		// inside the header — pass parentAddr (the iterate's address) so
		// children get e.g. 1.1, 1.2.
		nextParentAddr := addr
		if view.Kind == "__iteration_header__" {
			nextParentAddr = parentAddr
		}
		for j, childIdx := range children[n.key] {
			visit(childIdx, nextParentAddr, j)
		}
	}
	for j, rootIdx := range roots {
		visit(rootIdx, "", j)
	}
	return rows
}

// addOrUpdateStep adds a new step or updates an existing one from a
// StepStartedMsg. Steps inside an active iterate iteration are keyed by
// (stepID, iterationIndex) so each iteration produces its own row. Steps
// outside any iterate are keyed by stepID only.
func (m *TUIApp) addOrUpdateStep(msg session.StepStartedMsg, name, status string) {
	iterState, iterOwner := m.activeIterationFor(msg.ParentStepID)
	for i := range m.steps {
		if m.steps[i].ID != msg.StepID {
			continue
		}
		// When inside an iterate, only collide with the row from the SAME
		// iteration; a different iteration index becomes a new row.
		if iterOwner != "" && m.steps[i].IterationIndex != iterState.Index {
			continue
		}
		m.steps[i].Name = name
		m.steps[i].Status = status
		m.steps[i].Depth = msg.NestDepth
		m.steps[i].Kind = msg.Type
		m.steps[i].ParentID = msg.ParentStepID
		m.steps[i].ParentKind = msg.ParentKind
		m.steps[i].IncludeAlias = msg.IncludeAlias
		m.steps[i].BranchLabel = msg.BranchLabel
		return
	}
	entry := StepView{
		ID:           msg.StepID,
		Name:         name,
		Status:       status,
		Kind:         msg.Type,
		Depth:        msg.NestDepth,
		DisplayOrder: msg.DisplayOrder,
		ParentID:     msg.ParentStepID,
		ParentKind:   msg.ParentKind,
		IncludeAlias: msg.IncludeAlias,
		BranchLabel:  msg.BranchLabel,
	}
	if iterOwner != "" {
		entry.IterationIndex = iterState.Index
		entry.IterationAs = iterState.As
		entry.IterationValue = iterState.Value
	}
	m.steps = append(m.steps, entry)
}

// activeIterationFor walks the parent-ID chain from parentID upward (using
// already-stored StepViews) and returns the iteration state of the nearest
// ancestor whose ID is in m.activeIteration. The returned ownerID is "" when
// no iterate ancestor is currently iterating.
//
// When the chain hits a parent that has no event of its own (e.g. an include
// step that the engine never emits), we fall back to the matching `__with`
// fence row to continue walking, and we trust the most-recent such row to
// reflect the current iteration.
func (m *TUIApp) activeIterationFor(parentID string) (iterationState, string) {
	visited := map[string]bool{}
	for parentID != "" && !visited[parentID] {
		if state, ok := m.activeIteration[parentID]; ok {
			return state, parentID
		}
		visited[parentID] = true
		next := ""
		// Direct lookup first.
		for i := len(m.steps) - 1; i >= 0; i-- {
			if m.steps[i].ID == parentID {
				next = m.steps[i].ParentID
				break
			}
		}
		// Fallback: include parents have no row of their own. Look for a
		// matching `__with` fence row (most recent wins so we land on the
		// current iteration).
		if next == "" {
			fence := parentID + "__with"
			for i := len(m.steps) - 1; i >= 0; i-- {
				if m.steps[i].ID == fence {
					if state, ok := m.activeIteration[m.steps[i].ParentID]; ok {
						return state, m.steps[i].ParentID
					}
					next = m.steps[i].ParentID
					break
				}
			}
		}
		parentID = next
	}
	return iterationState{}, ""
}

// addIterationHeader inserts (or updates) a synthetic header row marking the
// start of an iteration, e.g. `── svc = registry.npmjs.org ──`. The row is
// keyed by (iterateStepID, iterationIndex) and never collides with subsequent
// iterations of the same iterate.
func (m *TUIApp) addIterationHeader(iterateStepID string, state iterationState) {
	headerID := fmt.Sprintf("__iter__:%s:%d", iterateStepID, state.Index)
	for i := range m.steps {
		if m.steps[i].ID == headerID {
			return
		}
	}
	// Look up the iterate row to inherit its depth.
	depth := 0
	for i := range m.steps {
		if m.steps[i].ID == iterateStepID {
			depth = m.steps[i].Depth + 1
			break
		}
	}
	m.steps = append(m.steps, StepView{
		ID:             headerID,
		Name:           fmt.Sprintf("%s = %s", state.As, state.Value),
		Status:         "running",
		Kind:           "__iteration_header__",
		Depth:          depth,
		ParentID:       iterateStepID,
		ParentKind:     "iterate",
		IterationIndex: state.Index,
		IterationAs:    state.As,
		IterationValue: state.Value,
	})
}
