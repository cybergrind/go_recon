package main

import "testing"

func TestPaneStatus_WorkingFromSpinnerEllipsis(t *testing.T) {
	content := "✽ Thinking…\n  some output\n> _\n"
	if got := paneStatusFromContent(content); got != StatusWorking {
		t.Errorf("got %v, want Working", got)
	}
}

func TestPaneStatus_WorkingDetectedAboveBottom(t *testing.T) {
	// Spinner can sit far above the prompt as Claude renders todos / tool output.
	lines := "✽ Thinking…\n"
	for i := 0; i < 20; i++ {
		lines += "  todo item\n"
	}
	lines += "> _\n"
	if got := paneStatusFromContent(lines); got != StatusWorking {
		t.Errorf("got %v, want Working", got)
	}
}

func TestPaneStatus_InputOnEscToCancel(t *testing.T) {
	content := "✽ Thinking…\nsome output\nPress Esc to cancel\n"
	if got := paneStatusFromContent(content); got != StatusInput {
		t.Errorf("got %v, want Input", got)
	}
}

func TestPaneStatus_InputOnNumericSelection(t *testing.T) {
	content := "Choose an option:\n❯ 1. Yes\n  2. No\n"
	if got := paneStatusFromContent(content); got != StatusInput {
		t.Errorf("got %v, want Input", got)
	}
}

func TestPaneStatus_IdleForPlainText(t *testing.T) {
	content := "$ ls\nfoo.txt\nbar.txt\n$\n"
	if got := paneStatusFromContent(content); got != StatusIdle {
		t.Errorf("got %v, want Idle", got)
	}
}

func TestPaneStatus_SpinnerWithoutEllipsisIsIdle(t *testing.T) {
	if got := paneStatusFromContent("✽ done\n"); got != StatusIdle {
		t.Errorf("got %v, want Idle", got)
	}
}
