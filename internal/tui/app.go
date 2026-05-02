package tui

import (
"fmt"
"strings"
"time"

tea "github.com/charmbracelet/bubbletea"
"github.com/charmbracelet/lipgloss"
"github.com/ormasoftchile/gert-tui/internal/interaction"
"github.com/ormasoftchile/gert-tui/internal/session"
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
activeInteraction tea.Model

// Spinner
spinnerFrame int  // 0-9 cycling through spinner chars
spinning     bool // true when a step is running

// Status
status         string // "running" | "completed" | "failed"
err            string
lastFormPrompt string // prompt text of the most recent FormRequestMsg

// focusedStepIdx is the index into m.graph.Nodes() of the currently focused step.
// -1 means no step is focused (show aggregate output).
focusedStepIdx int
}

// StepView is a display-friendly representation of a step.
type StepView struct {
ID           string
Name         string
Status       string // "pending" | "running" | "done" | "completed" | "failed" | "skipped"
Depth        int
DisplayOrder int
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
}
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
// q quits only when no interaction is active.
if m.activeInteraction == nil {
if msg.Type == tea.KeyRunes && string(msg.Runes) == "q" {
return m, tea.Quit
}
}
// Step focus navigation — only when run is completed and no interaction is active.
if m.status == "completed" && m.activeInteraction == nil {
nodes := m.graph.Nodes()
n := len(nodes)
if n > 0 {
switch {
case msg.Type == tea.KeyUp || (msg.Type == tea.KeyRunes && string(msg.Runes) == "k"):
if m.focusedStepIdx <= 0 {
m.focusedStepIdx = n - 1
} else {
m.focusedStepIdx--
}
m.graph.Focus(nodes[m.focusedStepIdx].ID)
return m, nil
case msg.Type == tea.KeyDown || (msg.Type == tea.KeyRunes && string(msg.Runes) == "j"):
if m.focusedStepIdx < 0 || m.focusedStepIdx >= n-1 {
m.focusedStepIdx = 0
} else {
m.focusedStepIdx++
}
m.graph.Focus(nodes[m.focusedStepIdx].ID)
return m, nil
case msg.Type == tea.KeyEsc:
m.focusedStepIdx = -1
m.graph.Unfocus()
return m, nil
}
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
m.addOrUpdateStep(msg.StepID, title, "running", msg.NestDepth, msg.DisplayOrder)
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
m.graph.Apply(session.NodeEvent{NodeID: msg.StepID, Status: session.NodeStatusCompleted})
m.spinning = false
return m, waitForSessionMsg(m.sess.Msgs())

case session.StepFailedMsg:
m.setStepStatus(msg.StepID, "failed")
m.graph.Apply(session.NodeEvent{NodeID: msg.StepID, Status: session.NodeStatusFailed})
m.spinning = false
if msg.Reason != "" {
m.output = append(m.output, "✗ "+msg.Reason)
}
return m, waitForSessionMsg(m.sess.Msgs())

case session.StepSkippedMsg:
m.setStepStatus(msg.StepID, "skipped")
m.graph.Apply(session.NodeEvent{NodeID: msg.StepID, Status: session.NodeStatusSkipped})
m.spinning = false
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

// --- interaction requests ---
case session.ChoiceRequestMsg:
m.activeInteraction = interaction.NewChoiceModel(msg)
return m, waitForSessionMsg(m.sess.Msgs())

	case session.DecisionRequestMsg:
		m.activeInteraction = interaction.NewDecisionModel(msg)
		return m, waitForSessionMsg(m.sess.Msgs())

case session.FormRequestMsg:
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
m.activeInteraction = interaction.NewAckModel(msg)
return m, waitForSessionMsg(m.sess.Msgs())

// --- interaction completion ---
case interaction.DoneMsg:
m.sess.Respond(msg.Response)
m.activeInteraction = nil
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

var stepLines []string
for i, step := range m.steps {
var icon string
if step.Status == "running" {
icon = spinnerFrames[m.spinnerFrame]
} else {
icon = StepStatusIcon(step.Status)
}
style := StepStatusStyle(step.Status)
indent := strings.Repeat("  ", step.Depth)
rawLine := truncate(fmt.Sprintf("%s %s%d. %s", icon, indent, i+1, step.Name))
line := style.Render(rawLine)
// Highlight the focused step with bold+underline and a ▶ prefix.
if m.focusedStepIdx >= 0 && i == m.focusedStepIdx {
line = lipgloss.NewStyle().Bold(true).Underline(true).Render("▶ " + rawLine)
}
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
stepLines = stepLines[len(stepLines)-maxStepLines:]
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
raw := m.graph.FocusedOutput()
if raw == "" {
raw = m.stepDetailCard()
}
lines := strings.Split(raw, "\n")

// Show last N lines that fit
startLine := 0
if len(lines) > height {
startLine = len(lines) - height
}
visibleLines := lines[startLine:]
content := strings.Join(visibleLines, "\n")

return OutputPanelStyle.Width(width).Height(height).MaxHeight(height).Render(content)
}

// stepDetailCard returns metadata about the focused step when it has no output,
// or an aggregate summary when nothing is focused.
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
return fmt.Sprintf("%s  %s\n%s\nKind:    %s\nStatus:  %s %s\n\n(no output)",
icon, node.Name, sep, kind, icon, string(node.Status))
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

line2 := "  q: quit  │  ↑↓: scroll   │  ?: help"

if m.status == "completed" {
if m.focusedStepIdx >= 0 {
line2 = "  ✓ Run complete — ↑↓ navigate steps  │  Esc: show all  │  q: quit"
} else {
line2 = "  ✓ Run complete — ↑↓ to navigate steps  │  q: quit"
}
} else if m.status == "failed" {
line2 = "  ✗ Run failed — press q to exit"
}

if m.err != "" {
line1 = StepFailedStyle.Render(fmt.Sprintf("  ERROR: %s", m.err))
}

return StatusBarStyle.Width(m.width).Render(line1 + "\n" + line2)
}

// renderLayoutWithPrompt renders the layout with the inline prompt panel at the bottom.
func (m *TUIApp) renderLayoutWithPrompt() string {
// Measure the actual height needed for the interaction content:
//   1 line: "─── Your input needed"
//   1 line: blank separator
//   N lines: the interaction's own View()
//   2 lines: top + bottom border of PromptPanelStyle
var promptH int
if m.activeInteraction != nil {
formView := m.activeInteraction.View()
formLines := len(strings.Split(formView, "\n"))
promptH = formLines + 4 // title + blank + borders
}
if promptH < 8 {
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
lines = append(lines, PromptSectionTitleStyle.Render("─── Your input needed"))
lines = append(lines, "")
lines = append(lines, m.activeInteraction.View())

content := strings.Join(lines, "\n")
// innerH = height - 2 for the rounded border (top + bottom)
innerH := height - 2
if innerH < 2 {
innerH = 2
}
return PromptPanelStyle.Width(width - 2).Height(innerH).Render(content)
}

// Helper methods

// setStepStatus updates the status of a step by ID.
func (m *TUIApp) setStepStatus(stepID, status string) {
for i := range m.steps {
if m.steps[i].ID == stepID {
m.steps[i].Status = status
return
}
}
}

// addOrUpdateStep adds a new step or updates an existing one.
// New steps are inserted at the position matching displayOrder so the list
// always reflects the runbook authoring order (parent before children),
// regardless of post-order execution.
func (m *TUIApp) addOrUpdateStep(stepID, name, status string, depth, displayOrder int) {
for i := range m.steps {
if m.steps[i].ID == stepID {
m.steps[i].Name = name
m.steps[i].Status = status
m.steps[i].Depth = depth
return
}
}
entry := StepView{
ID:           stepID,
Name:         name,
Status:       status,
Depth:        depth,
DisplayOrder: displayOrder,
}
// Insert in display order position.
for i, s := range m.steps {
if s.DisplayOrder > displayOrder {
m.steps = append(m.steps, StepView{})
copy(m.steps[i+1:], m.steps[i:])
m.steps[i] = entry
return
}
}
m.steps = append(m.steps, entry)
}
