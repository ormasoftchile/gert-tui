package tui

import (
	"fmt"
	"strings"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/ormasoftchile/gert/pkg/engine"
	"github.com/ormasoftchile/gert/pkg/input"
)

// TUIApp is the main bubbletea Model for the 3-panel TUI.
type TUIApp struct {
	// Layout
	width  int
	height int

	// Run state
	handle      engine.RunHandle
	runbookName string
	plan        *engine.ExecutionPlan

	// Step tracking
	steps      []StepView
	currentIdx int
	output     []string // lines for the output panel

	// Prompt state
	pendingPrompt  *PromptRequest
	promptInput    string
	promptCursor   int
	promptOptions  []string
	promptSel      int
	promptFormData map[string]interface{}
	promptFieldIdx int // index of the currently active form field

	// Channels
	promptReqs chan PromptRequest
	events     <-chan engine.Event

	// Status
	status string // "running" | "completed" | "failed" | "cancelled"
	err    string // last error message
	done   bool
}

// StepView is a display-friendly representation of a step.
type StepView struct {
	ID     string
	Name   string
	Status string // "pending" | "running" | "done" | "failed" | "skipped"
	Depth  int
}

// NewTUIApp creates a new TUI application model.
func NewTUIApp(handle engine.RunHandle, runbookName string, promptReqs chan PromptRequest) *TUIApp {
	state := handle.State()
	steps := make([]StepView, 0)

	// Build step views from the execution plan
	if state.Plan != nil {
		for i, resolvedStep := range state.Plan.Steps {
			name := resolvedStep.ID
			if i < len(state.Plan.Steps) {
				name = resolvedStep.ID
			}
			steps = append(steps, StepView{
				ID:     resolvedStep.ID,
				Name:   name,
				Status: "pending",
				Depth:  resolvedStep.Depth,
			})
		}
	}

	return &TUIApp{
		handle:      handle,
		runbookName: runbookName,
		plan:        state.Plan,
		steps:       steps,
		currentIdx:  -1,
		output:      []string{},
		promptReqs:  promptReqs,
		events:      handle.Events(),
		status:      "running",
		width:       80,
		height:      24,
	}
}

// Init implements tea.Model.
func (m *TUIApp) Init() tea.Cmd {
	return tea.Batch(
		waitForEvent(m.events),
		waitForPrompt(m.promptReqs),
	)
}

// Update implements tea.Model.
func (m *TUIApp) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.width = msg.Width
		m.height = msg.Height
		return m, nil

	case tea.KeyMsg:
		if m.pendingPrompt != nil {
			return m.handlePromptKey(msg)
		}

		switch msg.String() {
		case "q", "ctrl+c":
			m.done = true
			return m, tea.Quit
		}
		return m, nil

	case eventMsg:
		return m.handleEvent(engine.Event(msg))

	case promptMsg:
		return m.handlePromptRequest(PromptRequest(msg))
	}

	return m, nil
}

// View implements tea.Model.
func (m *TUIApp) View() string {
	if m.width < 80 || m.height < 24 {
		return fmt.Sprintf("\nTerminal too small (%dx%d).\nResize to at least 80x24 to continue.\n", m.width, m.height)
	}
	if m.pendingPrompt != nil {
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
	var lines []string
	lines = append(lines, StepRunningStyle.Render(fmt.Sprintf("Runbook: %s", m.runbookName)))
	lines = append(lines, "")

	for i, step := range m.steps {
		icon := StepStatusIcon(step.Status)
		style := StepStatusStyle(step.Status)
		indent := strings.Repeat("  ", step.Depth)
		line := fmt.Sprintf("%s %s%d. %s", icon, indent, i+1, step.Name)
		lines = append(lines, style.Render(line))
	}

	content := strings.Join(lines, "\n")
	return StepListStyle.Width(width).Height(height).Render(content)
}

// renderOutput renders the right panel with step output.
func (m *TUIApp) renderOutput(width, height int) string {
	// Show last N lines that fit
	startLine := 0
	if len(m.output) > height {
		startLine = len(m.output) - height
	}

	visibleLines := m.output[startLine:]
	content := strings.Join(visibleLines, "\n")

	return OutputPanelStyle.Width(width).Height(height).Render(content)
}

// renderStatusBar renders the bottom status bar.
func (m *TUIApp) renderStatusBar() string {
	line1 := fmt.Sprintf("  %s  │  Step %d of %d  │  Status: %s",
		strings.ToUpper(m.status),
		m.currentIdx+1,
		len(m.steps),
		m.status)

	line2 := "  q: quit  │  ↑↓: scroll   │  ?: help"

	if m.err != "" {
		line1 = StepFailedStyle.Render(fmt.Sprintf("  ERROR: %s", m.err))
	}

	return StatusBarStyle.Width(m.width).Render(line1 + "\n" + line2)
}

// renderPromptModal renders a centered prompt modal.
func (m *TUIApp) renderPromptModal() string {
	if m.pendingPrompt == nil {
		return ""
	}

	var content []string
	subtextStyle := lipgloss.NewStyle().Foreground(ColorSubtext0)
	textStyle := lipgloss.NewStyle().Foreground(ColorText)

	switch m.pendingPrompt.Kind {
	case "choice":
		req := m.pendingPrompt.Payload.(input.ChoiceRequest)
		content = append(content, PromptTitleStyle.Render(req.Prompt))
		content = append(content, "")
		for i, opt := range req.Options {
			style := PromptOptionStyle
			prefix := "  "
			if i == m.promptSel {
				style = PromptOptionSelectedStyle
				prefix = "▶ "
			}
			content = append(content, style.Render(fmt.Sprintf("%s%s", prefix, opt.Label)))
		}
		content = append(content, "")
		content = append(content, subtextStyle.Render("Use ↑↓ to navigate, Enter to select"))

	case "decision":
		req := m.pendingPrompt.Payload.(input.DecisionRequest)
		content = append(content, PromptTitleStyle.Render(req.Prompt))
		content = append(content, "")
		for i, route := range req.Routes {
			style := PromptOptionStyle
			prefix := "  "
			if i == m.promptSel {
				style = PromptOptionSelectedStyle
				prefix = "▶ "
			}
			content = append(content, style.Render(fmt.Sprintf("%s%s", prefix, route.Label)))
		}
		content = append(content, "")
		content = append(content, subtextStyle.Render("Use ↑↓ to navigate, Enter to select"))

	case "form":
		req := m.pendingPrompt.Payload.(input.FormRequest)
		content = append(content, PromptTitleStyle.Render(req.Prompt))
		content = append(content, "")
		for _, field := range req.Fields {
			label := field.Label
			if field.Required {
				label += " *"
			}
			content = append(content, textStyle.Render(label))
			content = append(content, PromptInputStyle.Render(m.promptInput))
		}
		content = append(content, "")
		content = append(content, subtextStyle.Render("Type your answer, Enter to submit"))
	}

	return PromptModalStyle.Render(strings.Join(content, "\n"))
}

// promptPanelHeight returns the total outer height (including border) needed for the inline prompt panel.
// Floor rule: content area above the prompt must never be less than 8 lines.
func (m *TUIApp) promptPanelHeight() int {
	if m.pendingPrompt == nil {
		return 0
	}

	var contentLines int
	switch m.pendingPrompt.Kind {
	case "choice":
		req := m.pendingPrompt.Payload.(input.ChoiceRequest)
		contentLines = len(req.Options)
	case "decision":
		req := m.pendingPrompt.Payload.(input.DecisionRequest)
		contentLines = len(req.Routes)
	case "form":
		req := m.pendingPrompt.Payload.(input.FormRequest)
		// Each field: 1 label + 1 input box (with border = 3 rendered lines) = 3 lines
		// Plus: 1 blank between fields
		contentLines = len(req.Fields)*3 + max(0, len(req.Fields)-1)
	default:
		contentLines = 1
	}

	// base = 2 (border) + 1 (section title) + 1 (prompt) + 1 (blank) + contentLines + 1 (blank) + 1 (instruction)
	base := 7 + contentLines

	// Cap so that the top content area never falls below 8 lines
	max := m.height - 8
	if base > max {
		base = max
	}
	if base < 7 {
		base = 7
	}
	return base
}

// renderLayoutWithPrompt renders the 3-panel layout with the inline prompt panel at the bottom.
// The status bar is hidden; the prompt panel takes its place (and more).
func (m *TUIApp) renderLayoutWithPrompt() string {
	promptH := m.promptPanelHeight()
	contentH := m.height - promptH

	stepListW := m.width * 30 / 100
	outputW := m.width - stepListW - 1

	stepList := m.renderStepList(stepListW, contentH)
	output := m.renderOutput(outputW, contentH)
	topRow := lipgloss.JoinHorizontal(lipgloss.Top, stepList, output)

	promptPanel := m.renderPromptPanel(m.width, promptH)

	return lipgloss.JoinVertical(lipgloss.Left, topRow, promptPanel)
}

// renderPromptPanel renders the inline prompt panel that replaces the status bar.
// width and height are the desired outer dimensions (including border).
func (m *TUIApp) renderPromptPanel(width, height int) string {
	if m.pendingPrompt == nil {
		return ""
	}

	subtextStyle := lipgloss.NewStyle().Foreground(ColorSubtext0)
	labelStyle := lipgloss.NewStyle().Foreground(ColorSubtext0)

	// innerHeight = lines available inside the border
	innerHeight := height - 2
	// maxOptions = inner lines minus fixed lines: section title + prompt + blank + blank + instruction = 5
	maxOptions := innerHeight - 5
	if maxOptions < 1 {
		maxOptions = 1
	}

	var lines []string
	lines = append(lines, PromptSectionTitleStyle.Render("─── Your input needed"))

	switch m.pendingPrompt.Kind {
	case "choice":
		req := m.pendingPrompt.Payload.(input.ChoiceRequest)
		lines = append(lines, PromptTitleStyle.Render(req.Prompt))
		lines = append(lines, "")
		opts := req.Options
		truncated := len(opts) > maxOptions
		shownCount := maxOptions
		if truncated {
			shownCount = maxOptions - 1
		}
		for i := 0; i < shownCount && i < len(opts); i++ {
			if i == m.promptSel {
				lines = append(lines, PromptOptionSelectedStyle.Render(fmt.Sprintf("▶ %s", opts[i].Label)))
			} else {
				lines = append(lines, PromptOptionStyle.Render(opts[i].Label))
			}
		}
		if truncated {
			lines = append(lines, subtextStyle.Render("  (↓ more below)"))
		}
		lines = append(lines, "")
		lines = append(lines, subtextStyle.Render("↑↓ navigate · Enter to select"))

	case "decision":
		req := m.pendingPrompt.Payload.(input.DecisionRequest)
		lines = append(lines, PromptTitleStyle.Render(req.Prompt))
		lines = append(lines, "")
		routes := req.Routes
		truncated := len(routes) > maxOptions
		shownCount := maxOptions
		if truncated {
			shownCount = maxOptions - 1
		}
		for i := 0; i < shownCount && i < len(routes); i++ {
			if i == m.promptSel {
				lines = append(lines, PromptOptionSelectedStyle.Render(fmt.Sprintf("▶ %s", routes[i].Label)))
			} else {
				lines = append(lines, PromptOptionStyle.Render(routes[i].Label))
			}
		}
		if truncated {
			lines = append(lines, subtextStyle.Render("  (↓ more below)"))
		}
		lines = append(lines, "")
		lines = append(lines, subtextStyle.Render("↑↓ navigate · Enter to select"))

	case "form":
		req := m.pendingPrompt.Payload.(input.FormRequest)
		lines = append(lines, PromptTitleStyle.Render(req.Prompt))
		lines = append(lines, "")
		for i, field := range req.Fields {
			label := field.Label
			if field.Required {
				label += " *"
			}
			lines = append(lines, labelStyle.Render(label))

			var val string
			if i == m.promptFieldIdx {
				// Active field: live input with cursor
				val = m.promptInput + "█"
				lines = append(lines, PromptInputBoxStyle.Width(width-8).Render(val))
			} else {
				// Inactive field: show saved value or empty, dimmed
				if v, ok := m.promptFormData[field.Name]; ok {
					if s, ok2 := v.(string); ok2 {
						val = s
					}
				}
				lines = append(lines, PromptInputBoxInactiveStyle.Width(width-8).Render(val))
			}

			if field.Hint != "" && i == m.promptFieldIdx {
				lines = append(lines, PromptHintStyle.Render(field.Hint))
			}
		}
		lines = append(lines, "")
		lines = append(lines, subtextStyle.Render("Tab/↑↓ switch field · Enter to submit"))
	}

	content := strings.Join(lines, "\n")
	// Width(width-2): lipgloss Width is content+padding (excludes border); border adds 2 -> outer = width
	// Height(height-2): same logic for height
	return PromptPanelStyle.Width(width - 2).Height(height - 2).Render(content)
}


// handleEvent processes an engine event.
func (m *TUIApp) handleEvent(evt engine.Event) (tea.Model, tea.Cmd) {
	// Empty Kind means the events channel was closed (engine finished).
	if evt.Kind == "" {
		return m, nil
	}

	switch evt.Kind {
	case "run/started":
		m.status = "running"

	case "step/started":
		stepID := evt.Payload["step_id"].(string)
		m.updateStepStatus(stepID, "running")
		m.currentIdx = m.findStepIndex(stepID)

	case "step/completed":
		stepID := evt.Payload["step_id"].(string)
		m.updateStepStatus(stepID, "completed")

	case "step/failed":
		stepID := evt.Payload["step_id"].(string)
		m.updateStepStatus(stepID, "failed")
		if errMsg, ok := evt.Payload["error"].(string); ok {
			m.err = errMsg
		}

	case "step/skipped":
		stepID := evt.Payload["step_id"].(string)
		m.updateStepStatus(stepID, "skipped")

	case "step/output":
		if output, ok := evt.Payload["output"].(string); ok {
			m.appendOutput(output)
		}

	case "run/completed":
		m.status = "completed"
		m.done = true
		return m, tea.Quit

	case "run/failed":
		m.status = "failed"
		if errMsg, ok := evt.Payload["error"].(string); ok {
			m.err = errMsg
		}
		m.done = true
		// Keep TUI alive so the failure state is visible; user presses q to exit.
		return m, waitForEvent(m.events)

	case "run/cancelled":
		m.status = "cancelled"
		m.done = true
		return m, tea.Quit
	}

	return m, waitForEvent(m.events)
}

// handlePromptRequest sets up a pending prompt for user interaction.
func (m *TUIApp) handlePromptRequest(req PromptRequest) (tea.Model, tea.Cmd) {
	m.pendingPrompt = &req
	m.promptSel = 0
	m.promptInput = ""
	m.promptFieldIdx = 0
	m.promptFormData = map[string]interface{}{}

	// Pre-populate options for choice/decision prompts
	switch req.Kind {
	case "choice":
		choiceReq := req.Payload.(input.ChoiceRequest)
		m.promptOptions = make([]string, len(choiceReq.Options))
		for i, opt := range choiceReq.Options {
			m.promptOptions[i] = opt.Value
		}
	case "decision":
		decisionReq := req.Payload.(input.DecisionRequest)
		m.promptOptions = make([]string, len(decisionReq.Routes))
		for i, route := range decisionReq.Routes {
			m.promptOptions[i] = route.Label
		}
	}

	return m, waitForPrompt(m.promptReqs)
}

// handlePromptKey handles keyboard input for the active prompt.
func (m *TUIApp) handlePromptKey(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch msg.String() {
	case "up":
		if m.pendingPrompt.Kind == "form" {
			if m.promptFieldIdx > 0 {
				m.saveFormField()
				m.promptFieldIdx--
				m.restoreFormField()
			}
		} else if m.promptSel > 0 {
			m.promptSel--
		}
	case "down":
		if m.pendingPrompt.Kind == "form" {
			req := m.pendingPrompt.Payload.(input.FormRequest)
			if m.promptFieldIdx < len(req.Fields)-1 {
				m.saveFormField()
				m.promptFieldIdx++
				m.restoreFormField()
			}
		} else if m.pendingPrompt.Kind == "choice" {
			req := m.pendingPrompt.Payload.(input.ChoiceRequest)
			if m.promptSel < len(req.Options)-1 {
				m.promptSel++
			}
		} else if m.pendingPrompt.Kind == "decision" {
			req := m.pendingPrompt.Payload.(input.DecisionRequest)
			if m.promptSel < len(req.Routes)-1 {
				m.promptSel++
			}
		}
	case "tab":
		if m.pendingPrompt.Kind == "form" {
			req := m.pendingPrompt.Payload.(input.FormRequest)
			if m.promptFieldIdx < len(req.Fields)-1 {
				m.saveFormField()
				m.promptFieldIdx++
				m.restoreFormField()
			}
		}
	case "shift+tab":
		if m.pendingPrompt.Kind == "form" && m.promptFieldIdx > 0 {
			m.saveFormField()
			m.promptFieldIdx--
			m.restoreFormField()
		}
	case "backspace":
		if m.pendingPrompt.Kind == "form" && len(m.promptInput) > 0 {
			runes := []rune(m.promptInput)
			m.promptInput = string(runes[:len(runes)-1])
		}
	case "enter":
		return m.submitPrompt()
	default:
		if m.pendingPrompt.Kind == "form" && msg.Type == tea.KeyRunes {
			m.promptInput += msg.String()
		}
	}
	return m, nil
}

// saveFormField saves the current field's input to promptFormData.
func (m *TUIApp) saveFormField() {
	if m.pendingPrompt == nil || m.pendingPrompt.Kind != "form" {
		return
	}
	req := m.pendingPrompt.Payload.(input.FormRequest)
	if m.promptFieldIdx < len(req.Fields) {
		m.promptFormData[req.Fields[m.promptFieldIdx].Name] = m.promptInput
	}
}

// restoreFormField loads the saved value for the current field into promptInput.
func (m *TUIApp) restoreFormField() {
	if m.pendingPrompt == nil || m.pendingPrompt.Kind != "form" {
		return
	}
	req := m.pendingPrompt.Payload.(input.FormRequest)
	if m.promptFieldIdx < len(req.Fields) {
		if v, ok := m.promptFormData[req.Fields[m.promptFieldIdx].Name]; ok {
			if s, ok2 := v.(string); ok2 {
				m.promptInput = s
				return
			}
		}
	}
	m.promptInput = ""
}

// submitPrompt sends the user's response back to the engine.
func (m *TUIApp) submitPrompt() (tea.Model, tea.Cmd) {
	if m.pendingPrompt == nil {
		return m, nil
	}

	switch m.pendingPrompt.Kind {
	case "choice":
		resp := &input.ChoiceResponse{
			Selected: []string{m.promptOptions[m.promptSel]},
		}
		m.pendingPrompt.Response <- resp
	case "decision":
		resp := &input.DecisionResponse{
			Label: m.promptOptions[m.promptSel],
		}
		m.pendingPrompt.Response <- resp
	case "form":
		req := m.pendingPrompt.Payload.(input.FormRequest)
		values := make(map[string]any)
		// Collect all previously saved fields
		for k, v := range m.promptFormData {
			values[k] = v
		}
		// Add the current (last) field
		if m.promptFieldIdx < len(req.Fields) {
			values[req.Fields[m.promptFieldIdx].Name] = m.promptInput
		}
		resp := &input.FormResponse{
			Values: values,
		}
		m.pendingPrompt.Response <- resp
	}

	m.pendingPrompt = nil
	return m, waitForPrompt(m.promptReqs)
}

// Helper methods

func (m *TUIApp) updateStepStatus(stepID, status string) {
	for i := range m.steps {
		if m.steps[i].ID == stepID {
			m.steps[i].Status = status
			break
		}
	}
}

func (m *TUIApp) findStepIndex(stepID string) int {
	for i, step := range m.steps {
		if step.ID == stepID {
			return i
		}
	}
	return -1
}

func (m *TUIApp) appendOutput(text string) {
	lines := strings.Split(text, "\n")
	m.output = append(m.output, lines...)
}

// Message types for wrapping channel events into bubbletea messages

type eventMsg engine.Event
type promptMsg PromptRequest

// waitForEvent converts engine events into bubbletea messages.
func waitForEvent(events <-chan engine.Event) tea.Cmd {
	return func() tea.Msg {
		evt := <-events
		return eventMsg(evt)
	}
}

// waitForPrompt converts prompt requests into bubbletea messages.
func waitForPrompt(requests chan PromptRequest) tea.Cmd {
	return func() tea.Msg {
		req := <-requests
		return promptMsg(req)
	}
}
