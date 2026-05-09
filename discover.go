package main

import (
	"path/filepath"
	"sort"
)

// probe abstracts the system calls discoverSessions needs, so tests can
// substitute deterministic stand-ins for tmux/process inspection.
type probe interface {
	listPanes() []paneInfo
	pidSessions() map[int]pidSessionInfo
	paneCapture(target string) SessionStatus
	// claudeChildPid resolves a pane's shell pid to the claude child process.
	// Returns 0 if no claude child is found (or none is needed).
	claudeChildPid(parent int) int
}

// discoverSessions joins live tmux panes with on-disk session files and
// returns Sessions sorted newest-first by startedAt.
func discoverSessions(p probe) []Session {
	pidMap := p.pidSessions()
	var out []Session
	for _, pn := range p.listPanes() {
		if !isClaudeCommand(pn.command) {
			continue
		}

		// pane_pid may be the shell, not claude itself. If pane_pid lacks a
		// session file, ask the probe to resolve to the real claude child.
		claudePid := pn.pid
		info, hit := pidMap[claudePid]
		if !hit {
			if child := p.claudeChildPid(pn.pid); child != 0 {
				claudePid = child
				info, hit = pidMap[claudePid]
			}
		}

		project := filepath.Base(pn.cwd)
		s := Session{
			PID:         claudePid,
			TmuxSession: pn.sessionName,
			PaneTarget:  pn.paneTarget,
			Project:     project,
			Cwd:         pn.cwd,
			Status:      p.paneCapture(pn.paneTarget),
		}
		if hit {
			s.SessionID = info.sessionID
			s.StartedAt = info.startedAt
		} else {
			// Pane is running claude but no session file exists yet — treat
			// as a brand-new session. Synthesize a stable id from the pane
			// target so the row stays put across refreshes.
			s.SessionID = "tmux-" + pn.paneTarget
			s.Status = StatusNew
		}
		out = append(out, s)
	}

	sort.SliceStable(out, func(i, j int) bool {
		return out[i].StartedAt > out[j].StartedAt
	})
	return out
}
