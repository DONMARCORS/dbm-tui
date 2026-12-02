package ui

import (
	"fmt"

	"github.com/DONMARCORS/dbm-tui/internal/i18n"
	"github.com/DONMARCORS/dbm-tui/internal/query"

	"github.com/charmbracelet/bubbles/table"
	"github.com/charmbracelet/lipgloss"
)

// resultTab holds a complete result set. Only one page is loaded into the
// table at a time, so the UI stays responsive with large results.
type resultTab struct {
	title   string
	outcome *query.Outcome
	columns []table.Column
	allRows []table.Row
	page    int
}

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

func (m *Model) addResultTab(out *query.Outcome) {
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

	tab := &resultTab{
		title:   i18n.T("Query %d", len(m.tabs)+1),
		outcome: out,
		columns: columns,
		allRows: rows,
	}
	m.tabs = append(m.tabs, tab)
	m.activeTab = tab
	m.showActiveTab()
}

func (m *Model) pageSize() int {
	size := m.resultsH - 4
	if size < 1 {
		size = 1
	}
	return size
}

func (m *Model) pageCount(tab *resultTab) int {
	if tab == nil || len(tab.allRows) == 0 {
		return 1
	}
	size := m.pageSize()
	return (len(tab.allRows) + size - 1) / size
}

// showActiveTab loads the current page of the active tab into the table.
func (m *Model) showActiveTab() {
	if m.activeTab == nil {
		// Clear rows before changing columns: bubbles/table.renderRow iterates
		// row values and indexes the column slice, so stale rows with more
		// values than the new columns would panic.
		m.results.SetRows(nil)
		m.results.SetColumns([]table.Column{{Title: i18n.T("(no results)"), Width: 30}})
		m.results.GotoTop()
		return
	}

	tab := m.activeTab
	if tab.page >= m.pageCount(tab) {
		tab.page = 0
	}
	start := tab.page * m.pageSize()
	end := start + m.pageSize()
	if end > len(tab.allRows) {
		end = len(tab.allRows)
	}
	m.results.SetRows(nil)
	m.results.SetColumns(tab.columns)
	m.results.SetRows(tab.allRows[start:end])
	m.results.GotoTop()
}

func (m *Model) closeActiveTab() {
	if m.activeTab == nil {
		return
	}
	for i, tab := range m.tabs {
		if tab == m.activeTab {
			m.tabs = append(m.tabs[:i], m.tabs[i+1:]...)
			break
		}
	}
	if len(m.tabs) == 0 {
		m.activeTab = nil
	} else {
		index := 0
		for i, tab := range m.tabs {
			if tab == m.activeTab {
				index = i
			}
		}
		m.activeTab = m.tabs[index]
	}
	m.showActiveTab()
}

func (m *Model) switchTab(delta int) {
	if len(m.tabs) == 0 {
		return
	}
	index := 0
	for i, tab := range m.tabs {
		if tab == m.activeTab {
			index = i
			break
		}
	}
	index = (index + delta + len(m.tabs)) % len(m.tabs)
	m.activeTab = m.tabs[index]
	m.showActiveTab()
}

func (m *Model) changePage(delta int) {
	if m.activeTab == nil {
		return
	}
	pages := m.pageCount(m.activeTab)
	page := m.activeTab.page + delta
	if page < 0 {
		page = 0
	}
	if page >= pages {
		page = pages - 1
	}
	m.activeTab.page = page
	m.showActiveTab()
}

func (m *Model) tabSummary() string {
	if m.activeTab == nil {
		return ""
	}
	tab := m.activeTab
	start := tab.page*m.pageSize() + 1
	end := (tab.page + 1) * m.pageSize()
	if end > len(tab.allRows) {
		end = len(tab.allRows)
	}
	return fmt.Sprintf("%s · %d/%d · %s %d/%d · %d-%d/%d",
		tab.title, m.tabIndex()+1, len(m.tabs),
		i18n.T("Page"), tab.page+1, m.pageCount(tab),
		start, end, len(tab.allRows))
}

func (m *Model) tabIndex() int {
	for i, tab := range m.tabs {
		if tab == m.activeTab {
			return i
		}
	}
	return 0
}

func (m *Model) renderResults(w, h int) string {
	return fitLines(m.results.View(), w, h)
}
