package tui_test

import (
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/ormasoftchile/gert-tui/internal/tui"
	"github.com/ormasoftchile/gert/pkg/input"
)

func TestView_TerminalTooSmall(t *testing.T) {
	app := newTestApp()
	app, _ = updateApp(app, tea.WindowSizeMsg{Width: 79, Height: 24})
	view := app.View()
	if !strings.Contains(view, "Terminal too small") {
		t.Errorf("expected 'Terminal too small' in view for 79x24 terminal, got:\n%s", view)
	}
}

func TestView_NormalSize_NoTooSmallMessage(t *testing.T) {
	app := newTestApp("step1")
	view := app.View()
	if strings.Contains(view, "Terminal too small") {
		t.Errorf("did not expect 'Terminal too small' for 120x40 terminal, got:\n%s", view)
	}
}

func TestView_WithPendingPrompt_ShowsPromptText(t *testing.T) {
	app := newTestApp("step1")
	pr := tui.PromptRequest{
		Kind: "choice",
		Payload: input.ChoiceRequest{
			Prompt:  "MyUniquePromptText",
			Options: []input.Option{{Label: "Yes", Value: "yes"}, {Label: "No", Value: "no"}},
		},
		Response: make(chan interface{}, 1),
		Err:      make(chan error, 1),
	}
	app, _ = updateApp(app, tui.WrapPrompt(pr))

	view := app.View()
	if !strings.Contains(view, "MyUniquePromptText") {
		t.Errorf("expected prompt text 'MyUniquePromptText' in view, got:\n%s", view)
	}
}
