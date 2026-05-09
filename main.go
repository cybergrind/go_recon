package main

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"

	tea "github.com/charmbracelet/bubbletea"
)

// realProbe is the production probe — it shells out to tmux and reads
// ~/.claude/sessions for live session data.
type realProbe struct{}

func (realProbe) listPanes() []paneInfo {
	out, err := exec.Command(
		"tmux", "list-panes", "-a", "-F",
		"#{pane_pid}|||#{session_name}|||#{pane_current_command}|||#{pane_current_path}|||#{window_index}|||#{pane_index}",
	).Output()
	if err != nil {
		return nil
	}
	return parseTmuxPanes(string(out))
}

func (realProbe) pidSessions() map[int]pidSessionInfo {
	home, err := os.UserHomeDir()
	if err != nil {
		return map[int]pidSessionInfo{}
	}
	return readPidSessionMap(filepath.Join(home, ".claude", "sessions"))
}

func (realProbe) claudeChildPid(parent int) int {
	out, err := exec.Command("pgrep", "-P", strconv.Itoa(parent)).Output()
	if err != nil {
		return 0
	}
	home, _ := os.UserHomeDir()
	sessionsDir := filepath.Join(home, ".claude", "sessions")

	// Prefer a child that already has a session file — that's the live claude.
	var fallback int
	for _, line := range strings.Split(string(out), "\n") {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}
		pid, err := strconv.Atoi(line)
		if err != nil {
			continue
		}
		if _, err := os.Stat(filepath.Join(sessionsDir, strconv.Itoa(pid)+".json")); err == nil {
			return pid
		}
		if fallback == 0 && isClaudeProcess(pid) {
			fallback = pid
		}
	}
	return fallback
}

// isClaudeProcess reports whether a PID's command name looks like claude.
func isClaudeProcess(pid int) bool {
	out, err := exec.Command("ps", "-p", strconv.Itoa(pid), "-o", "comm=").Output()
	if err != nil {
		return false
	}
	cmd := strings.TrimSpace(string(out))
	return cmd == "claude" || cmd == "claude.exe" || cmd == "node"
}

func (realProbe) paneCapture(target string) SessionStatus {
	out, err := exec.Command("tmux", "capture-pane", "-t", target, "-p").Output()
	if err != nil {
		return StatusIdle
	}
	return paneStatusFromContent(string(out))
}

func main() {
	probe := realProbe{}
	refresh := func() []Session { return discoverSessions(probe) }

	m := newModel(refresh())
	m.refresh = refresh

	p := tea.NewProgram(m, tea.WithAltScreen())
	if _, err := p.Run(); err != nil {
		fmt.Fprintln(os.Stderr, strings.TrimSpace(err.Error()))
		os.Exit(1)
	}
}
