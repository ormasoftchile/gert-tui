package tui_test

import (
"fmt"
"strings"
"testing"

tea "github.com/charmbracelet/bubbletea"
"github.com/ormasoftchile/gert-tui/internal/session"
"github.com/ormasoftchile/gert-tui/internal/tui"
)

func TestStepList_VisibleAtNarrowWidths(t *testing.T) {
steps := []struct {
id    string
title string
}{
{"collect_dns", "Collect DNS"},
{"collect_http", "Collect HTTP"},
{"collect_tls", "Collect TLS"},
{"collect_latency", "Collect Latency"},
{"collect_connectivity", "Collect Connectivity"},
{"analyze_health", "Analyze Health"},
{"show_report", "Show Report"},
}

for _, tc := range []struct {
name string
w, h int
}{
{"80x24", 80, 24},
{"100x30", 100, 30},
{"120x40", 120, 40},
} {
t.Run(tc.name, func(t *testing.T) {
script := session.NewScript()
fake := session.NewFakeSession(script)
app := tui.NewTUIApp(fake, "collect-health")

m, _ := app.Update(tea.WindowSizeMsg{Width: tc.w, Height: tc.h})
app = m.(*tui.TUIApp)

// Simulate all 7 steps starting
for _, s := range steps {
m, _ = app.Update(session.StepStartedMsg{StepID: s.id, Title: s.title, Type: "cli"})
app = m.(*tui.TUIApp)
}
// First 6 complete; step 7 stays running
for _, s := range steps[:6] {
m, _ = app.Update(session.StepCompletedMsg{StepID: s.id})
app = m.(*tui.TUIApp)
}

view := app.View()
t.Logf("=== VIEW at %s ===", tc.name)
for i, line := range strings.Split(view, "\n") {
fmt.Printf("  %02d: %s\n", i, line)
}
t.Logf("=== END ===")

for i, s := range steps {
label := fmt.Sprintf("%d.", i+1)
if !strings.Contains(view, label) {
t.Errorf("step %d (%s) label %q not visible at %s", i+1, s.id, label, tc.name)
}
}
})
}
}

// TestStepList_AtFormStage tests the exact layout when a form is active
// and the step list should show all steps alongside it.
func TestStepList_AtFormStage(t *testing.T) {
// Real step IDs from collect-health runbook (3 iterations × 2 steps + 1 final)
iterSteps := []struct{ id, title string }{
{"check_svc_0", "Check api.east.contoso.com"},
{"accumulate_0", "Record api.east.contoso.com result"},
{"check_svc_1", "Check api.west.contoso.com"},
{"accumulate_1", "Record api.west.contoso.com result"},
{"check_svc_2", "Check api.eu.contoso.com"},
{"accumulate_2", "Record api.eu.contoso.com result"},
}

for _, tc := range []struct {
name string
w, h int
}{
{"80x24", 80, 24},
{"120x40", 120, 40},
} {
t.Run(tc.name, func(t *testing.T) {
script := session.NewScript()
fake := session.NewFakeSession(script)
app := tui.NewTUIApp(fake, "collect-health")

m, _ := app.Update(tea.WindowSizeMsg{Width: tc.w, Height: tc.h})
app = m.(*tui.TUIApp)

// Simulate 6 iterate sub-steps starting + completing
for _, s := range iterSteps {
m, _ = app.Update(session.StepStartedMsg{StepID: s.id, Title: s.title, Type: "include"})
app = m.(*tui.TUIApp)
m, _ = app.Update(session.StepCompletedMsg{StepID: s.id})
app = m.(*tui.TUIApp)
}
// Step 7 starts
m, _ = app.Update(session.StepStartedMsg{StepID: "show_report", Title: "Review accumulated health report", Type: "collector"})
app = m.(*tui.TUIApp)
// Form prompt is shown
m, _ = app.Update(session.FormRequestMsg{
StepID: "show_report",
Prompt: "Health check results:\n\napi.east.contoso.com: degraded\n\nReview and decide next steps.",
Fields: []session.FormField{{Name: "next_steps", Label: "Next steps", Required: false}},
})
app = m.(*tui.TUIApp)

view := app.View()
t.Logf("=== VIEW at %s (form active) ===", tc.name)
for i, line := range strings.Split(view, "\n") {
fmt.Printf("  %02d: %s\n", i, line)
}
t.Logf("=== END ===")

// At small terminals, only recent steps are visible (form takes more vertical
// space). Always require at least 2 steps visible, and at wider sizes all 7.
visibleCount := 0
for i := 1; i <= 7; i++ {
if strings.Contains(view, fmt.Sprintf("%d.", i)) {
visibleCount++
}
}
if visibleCount < 2 {
t.Errorf("expected at least 2 steps visible at %s with form active, got %d\n%s",
tc.name, visibleCount, view)
}
if tc.w >= 120 && visibleCount < 7 {
t.Errorf("expected all 7 steps visible at %s, got %d\n%s",
tc.name, visibleCount, view)
}
})
}
}
