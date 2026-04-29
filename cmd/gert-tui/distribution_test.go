package main

import (
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"testing"
)

// TestBinaryBuildsClean verifies `go build` succeeds
func TestBinaryBuildsClean(t *testing.T) {
	if testing.Short() {
		t.Skip("skipping build test in short mode")
	}

	// Build to a temporary file (not /tmp, per security requirements)
	wd, err := os.Getwd()
	if err != nil {
		t.Fatalf("failed to get working directory: %v", err)
	}

	outputPath := filepath.Join(wd, "test-binary-build")
	defer os.Remove(outputPath)

	cmd := exec.Command("go", "build", "-o", outputPath, "./cmd/gert-tui/")
	cmd.Dir = filepath.Join(wd, "..", "..")

	output, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("go build failed: %v\nOutput: %s", err, output)
	}

	// Verify the binary exists
	if _, err := os.Stat(outputPath); os.IsNotExist(err) {
		t.Error("binary was not created")
	}
}

// TestRunbookFSContainsAllExpectedFiles lists all files in embed.FS
// and verifies example.yaml, net-diag.yaml, ssl-check.yaml are present
func TestRunbookFSContainsAllExpectedFiles(t *testing.T) {
	if !IsImplemented() {
		t.Skip("runbookFS not properly embedded")
	}

	entries, err := runbookFS.ReadDir("runbooks")
	if err != nil {
		t.Fatalf("failed to read runbooks directory: %v", err)
	}

	expectedFiles := []string{
		"example.yaml",
		"net-diag.yaml",
		"ssl-check.yaml",
	}

	foundFiles := make(map[string]bool)
	for _, entry := range entries {
		if !entry.IsDir() {
			foundFiles[entry.Name()] = true
		}
	}

	var missing []string
	for _, expected := range expectedFiles {
		if !foundFiles[expected] {
			missing = append(missing, expected)
		}
	}

	if len(missing) > 0 {
		t.Errorf("missing expected runbook files (pending Roy's runbooks): %v", missing)
	}
}

// TestRunbookFSIsReadable verifies all embedded files can be read
func TestRunbookFSIsReadable(t *testing.T) {
	if !IsImplemented() {
		t.Skip("runbookFS not properly embedded")
	}

	entries, err := runbookFS.ReadDir("runbooks")
	if err != nil {
		t.Fatalf("failed to read runbooks directory: %v", err)
	}

	for _, entry := range entries {
		if entry.IsDir() {
			continue
		}

		name := entry.Name()
		t.Run(name, func(t *testing.T) {
			data, err := fs.ReadFile(runbookFS, "runbooks/"+name)
			if err != nil {
				t.Errorf("failed to read %s from embed.FS: %v", name, err)
			}

			if len(data) == 0 {
				t.Errorf("%s is empty", name)
			}
		})
	}
}
