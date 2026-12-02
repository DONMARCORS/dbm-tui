package ui

import (
	"fmt"
	"strings"
	"time"

	"github.com/charmbracelet/lipgloss"
)

import "github.com/DONMARCORS/dbm-tui/internal/i18n"

var modalStyle = lipgloss.NewStyle().
	Border(lipgloss.RoundedBorder()).
	BorderForeground(lipgloss.Color("86")).
	Padding(1, 2).
	Background(lipgloss.Color("235")).
	Foreground(lipgloss.Color("252"))

// renderOverlay draws the active modal on top of the UI. It is a no-op when
// neither the help nor the connection-detail overlay is open.
func (m *Model) renderOverlay(w, h int) string {
	if !m.helpOpen && !m.infoOpen {
		return ""
	}
	if w < 20 || h < 10 {
		return ""
	}

	body := m.helpContent()
	if m.infoOpen {
		body = m.infoContent()
	}
	// Padding(1,2) + border => content area is w-10 by h-6.
	box := modalStyle.Width(w - 6).Render(fitLines(body, w-10, h-6))
	return lipgloss.Place(w, h, lipgloss.Center, lipgloss.Center, box)
}

func (m *Model) renderDeleteConfirmation(w, h int) string {
	name := i18n.T("this connection")
	if m.deleteIdx >= 0 && m.deleteIdx < len(m.state.conns) {
		name = "'" + m.state.conns[m.deleteIdx].Name + "'"
	}
	lines := []string{
		accentStyle.Render(i18n.T("DELETE CONNECTION")),
		"",
		i18n.T("  Delete ") + name + i18n.T(" from connections.yml?"),
		"",
		mutedStyle.Render("  s / Enter  confirmar      n / Esc  cancel"),
	}
	box := modalStyle.Width(w - 6).Render(fitLines(strings.Join(lines, "\n"), w-10, h-6))
	return lipgloss.Place(w, h, lipgloss.Center, lipgloss.Center, box)
}

func (m *Model) helpContent() string {
	lines := []string{
		accentStyle.Render(i18n.T("HELP — dbm")),
		"",
		mutedStyle.Render(i18n.T("Context: ")) + m.modeLabel() + mutedStyle.Render(" · ") + m.connectionLabel(),
		"",
		accentStyle.Render(i18n.T("NAVIGATION")),
		i18n.T("  Tab / Shift+Tab   Switch panel"),
		i18n.T("  ↑/↓ or k/j        Move through the explorer"),
		i18n.T("  Enter             Connect / expand schema, table or column"),
		i18n.T("  R                 Refresh catalog"),
		i18n.T("  A                 New connection"),
		i18n.T("  E                 Edit the selected connection"),
		i18n.T("  D                 Delete the selected connection"),
		"",
		accentStyle.Render(i18n.T("EDITOR")),
		i18n.T("  Ctrl+E / F5       Execute (statement under cursor in scripts)"),
		i18n.T("  Ctrl+O            Open .sql file"),
		i18n.T("  F2                Toggle SQL highlighting"),
		i18n.T("  Form              Advanced button: SSH, TLS, timeouts, plugins, application name"),
		i18n.T("  :                 Starlark command palette"),
		"",
		accentStyle.Render(i18n.T("RESULTS")),
		i18n.T("  ↑/↓               Move within the page"),
		i18n.T("  PgUp / PgDown     Change page"),
		i18n.T("  [ / ]             Previous / next result tab"),
		i18n.T("  Ctrl+W            Close result tab"),
		i18n.T("  Ctrl+S            Export results to CSV or JSON"),
		"",
		accentStyle.Render(i18n.T("GLOBAL")),
		i18n.T("  ?                 This help"),
		i18n.T("  F1                Connection details"),
		i18n.T("  Ctrl+C            Cancel query; if none is running, quit"),
		i18n.T("  Ctrl+Q            Quit"),
		i18n.T("  Esc               Close help / clear errors"),
		"",
		mutedStyle.Render(i18n.T("Press any key to close.")),
	}
	return strings.Join(lines, "\n")
}

func (m *Model) infoContent() string {
	lines := []string{
		accentStyle.Render(i18n.T("CONNECTION DETAILS")),
		"",
	}

	if m.active == nil {
		lines = append(lines,
			mutedStyle.Render(i18n.T("No active connection.")),
			"",
			mutedStyle.Render(i18n.T("Select a connection in the left panel and press Enter.")),
			mutedStyle.Render(i18n.T("Press any key to close.")),
		)
		return strings.Join(lines, "\n")
	}

	info := m.serverInfo
	uptime := "—"
	if !m.connectedAt.IsZero() {
		uptime = time.Since(m.connectedAt).Round(time.Second).String()
	}
	if info == nil {
		lines = append(lines, mutedStyle.Render(i18n.T("Fetching server information…")))
	} else {
		version := info.Version
		if i := strings.Index(version, ","); i > 0 {
			version = version[:i]
		}
		lines = append(lines,
			infoRow(i18n.T("Name"), m.active.Name()),
			infoRow(i18n.T("Engine"), info.Engine),
			infoRow(i18n.T("Version"), version),
			infoRow(i18n.T("Database"), info.Database),
			infoRow(i18n.T("User"), info.User),
			infoRow(i18n.T("Host"), info.Host),
		)
		if info.Port > 0 {
			lines = append(lines, infoRow(i18n.T("Port"), fmt.Sprint(info.Port)))
		}
		if path := info.Details["path"]; path != "" {
			lines = append(lines, infoRow(i18n.T("File"), path))
		}
	}
	lines = append(lines,
		infoRow(i18n.T("Connected for"), uptime),
		infoRow("Querys", fmt.Sprint(m.queryCount)),
		"",
		mutedStyle.Render(i18n.T("Press any key to close.")),
	)
	return strings.Join(lines, "\n")
}

func infoRow(label, value string) string {
	return "  " + mutedStyle.Render(padRight(label, 16)) + value
}

func padRight(s string, width int) string {
	if len(s) >= width {
		return s
	}
	return s + strings.Repeat(" ", width-len(s))
}
