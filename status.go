package main

import (
	"strings"
	"unicode"
)

// paneStatusFromContent classifies a captured tmux pane.
//
// Working: a non-empty line begins with a Claude spinner glyph and contains
// the horizontal ellipsis (U+2026).
// Input:   the bottom-most non-empty line contains "Esc to cancel", or a
//          line begins with "❯ " followed by an ASCII digit (numeric prompt).
// Idle:    everything else.
func paneStatusFromContent(content string) SessionStatus {
	lines := strings.Split(content, "\n")
	// Iterate bottom-up over non-empty lines.
	checked := 0
	for i := len(lines) - 1; i >= 0; i-- {
		line := strings.TrimSpace(lines[i])
		if line == "" {
			continue
		}

		if checked == 0 && strings.Contains(line, "Esc to cancel") {
			return StatusInput
		}

		runes := []rune(line)
		if len(runes) > 0 && isSpinner(runes[0]) && strings.ContainsRune(line, '…') {
			return StatusWorking
		}

		if idx := strings.IndexRune(line, '❯'); idx >= 0 {
			rest := strings.TrimLeftFunc(line[idx+len("❯"):], unicode.IsSpace)
			if len(rest) > 0 && rest[0] >= '0' && rest[0] <= '9' {
				return StatusInput
			}
		}

		checked++
	}
	return StatusIdle
}

// isSpinner reports whether a rune is a Claude Code activity indicator.
// Covers dingbat spinners (✽✢✳✶✻ etc.), record symbol (⏺), middle dot (·).
func isSpinner(r rune) bool {
	if r >= 0x2720 && r <= 0x2767 {
		return true
	}
	return r == '⏺' || r == '·'
}
