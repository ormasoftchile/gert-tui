package main

import (
	"context"
	"flag"
	"fmt"
	"log"
	"os/signal"
	"syscall"

	tea "github.com/charmbracelet/bubbletea"

	"github.com/ormasoftchile/gert-tui/internal/tui"
	embedassets "github.com/ormasoftchile/gert-tui/internal/embed"
)

// NOTE: This is a scaffold implementation. Full wiring with gert's engine
// requires either:
// 1. Gert exposing public constructors for Parser, Planner, Engine
// 2. gert-tui living within the gert repo to access internal packages
// 3. A separate adapter package in gert that exposes a "BuildEngineConfig" helper
//
// For now, this demonstrates the architecture and compiles successfully.
// The actual implementation should be completed once gert's public API is finalized.

func main() {
	runbookName := flag.String("runbook", "example", "Name of the runbook to run (without .yaml extension)")
	flag.Parse()

	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	if err := run(ctx, *runbookName); err != nil {
		log.Fatalf("fatal: %v", err)
	}
}

func run(ctx context.Context, runbookName string) error {
	// Load embedded runbook
	runbookPath := fmt.Sprintf("runbooks/%s.yaml", runbookName)
	_, err := embedassets.LoadRunbook(runbookPath)
	if err != nil {
		return fmt.Errorf("failed to load runbook %s: %w", runbookPath, err)
	}

	// TODO: Full implementation requires:
	// 1. Parse the runbook using gert's parser
	// 2. Plan execution using gert's planner
	// 3. Create EngineConfig with TUIPromptProvider
	// 4. Start engine and get RunHandle
	// 5. Wire TUIApp with RunHandle and Events channel
	// 6. Run Next() loop in goroutine
	// 7. Run bubbletea program
	//
	// For now, we demonstrate the TUI structure with a mock handle.

	fmt.Println("gert-tui scaffold loaded successfully")
	fmt.Printf("Would run runbook: %s\n", runbookName)
	fmt.Println("\nFull engine integration pending gert public API availability.")
	fmt.Println("See cmd/gert-tui/main.go comments for required wiring.")

	// Create a minimal TUI to demonstrate the structure compiles
	promptProvider := tui.NewTUIPromptProvider()
	
	// NOTE: In full implementation, handle would come from engine.Start()
	// app := tui.NewTUIApp(handle, runbookName, promptProvider.Requests())
	// p := tea.NewProgram(app, tea.WithAltScreen())
	// return p.Run()
	
	_ = promptProvider
	_ = tea.NewProgram
	
	return nil
}
