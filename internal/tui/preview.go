package tui

import (
	"context"
	"strings"

	"github.com/charmbracelet/lipgloss"
	"github.com/ormasoftchile/gert/pkg/preview"
	"github.com/ormasoftchile/gert/pkg/preview/render/asciigraph"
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

// renderPreviewPane renders the asciigraph preview into the right panel.
// When the runState has any node entries, RenderWithState is used so the
// tree shows live status glyphs; otherwise the structural Render is used.
// Press 'p' to dismiss.
func (m *TUIApp) renderPreviewPane(width, height int) string {
	header := lipgloss.NewStyle().Bold(true).Render("Runbook Preview (press p to return)")

	var body string
	switch {
	case m.previewErr != nil:
		body = "preview error: " + m.previewErr.Error()
	case m.previewDoc == nil:
		body = "(preview unavailable — no runbook path)"
	case m.runState != nil:
		body = asciigraph.RenderWithState(m.previewDoc, m.runState)
	default:
		body = asciigraph.Render(m.previewDoc)
	}
	body = header + "\n\n" + body
	lines := strings.Split(body, "\n")
	if len(lines) > height {
		lines = lines[:height]
	}
	content := strings.Join(lines, "\n")
	return OutputPanelStyle.Width(width).Height(height).MaxHeight(height).Render(content)
}
