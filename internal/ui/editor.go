package ui

import (
	"github.com/DONMARCORS/dbm-tui/internal/highlight"

	"github.com/charmbracelet/bubbles/textarea"
)

import "github.com/DONMARCORS/dbm-tui/internal/i18n"

func newEditor() textarea.Model {
	ta := textarea.New()
	ta.Placeholder = i18n.T("-- Enter a SQL query and press Ctrl+E to execute it")
	ta.Prompt = "› "
	ta.SetHeight(8)
	ta.Focus()
	return ta
}

func (m *Model) renderEditor(w, h int) string {
	if m.editor.Value() != "" && (m.focus != panelEditor || m.highlightPreview) {
		return fitLines(highlight.SQL(m.editor.Value()), w, h)
	}
	return fitLines(m.editor.View(), w, h)
}
