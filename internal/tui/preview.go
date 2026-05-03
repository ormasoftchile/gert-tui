package tui

import (
	"context"
	"strings"

	"github.com/charmbracelet/lipgloss"
	"github.com/ormasoftchile/gert/pkg/preview"
)

// buildPreviewText parses the runbook at path and returns an ASCII tree.
// Errors surface as the returned string so the right pane can show them
// directly instead of crashing the TUI.
func buildPreviewText(runbookPath string) string {
	if runbookPath == "" {
		return "preview: no runbook path"
	}
	return preview.ASCIIGraph(context.Background(), runbookPath)
}

// renderPreviewPane renders the asciigraph preview text into the right
// panel, clipped to height. Press 'p' again to dismiss.
func (m *TUIApp) renderPreviewPane(width, height int) string {
	body := m.previewText
	if body == "" {
		body = "(preview unavailable — press p to dismiss)"
	}
	header := lipgloss.NewStyle().Bold(true).Render("Runbook Preview (press p to return)")
	body = header + "\n\n" + body
	lines := strings.Split(body, "\n")
	if len(lines) > height {
		lines = lines[:height]
	}
	content := strings.Join(lines, "\n")
	return OutputPanelStyle.Width(width).Height(height).MaxHeight(height).Render(content)
}
