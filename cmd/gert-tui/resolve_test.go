package main

import (
	"os"
	"path/filepath"
	"testing"
	"testing/fstest"
)

func TestResolveRunbook_ExplicitSlash(t *testing.T) {
	path, embFS, embName, err := resolveRunbook("path/to/runbook.yaml", nil)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if path != "path/to/runbook.yaml" {
		t.Errorf("want path/to/runbook.yaml, got %q", path)
	}
	if embFS != nil {
		t.Error("expected nil embedded FS for explicit path")
	}
	if embName != "" {
		t.Errorf("expected empty embName, got %q", embName)
	}
}

func TestResolveRunbook_ExplicitYamlSuffix(t *testing.T) {
	path, embFS, embName, err := resolveRunbook("mybook.yaml", nil)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if path != "mybook.yaml" {
		t.Errorf("want mybook.yaml, got %q", path)
	}
	if embFS != nil {
		t.Error("expected nil embedded FS for .yaml suffix name")
	}
	if embName != "" {
		t.Errorf("expected empty embName, got %q", embName)
	}
}

func TestResolveRunbook_CWD(t *testing.T) {
	tmpDir := t.TempDir()
	if err := os.WriteFile(filepath.Join(tmpDir, "mybook.yaml"), []byte("test"), 0644); err != nil {
		t.Fatal(err)
	}

	orig, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.Chdir(orig) })
	if err := os.Chdir(tmpDir); err != nil {
		t.Fatal(err)
	}

	path, embFS, embName, err := resolveRunbook("mybook", nil)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if path != "mybook.yaml" {
		t.Errorf("want mybook.yaml, got %q", path)
	}
	if embFS != nil {
		t.Error("expected nil embedded FS when found in cwd")
	}
	if embName != "" {
		t.Errorf("expected empty embName, got %q", embName)
	}
}

func TestResolveRunbook_Embedded(t *testing.T) {
	// Use a temp dir with no matching file so cwd lookup fails
	tmpDir := t.TempDir()
	orig, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.Chdir(orig) })
	if err := os.Chdir(tmpDir); err != nil {
		t.Fatal(err)
	}

	embFS := fstest.MapFS{
		"runbooks/testbook.yaml": &fstest.MapFile{Data: []byte("content")},
	}

	path, gotFS, embName, err := resolveRunbook("testbook", embFS)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if path != "" {
		t.Errorf("want empty runbookPath, got %q", path)
	}
	if gotFS == nil {
		t.Error("expected non-nil embedded FS")
	}
	if embName != "runbooks/testbook.yaml" {
		t.Errorf("want runbooks/testbook.yaml, got %q", embName)
	}
}

func TestResolveRunbook_NotFound(t *testing.T) {
	tmpDir := t.TempDir()
	orig, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.Chdir(orig) })
	if err := os.Chdir(tmpDir); err != nil {
		t.Fatal(err)
	}

	_, _, _, err = resolveRunbook("nonexistent", fstest.MapFS{})
	if err == nil {
		t.Error("expected error for runbook not found in cwd or embedded FS")
	}
}

func TestResolveRunbook_CWDPriorityOverEmbedded(t *testing.T) {
	tmpDir := t.TempDir()
	if err := os.WriteFile(filepath.Join(tmpDir, "mybook.yaml"), []byte("local"), 0644); err != nil {
		t.Fatal(err)
	}

	orig, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.Chdir(orig) })
	if err := os.Chdir(tmpDir); err != nil {
		t.Fatal(err)
	}

	embFS := fstest.MapFS{
		"runbooks/mybook.yaml": &fstest.MapFile{Data: []byte("embedded")},
	}

	path, gotFS, embName, err := resolveRunbook("mybook", embFS)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if path != "mybook.yaml" {
		t.Errorf("want mybook.yaml (cwd wins), got %q", path)
	}
	if gotFS != nil {
		t.Error("expected nil embedded FS: cwd should take priority over embedded")
	}
	if embName != "" {
		t.Errorf("expected empty embName when cwd wins, got %q", embName)
	}
}
