package main

import (
	"reflect"
	"testing"
)

func TestParseTmuxPanes_BasicFields(t *testing.T) {
	in := "1234|||mywork|||claude|||/home/kpi/proj|||0|||0\n"
	got := parseTmuxPanes(in)
	want := []paneInfo{
		{pid: 1234, sessionName: "mywork", command: "claude", cwd: "/home/kpi/proj", paneTarget: "mywork:0.0"},
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("got %#v, want %#v", got, want)
	}
}

func TestParseTmuxPanes_SkipsMalformed(t *testing.T) {
	in := "garbage line\n5678|||sess|||zsh|||/tmp|||1|||2\n"
	got := parseTmuxPanes(in)
	if len(got) != 1 {
		t.Fatalf("expected 1 pane, got %d: %#v", len(got), got)
	}
	if got[0].paneTarget != "sess:1.2" {
		t.Fatalf("paneTarget = %q, want sess:1.2", got[0].paneTarget)
	}
}

func TestParseTmuxPanes_MultiplePanes(t *testing.T) {
	in := "100|||a|||claude|||/a|||0|||0\n200|||b|||node|||/b|||1|||3\n"
	got := parseTmuxPanes(in)
	if len(got) != 2 {
		t.Fatalf("expected 2 panes, got %d", len(got))
	}
	if got[0].pid != 100 || got[1].pid != 200 {
		t.Fatalf("pids = %d,%d", got[0].pid, got[1].pid)
	}
}

func TestIsClaudeCommand(t *testing.T) {
	cases := map[string]bool{
		"claude":     true,
		"claude.exe": true,
		"node":       true,
		"2.1.76":     true,
		"3.0.0":      true,
		"bash":       false,
		"zsh":        false,
		"vim":        false,
		"":           false,
	}
	for cmd, want := range cases {
		if got := isClaudeCommand(cmd); got != want {
			t.Errorf("isClaudeCommand(%q) = %v, want %v", cmd, got, want)
		}
	}
}
