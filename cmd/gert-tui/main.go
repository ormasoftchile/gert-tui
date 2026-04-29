package main

import (
	"context"
	"flag"
	"fmt"
	"io/fs"
	"log"
	"os"
	"path/filepath"
	"strings"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/ormasoftchile/gert/pkg/run"

	"github.com/ormasoftchile/gert-tui/internal/tui"
)

// resolveRunbook determines where to load a runbook from.
// Priority:
//  1. Explicit path (contains "/" or ends in ".yaml") → filesystem only
//  2. Name: current dir → ~/.config/gert-tui/runbooks/ → embedded FS
func resolveRunbook(name string, embedded fs.FS) (runbookPath string, embeddedFS fs.FS, embeddedName string, err error) {
	// Explicit file path — load directly, no fallback
	if strings.Contains(name, "/") || strings.HasSuffix(name, ".yaml") {
		return name, nil, "", nil
	}

	filename := name + ".yaml"

	// 2a. Current directory
	if _, statErr := os.Stat(filename); statErr == nil {
		return filename, nil, "", nil
	}

	// 2b. ~/.config/gert-tui/runbooks/
	if home, homeErr := os.UserHomeDir(); homeErr == nil {
		configPath := filepath.Join(home, ".config", "gert-tui", "runbooks", filename)
		if _, statErr := os.Stat(configPath); statErr == nil {
			return configPath, nil, "", nil
		}
	}

	// 2c. Embedded FS
	embeddedKey := "runbooks/" + filename
	if _, fsErr := fs.Stat(embedded, embeddedKey); fsErr == nil {
		return "", embedded, embeddedKey, nil
	}

	return "", nil, "", fmt.Errorf("runbook not found: %s", name)
}

func main() {
	runbookName := flag.String("runbook", "net-diag", "Runbook to run: file path (./foo.yaml), name to search (ssl-check), or embedded name.")
	flag.Parse()

	ctx := context.Background()

	runbookPath, embeddedFS, embeddedName, err := resolveRunbook(*runbookName, runbookFS)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		os.Exit(1)
	}

	// 1. Create the TUI prompt provider (implements input.PromptProvider)
	promptProvider := tui.NewTUIPromptProvider()

	// 2. Start gert engine via pkg/run
	handle, err := run.Start(ctx, run.Config{
		RunbookPath:    runbookPath,
		RunbookFS:      embeddedFS,
		RunbookName:    embeddedName,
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
