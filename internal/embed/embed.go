package embed

import "embed"

// RunbookFS embeds the runbooks directory
//go:embed runbooks
var RunbookFS embed.FS

// IsImplemented returns true when embedded assets are available
func IsImplemented() bool {
entries, err := RunbookFS.ReadDir("runbooks")
if err != nil {
return false
}
return len(entries) > 0
}

// GetRunbookFS returns the embedded runbook filesystem
func GetRunbookFS() embed.FS {
return RunbookFS
}
