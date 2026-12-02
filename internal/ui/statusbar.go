package ui

import (
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/charmbracelet/lipgloss"
)

import "github.com/DONMARCORS/dbm-tui/internal/i18n"

var scriptStyle = lipgloss.NewStyle().Foreground(lipgloss.Color("214")).Bold(true)

func (m *Model) renderStatus(w int) string {
	if m.exportPrompt {
		line1 := " Export: " + m.exportInput + "▌ (default: results.csv)"
		line2 := mutedStyle.Render(" .csv or .json · Enter export · Esc cancel")
		return fitLines(lipgloss.JoinVertical(lipgloss.Left, truncateVisible(line1, w), line2), w, 2)
	}

	if m.commandPrompt {
		line1 := " : " + m.commandInput + "▌"
		suggestions := ""
		if m.scripts != nil {
			suggestions = strings.Join(m.scripts.Matches(m.commandInput), "  ")
		}
		line2 := mutedStyle.Render(" " + truncateVisible(suggestions, w-2) + i18n.T("   (Enter execute · Tab complete · Esc cancel)"))
		return fitLines(lipgloss.JoinVertical(lipgloss.Left, truncateVisible(line1, w), line2), w, 2)
	}

	if m.scriptPrompt {
		line1 := " Open script: " + m.pathInput + "▌"
		line2 := mutedStyle.Render(i18n.T(" Enter load · Esc cancel · Ctrl+C quit"))
		return fitLines(lipgloss.JoinVertical(lipgloss.Left, truncateVisible(line1, w), line2), w, 2)
	}

	var info string
	switch {
	case m.busy:
		info = accentStyle.Render(i18n.T("running… (Ctrl+C to cancel)"))
	case m.errMsg != "":
		info = errorStyle.Render("✗ " + m.errMsg)
	case m.lastCommandOutput != "":
		info = mutedStyle.Render(truncateVisible(m.lastCommandOutput, w/3))
	case m.statusMsg != "":
		info = mutedStyle.Render(m.statusMsg)
	case m.lastRows > 0 || m.lastDuration > 0:
		info = fmt.Sprintf(i18n.T("%d rows · %s"), m.lastRows, m.lastDuration.Round(time.Millisecond))
		if m.truncated {
			info += i18n.T(" · limited to ") + strconv.Itoa(m.resultLimit())
		}
	default:
		info = mutedStyle.Render(i18n.T("ready"))
	}

	line1 := " " + m.modeLabel() + mutedStyle.Render(" · ") + m.connectionLabel() +
		mutedStyle.Render(" · ") + m.positionLabel()
	if summary := m.tabSummary(); summary != "" {
		line1 += mutedStyle.Render(" · " + summary)
	}
	line1 += mutedStyle.Render(" · ") + info
	hint := i18n.T(" : commands · A new · E edit · D delete · Tab panel · Ctrl+E execute · ? help · F1 connection")
	if m.helpOpen || m.infoOpen {
		hint = i18n.T(" Press any key to close · ? help · F1 connection")
	}
	line2 := mutedStyle.Render(hint)
	return fitLines(lipgloss.JoinVertical(lipgloss.Left, truncateVisible(line1, w), line2), w, 2)
}

func (m *Model) modeLabel() string {
	if m.mode == modeScript {
		name := m.scriptPath
		if i := strings.LastIndexAny(name, "/\\"); i >= 0 {
			name = name[i+1:]
		}
		if name == "" {
			name = "script.sql"
		}
		if m.scriptDirty {
			name += "*"
		}
		return scriptStyle.Render("[SCRIPT " + name + "]")
	}
	return accentStyle.Render("[CONSOLA]")
}

func (m *Model) connectionLabel() string {
	if m.active == nil {
		return mutedStyle.Render(i18n.T("no connection"))
	}
	parts := []string{m.active.Name() + " [" + m.active.Kind() + "]"}
	if m.serverInfo != nil {
		if db := m.serverInfo.Database; db != "" && db != m.active.Name() {
			parts = append(parts, db)
		}
		if user := m.serverInfo.User; user != "" && user != "local" {
			parts = append(parts, user)
		}
	}
	if m.activeIdx >= 0 && m.activeIdx < len(m.state.conns) {
		cfg := m.state.conns[m.activeIdx]
		if cfg.SSH != nil && cfg.SSH.Enabled {
			parts = append(parts, scriptStyle.Render("[SSH]"))
		}
		if cfg.Plugin != "" {
			parts = append(parts, scriptStyle.Render("[plugin:"+cfg.Plugin+"]"))
		}
	}
	return accentStyle.Render(strings.Join(parts, " · "))
}

func (m *Model) positionLabel() string {
	line, col := m.editorPosition()
	return mutedStyle.Render(i18n.T("Ln ") + strconv.Itoa(line) + ", Col " + strconv.Itoa(col))
}

func (m *Model) editorPosition() (int, int) {
	return m.editor.Line() + 1, m.editor.LineInfo().CharOffset + 1
}
