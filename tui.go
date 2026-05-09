package main

import (
	"fmt"
	"strings"
	"time"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

const refreshInterval = 2 * time.Second

// asyncKiller is what the TUI calls when the user hits 'x'. It must return
// quickly — the actual SIGTERM/SIGKILL escalation happens off the UI thread.
type asyncKiller interface {
	Kill(pid int)
}

type backgroundKiller struct{}

func (backgroundKiller) Kill(pid int) {
	go killProcess(realKiller{}, pid, 100*time.Millisecond, 30)
}

type model struct {
	sessions []Session
	cursor   int
	killer   asyncKiller
	refresh  func() []Session
}

func newModel(sessions []Session) model {
	return model{
		sessions: sessions,
		killer:   backgroundKiller{},
	}
}

// refreshMsg is delivered every refreshInterval with a fresh session list.
type refreshMsg struct{ sessions []Session }

func tickCmd(refresh func() []Session) tea.Cmd {
	return tea.Tick(refreshInterval, func(time.Time) tea.Msg {
		if refresh == nil {
			return refreshMsg{}
		}
		return refreshMsg{sessions: refresh()}
	})
}

func (m model) Init() tea.Cmd {
	if m.refresh == nil {
		return nil
	}
	return tickCmd(m.refresh)
}

func (m model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.KeyMsg:
		switch msg.Type {
		case tea.KeyCtrlC:
			return m, tea.Quit
		case tea.KeyDown:
			m.cursor = clamp(m.cursor+1, 0, len(m.sessions)-1)
			return m, nil
		case tea.KeyUp:
			m.cursor = clamp(m.cursor-1, 0, len(m.sessions)-1)
			return m, nil
		}
		switch string(msg.Runes) {
		case "q":
			return m, tea.Quit
		case "j":
			m.cursor = clamp(m.cursor+1, 0, len(m.sessions)-1)
		case "k":
			m.cursor = clamp(m.cursor-1, 0, len(m.sessions)-1)
		case "x":
			if m.cursor >= 0 && m.cursor < len(m.sessions) {
				if pid := m.sessions[m.cursor].PID; pid > 0 {
					m.killer.Kill(pid)
				}
			}
		}
	case refreshMsg:
		m.sessions = msg.sessions
		if m.cursor > len(m.sessions)-1 {
			m.cursor = 0
		}
		if m.cursor < 0 {
			m.cursor = 0
		}
		return m, tickCmd(m.refresh)
	}
	return m, nil
}

var (
	headerStyle   = lipgloss.NewStyle().Foreground(lipgloss.Color("14")).Bold(true)
	selectedStyle = lipgloss.NewStyle().Background(lipgloss.Color("237"))
	dotWorking    = lipgloss.NewStyle().Foreground(lipgloss.Color("10")).Render("●")
	dotIdle       = lipgloss.NewStyle().Foreground(lipgloss.Color("8")).Render("●")
	dotInput      = lipgloss.NewStyle().Foreground(lipgloss.Color("11")).Render("●")
	dotNew        = lipgloss.NewStyle().Foreground(lipgloss.Color("12")).Render("●")
	footerStyle   = lipgloss.NewStyle().Foreground(lipgloss.Color("8"))
	keyStyle      = lipgloss.NewStyle().Foreground(lipgloss.Color("14"))
)

func (m model) View() string {
	var b strings.Builder
	b.WriteString(headerStyle.Render(" recon — Claude Code Sessions"))
	b.WriteByte('\n')

	if len(m.sessions) == 0 {
		b.WriteString("\n  no sessions found — start one with `claude` in a tmux pane.\n\n")
		b.WriteString(footerLine())
		return b.String()
	}

	b.WriteString(headerStyle.Render(fmt.Sprintf(" %-3s %-20s %-24s %-10s %s", "#", "Session", "Project", "Status", "PID")))
	b.WriteByte('\n')

	for i, s := range m.sessions {
		row := fmt.Sprintf(" %-3d %-20s %-24s %s %-7s %d",
			i+1,
			truncate(s.TmuxSession, 20),
			truncate(s.Project, 24),
			statusDot(s.Status),
			s.Status.String(),
			s.PID,
		)
		if i == m.cursor {
			row = selectedStyle.Render(row)
		}
		b.WriteString(row)
		b.WriteByte('\n')
	}

	b.WriteByte('\n')
	b.WriteString(footerLine())
	return b.String()
}

func footerLine() string {
	parts := []string{
		keyStyle.Render("j/k"), " navigate  ",
		keyStyle.Render("x"), " kill  ",
		keyStyle.Render("q"), " quit",
	}
	return footerStyle.Render(strings.Join(parts, ""))
}

func statusDot(s SessionStatus) string {
	switch s {
	case StatusWorking:
		return dotWorking
	case StatusInput:
		return dotInput
	case StatusNew:
		return dotNew
	default:
		return dotIdle
	}
}

func truncate(s string, n int) string {
	if len(s) <= n {
		return s
	}
	if n <= 1 {
		return s[:n]
	}
	return s[:n-1] + "…"
}

func clamp(v, lo, hi int) int {
	if hi < lo {
		return lo
	}
	if v < lo {
		return lo
	}
	if v > hi {
		return hi
	}
	return v
}
