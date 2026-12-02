package ui

import (
	"github.com/DONMARCORS/dbm-tui/internal/query"

	"github.com/charmbracelet/bubbles/table"
	"github.com/charmbracelet/lipgloss"
)

import "github.com/DONMARCORS/dbm-tui/internal/i18n"

func newResults() table.Model {
	columns := []table.Column{{Title: i18n.T("(no results)"), Width: 30}}
	t := table.New(
		table.WithColumns(columns),
		table.WithRows([]table.Row{}),
		table.WithHeight(8),
	)
	styles := table.DefaultStyles()
	styles.Header = styles.Header.Bold(true).Foreground(lipgloss.Color("86"))
	styles.Selected = styles.Selected.Foreground(lipgloss.Color("205"))
	t.SetStyles(styles)
	return t
}

// setResults converts a query outcome into rows and columns for the table.
func (m *Model) setResults(out *query.Outcome) {
	if out == nil || out.Result == nil {
		return
	}

	columns := make([]table.Column, len(out.Result.Columns))
	for i, col := range out.Result.Columns {
		width := lipgloss.Width(col.Name)
		for _, row := range out.Result.Rows {
			if i < len(row) {
				if n := len(query.FormatValue(row[i])); n > width {
					width = n
				}
			}
		}
		if width < 8 {
			width = 8
		}
		if width > 40 {
			width = 40
		}
		columns[i] = table.Column{Title: col.Name, Width: width}
	}
	if len(columns) == 0 {
		columns = []table.Column{{Title: i18n.T("(no columns)"), Width: 30}}
	}

	rows := make([]table.Row, 0, len(out.Result.Rows))
	for _, resultRow := range out.Result.Rows {
		row := make(table.Row, len(columns))
		for i := range columns {
			if i < len(resultRow) {
				row[i] = query.FormatValue(resultRow[i])
			} else {
				row[i] = ""
			}
		}
		rows = append(rows, row)
	}

	m.results.SetColumns(columns)
	m.results.SetRows(rows)
	m.results.GotoTop()
}

func (m *Model) renderResults(w, h int) string {
	return fitLines(m.results.View(), w, h)
}
