package main

import "embed"

//go:embed runbooks/*.yaml
var runbookFS embed.FS

// IsImplemented returns true when embedded assets are available
func IsImplemented() bool {
	entries, err := runbookFS.ReadDir("runbooks")
	if err != nil {
		return false
	}
	return len(entries) > 0
}

// GetRunbookFS returns the embedded runbook filesystem
func GetRunbookFS() embed.FS {
	return runbookFS
}
