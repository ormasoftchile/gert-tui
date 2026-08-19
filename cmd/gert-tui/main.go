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
	var vars varFlags
	flag.Var(&vars, "var", "Variable override for a declared runbook input, e.g. -var env_name=prod (repeatable)")
	flag.Parse()

	ctx := context.Background()

	runbookPath, embeddedFS, embeddedName, err := resolveRunbook(*runbookName, runbookFS)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		os.Exit(1)
	}

	// -var name=value bindings (AR-CE §1: "provide repeatable caller-variable
	// binding ... so enum-constrained top-level inputs reach runtime").
	// parseVarFlags only checks "name=value" flag syntax; it never inspects
	// enum membership. An enum-constrained value that is syntactically valid
	// here still reaches run.Start unchanged and is judged solely by the
	// engine (schema.CheckCallerInputBindings), which returns a coded
	// ENUM-008 on rejection — never a client-invented parse error.
	callerVars, err := parseVarFlags(vars)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		os.Exit(1)
	}

	// F-6 (barbara-client-enum-parity-gate-review.md B-4): prompt for any
	// declared top-level enum-constrained inputs.<name> not already bound
	// via -var, using the TUI's own multi-field form widget, before the
	// engine plan is built. This must happen before run.StartWithWarnings:
	// RunOptions.Vars are fixed for the life of the run once that call is
	// made, so there is no later point at which the TUIApp itself could
	// still influence which values reach the plan.
	callerVars = collectDeclaredEnumInputs(ctx, runbookPath, callerVars)

	// 1. Create the prompt bridge (implements input.PromptProvider)
	bridge := session.NewPromptBridge()

	// 2. Sub-engine event channel: receives step/output events from branch/iterate
	// arm steps whose events never appear in the main RunHandle.Events() channel.
	subEventsCh := make(chan engine.Event, 64)

	// 3. Start gert engine via pkg/run. StartWithWarnings (not Start) is
	// used deliberately (F-5, barbara-client-enum-parity-gate-review.md
	// B-5/CE-W-01): the TUI must surface non-fatal parse warnings (e.g.
	// ENUM-W001) exactly as `gert run`'s own CLI path already does
	// (cmd/gert/run.go), instead of silently discarding them the way
	// run.Start does for source-compatibility with older callers.
	res, err := run.StartWithWarnings(ctx, run.Config{
		RunbookPath:    runbookPath,
		RunbookFS:      embeddedFS,
		RunbookName:    embeddedName,
		Client:         "tui",
		Output:         io.Discard,
		PromptProvider: bridge,
		Variables:      callerVars,
		OnSubEvent: func(evt engine.Event) {
			select {
			case subEventsCh <- evt:
			default: // drop if full; best-effort
			}
		},
	})
	if err != nil {
		// formatRunError surfaces the engine's own code (e.g. ENUM-008)
		// verbatim instead of a generic "Error loading runbook" paraphrase
		// (AR-CE §4 rule 4/5, D-3 avoidance).
		fmt.Fprintf(os.Stderr, "Error: %s\n", formatRunError(err))
		os.Exit(1)
	}
	handle := res.Handle

	// 4. Create a LiveSession that wraps the handle and bridge
	sess := session.NewLiveSession(handle, bridge, subEventsCh)
	sess.SetParseWarnings(res.Warnings)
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
