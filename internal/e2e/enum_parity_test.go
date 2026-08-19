package e2e

import (
	"context"
	"io"
	"os"
	"path/filepath"
	"testing"

	"github.com/ormasoftchile/gert-tui/internal/enumui"
	"github.com/ormasoftchile/gert/pkg/engine"
	"github.com/ormasoftchile/gert/pkg/run"
)

// TestEnumParity_DeclaredOrderCarriedToPlan covers CE-D-01/CE-D-02: the
// engine.ExecutionPlan.Inputs[name].Enum reaching the TUI via
// RunHandle.State().Plan carries the declared member order verbatim, even
// when the file lists members in a non-alphabetical order.
func TestEnumParity_DeclaredOrderCarriedToPlan(t *testing.T) {
	runbookYAML := `apiVersion: runbook/v1
id: enum-order
name: Enum Order
inputs:
  env_name:
    type: string
    required: true
    enum: ["staging", "prod", "dev"]
flow:
  - step:
      id: noop
      type: display
      title: Show env
      content: "env=${env_name}"
`
	handle := startAndDrain(t, runbookYAML, map[string]string{"env_name": "prod"})

	plan := handle.State().Plan
	if plan == nil {
		t.Fatal("expected a non-nil plan")
	}
	in := plan.Inputs["env_name"]
	if in == nil {
		t.Fatal("expected inputs.env_name in the plan")
	}
	want := []string{"staging", "prod", "dev"}
	if len(in.Enum) != len(want) {
		t.Fatalf("len(Enum) = %d, want %d", len(in.Enum), len(want))
	}
	for i, w := range want {
		if in.Enum[i] != w {
			t.Errorf("Enum[%d] = %q, want %q (declared order must be preserved)", i, in.Enum[i], w)
		}
	}

	// The TUI's own selector builder must render the same order.
	field := enumui.BuildEnumField("env_name", in, nil, "")
	for i, w := range want {
		if field.Options[i].Value != w {
			t.Errorf("rendered Options[%d].Value = %q, want %q", i, field.Options[i].Value, w)
		}
	}
}

// TestEnumParity_RedactedInputFallsBackToFreeText covers CE-R-05/CE-T-03:
// a governance-redacted enum input's plan-time metadata must drive the TUI
// selector builder to the free-text fallback, exposing only the member
// count, never a member value.
func TestEnumParity_RedactedInputFallsBackToFreeText(t *testing.T) {
	runbookYAML := `apiVersion: runbook/v1
id: enum-redacted
name: Enum Redacted
governance:
  redact:
    - pattern: "token"
      replace: "***"
inputs:
  token:
    type: string
    required: true
    enum: ["secret-a", "secret-b", "secret-c"]
flow:
  - step:
      id: noop
      type: display
      title: Show token
      content: "token=${token}"
`
	handle := startAndDrain(t, runbookYAML, map[string]string{"token": "secret-a"})

	plan := handle.State().Plan
	if plan == nil || plan.Validation == nil {
		t.Fatal("expected a validated plan")
	}
	meta, ok := plan.Validation.EnumConstraints["inputs.token"]
	if !ok {
		t.Fatal("expected EnumConstraints[\"inputs.token\"]")
	}
	if !meta.Redacted {
		t.Fatal("expected the governance-matched input to be redacted")
	}
	if meta.MemberCount != 3 {
		t.Errorf("MemberCount = %d, want 3", meta.MemberCount)
	}

	in := plan.Inputs["token"]
	field := enumui.BuildEnumField("token", in, &meta, "")
	if field.Type == "select" {
		t.Fatal("redacted input must fall back to free text, not a select")
	}
	if len(field.Options) != 0 {
		t.Fatalf("Options = %+v, want empty for a redacted field", field.Options)
	}
	for _, member := range in.Enum {
		if containsSubstring(field.Hint, member) {
			t.Errorf("Hint leaked a redacted member: %q", member)
		}
	}
}

// TestEnumParity_CLIAndTUIVarFlagAgreeOnRejection is the cross-repo parity
// check (barbara-client-enum-compatibility-ruling.md §8: "One parity test
// in gert-tui asserting it renders a selector from the engine's declared
// Enum field..."; §9 CE-V-01 "Submit 'not-a-member' for an enum input").
// It calls the exact same shared entry point (pkg/run.Start) that both
// gert-tui's -var and gert's --var ultimately drive, confirming a non-member
// value is rejected identically regardless of which CLI surface parsed the
// flag.
func TestEnumParity_CLIAndTUIVarFlagAgreeOnRejection(t *testing.T) {
	runbookYAML := `apiVersion: runbook/v1
id: enum-parity
name: Enum Parity
inputs:
  env_name:
    type: string
    required: true
    enum: ["prod", "staging"]
flow:
  - step:
      id: noop
      type: display
      title: Show env
      content: "env=${env_name}"
`
	tmpDir := t.TempDir()
	path := filepath.Join(tmpDir, "enum.yaml")
	if err := os.WriteFile(path, []byte(runbookYAML), 0644); err != nil {
		t.Fatal(err)
	}

	_, err := run.Start(context.Background(), run.Config{
		RunbookPath: path,
		Client:      "e2e-test",
		Output:      io.Discard,
		Variables:   map[string]string{"env_name": "not-a-member"},
	})
	if err == nil {
		t.Fatal("expected ENUM-008 rejection")
	}
	if !containsSubstring(err.Error(), "ENUM-008") {
		t.Errorf("error = %v, want it to contain ENUM-008 (same as cmd/gert's --var path uses schema.CheckCallerInputBindings)", err)
	}
}

// startAndDrain starts a run with the given runbook source and variables,
// drains it to completion (or t.Fatal on unexpected error), and returns the
// handle so the caller can still inspect its final State().Plan.
func startAndDrain(t *testing.T, runbookYAML string, vars map[string]string) engine.RunHandle {
	t.Helper()
	tmpDir := t.TempDir()
	path := filepath.Join(tmpDir, "runbook.yaml")
	if err := os.WriteFile(path, []byte(runbookYAML), 0644); err != nil {
		t.Fatal(err)
	}
	handle, err := run.Start(context.Background(), run.Config{
		RunbookPath: path,
		Client:      "e2e-test",
		Output:      io.Discard,
		Variables:   vars,
	})
	if err != nil {
		t.Fatalf("run.Start: %v", err)
	}
	ctx := context.Background()
	for {
		if _, nerr := handle.Next(ctx); nerr != nil {
			break
		}
	}
	return handle
}

func containsSubstring(s, substr string) bool {
	if substr == "" {
		return true
	}
	for i := 0; i+len(substr) <= len(s); i++ {
		if s[i:i+len(substr)] == substr {
			return true
		}
	}
	return false
}
