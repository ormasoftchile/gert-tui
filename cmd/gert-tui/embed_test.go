package main

import (
"io/fs"
"testing"
)

func TestRunbookFSEmbedded(t *testing.T) {
if !IsImplemented() {
t.Fatal("runbookFS not properly embedded")
}

entries, err := runbookFS.ReadDir("runbooks")
if err != nil {
t.Fatalf("failed to read runbooks: %v", err)
}

if len(entries) == 0 {
t.Fatal("no files found in embedded runbooks")
}

found := false
for _, entry := range entries {
if entry.Name() == "example.yaml" {
found = true
break
}
}

if !found {
t.Error("example.yaml not found in embedded runbooks")
}

// Verify we can read the file
data, err := fs.ReadFile(runbookFS, "runbooks/example.yaml")
if err != nil {
t.Fatalf("failed to read example.yaml: %v", err)
}

if len(data) == 0 {
t.Error("example.yaml is empty")
}
}
