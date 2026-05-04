package e2e

import (
	"net"
	"sync"
	"testing"
	"time"
)

// requireNetworkOnce caches the network-reachability probe so the tests
// don't dial out repeatedly per package run.
var (
	requireNetworkOnce sync.Once
	requireNetworkOK   bool
)

// RequireNetwork skips the test when outbound TCP to a well-known public
// endpoint is unreachable (CI sandbox, offline laptop, restrictive proxy).
//
// Several E2E runbooks exec real tools — nslookup, curl, ping — against
// external hosts. When those fail because the host has no network access,
// the steps fail and the assertions don't reflect anything about the TUI
// itself. Skip the test in that case rather than report a false failure.
func RequireNetwork(t *testing.T) {
	t.Helper()
	requireNetworkOnce.Do(func() {
		conn, err := net.DialTimeout("tcp", "1.1.1.1:443", 2*time.Second)
		if err != nil {
			return
		}
		_ = conn.Close()
		requireNetworkOK = true
	})
	if !requireNetworkOK {
		t.Skip("e2e: outbound network unavailable; skipping network-dependent runbook test")
	}
}
