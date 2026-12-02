package ui

import (
	"strings"

	"github.com/charmbracelet/lipgloss"
)

var (
	accentStyle   = lipgloss.NewStyle().Foreground(lipgloss.Color("86")).Bold(true)
	titleStyle    = lipgloss.NewStyle().Foreground(lipgloss.Color("86")).Bold(true)
	mutedStyle    = lipgloss.NewStyle().Foreground(lipgloss.Color("241"))
	errorStyle    = lipgloss.NewStyle().Foreground(lipgloss.Color("203"))
	selectedStyle = lipgloss.NewStyle().Foreground(lipgloss.Color("230")).Background(lipgloss.Color("237"))
)

// panelView wraps content in a bordered box, optionally highlighted when focused.
func panelView(title, content string, w, h int, focused bool) string {
	if w < 8 {
		w = 8
	}
	if h < 4 {
		h = 4
	}
	borderColor := lipgloss.Color("238")
	if focused {
		borderColor = lipgloss.Color("86")
	}
	// lipgloss Width includes horizontal padding but excludes the border, so
	// Width(w-2) + 2 border columns = w total. Height(h-2) is only a minimum,
	// hence the exact canvas: a growing textarea must not grow the panel.
	inner := fitLines(lipgloss.JoinVertical(lipgloss.Left, titleStyle.Render(title), content), w-4, h-2)
	return lipgloss.NewStyle().
		Border(lipgloss.RoundedBorder()).
		BorderForeground(borderColor).
		Padding(0, 1).
		Width(w - 2).
		Height(h - 2).
		Render(inner)
}

// fitLines normalizes a rendered block to an exact geometry: at most maxWidth
// visible columns per line and exactly maxLines lines. Trailing newlines are
// dropped and short blocks are padded, so no panel can ever grow unexpectedly.
func fitLines(s string, maxWidth, maxLines int) string {
	if maxWidth < 1 {
		maxWidth = 1
	}
	if maxLines < 1 {
		return ""
	}
	lines := strings.Split(strings.TrimRight(s, "\n"), "\n")
	if len(lines) > maxLines {
		lines = lines[:maxLines]
	}
	for len(lines) < maxLines {
		lines = append(lines, "")
	}
	for i, line := range lines {
		if lipgloss.Width(line) > maxWidth {
			lines[i] = truncateVisible(line, maxWidth)
		}
	}
	return strings.Join(lines, "\n")
}

// truncateVisible cuts a string to maxWidth visible cells while preserving
// ANSI escape sequences. A reset is appended when the text was actually cut.
func truncateVisible(s string, maxWidth int) string {
	if lipgloss.Width(s) <= maxWidth {
		return s
	}

	var b strings.Builder
	visible := 0
	inEscape := false
	cut := false

	for _, r := range s {
		if inEscape {
			b.WriteRune(r)
			if (r >= 'a' && r <= 'z') || (r >= 'A' && r <= 'Z') {
				inEscape = false
			}
			continue
		}
		if r == '\x1b' {
			inEscape = true
			b.WriteRune(r)
			continue
		}
		w := lipgloss.Width(string(r))
		if visible+w > maxWidth {
			cut = true
			break
		}
		visible += w
		b.WriteRune(r)
	}
	if cut {
		b.WriteString("\x1b[0m")
	}
	return b.String()
}
