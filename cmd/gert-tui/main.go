package main

import (
	"context"
	"flag"
	"fmt"
	"io"
	"io/fs"
	"log"
	"os"
	"path/filepath"
	"strings"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/ormasoftchile/gert/pkg/engine"
	"github.com/ormasoftchile/gert/pkg/run"

	"github.com/ormasoftchile/gert-tui/internal/session"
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

	// 1. Create the prompt bridge (implements input.PromptProvider)
	bridge := session.NewPromptBridge()

	// 2. Sub-engine event channel: receives step/output events from branch/iterate
	// arm steps whose events never appear in the main RunHandle.Events() channel.
	subEventsCh := make(chan engine.Event, 64)

	// 3. Start gert engine via pkg/run
	handle, err := run.Start(ctx, run.Config{
		RunbookPath:    runbookPath,
		RunbookFS:      embeddedFS,
		RunbookName:    embeddedName,
		Client:         "tui",
		Output:         io.Discard,
		PromptProvider: bridge,
		OnSubEvent: func(evt engine.Event) {
			select {
			case subEventsCh <- evt:
			default: // drop if full; best-effort
			}
		},
	})
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error loading runbook: %v\n", err)
		os.Exit(1)
	}

	// 4. Create a LiveSession that wraps the handle and bridge
	sess := session.NewLiveSession(handle, bridge, subEventsCh)
	sess.Start(ctx)

	// Derive a clean display name from the runbook identifier.
	// If the user passed a file path, strip directories and extensions.
	displayName := *runbookName
	if strings.Contains(displayName, "/") || strings.HasSuffix(displayName, ".yaml") {
		displayName = filepath.Base(displayName)
		displayName = strings.TrimSuffix(displayName, ".runbook.yaml")
		displayName = strings.TrimSuffix(displayName, ".yaml")
	}

	// 4. Create TUI app with the session
	app := tui.NewTUIAppWithRunbookPath(sess, displayName, runbookPath)

	// 5. Start bubbletea (owns the main goroutine)
	p := tea.NewProgram(app, tea.WithAltScreen())
	if _, err := p.Run(); err != nil {
		log.Fatalf("TUI error: %v", err)
	}
}
