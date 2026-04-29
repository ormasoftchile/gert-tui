package main

import (
	"io/fs"
	"testing"

	"gopkg.in/yaml.v3"
)

// TestNetDiagRunbookEmbedded verifies net-diag.yaml is embedded
func TestNetDiagRunbookEmbedded(t *testing.T) {
	if !IsImplemented() {
		t.Skip("runbookFS not properly embedded")
	}

	data, err := fs.ReadFile(runbookFS, "runbooks/net-diag.yaml")
	if err != nil {
		t.Fatalf("net-diag.yaml not found in embed.FS: %v (pending Roy's runbooks)", err)
	}

	if len(data) == 0 {
		t.Error("net-diag.yaml is empty")
	}
}

// TestSSLCheckRunbookEmbedded verifies ssl-check.yaml is embedded
func TestSSLCheckRunbookEmbedded(t *testing.T) {
	if !IsImplemented() {
		t.Skip("runbookFS not properly embedded")
	}

	data, err := fs.ReadFile(runbookFS, "runbooks/ssl-check.yaml")
	if err != nil {
		t.Fatalf("ssl-check.yaml not found in embed.FS: %v (pending Roy's runbooks)", err)
	}

	if len(data) == 0 {
		t.Error("ssl-check.yaml is empty")
	}
}

// TestAllRunbooksAreValidYAML parses each embedded runbook with yaml.v3
func TestAllRunbooksAreValidYAML(t *testing.T) {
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
				t.Fatalf("failed to read %s: %v", name, err)
			}

			var doc map[string]interface{}
			if err := yaml.Unmarshal(data, &doc); err != nil {
				t.Errorf("%s is not valid YAML: %v", name, err)
			}
		})
	}
}
