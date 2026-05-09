package main

import (
	"reflect"
	"sort"
	"testing"
)

// stubProbe lets discoverSessions run without spawning real tmux/processes.
type stubProbe struct {
	panes      []paneInfo
	pidMap     map[int]pidSessionInfo
	paneStatus map[string]SessionStatus
	children   map[int]int // pane pid → resolved claude child pid
}

func (s stubProbe) listPanes() []paneInfo                   { return s.panes }
func (s stubProbe) pidSessions() map[int]pidSessionInfo     { return s.pidMap }
func (s stubProbe) paneCapture(target string) SessionStatus { return s.paneStatus[target] }
func (s stubProbe) claudeChildPid(parent int) int {
	if c, ok := s.children[parent]; ok {
		return c
	}
	return 0
}

func TestDiscoverSessions_JoinsPanesAndPidFiles(t *testing.T) {
	p := stubProbe{
		panes: []paneInfo{
			{pid: 100, sessionName: "work", command: "claude", cwd: "/home/u/proj", paneTarget: "work:0.0"},
		},
		pidMap: map[int]pidSessionInfo{
			100: {pid: 100, sessionID: "abc", startedAt: 42},
		},
		paneStatus: map[string]SessionStatus{"work:0.0": StatusIdle},
	}
	got := discoverSessions(p)
	if len(got) != 1 {
		t.Fatalf("got %d sessions, want 1", len(got))
	}
	want := Session{
		SessionID:   "abc",
		PID:         100,
		TmuxSession: "work",
		PaneTarget:  "work:0.0",
		Project:     "proj",
		Cwd:         "/home/u/proj",
		Status:      StatusIdle,
		StartedAt:   42,
	}
	if !reflect.DeepEqual(got[0], want) {
		t.Fatalf("got %#v\nwant %#v", got[0], want)
	}
}

func TestDiscoverSessions_SkipsNonClaudeCommands(t *testing.T) {
	p := stubProbe{
		panes: []paneInfo{
			{pid: 1, sessionName: "a", command: "vim", cwd: "/x", paneTarget: "a:0.0"},
			{pid: 2, sessionName: "b", command: "claude", cwd: "/y", paneTarget: "b:0.0"},
		},
		pidMap: map[int]pidSessionInfo{2: {pid: 2, sessionID: "id2", startedAt: 1}},
	}
	got := discoverSessions(p)
	if len(got) != 1 || got[0].PID != 2 {
		t.Fatalf("expected only the claude pane, got %#v", got)
	}
}

func TestDiscoverSessions_NewWhenNoPidFile(t *testing.T) {
	p := stubProbe{
		panes:  []paneInfo{{pid: 9, sessionName: "fresh", command: "claude", cwd: "/tmp", paneTarget: "fresh:0.0"}},
		pidMap: map[int]pidSessionInfo{},
	}
	got := discoverSessions(p)
	if len(got) != 1 {
		t.Fatalf("expected 1, got %d", len(got))
	}
	if got[0].Status != StatusNew {
		t.Errorf("status = %v, want New", got[0].Status)
	}
	if got[0].SessionID == "" {
		t.Errorf("expected synthetic session id, got empty")
	}
}

func TestDiscoverSessions_StatusFromPane(t *testing.T) {
	p := stubProbe{
		panes:      []paneInfo{{pid: 5, sessionName: "s", command: "claude", cwd: "/p", paneTarget: "s:0.0"}},
		pidMap:     map[int]pidSessionInfo{5: {pid: 5, sessionID: "x", startedAt: 1}},
		paneStatus: map[string]SessionStatus{"s:0.0": StatusWorking},
	}
	got := discoverSessions(p)
	if got[0].Status != StatusWorking {
		t.Errorf("status = %v, want Working", got[0].Status)
	}
}

func TestDiscoverSessions_ResolvesChildPidWhenPaneIsShell(t *testing.T) {
	// pane reports pane_pid=10 (the shell) and pane_current_command=claude;
	// the real claude is a child at pid=11 with a session file.
	p := stubProbe{
		panes: []paneInfo{
			{pid: 10, sessionName: "s", command: "claude", cwd: "/p", paneTarget: "s:0.0"},
		},
		pidMap: map[int]pidSessionInfo{
			11: {pid: 11, sessionID: "real", startedAt: 1},
		},
		children: map[int]int{10: 11},
	}
	got := discoverSessions(p)
	if len(got) != 1 {
		t.Fatalf("expected 1 session, got %d", len(got))
	}
	if got[0].PID != 11 {
		t.Errorf("PID = %d, want 11 (resolved child)", got[0].PID)
	}
	if got[0].SessionID != "real" {
		t.Errorf("SessionID = %q, want \"real\"", got[0].SessionID)
	}
}

func TestDiscoverSessions_DirectMatchSkipsChildLookup(t *testing.T) {
	// pane_pid already has a session file → no need to consult childMap.
	p := stubProbe{
		panes: []paneInfo{
			{pid: 100, sessionName: "s", command: "claude", cwd: "/p", paneTarget: "s:0.0"},
		},
		pidMap: map[int]pidSessionInfo{
			100: {pid: 100, sessionID: "direct", startedAt: 9},
		},
		// children map intentionally empty — must not be needed
	}
	got := discoverSessions(p)
	if got[0].SessionID != "direct" {
		t.Errorf("SessionID = %q, want \"direct\"", got[0].SessionID)
	}
}

func TestDiscoverSessions_SortsByStartedAtDesc(t *testing.T) {
	p := stubProbe{
		panes: []paneInfo{
			{pid: 1, sessionName: "old", command: "claude", cwd: "/a", paneTarget: "old:0.0"},
			{pid: 2, sessionName: "new", command: "claude", cwd: "/b", paneTarget: "new:0.0"},
		},
		pidMap: map[int]pidSessionInfo{
			1: {pid: 1, sessionID: "1", startedAt: 100},
			2: {pid: 2, sessionID: "2", startedAt: 200},
		},
	}
	got := discoverSessions(p)
	// Ensure deterministic order across map iteration: newer started_at first.
	ids := []string{got[0].SessionID, got[1].SessionID}
	sort.Strings(ids) // sanity
	if got[0].StartedAt != 200 {
		t.Errorf("first entry startedAt = %d, want 200 (newer first)", got[0].StartedAt)
	}
}
