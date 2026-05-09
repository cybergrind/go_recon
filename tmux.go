package main

import (
	"fmt"
	"strconv"
	"strings"
)

type paneInfo struct {
	pid         int
	sessionName string
	command     string
	cwd         string
	paneTarget  string
}

// parseTmuxPanes parses output produced by:
//   tmux list-panes -a -F "#{pane_pid}|||#{session_name}|||#{pane_current_command}|||#{pane_current_path}|||#{window_index}|||#{pane_index}"
func parseTmuxPanes(s string) []paneInfo {
	var out []paneInfo
	for _, line := range strings.Split(s, "\n") {
		if line == "" {
			continue
		}
		parts := strings.SplitN(line, "|||", 6)
		if len(parts) < 6 {
			continue
		}
		pid, err := strconv.Atoi(parts[0])
		if err != nil {
			continue
		}
		out = append(out, paneInfo{
			pid:         pid,
			sessionName: parts[1],
			command:     parts[2],
			cwd:         parts[3],
			paneTarget:  fmt.Sprintf("%s:%s.%s", parts[1], parts[4], parts[5]),
		})
	}
	return out
}

// isClaudeCommand reports whether a tmux pane_current_command looks like
// a Claude Code process. Claude binaries surface as "claude", "claude.exe",
// "node", or as a version number (the npm shim's argv[0] becomes the version).
func isClaudeCommand(cmd string) bool {
	switch cmd {
	case "claude", "claude.exe", "node":
		return true
	case "":
		return false
	}
	c := cmd[0]
	return c >= '0' && c <= '9'
}
