package main

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"testing"

	"github.com/ormasoftchile/gert/pkg/errkit"
	"github.com/ormasoftchile/gert/pkg/run"
)

func TestParseVarFlags_ValidPairs(t *testing.T) {
	vars := varFlags{"env_name=prod", "region=us-east-1"}
	out, err := parseVarFlags(vars)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if out["env_name"] != "prod" {
		t.Errorf("env_name = %q, want prod", out["env_name"])
	}
	if out["region"] != "us-east-1" {
		t.Errorf("region = %q, want us-east-1", out["region"])
	}
}

func TestParseVarFlags_RepeatableFlagCollectsAll(t *testing.T) {
	var vars varFlags
	_ = vars.Set("a=1")
	_ = vars.Set("b=2")
	_ = vars.Set("c=3")
	out, err := parseVarFlags(vars)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(out) != 3 {
		t.Fatalf("len(out) = %d, want 3", len(out))
	}
}

func TestParseVarFlags_ValuePreservedVerbatim(t *testing.T) {
	// AR-CE-5: free-text values transmitted verbatim — no trim, no
	// case-fold, no NFC. Leading/trailing space and mixed case in the value
	// portion of "name=value" must survive parseVarFlags unchanged.
	vars := varFlags{"env_name= PROD "}
	out, err := parseVarFlags(vars)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if out["env_name"] != " PROD " {
		t.Errorf("env_name = %q, want %q (verbatim, unmodified)", out["env_name"], " PROD ")
	}
}

func TestParseVarFlags_ValueMayContainEquals(t *testing.T) {
	vars := varFlags{"query=a=b=c"}
	out, err := parseVarFlags(vars)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if out["query"] != "a=b=c" {
		t.Errorf("query = %q, want %q", out["query"], "a=b=c")
	}
}

func TestParseVarFlags_MissingEqualsIsRejected(t *testing.T) {
	vars := varFlags{"env_name"}
	if _, err := parseVarFlags(vars); err == nil {
		t.Error("expected error for missing '=', got nil")
	}
}

func TestParseVarFlags_EmptyNameIsRejected(t *testing.T) {
	vars := varFlags{"=prod"}
	if _, err := parseVarFlags(vars); err == nil {
		t.Error("expected error for empty name, got nil")
	}
}

// TestVarFlags_EnumInvalidProducesENUM008NotUIParseError is a regression
// test for AR-CE §1 ("ensure invalid produces coded ENUM-008 not UI parse
// error"). A syntactically well-formed -var pointing at a non-member value
// for an enum-constrained input must be rejected by the engine with
// ENUM-008 — not by any TUI-side validation, and not surfaced as a generic
// parse failure.
func TestVarFlags_EnumInvalidProducesENUM008NotUIParseError(t *testing.T) {
	runbookYAML := `apiVersion: runbook/v1
id: enum-cli-parity
name: Enum CLI Parity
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
      content: "ok ${env_name}"
`
	tmpDir := t.TempDir()
	path := filepath.Join(tmpDir, "enum.yaml")
	if err := os.WriteFile(path, []byte(runbookYAML), 0644); err != nil {
		t.Fatal(err)
	}

	vars := varFlags{"env_name=not-a-member"}
	callerVars, err := parseVarFlags(vars)
	if err != nil {
		t.Fatalf("-var syntax must be accepted (semantics are the engine's job): %v", err)
	}

	_, err = run.Start(context.Background(), run.Config{
		RunbookPath: path,
		Client:      "test",
		Variables:   callerVars,
	})
	if err == nil {
		t.Fatal("expected ENUM-008 rejection for non-member -var value, got nil error")
	}

	coder, ok := asCoder(err)
	if !ok {
		t.Fatalf("expected an errkit.Coder-bearing error, got %T: %v", err, err)
	}
	if coder.Code() != "ENUM-008" {
		t.Errorf("Code() = %q, want ENUM-008", coder.Code())
	}

	rendered := formatRunError(err)
	if !contains(rendered, "ENUM-008") {
		t.Errorf("formatRunError(err) = %q, want it to contain ENUM-008 verbatim", rendered)
	}
}

// TestVarFlags_EnumValidReachesRuntime is the accepted-value counterpart:
// a -var supplying a declared member must let the run proceed with no
// client-originated diagnostic (AR-CE §9 CE-S-02).
func TestVarFlags_EnumValidReachesRuntime(t *testing.T) {
	runbookYAML := `apiVersion: runbook/v1
id: enum-cli-parity-ok
name: Enum CLI Parity OK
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
      content: "ok ${env_name}"
`
	tmpDir := t.TempDir()
	path := filepath.Join(tmpDir, "enum.yaml")
	if err := os.WriteFile(path, []byte(runbookYAML), 0644); err != nil {
		t.Fatal(err)
	}

	callerVars, err := parseVarFlags(varFlags{"env_name=prod"})
	if err != nil {
		t.Fatalf("unexpected -var parse error: %v", err)
	}

	handle, err := run.Start(context.Background(), run.Config{
		RunbookPath: path,
		Client:      "test",
		Variables:   callerVars,
	})
	if err != nil {
		t.Fatalf("expected accepted run, got error: %v", err)
	}
	if handle == nil {
		t.Fatal("expected a non-nil handle")
	}
	// Drain the run to completion so it doesn't leak goroutines.
	for {
		if _, nerr := handle.Next(context.Background()); nerr != nil {
			break
		}
	}
}

func TestFormatRunError_UncodedErrorPassesThroughVerbatim(t *testing.T) {
	err := errors.New("plain failure")
	if got := formatRunError(err); got != "plain failure" {
		t.Errorf("formatRunError = %q, want %q", got, "plain failure")
	}
}

func TestFormatRunError_CodedErrorIncludesCode(t *testing.T) {
	err := errkit.New("ENUM-008", "materialised bound value is not a member")
	got := formatRunError(err)
	if !contains(got, "ENUM-008") {
		t.Errorf("formatRunError = %q, want it to contain ENUM-008", got)
	}
}

func contains(s, substr string) bool {
	return len(s) >= len(substr) && (substr == "" || indexOf(s, substr) >= 0)
}

func indexOf(s, substr string) int {
	for i := 0; i+len(substr) <= len(s); i++ {
		if s[i:i+len(substr)] == substr {
			return i
		}
	}
	return -1
}
