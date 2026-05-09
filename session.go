package main

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

// SessionStatus enumerates the four states reported in the TUI.
type SessionStatus int

const (
	StatusNew SessionStatus = iota
	StatusWorking
	StatusInput
	StatusIdle
)

func (s SessionStatus) String() string {
	switch s {
	case StatusNew:
		return "New"
	case StatusWorking:
		return "Working"
	case StatusInput:
		return "Input"
	default:
		return "Idle"
	}
}

// Session is the minimum data we render and act on per Claude pane.
type Session struct {
	SessionID   string
	PID         int
	TmuxSession string
	PaneTarget  string
	Project     string // basename of cwd (good enough for MVP)
	Cwd         string
	Status      SessionStatus
	StartedAt   int64
}

type pidSessionInfo struct {
	pid       int
	sessionID string
	startedAt int64
}

// parsePidSessionFile parses one ~/.claude/sessions/{PID}.json file.
func parsePidSessionFile(data []byte) (pidSessionInfo, error) {
	var v struct {
		PID       int    `json:"pid"`
		SessionID string `json:"sessionId"`
		StartedAt int64  `json:"startedAt"`
	}
	if err := json.Unmarshal(data, &v); err != nil {
		return pidSessionInfo{}, err
	}
	if v.SessionID == "" {
		return pidSessionInfo{}, fmt.Errorf("missing sessionId")
	}
	return pidSessionInfo{pid: v.PID, sessionID: v.SessionID, startedAt: v.StartedAt}, nil
}

// readPidSessionMap reads every *.json file in dir and returns a map
// keyed by PID. Malformed files are skipped silently. A missing dir is
// not an error — the map is just empty.
func readPidSessionMap(dir string) map[int]pidSessionInfo {
	out := make(map[int]pidSessionInfo)
	entries, err := os.ReadDir(dir)
	if err != nil {
		return out
	}
	for _, e := range entries {
		if e.IsDir() || !strings.HasSuffix(e.Name(), ".json") {
			continue
		}
		data, err := os.ReadFile(filepath.Join(dir, e.Name()))
		if err != nil {
			continue
		}
		info, err := parsePidSessionFile(data)
		if err != nil {
			continue
		}
		out[info.pid] = info
	}
	return out
}
