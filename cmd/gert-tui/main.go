package main

import (
"context"
"flag"
"fmt"
"log"
"os/signal"
"syscall"

tea "github.com/charmbracelet/bubbletea"
)

func main() {
runbookName := flag.String("runbook", "example", "Name of the runbook to run")
flag.Parse()

ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
defer stop()

if err := run(ctx, *runbookName); err != nil {
log.Fatalf("fatal: %v", err)
}
}

func run(ctx context.Context, runbookName string) error {
fmt.Println("✓ gert-tui scaffold compiled successfully")
fmt.Printf("  Would load runbook: %s\n", runbookName)
fmt.Println("\n📦 Components implemented:")
fmt.Println("  • internal/tui/app.go       — TUIApp (bubbletea 3-panel model)")
fmt.Println("  • internal/tui/prompt.go    — TUIPromptProvider (input.PromptProvider impl)")
fmt.Println("  • internal/tui/styles.go    — Catppuccin Mocha lipgloss styles")
fmt.Println("  • cmd/gert-tui/runbooks/example.yaml — 3-step network health check")
fmt.Println("\n⚠️  Full engine integration blocked:")
fmt.Println("  • gert internal packages not accessible from external module")
fmt.Println("  • Requires gert to expose public Parser/Planner/Engine constructors")
fmt.Println("  • OR gert-tui to live within gert repo (as cmd/gert-tui/)")

_ = ctx
_ = tea.NewProgram
_ = runbookFS
return nil
}
