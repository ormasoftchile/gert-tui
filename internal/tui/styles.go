package tui

import "github.com/charmbracelet/lipgloss"

// Catppuccin Mocha color palette
var (
	ColorBase     = lipgloss.Color("#1e1e2e")
	ColorSurface0 = lipgloss.Color("#313244")
	ColorOverlay0 = lipgloss.Color("#6c7086")
	ColorText     = lipgloss.Color("#cdd6f4")
	ColorSubtext0 = lipgloss.Color("#a6adc8")
	ColorBlue     = lipgloss.Color("#89b4fa")
	ColorGreen    = lipgloss.Color("#a6e3a1")
	ColorRed      = lipgloss.Color("#f38ba8")
	ColorYellow   = lipgloss.Color("#f9e2af")
	ColorMauve    = lipgloss.Color("#cba6f7")
)

// Panel styles
var (
	StepListStyle = lipgloss.NewStyle().
			BorderStyle(lipgloss.NormalBorder()).
			BorderRight(true).
			BorderForeground(ColorOverlay0).
			Padding(0, 1)

	OutputPanelStyle = lipgloss.NewStyle().
				Padding(0, 1).
				Foreground(ColorText)

	StatusBarStyle = lipgloss.NewStyle().
			Background(ColorSurface0).
			Foreground(ColorSubtext0).
			Padding(0, 1)

	// WarningStyle renders nonfatal, coded advisories (e.g. ENUM-W001,
	// CE-W-01) distinctly from both the normal status bar and a fatal
	// error: yellow, not red, and never gates the run.
	WarningStyle = lipgloss.NewStyle().
			Background(ColorSurface0).
			Foreground(ColorYellow).
			Padding(0, 1)
)

// Step status styles
var (
	StepPendingStyle = lipgloss.NewStyle().
				Foreground(ColorOverlay0)

	StepRunningStyle = lipgloss.NewStyle().
				Foreground(ColorBlue).
				Bold(true)

	StepCompletedStyle = lipgloss.NewStyle().
				Foreground(ColorGreen)

	StepFailedStyle = lipgloss.NewStyle().
				Foreground(ColorRed).
				Bold(true)

	StepSkippedStyle = lipgloss.NewStyle().
				Foreground(ColorOverlay0).
				Italic(true)
)

// Prompt styles
var (
	// PromptModalStyle is kept for reference but no longer used in layout rendering.
	PromptModalStyle = lipgloss.NewStyle().
				Border(lipgloss.RoundedBorder()).
				BorderForeground(ColorMauve).
				Padding(1, 2).
				Background(ColorBase).
				Foreground(ColorText)

	// PromptPanelStyle is the inline bottom panel that replaces the status bar when a prompt is active.
	PromptPanelStyle = lipgloss.NewStyle().
				Border(lipgloss.RoundedBorder()).
				BorderForeground(ColorMauve).
				Padding(0, 2).
				Background(ColorBase).
				Foreground(ColorText)

	PromptTitleStyle = lipgloss.NewStyle().
				Foreground(ColorMauve).
				Bold(true)

	// PromptSectionTitleStyle is the header line inside the prompt panel.
	PromptSectionTitleStyle = lipgloss.NewStyle().
					Foreground(ColorMauve).
					Bold(true)

	PromptOptionStyle = lipgloss.NewStyle().
				Foreground(ColorText).
				PaddingLeft(2)

	PromptOptionSelectedStyle = lipgloss.NewStyle().
					Foreground(ColorBlue).
					Bold(true).
					PaddingLeft(0)

	PromptInputStyle = lipgloss.NewStyle().
				Foreground(ColorBlue).
				Background(ColorSurface0).
				Padding(0, 1)

	// PromptInputBoxStyle is the active text input box within a form prompt.
	PromptInputBoxStyle = lipgloss.NewStyle().
					Border(lipgloss.NormalBorder()).
					BorderForeground(ColorBlue).
					Padding(0, 1).
					Foreground(ColorText).
					Background(ColorSurface0)

	// PromptInputBoxInactiveStyle is for form fields that are not currently focused.
	PromptInputBoxInactiveStyle = lipgloss.NewStyle().
					Border(lipgloss.NormalBorder()).
					BorderForeground(ColorOverlay0).
					Padding(0, 1).
					Foreground(ColorOverlay0).
					Background(ColorSurface0)

	// PromptHintStyle is used for hint text below form fields.
	PromptHintStyle = lipgloss.NewStyle().
				Foreground(ColorOverlay0).
				Italic(true)
)

// Step status icons
const (
	IconPending   = "·"
	IconRunning   = "▶"
	IconCompleted = "✓"
	IconFailed    = "✗"
	IconSkipped   = "↷"
)

// Status bar messages
func StepStatusIcon(status string) string {
	switch status {
	case "pending":
		return IconPending
	case "running":
		return IconRunning
	case "completed", "done":
		return IconCompleted
	case "failed":
		return IconFailed
	case "skipped":
		return IconSkipped
	default:
		return IconPending
	}
}

func StepStatusStyle(status string) lipgloss.Style {
	switch status {
	case "pending":
		return StepPendingStyle
	case "running":
		return StepRunningStyle
	case "completed", "done":
		return StepCompletedStyle
	case "failed":
		return StepFailedStyle
	case "skipped":
		return StepSkippedStyle
	default:
		return StepPendingStyle
	}
}
