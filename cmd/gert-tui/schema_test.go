package main

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/ormasoftchile/gert/pkg/run"
)

func TestEmbeddedRunbooksAreSchemaValid(t *testing.T) {
	cases := []struct {
		name string
		key  string
	}{
		{"net-diag", "runbooks/net-diag.yaml"},
		{"ssl-check", "runbooks/ssl-check.yaml"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			ctx := context.Background()
			_, err := run.Start(ctx, run.Config{
				RunbookFS:   runbookFS,
				RunbookName: tc.key,
				Client:      "test",
			})
			if err != nil {
				t.Errorf("runbook %s failed schema validation: %v", tc.name, err)
			}
		})
	}
}

func TestInvalidRunbookIsRejected(t *testing.T) {
	badYAML := `apiVersion: v2
kind: nonsense
`
	tmpDir := t.TempDir()
	badFile := filepath.Join(tmpDir, "bad.yaml")
	if err := os.WriteFile(badFile, []byte(badYAML), 0644); err != nil {
		t.Fatal(err)
	}

	ctx := context.Background()
	_, err := run.Start(ctx, run.Config{
		RunbookPath: badFile,
		Client:      "test",
	})
	if err == nil {
		t.Error("expected error for invalid runbook, got nil")
	}
	// ValidationErrors for multiple errors includes "validation errors:" in the message.
	// Single errors use "[schema/structural] ..." format.
	// Either way the error must be non-nil; additionally confirm it is schema-related.
	if !strings.Contains(err.Error(), "validation") && !strings.Contains(err.Error(), "schema") {
		t.Errorf("expected schema/validation error, got: %v", err)
	}
}
