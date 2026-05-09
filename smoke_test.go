package main

import (
	"os"
	"testing"
)

// TestSmokeDiscoverReal calls into the real probes against the live tmux
// server and ~/.claude/sessions. Skipped unless RECON_SMOKE=1 is set so it
// stays out of the default test run.
func TestSmokeDiscoverReal(t *testing.T) {
	if os.Getenv("RECON_SMOKE") == "" {
		t.Skip("set RECON_SMOKE=1 to run")
	}
	got := discoverSessions(realProbe{})
	t.Logf("discovered %d sessions", len(got))
	for _, s := range got {
		t.Logf("  %s | %s | %-7s | pid=%d | %s", s.TmuxSession, s.Project, s.Status, s.PID, s.SessionID)
	}
}
