package ui

import (
	"fmt"
	"regexp"
	"strings"
	"testing"

	"github.com/DONMARCORS/dbm-tui/internal/adapter"
	"github.com/DONMARCORS/dbm-tui/internal/config"
	"github.com/DONMARCORS/dbm-tui/internal/query"

	"github.com/charmbracelet/lipgloss"
)

func TestBrowserTreeExpansion(t *testing.T) {
	state := newBrowserState([]adapter.Config{{Name: "local", Type: "sqlite", Path: "test.db"}})
	if got := len(state.rebuild()); got != 1 {
		t.Fatalf("collapsed tree = %d items, want 1", got)
	}

	state.expandedConns[0] = true
	state.schemas[0] = []string{"main"}
	if got := len(state.rebuild()); got != 2 {
		t.Fatalf("expanded connection = %d items, want 2", got)
	}

	state.expandedSchemas[schemaKey(0, "main")] = true
	state.tables[schemaKey(0, "main")] = []string{"users"}
	state.expandedTables[tableKey(0, "main", "users")] = true
	state.columns[tableKey(0, "main", "users")] = []adapter.ColumnInfo{
		{Name: "id", Type: "INTEGER", PrimaryKey: true},
		{Name: "name", Type: "TEXT"},
	}

	tree := state.rebuild()
	if len(tree) != 5 {
		t.Fatalf("fully expanded tree = %d items, want 5", len(tree))
	}
	if tree[4].kind != treeColumn || tree[4].label == "" {
		t.Fatalf("last item = %+v, want a column", tree[4])
	}
}

func TestViewHeightStableWhenTyping(t *testing.T) {
	m := New(&config.File{}, "")
	m.width, m.height = 120, 40
	m.ready = true
	m.setSizes()

	measure := func(label string) (int, int, int) {
		t.Helper()
		view := m.View()
		lines := strings.Split(view, "\n")
		top, status := -1, -1
		for i, line := range lines {
			if top == -1 && strings.Contains(line, "╭") {
				top = i
			}
			if strings.Contains(line, "Tab cambia panel") {
				status = i
			}
		}
		if h := lipgloss.Height(view); h != m.height {
			t.Fatalf("%s: frame height = %d, want %d", label, h, m.height)
		}
		return top, status, lipgloss.Width(view)
	}

	initialTop, initialStatus, initialWidth := measure("empty editor")
	m.editor.SetValue("SELECT * FROM users;")
	typedTop, typedStatus, typedWidth := measure("typed editor")

	if initialTop != typedTop || initialStatus != typedStatus {
		t.Fatalf("layout moved: top %d->%d, status %d->%d", initialTop, typedTop, initialStatus, typedStatus)
	}
	if initialWidth != m.width || typedWidth != m.width {
		t.Fatalf("frame width = %d/%d, want %d", initialWidth, typedWidth, m.width)
	}
}

func TestStatusbarContext(t *testing.T) {
	m := New(&config.File{}, "")
	m.width, m.height = 120, 40
	m.ready = true
	m.setSizes()

	status := m.renderStatus(120)
	if !strings.Contains(status, "[CONSOLA]") {
		t.Fatalf("missing console badge: %q", status)
	}
	if !strings.Contains(status, "Ln 1, Col 1") {
		t.Fatalf("missing cursor position: %q", status)
	}

	m.mode = modeScript
	m.scriptPath = "/tmp/script.sql"
	m.scriptContent = "SELECT 1;"
	m.editor.SetValue("SELECT 2;")
	m.scriptDirty = m.editor.Value() != m.scriptContent

	status = m.renderStatus(120)
	if !strings.Contains(status, "[SCRIPT script.sql*]") {
		t.Fatalf("missing dirty script badge: %q", status)
	}
}

func TestOverlaysKeepGeometry(t *testing.T) {
	m := New(&config.File{}, "")
	m.width, m.height = 120, 40
	m.ready = true
	m.setSizes()

	for label, setup := range map[string]func(){
		"help":       func() { m.helpOpen = true },
		"connection": func() { m.infoOpen = true },
		"ninguno":    func() {},
	} {
		t.Run(label, func(t *testing.T) {
			m.helpOpen, m.infoOpen = false, false
			setup()
			view := m.View()
			if h := lipgloss.Height(view); h != m.height {
				t.Fatalf("height = %d, want %d", h, m.height)
			}
			if w := lipgloss.Width(view); w != m.width {
				t.Fatalf("width = %d, want %d", w, m.width)
			}
		})
	}
}

func TestPanelViewFixedGeometry(t *testing.T) {
	for name, content := range map[string]string{
		"short": "one line",
		"long":  strings.Repeat("a line that grows long\n", 40),
		"empty": "",
	} {
		t.Run(name, func(t *testing.T) {
			view := panelView("TITLE", content, 40, 12, false)
			if got := lipgloss.Width(view); got != 40 {
				t.Fatalf("width = %d, want 40: %q", got, view)
			}
			if got := lipgloss.Height(view); got != 12 {
				t.Fatalf("height = %d, want 12: %q", got, view)
			}
		})
	}
}

func TestFitLinesNormalizesLineCount(t *testing.T) {
	if got := lipgloss.Height(fitLines("a\nb", 10, 5)); got != 5 {
		t.Fatalf("short block = %d lines, want 5", got)
	}
	if got := lipgloss.Height(fitLines("a\nb\nc\nd\ne\nf", 10, 3)); got != 3 {
		t.Fatalf("long block = %d lines, want 3", got)
	}
	if got := fitLines("abc\n", 10, 2); got != "abc\n" {
		t.Fatalf("trailing newline not normalized: %q", got)
	}
}

func TestTruncateVisible(t *testing.T) {
	styled := "\x1b[38;5;86m" + "abcdefghij" + "\x1b[0m"
	got := truncateVisible(styled, 5)
	if lipgloss.Width(got) > 5 {
		t.Fatalf("visible width = %d, want <= 5: %q", lipgloss.Width(got), got)
	}
	if !strings.HasSuffix(got, "\x1b[0m") {
		t.Fatalf("missing reset sequence: %q", got)
	}
	if truncateVisible("abc", 5) != "abc" {
		t.Fatal("short strings must be returned unchanged")
	}
}

func TestHighlightedEditorCursorAndWindow(t *testing.T) {
	line := "\x1b[38;5;86mSELECT\x1b[0m name FROM users;"

	if got := placeCursor(line, 0); !strings.Contains(got, "\x1b[7mS") {
		t.Fatalf("cursor at start = %q", got)
	}
	if got := placeCursor(line, 7); !strings.Contains(got, "\x1b[7m") {
		t.Fatalf("cursor after word = %q", got)
	}
	if got := visibleWindow(line, 7, 10); strings.Contains(got, "SELECT") {
		t.Fatalf("window did not skip first column: %q", got)
	}

	m := New(&config.File{}, "")
	m.width, m.height = 120, 40
	m.ready = true
	m.setSizes()
	m.setFocus(panelEditor)
	m.editor.SetValue("SELECT id FROM users;" + strings.Repeat(" ", 60))
	m.editor.CursorEnd()

	view := m.renderEditor(m.mainW-2, m.editorH-3)
	if !strings.Contains(view, "\x1b[7m") {
		t.Fatalf("no visible cursor in editor view: %q", view)
	}
	if !strings.Contains(view, "\x1b[38;5;") {
		t.Fatalf("no syntax colours in editor view: %q", view)
	}
}

var ansiPattern = regexp.MustCompile(`\x1b\[[0-9;?]*[a-zA-Z]`)

func TestEditorGutterFollowsScroll(t *testing.T) {
	m := New(&config.File{}, "")
	m.width, m.height = 120, 40
	m.ready = true
	m.setSizes()
	m.setFocus(panelEditor)

	lines := make([]string, 60)
	for i := range lines {
		lines[i] = fmt.Sprintf("SELECT %d;", i+1)
	}
	m.editor.SetValue(strings.Join(lines, "\n"))
	for i := 0; i < 59; i++ {
		m.editor.CursorDown()
	}

	view := ansiPattern.ReplaceAllString(m.renderEditor(m.mainW-2, m.editorH-3), "")
	if !strings.Contains(view, "60 │") {
		t.Fatalf("gutter does not show line 60: %q", view)
	}
	numbers := ansiPattern.ReplaceAllString(view, "")
	matches := regexp.MustCompile(`(\d+) │`).FindAllStringSubmatch(numbers, -1)
	if len(matches) < 2 {
		t.Fatalf("gutter has fewer than two lines: %q", view)
	}
	if matches[0][1] == matches[len(matches)-1][1] {
		t.Fatalf("gutter numbers do not follow the scroll: %q", view)
	}
}

func TestConnectionTypeLabels(t *testing.T) {
	cases := map[string]string{
		"postgres": "PostgreSQL",
		"mysql":    "MySQL",
		"mariadb":  "MariaDB",
		"sqlite":   "SQLite",
	}
	for kind, want := range cases {
		if got := connectionTypeLabel(adapter.Config{Type: kind}); got != want {
			t.Fatalf("type %q = %q, want %q", kind, got, want)
		}
	}
	if got := connectionTypeLabel(adapter.Config{Type: "plugin", Plugin: "fake"}); got != "Plugin: fake" {
		t.Fatalf("plugin label = %q", got)
	}
}

func TestResultTabsAndPagination(t *testing.T) {
	m := New(&config.File{}, "")
	m.width, m.height = 120, 40
	m.ready = true
	m.setSizes()

	for tab := 0; tab < 3; tab++ {
		rows := make([][]any, 50)
		for i := range rows {
			rows[i] = []any{i}
		}
		m.addResultTab(&query.Outcome{Result: &adapter.Result{
			Columns: []adapter.Column{{Name: "n", Type: "INTEGER"}},
			Rows:    rows,
		}})
	}
	if len(m.tabs) != 3 || m.activeTab == nil {
		t.Fatalf("tabs = %d, active = %v", len(m.tabs), m.activeTab)
	}
	if pages := m.pageCount(m.activeTab); pages < 2 {
		t.Fatalf("pages = %d, want >= 2", pages)
	}

	firstPage := m.activeTab.page
	m.changePage(1)
	if m.activeTab.page != firstPage+1 {
		t.Fatalf("page after changePage = %d", m.activeTab.page)
	}
	if summary := m.tabSummary(); !strings.Contains(summary, "Page") {
		t.Fatalf("summary = %q", summary)
	}

	m.switchTab(-1)
	if m.activeTab == m.tabs[2] {
		t.Fatal("switchTab did not change the active tab")
	}
	m.closeActiveTab()
	if len(m.tabs) != 2 {
		t.Fatalf("tabs after close = %d, want 2", len(m.tabs))
	}
}

func TestResultTabsHandleColumnCountChanges(t *testing.T) {
	m := New(&config.File{}, "")
	m.width, m.height = 120, 40
	m.ready = true
	m.setSizes()

	makeOutcome := func(columns []adapter.Column, rows [][]any) *query.Outcome {
		return &query.Outcome{Result: &adapter.Result{Columns: columns, Rows: rows}}
	}

	threeColumns := []adapter.Column{
		{Name: "id", Type: "INTEGER"},
		{Name: "name", Type: "TEXT"},
		{Name: "email", Type: "TEXT"},
	}
	m.addResultTab(makeOutcome(threeColumns, [][]any{{int64(1), "Ana", "ana@example.com"}}))

	// Switching from 3 columns to 1 used to panic in setColumns().
	m.addResultTab(makeOutcome(
		[]adapter.Column{{Name: "id", Type: "INTEGER"}},
		[][]any{{int64(1)}},
	))
	if got := len(m.activeTab.columns); got != 1 {
		t.Fatalf("columns after narrowing = %d, want 1", got)
	}

	// And the reverse direction must be safe too.
	m.addResultTab(makeOutcome(threeColumns, [][]any{{int64(2), "Bob", "bob@example.com"}}))
	if got := len(m.activeTab.columns); got != 3 {
		t.Fatalf("columns after widening = %d, want 3", got)
	}

	// Closing tabs back to an empty table also clears the rows first.
	for len(m.tabs) > 0 {
		m.closeActiveTab()
	}
	if m.activeTab != nil {
		t.Fatalf("active tab after closing all = %v", m.activeTab)
	}
}

func TestResultLimitFromConfig(t *testing.T) {
	m := New(&config.File{Connections: []adapter.Config{{
		Name: "demo", Type: "sqlite",
		Advanced: adapter.AdvancedConfig{MaxRows: 25},
	}}}, "")
	m.activeIdx = 0
	if got := m.resultLimit(); got != 25 {
		t.Fatalf("resultLimit = %d, want 25", got)
	}
	m.activeIdx = 99
	if got := m.resultLimit(); got != MaxRows {
		t.Fatalf("fallback resultLimit = %d, want %d", got, MaxRows)
	}
}
