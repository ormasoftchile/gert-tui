package tui

import (
	"context"
	"strings"

	"github.com/charmbracelet/lipgloss"
	"github.com/ormasoftchile/gert/pkg/preview"
	"github.com/ormasoftchile/gert/pkg/preview/render/asciigraph"
	"github.com/ormasoftchile/gert/pkg/preview/render/prose"
)

// ensurePreviewDoc lazily parses the runbook into a graphdoc.Document the
// first time the user toggles preview mode. Errors are stashed on the model
// so the pane can render them inline.
func (m *TUIApp) ensurePreviewDoc() {
	if m.previewDoc != nil || m.previewErr != nil {
		return
	}
	if m.runbookPath == "" {
		return
	}
	doc, err := preview.BuildDocument(context.Background(), m.runbookPath, false)
	if err != nil {
		m.previewErr = err
		return
	}
	m.previewDoc = doc
}

// renderPreviewPane renders the right-pane preview. The header label
// reflects the current mode (ascii vs prose) and points users at 'p' to
// cycle. When a step is focused in the steplist, the matching line in
// the preview body is highlighted with a ▶ prefix and bold styling.
func (m *TUIApp) renderPreviewPane(width, height int) string {
	var label string
	switch m.previewMode {
	case previewModeProse:
		label = "Runbook Prose"
	default:
		label = "Runbook Tree"
	}
	header := lipgloss.NewStyle().Bold(true).Render(label + " (press p to cycle)")

	var body string
	switch {
	case m.previewErr != nil:
		body = "preview error: " + m.previewErr.Error()
	case m.previewDoc == nil:
		body = "(preview unavailable — no runbook path)"
	case m.previewMode == previewModeProse && m.runState != nil:
		body = prose.RenderWithState(m.previewDoc, m.runState)
	case m.previewMode == previewModeProse:
		body = prose.Render(m.previewDoc)
	case m.runState != nil:
		body = asciigraph.RenderWithState(m.previewDoc, m.runState)
	default:
		body = asciigraph.Render(m.previewDoc)
	}

	body = m.highlightFocusedLine(body)
	body = header + "\n\n" + body
	lines := strings.Split(body, "\n")
	if len(lines) > height {
		lines = lines[:height]
	}
	content := strings.Join(lines, "\n")
	return OutputPanelStyle.Width(width).Height(height).MaxHeight(height).Render(content)
}

// highlightFocusedLine wraps the line containing the focused step's ID
// with bold styling and a ▶ marker, so the preview pane mirrors the
// steplist selection. Falls through unchanged when no step is focused or
// the ID isn't found in the rendered body.
func (m *TUIApp) highlightFocusedLine(body string) string {
	if m.focusedStepIdx < 0 || m.focusedStepIdx >= len(m.steps) {
		return body
	}
	stepID := m.steps[m.focusedStepIdx].ID
	if stepID == "" {
		return body
	}
	style := lipgloss.NewStyle().Bold(true).Underline(true)
	lines := strings.Split(body, "\n")
	for i, ln := range lines {
		// Match against the raw ID surrounded by space, end-of-line, or
		// punctuation so partial-name collisions don't false-match.
		if !lineMentionsStep(ln, stepID) {
			continue
		}
		lines[i] = style.Render("▶ " + ln)
		break
	}
	return strings.Join(lines, "\n")
}

// lineMentionsStep returns true when ln contains stepID as a delimited
// token (asciigraph emits `id` literal; prose wraps IDs in backticks).
func lineMentionsStep(ln, stepID string) bool {
	if !strings.Contains(ln, stepID) {
		return false
	}
	delims := []string{
		"`" + stepID + "`",
		" " + stepID + " ",
		" " + stepID,
		"[" + stepID + "]",
	}
	for _, d := range delims {
		if strings.Contains(ln, d) {
			return true
		}
	}
	// Trailing-EOL match.
	return strings.HasSuffix(ln, " "+stepID) || strings.HasSuffix(ln, stepID)
}
