package ui

import (
	"fmt"
	"strconv"
	"strings"
	"unicode/utf8"

	"github.com/DONMARCORS/dbm-tui/internal/highlight"
	"github.com/DONMARCORS/dbm-tui/internal/i18n"

	"github.com/charmbracelet/bubbles/textarea"
	"github.com/charmbracelet/lipgloss"
)

var gutterStyle = lipgloss.NewStyle().Foreground(lipgloss.Color("241"))

func newEditor() textarea.Model {
	ta := textarea.New()
	ta.Placeholder = i18n.T("-- Enter a SQL query and press Ctrl+E to execute it")
	ta.Prompt = "› "
	ta.ShowLineNumbers = true
	ta.SetHeight(8)
	ta.Focus()
	return ta
}

func (m *Model) renderEditor(w, h int) string {
	if m.editor.Value() == "" || !m.highlightPreview {
		return fitLines(m.editor.View(), w, h)
	}
	return m.renderHighlightedEditor(w, h)
}

// renderHighlightedEditor draws chroma-coloured SQL with an explicit cursor.
// The textarea still owns the buffer and keyboard handling; we only replace
// its visual representation.
func (m *Model) renderHighlightedEditor(w, h int) string {
	lines := strings.Split(highlight.SQL(m.editor.Value()), "\n")
	cursorLine := m.editor.Line()
	cursorCol := m.editor.LineInfo().CharOffset

	start := 0
	if len(lines) > h {
		start = cursorLine - h/2
		if start < 0 {
			start = 0
		}
		if start+h > len(lines) {
			start = len(lines) - h
		}
	}
	end := start + h
	if end > len(lines) {
		end = len(lines)
	}

	// Gutter width follows the number of lines so the alignment is stable.
	digits := len(strconv.Itoa(len(lines)))
	if digits < 2 {
		digits = 2
	}
	gutterWidth := digits + 3 // "NN │ "
	contentWidth := w - gutterWidth
	if contentWidth < 1 {
		contentWidth = 1
	}

	offset := 0
	if cursorCol >= contentWidth-2 {
		offset = cursorCol - contentWidth + 3
	}

	rendered := make([]string, 0, end-start)
	for i := start; i < end; i++ {
		prefix := gutterStyle.Render(fmt.Sprintf("%*d │ ", digits, i+1))
		line := lines[i]
		if offset > 0 {
			line = visibleWindow(line, offset, contentWidth)
		}
		if i == cursorLine {
			line = placeCursor(line, cursorCol-offset)
		}
		rendered = append(rendered, prefix+line)
	}
	return fitLines(strings.Join(rendered, "\n"), w, h)
}

// ansiEnd returns the index just after the escape sequence starting at i.
func ansiEnd(s string, i int) int {
	j := i + 1
	for j < len(s) {
		c := s[j]
		j++
		if (c >= 'A' && c <= 'Z') || (c >= 'a' && c <= 'z') {
			return j
		}
	}
	return j
}

// visibleWindow keeps columns [start, start+width) of an ANSI-styled line.
func visibleWindow(s string, start, width int) string {
	var out strings.Builder
	visible := 0
	for i := 0; i < len(s); {
		if s[i] == '\x1b' {
			end := ansiEnd(s, i)
			out.WriteString(s[i:end])
			i = end
			continue
		}
		r, size := utf8.DecodeRuneInString(s[i:])
		cellWidth := lipgloss.Width(string(r))
		if visible >= start && visible < start+width {
			out.WriteString(string(r))
		}
		visible += cellWidth
		if visible >= start+width {
			break
		}
		i += size
	}
	return out.String()
}

// placeCursor highlights the grapheme at visible column col with inverse video.
func placeCursor(s string, col int) string {
	var out strings.Builder
	visible := 0
	inserted := false
	lastSGR := ""

	for i := 0; i < len(s); {
		if s[i] == '\x1b' {
			end := ansiEnd(s, i)
			sequence := s[i:end]
			out.WriteString(sequence)
			if strings.HasSuffix(sequence, "m") {
				lastSGR = sequence
			}
			i = end
			continue
		}
		r, size := utf8.DecodeRuneInString(s[i:])
		cellWidth := lipgloss.Width(string(r))
		if !inserted && visible >= col {
			out.WriteString("\x1b[7m")
			out.WriteString(string(r))
			out.WriteString("\x1b[0m")
			if lastSGR != "" {
				out.WriteString(lastSGR)
			}
			inserted = true
		} else {
			out.WriteString(string(r))
		}
		visible += cellWidth
		i += size
	}
	if !inserted {
		out.WriteString("\x1b[7m \x1b[0m")
	}
	return out.String()
}
