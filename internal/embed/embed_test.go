package embed_test

import (
	"io/fs"
	"testing"

	"github.com/ormasoftchile/gert-tui/internal/embed"
	"gopkg.in/yaml.v3"
)

func TestRunbookFSContainsExample(t *testing.T) {
	if !embed.IsImplemented() {
		t.Skip("embedded FS implementation pending")
	}

	runbookFS := embed.GetRunbookFS()

	// Check if example.yaml exists in the embedded FS
	entries, err := fs.ReadDir(runbookFS, "runbooks")
	if err != nil {
		t.Fatalf("failed to read runbooks directory: %v", err)
	}

	found := false
	for _, entry := range entries {
		if entry.Name() == "example.yaml" {
			found = true
			break
		}
	}

	if !found {
		t.Error("runbooks/example.yaml not found in embedded FS")
	}
}

func TestRunbookFSReadable(t *testing.T) {
	if !embed.IsImplemented() {
		t.Skip("embedded FS implementation pending")
	}

	runbookFS := embed.GetRunbookFS()

	// Read the example.yaml file
	data, err := fs.ReadFile(runbookFS, "runbooks/example.yaml")
	if err != nil {
		t.Fatalf("failed to read runbooks/example.yaml: %v", err)
	}

	if len(data) == 0 {
		t.Error("runbooks/example.yaml is empty")
	}

	// Verify it's non-empty and has some content
	if len(data) < 10 {
		t.Errorf("runbooks/example.yaml seems too small: %d bytes", len(data))
	}
}

func TestRunbookFSIsValidYAML(t *testing.T) {
	if !embed.IsImplemented() {
		t.Skip("embedded FS implementation pending")
	}

	runbookFS := embed.GetRunbookFS()

	// Read the example.yaml file
	data, err := fs.ReadFile(runbookFS, "runbooks/example.yaml")
	if err != nil {
		t.Fatalf("failed to read runbooks/example.yaml: %v", err)
	}

	// Parse as YAML
	var content map[string]any
	if err := yaml.Unmarshal(data, &content); err != nil {
		t.Fatalf("runbooks/example.yaml is not valid YAML: %v", err)
	}

	// Basic sanity check - should have some top-level keys
	if len(content) == 0 {
		t.Error("runbooks/example.yaml has no top-level keys")
	}
}

func TestRunbookFSHasRequiredStructure(t *testing.T) {
	if !embed.IsImplemented() {
		t.Skip("embedded FS implementation pending")
	}

	runbookFS := embed.GetRunbookFS()

	// Read the example.yaml file
	data, err := fs.ReadFile(runbookFS, "runbooks/example.yaml")
	if err != nil {
		t.Fatalf("failed to read runbooks/example.yaml: %v", err)
	}

	// Parse as YAML
	var runbook map[string]any
	if err := yaml.Unmarshal(data, &runbook); err != nil {
		t.Fatalf("failed to parse YAML: %v", err)
	}

	// Check for required runbook fields according to gert schema
	requiredFields := []string{"version", "name", "steps"}
	for _, field := range requiredFields {
		if _, ok := runbook[field]; !ok {
			t.Errorf("runbook missing required field: %s", field)
		}
	}

	// Verify steps is an array
	steps, ok := runbook["steps"].([]any)
	if !ok {
		t.Error("steps field is not an array")
	}
	if len(steps) == 0 {
		t.Error("runbook has no steps")
	}
}

func TestRunbookFSMultipleFiles(t *testing.T) {
	if !embed.IsImplemented() {
		t.Skip("embedded FS implementation pending")
	}

	runbookFS := embed.GetRunbookFS()

	// List all files in runbooks directory
	entries, err := fs.ReadDir(runbookFS, "runbooks")
	if err != nil {
		t.Fatalf("failed to read runbooks directory: %v", err)
	}

	yamlCount := 0
	for _, entry := range entries {
		if !entry.IsDir() && (len(entry.Name()) > 5 && entry.Name()[len(entry.Name())-5:] == ".yaml" ||
			len(entry.Name()) > 4 && entry.Name()[len(entry.Name())-4:] == ".yml") {
			yamlCount++

			// Verify each YAML file is readable and valid
			data, err := fs.ReadFile(runbookFS, "runbooks/"+entry.Name())
			if err != nil {
				t.Errorf("failed to read runbooks/%s: %v", entry.Name(), err)
				continue
			}

			var content map[string]any
			if err := yaml.Unmarshal(data, &content); err != nil {
				t.Errorf("runbooks/%s is not valid YAML: %v", entry.Name(), err)
			}
		}
	}

	if yamlCount == 0 {
		t.Error("no YAML files found in runbooks directory")
	}

	t.Logf("Found %d YAML runbook file(s)", yamlCount)
}

func TestRunbookFSIntegrity(t *testing.T) {
	if !embed.IsImplemented() {
		t.Skip("embedded FS implementation pending")
	}

	runbookFS := embed.GetRunbookFS()

	// Walk the entire embedded FS to ensure it's accessible
	err := fs.WalkDir(runbookFS, ".", func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}

		// For files, try to read them to ensure they're properly embedded
		if !d.IsDir() {
			_, err := fs.ReadFile(runbookFS, path)
			if err != nil {
				t.Errorf("failed to read embedded file %s: %v", path, err)
			}
		}

		return nil
	})

	if err != nil {
		t.Fatalf("failed to walk embedded FS: %v", err)
	}
}
