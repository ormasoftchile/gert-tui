package main

import (
	"context"
	"flag"
	"fmt"
	"log"
	"os"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/ormasoftchile/gert/pkg/run"

	"github.com/ormasoftchile/gert-tui/internal/tui"
)

func main() {
	runbookName := flag.String("runbook", "example", "Runbook name (without .yaml)")
	flag.Parse()

	ctx := context.Background()

	// 1. Create the TUI prompt provider (implements input.PromptProvider)
	promptProvider := tui.NewTUIPromptProvider()

	// 2. Start gert engine via pkg/run
	handle, err := run.Start(ctx, run.Config{
		RunbookFS:      runbookFS,
		RunbookName:    *runbookName + ".yaml",
		Client:         "tui",
		PromptProvider: promptProvider,
	})
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error loading runbook: %v\n", err)
		os.Exit(1)
	}

	// 3. Create TUI app
	app := tui.NewTUIApp(handle, *runbookName, promptProvider.Requests())

	// 4. Run engine.Next() loop in background goroutine
	go func() {
		for {
			_, err := handle.Next(ctx)
			if err != nil {
				break // EOF = normal completion; any other error = failure
			}
		}
	}()

	// 5. Start bubbletea (owns the main goroutine)
	p := tea.NewProgram(app, tea.WithAltScreen())
	if _, err := p.Run(); err != nil {
		log.Fatalf("TUI error: %v", err)
	}
}
