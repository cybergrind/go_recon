package main

import (
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
)

func sample() []Session {
	return []Session{
		{SessionID: "a", PID: 1, TmuxSession: "alpha", Project: "proja", Status: StatusWorking, PaneTarget: "alpha:0.0"},
		{SessionID: "b", PID: 2, TmuxSession: "beta", Project: "projb", Status: StatusIdle, PaneTarget: "beta:0.0"},
		{SessionID: "c", PID: 3, TmuxSession: "gamma", Project: "projc", Status: StatusInput, PaneTarget: "gamma:0.0"},
	}
}

func TestModel_JMovesDown(t *testing.T) {
	m := newModel(sample())
	if m.cursor != 0 {
		t.Fatalf("initial cursor = %d, want 0", m.cursor)
	}
	out, _ := m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'j'}})
	m = out.(model)
	if m.cursor != 1 {
		t.Fatalf("after j cursor = %d, want 1", m.cursor)
	}
}

func TestModel_KMovesUp(t *testing.T) {
	m := newModel(sample())
	m.cursor = 2
	out, _ := m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'k'}})
	m = out.(model)
	if m.cursor != 1 {
		t.Fatalf("after k cursor = %d, want 1", m.cursor)
	}
}

func TestModel_JStopsAtBottom(t *testing.T) {
	m := newModel(sample())
	m.cursor = 2
	out, _ := m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'j'}})
	m = out.(model)
	if m.cursor != 2 {
		t.Fatalf("cursor escaped past bottom: %d", m.cursor)
	}
}

func TestModel_KStopsAtTop(t *testing.T) {
	m := newModel(sample())
	out, _ := m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'k'}})
	m = out.(model)
	if m.cursor != 0 {
		t.Fatalf("cursor went negative: %d", m.cursor)
	}
}

func TestModel_QQuits(t *testing.T) {
	m := newModel(sample())
	_, cmd := m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'q'}})
	if cmd == nil {
		t.Fatal("expected quit cmd, got nil")
	}
	// tea.Quit returns a tea.QuitMsg when invoked.
	if _, ok := cmd().(tea.QuitMsg); !ok {
		t.Fatalf("expected tea.QuitMsg, got %T", cmd())
	}
}

func TestModel_CtrlCQuits(t *testing.T) {
	m := newModel(sample())
	_, cmd := m.Update(tea.KeyMsg{Type: tea.KeyCtrlC})
	if cmd == nil {
		t.Fatal("expected quit cmd")
	}
	if _, ok := cmd().(tea.QuitMsg); !ok {
		t.Fatalf("expected tea.QuitMsg, got %T", cmd())
	}
}

type recordingKiller struct{ pids []int }

func (r *recordingKiller) Kill(pid int) { r.pids = append(r.pids, pid) }

func TestModel_XKillsSelected(t *testing.T) {
	rk := &recordingKiller{}
	m := newModel(sample())
	m.killer = rk
	m.cursor = 1 // beta, pid 2
	out, _ := m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'x'}})
	_ = out
	if len(rk.pids) != 1 || rk.pids[0] != 2 {
		t.Fatalf("expected kill of pid 2, got %v", rk.pids)
	}
}

func TestModel_ViewListsSessions(t *testing.T) {
	m := newModel(sample())
	v := m.View()
	for _, name := range []string{"alpha", "beta", "gamma", "Working", "Idle", "Input"} {
		if !strings.Contains(v, name) {
			t.Errorf("View missing %q. Got:\n%s", name, v)
		}
	}
}

func TestModel_ViewShowsEmptyState(t *testing.T) {
	m := newModel(nil)
	v := m.View()
	if !strings.Contains(strings.ToLower(v), "no sessions") {
		t.Errorf("expected empty state hint, got:\n%s", v)
	}
}

func TestModel_RefreshUpdatesSessions(t *testing.T) {
	m := newModel(sample())
	updated := []Session{{SessionID: "z", TmuxSession: "zeta", Project: "projz", Status: StatusIdle}}
	out, _ := m.Update(refreshMsg{sessions: updated})
	m = out.(model)
	if len(m.sessions) != 1 || m.sessions[0].TmuxSession != "zeta" {
		t.Fatalf("refresh did not update sessions: %#v", m.sessions)
	}
}

func TestModel_CursorClampedAfterRefreshShrinks(t *testing.T) {
	m := newModel(sample())
	m.cursor = 2
	out, _ := m.Update(refreshMsg{sessions: []Session{sample()[0]}})
	m = out.(model)
	if m.cursor != 0 {
		t.Fatalf("cursor not clamped after shrink: %d", m.cursor)
	}
}
