// Package ui contains the full-screen Bubble Tea interface.
package ui

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/DONMARCORS/dbm-tui/internal/adapter"
	"github.com/DONMARCORS/dbm-tui/internal/config"
	"github.com/DONMARCORS/dbm-tui/internal/export"
	"github.com/DONMARCORS/dbm-tui/internal/query"
	"github.com/DONMARCORS/dbm-tui/internal/script"

	"github.com/charmbracelet/bubbles/key"
	"github.com/charmbracelet/bubbles/table"
	"github.com/charmbracelet/bubbles/textarea"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

import "github.com/DONMARCORS/dbm-tui/internal/i18n"

// MaxRows is the hard cap applied to every result set.
const MaxRows = query.DefaultMaxRows

type panel int

const (
	panelSidebar panel = iota
	panelEditor
	panelResults
	panelCount
)

type editorMode int

const (
	modeConsole editorMode = iota
	modeScript
)

type keyMap struct {
	Quit       key.Binding
	Execute    key.Binding
	NextPanel  key.Binding
	PrevPanel  key.Binding
	Cancel     key.Binding
	Help       key.Binding
	Info       key.Binding
	OpenScript key.Binding
	Command    key.Binding
	Export     key.Binding
	CloseTab   key.Binding
	PrevTab    key.Binding
	NextTab    key.Binding
	Highlight  key.Binding
}

var keys = keyMap{
	Quit:       key.NewBinding(key.WithKeys("ctrl+c", "ctrl+q"), key.WithHelp("ctrl+c", "salir")),
	Execute:    key.NewBinding(key.WithKeys("ctrl+e", "f5"), key.WithHelp("ctrl+e", "execute")),
	NextPanel:  key.NewBinding(key.WithKeys("tab"), key.WithHelp("tab", "next panel")),
	PrevPanel:  key.NewBinding(key.WithKeys("shift+tab"), key.WithHelp("shift+tab", "previous panel")),
	Cancel:     key.NewBinding(key.WithKeys("esc"), key.WithHelp("esc", "cancel")),
	Help:       key.NewBinding(key.WithKeys("?"), key.WithHelp("?", "help")),
	Info:       key.NewBinding(key.WithKeys("f1"), key.WithHelp("f1", "detalle de connection")),
	OpenScript: key.NewBinding(key.WithKeys("ctrl+o"), key.WithHelp("ctrl+o", "abrir script")),
	Command:    key.NewBinding(key.WithKeys(":"), key.WithHelp(":", "Starlark commands")),
	Export:     key.NewBinding(key.WithKeys("ctrl+s"), key.WithHelp("ctrl+s", "export results")),
	CloseTab:   key.NewBinding(key.WithKeys("ctrl+w"), key.WithHelp("ctrl+w", "close result tab")),
	PrevTab:    key.NewBinding(key.WithKeys("ctrl+left", "["), key.WithHelp("[", "previous tab")),
	NextTab:    key.NewBinding(key.WithKeys("ctrl+right", "]"), key.WithHelp("]", "next tab")),
	Highlight:  key.NewBinding(key.WithKeys("f2"), key.WithHelp("f2", "toggle SQL highlighting")),
}

// Tea messages.
type connectDoneMsg struct{ err error }

type queryDoneMsg struct {
	outcome *query.Outcome
	err     error
}

type metadataMsg struct {
	kind    string
	connIdx int
	schema  string
	table   string
	names   []string
	columns []adapter.ColumnInfo
	err     error
}

type serverInfoMsg struct {
	info *adapter.ServerInfo
	err  error
}

type scriptLoadedMsg struct {
	path    string
	content string
	err     error
}

type testConnectionMsg struct {
	detail string
	err    error
}

// Model is the root Bubble Tea model.
type Model struct {
	configPath string
	state      *browserState
	tree       []treeItem
	cursor     int

	active    adapter.Adapter
	activeIdx int
	pending   adapter.Adapter

	editor  textarea.Model
	results table.Model

	tabs      []*resultTab
	activeTab *resultTab

	focus  panel
	width  int
	height int
	ready  bool
	busy   bool

	sidebarW int
	mainW    int
	editorH  int
	resultsH int

	queryCancel context.CancelFunc

	statusMsg    string
	errMsg       string
	lastRows     int
	lastDuration time.Duration
	truncated    bool
	queryCount   int

	mode          editorMode
	scriptPath    string
	scriptContent string
	scriptDirty   bool
	scriptPrompt  bool
	pathInput     string

	helpOpen    bool
	infoOpen    bool
	serverInfo  *adapter.ServerInfo
	connectedAt time.Time

	form          *connectionForm
	advanced      *advancedForm
	advancedCfg   adapter.Config
	editingIdx    int
	deleteConfirm bool
	deleteIdx     int

	scripts           *script.Engine
	commandPrompt     bool
	commandInput      string
	lastCommandOutput string

	exportPrompt     bool
	exportInput      string
	highlightPreview bool
}

// New builds the root model from a loaded configuration. An optional script
// path starts dbm in script mode with that file loaded in the editor.
func New(file *config.File, configPath string, scriptFile ...string) *Model {
	state := newBrowserState(file.Connections)
	m := &Model{
		configPath:       configPath,
		state:            state,
		editor:           newEditor(),
		results:          newResults(),
		highlightPreview: true,
		focus:            panelSidebar,
		width:            120,
		height:           32,
	}
	if len(scriptFile) > 0 && scriptFile[0] != "" {
		m.openScript(scriptFile[0])
	}
	m.tree = state.rebuild()
	m.setSizes()
	m.setFocus(panelSidebar)
	return m
}

func (m *Model) openScript(path string) {
	data, err := os.ReadFile(path)
	if err != nil {
		m.errMsg = "Could not abrir " + path + ": " + err.Error()
		return
	}
	m.mode = modeScript
	m.scriptPath = path
	m.scriptContent = string(data)
	m.scriptDirty = false
	m.editor.SetValue(m.scriptContent)
	m.resetEditorCursor()
	m.statusMsg = i18n.T("Script loaded: ") + path
}

func (m *Model) resetEditorCursor() {
	for m.editor.Line() > 0 {
		m.editor.CursorUp()
	}
	m.editor.SetCursor(0)
}

// LoadScripts loads Starlark scripts from dir. Errors are shown in the status
// bar so a broken script does not prevent dbm from starting.
func (m *Model) LoadScripts(dir string) []error {
	m.scripts = script.New(m.runScriptQuery)
	errs := m.scripts.LoadDir(dir)
	for _, err := range errs {
		m.errMsg = i18n.T("Script error: ") + err.Error()
	}
	return errs
}

func (m *Model) runScriptQuery(sql string, maxRows int) ([]map[string]any, error) {
	if m.active == nil {
		return nil, fmt.Errorf("there are no connection activa")
	}
	result, err := m.active.Query(context.Background(), sql, maxRows)
	if err != nil {
		return nil, err
	}
	rows := make([]map[string]any, 0, len(result.Rows))
	for _, row := range result.Rows {
		item := make(map[string]any, len(result.Columns))
		for i, column := range result.Columns {
			if i < len(row) {
				item[column.Name] = row[i]
			}
		}
		rows = append(rows, item)
	}
	return rows, nil
}

func (m *Model) handleExportKey(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch msg.String() {
	case "esc":
		m.exportPrompt = false
		m.errMsg = ""
	case "enter":
		path := strings.TrimSpace(m.exportInput)
		m.exportPrompt = false
		if path == "" {
			path = "results.csv"
		}
		if m.activeTab == nil || m.activeTab.outcome == nil {
			return m, nil
		}
		if filepath.Ext(path) == "" {
			path += ".csv"
		}
		var data []byte
		var err error
		if strings.EqualFold(filepath.Ext(path), ".json") {
			data, err = export.JSON(m.activeTab.outcome.Result)
		} else {
			data, err = export.CSV(m.activeTab.outcome.Result)
		}
		if err != nil {
			m.errMsg = err.Error()
			return m, nil
		}
		if err := os.WriteFile(path, data, 0o644); err != nil {
			m.errMsg = err.Error()
			return m, nil
		}
		m.errMsg = ""
		m.lastCommandOutput = ""
		m.statusMsg = fmt.Sprintf(i18n.T("Exported %d rows to %s"), len(m.activeTab.allRows), path)
	default:
		switch msg.Type {
		case tea.KeyRunes:
			m.exportInput += string(msg.Runes)
		case tea.KeyBackspace:
			if len(m.exportInput) > 0 {
				m.exportInput = m.exportInput[:len(m.exportInput)-1]
			}
		}
	}
	return m, nil
}

func (m *Model) handleCommandKey(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch msg.String() {
	case "esc":
		m.commandPrompt = false
	case "enter":
		name := strings.TrimSpace(m.commandInput)
		m.commandPrompt = false
		if name == "" {
			return m, nil
		}
		matches := m.scripts.Matches(name)
		if len(matches) == 0 {
			m.errMsg = i18n.T("Unknown command: ") + name
			return m, nil
		}
		output, err := m.scripts.Run(matches[0])
		if err != nil {
			m.errMsg = err.Error()
			return m, nil
		}
		m.lastCommandOutput = output
		m.errMsg = ""
		m.statusMsg = ""
	default:
		switch msg.Type {
		case tea.KeyRunes:
			m.commandInput += string(msg.Runes)
		case tea.KeyBackspace:
			if len(m.commandInput) > 0 {
				m.commandInput = m.commandInput[:len(m.commandInput)-1]
			}
		case tea.KeyTab:
			if matches := m.scripts.Matches(m.commandInput); len(matches) == 1 {
				m.commandInput = matches[0]
			}
		}
	}
	return m, nil
}

func (m *Model) Init() tea.Cmd {
	return nil
}

func (m *Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.width, m.height = msg.Width, msg.Height
		m.ready = true
		m.setSizes()
		m.showActiveTab()
		return m, nil

	case tea.KeyMsg:
		if m.advanced != nil {
			cmd, action := m.advanced.Update(msg)
			switch action {
			case advancedApply:
				m.form.applyConfig(m.advancedCfg)
				m.advanced = nil
			case advancedCancel:
				m.advanced = nil
			}
			return m, cmd
		}
		if m.form != nil {
			cmd, action := m.form.Update(msg)
			switch action {
			case formCancel:
				m.form = nil
			case formSave:
				return m, m.saveConnection()
			case formTest:
				cfg, err := m.form.config()
				if err != nil {
					m.form.setError(err)
					return m, nil
				}
				return m, testConnectionCmd(cfg)
			case formAdvanced:
				cfg, err := m.form.config()
				if err != nil {
					m.form.setError(err)
					return m, nil
				}
				m.advancedCfg = cfg
				m.advanced = newAdvancedForm(&m.advancedCfg)
			}
			return m, cmd
		}
		if m.deleteConfirm {
			switch msg.String() {
			case "y", "s", "enter":
				m.deleteConfirm = false
				return m, m.deleteConnection()
			case "n", "esc":
				m.deleteConfirm = false
				m.errMsg = ""
			}
			return m, nil
		}
		if m.helpOpen || m.infoOpen {
			m.helpOpen, m.infoOpen = false, false
			return m, nil
		}
		if m.scriptPrompt {
			return m.handlePromptKey(msg)
		}
		if m.commandPrompt {
			return m.handleCommandKey(msg)
		}
		if m.exportPrompt {
			return m.handleExportKey(msg)
		}
		switch {
		case key.Matches(msg, keys.Export):
			if m.activeTab == nil || len(m.activeTab.allRows) == 0 {
				m.errMsg = i18n.T("No results to export")
				return m, nil
			}
			m.exportPrompt = true
			m.exportInput = ""
			return m, nil
		case key.Matches(msg, keys.Highlight):
			m.highlightPreview = !m.highlightPreview
			return m, nil
		case key.Matches(msg, keys.CloseTab):
			m.closeActiveTab()
			return m, nil
		case key.Matches(msg, keys.PrevTab):
			m.switchTab(-1)
			return m, nil
		case key.Matches(msg, keys.NextTab):
			m.switchTab(1)
			return m, nil
		case key.Matches(msg, keys.Command):
			if m.scripts == nil || len(m.scripts.CommandNames()) == 0 {
				m.errMsg = "There are no comandos Starlark registrados"
				return m, nil
			}
			m.commandPrompt = true
			m.commandInput = ""
			return m, nil
		case key.Matches(msg, keys.Help):
			m.helpOpen = true
			return m, nil
		case key.Matches(msg, keys.Info):
			m.infoOpen = true
			return m, m.loadServerInfo()
		case key.Matches(msg, keys.OpenScript):
			m.scriptPrompt = true
			m.pathInput = m.scriptPath
			return m, nil
		case key.Matches(msg, keys.Quit):
			if m.busy && msg.String() == "ctrl+c" {
				m.cancelQuery()
				return m, nil
			}
			m.closeActive()
			return m, tea.Quit
		case key.Matches(msg, keys.Execute):
			return m, m.startQuery()
		case key.Matches(msg, keys.Cancel):
			if m.busy {
				m.cancelQuery()
			} else {
				m.errMsg = ""
			}
			return m, nil
		case key.Matches(msg, keys.NextPanel):
			m.setFocus((m.focus + 1) % panelCount)
			return m, nil
		case key.Matches(msg, keys.PrevPanel):
			m.setFocus((m.focus + panelCount - 1) % panelCount)
			return m, nil
		}
		return m.handlePanelKey(msg)

	case connectDoneMsg:
		if msg.err != nil {
			m.errMsg = msg.err.Error()
			if m.pending != nil {
				m.pending.Close()
				m.pending = nil
			}
			return m, nil
		}
		if m.active != nil {
			m.active.Close()
		}
		m.active = m.pending
		m.pending = nil
		m.errMsg = ""
		m.lastCommandOutput = ""
		m.statusMsg = i18n.T("Connected to ") + m.active.Name()
		m.connectedAt = time.Now()
		m.serverInfo = nil
		idx := m.activeIdx
		delete(m.state.schemas, idx)
		for key := range m.state.tables {
			delete(m.state.tables, key)
		}
		for key := range m.state.columns {
			delete(m.state.columns, key)
		}
		return m, tea.Batch(m.loadMetadataCmd("schemas", idx, "", ""), m.loadServerInfo())

	case queryDoneMsg:
		m.busy = false
		m.queryCancel = nil
		if msg.err != nil {
			m.errMsg = msg.err.Error()
			return m, nil
		}
		m.errMsg = ""
		m.lastCommandOutput = ""
		m.statusMsg = ""
		if msg.outcome != nil && msg.outcome.Result != nil {
			m.queryCount++
			m.addResultTab(msg.outcome)
			m.lastRows = len(msg.outcome.Result.Rows)
			m.lastDuration = msg.outcome.Duration
			m.truncated = msg.outcome.Truncated
		}
		return m, nil

	case metadataMsg:
		m.applyMetadata(msg)
		return m, nil

	case serverInfoMsg:
		if msg.err != nil {
			m.errMsg = i18n.T("Could not read server information: ") + msg.err.Error()
			return m, nil
		}
		m.serverInfo = msg.info
		return m, nil

	case testConnectionMsg:
		if m.form != nil {
			if msg.err != nil {
				m.form.setError(msg.err)
			} else {
				m.form.setFeedback(i18n.T("✔ Connection successful: ") + msg.detail)
			}
		}
		return m, nil

	case scriptLoadedMsg:
		if msg.err != nil {
			m.errMsg = "Could not abrir " + msg.path + ": " + msg.err.Error()
			return m, nil
		}
		m.mode = modeScript
		m.scriptPath = msg.path
		m.scriptContent = msg.content
		m.scriptDirty = false
		m.editor.SetValue(msg.content)
		m.resetEditorCursor()
		m.setFocus(panelEditor)
		m.statusMsg = i18n.T("Script loaded: ") + msg.path
		return m, nil
	}

	return m, nil
}

func (m *Model) View() string {
	if !m.ready {
		return "Inicializando…"
	}

	editorTitle := i18n.T("EDITOR SQL")
	if m.mode == modeScript {
		name := m.scriptPath
		if i := strings.LastIndexAny(name, "/\\"); i >= 0 {
			name = name[i+1:]
		}
		editorTitle += " — " + name
	}

	sidebarHeight := m.editorH + m.resultsH
	sidebar := panelView(i18n.T("CONNECTIONS"), m.renderSidebar(m.sidebarW-2, sidebarHeight-3), m.sidebarW, sidebarHeight, m.focus == panelSidebar)
	editor := panelView(editorTitle, m.renderEditor(m.mainW-2, m.editorH-3), m.mainW, m.editorH, m.focus == panelEditor)
	results := panelView(i18n.T("RESULTS"), m.renderResults(m.mainW-2, m.resultsH-3), m.mainW, m.resultsH, m.focus == panelResults)

	body := lipgloss.JoinHorizontal(lipgloss.Top, sidebar, lipgloss.JoinVertical(lipgloss.Left, editor, results))
	frame := lipgloss.JoinVertical(lipgloss.Left, body, m.renderStatus(m.width))
	// Last line of defence: the frame must never exceed the terminal, or the
	// terminal scrolls and crops the top borders.
	frame = fitLines(frame, m.width, m.height)
	if m.advanced != nil {
		return m.advanced.View(m.width, m.height)
	}
	if m.form != nil {
		return m.form.View(m.width, m.height)
	}
	if m.deleteConfirm {
		return m.renderDeleteConfirmation(m.width, m.height)
	}
	if overlay := m.renderOverlay(m.width, m.height); overlay != "" {
		return overlay
	}
	return frame
}

func (m *Model) setSizes() {
	sidebarW := m.width / 4
	if sidebarW < 22 {
		sidebarW = 22
	}
	if sidebarW > 42 {
		sidebarW = 42
	}
	if m.width < 60 {
		sidebarW = 20
	}

	available := m.height - 2
	if available < 8 {
		available = 8
	}
	editorH := available / 3
	if editorH < 5 {
		editorH = 5
	}
	resultsH := available - editorH
	if resultsH < 4 {
		resultsH = 4
	}

	m.sidebarW = sidebarW
	m.mainW = m.width - sidebarW
	m.editorH = editorH
	m.resultsH = resultsH

	// mainW-4 is the panel's real inner width (border + padding on both sides).
	m.editor.SetWidth(m.mainW - 4)
	m.editor.SetHeight(m.editorH - 3)
	m.results.SetHeight(m.resultsH - 3)
	m.results.SetWidth(m.mainW - 4)
}

func (m *Model) setFocus(next panel) {
	m.focus = next
	if next == panelEditor {
		m.editor.Focus()
	} else {
		m.editor.Blur()
	}
}

func (m *Model) handlePanelKey(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch m.focus {
	case panelSidebar:
		switch msg.String() {
		case "up", "k":
			if m.cursor > 0 {
				m.cursor--
			}
		case "down", "j":
			if m.cursor < len(m.tree)-1 {
				m.cursor++
			}
		case "enter":
			return m, m.activateTreeItem()
		case "r":
			return m, m.refreshMetadata()
		case "a":
			m.form = newConnectionForm(adapter.Config{}, false)
		case "e":
			if item, ok := m.selectedConnectionItem(); ok {
				m.editingIdx = item.connIdx
				m.form = newConnectionForm(m.state.conns[item.connIdx], true)
			} else {
				m.errMsg = i18n.T("Select a connection to edit")
			}
		case "d":
			if item, ok := m.selectedConnectionItem(); ok {
				m.deleteIdx = item.connIdx
				m.deleteConfirm = true
			} else {
				m.errMsg = i18n.T("Select a connection to delete")
			}
		}
		return m, nil

	case panelEditor:
		var cmd tea.Cmd
		m.editor, cmd = m.editor.Update(msg)
		if m.mode == modeScript {
			m.scriptDirty = m.editor.Value() != m.scriptContent
		}
		return m, cmd

	case panelResults:
		switch msg.String() {
		case "pgup", "pgdown":
			delta := 1
			if msg.String() == "pgup" {
				delta = -1
			}
			m.changePage(delta)
			return m, nil
		}
		var cmd tea.Cmd
		m.results, cmd = m.results.Update(msg)
		return m, cmd
	}
	return m, nil
}

func (m *Model) activateTreeItem() tea.Cmd {
	if m.cursor < 0 || m.cursor >= len(m.tree) {
		return nil
	}
	item := m.tree[m.cursor]

	switch item.kind {
	case treeConnection:
		if m.busy {
			m.errMsg = i18n.T("Wait for the current query to finish")
			return nil
		}
		cfg := m.state.conns[item.connIdx]
		adapterInstance, err := adapter.New(config.Expand(cfg))
		if err != nil {
			m.errMsg = err.Error()
			return nil
		}
		if m.active != nil && m.active != adapterInstance {
			m.active.Close()
		}
		m.active = nil
		m.pending = adapterInstance
		m.activeIdx = item.connIdx
		m.statusMsg = i18n.T("Connecting to ") + cfg.Name + "…"
		return connectCmd(adapterInstance)

	case treeSchema:
		key := schemaKey(item.connIdx, item.schema)
		if m.state.expandedSchemas[key] {
			delete(m.state.expandedSchemas, key)
			m.tree = m.state.rebuild()
			return nil
		}
		if !m.isActive(item.connIdx) {
			m.errMsg = i18n.T("Connect to this connection first (Enter on its name)")
			return nil
		}
		return m.loadMetadataCmd("tables", item.connIdx, item.schema, "")

	case treeTable:
		key := tableKey(item.connIdx, item.schema, item.table)
		if m.state.expandedTables[key] {
			delete(m.state.expandedTables, key)
			m.tree = m.state.rebuild()
			return nil
		}
		if !m.isActive(item.connIdx) {
			m.errMsg = i18n.T("Connect to this connection first (Enter on its name)")
			return nil
		}
		return m.loadMetadataCmd("columns", item.connIdx, item.schema, item.table)

	case treeColumn:
		m.statusMsg = "Column " + item.table + "." + strings.Fields(item.label)[0]
	}
	return nil
}

func (m *Model) resultLimit() int {
	if m.activeIdx >= 0 && m.activeIdx < len(m.state.conns) {
		if limit := m.state.conns[m.activeIdx].Advanced.MaxRows; limit > 0 {
			return limit
		}
	}
	return MaxRows
}

func (m *Model) isActive(idx int) bool {
	return m.active != nil && m.activeIdx == idx
}

func (m *Model) selectedConnectionItem() (treeItem, bool) {
	if m.cursor < 0 || m.cursor >= len(m.tree) {
		return treeItem{}, false
	}
	item := m.tree[m.cursor]
	if item.kind != treeConnection {
		return treeItem{}, false
	}
	return item, true
}

func (m *Model) refreshMetadata() tea.Cmd {
	if m.active == nil {
		m.errMsg = "There are no connection activa"
		return nil
	}
	for key := range m.state.schemas {
		delete(m.state.schemas, key)
	}
	for key := range m.state.expandedConns {
		delete(m.state.expandedConns, key)
	}
	for key := range m.state.tables {
		delete(m.state.tables, key)
	}
	for key := range m.state.expandedSchemas {
		delete(m.state.expandedSchemas, key)
	}
	for key := range m.state.columns {
		delete(m.state.columns, key)
	}
	for key := range m.state.expandedTables {
		delete(m.state.expandedTables, key)
	}
	m.state.expandedConns[m.activeIdx] = true
	m.tree = m.state.rebuild()
	if m.cursor >= len(m.tree) {
		m.cursor = 0
	}
	return m.loadMetadataCmd("schemas", m.activeIdx, "", "")
}

func (m *Model) applyMetadata(msg metadataMsg) {
	if msg.err != nil {
		m.errMsg = msg.err.Error()
		return
	}
	m.errMsg = ""
	switch msg.kind {
	case "schemas":
		m.state.schemas[msg.connIdx] = msg.names
		m.state.expandedConns[msg.connIdx] = true
	case "tables":
		key := schemaKey(msg.connIdx, msg.schema)
		m.state.tables[key] = msg.names
		m.state.expandedSchemas[key] = true
	case "columns":
		key := tableKey(msg.connIdx, msg.schema, msg.table)
		m.state.columns[key] = msg.columns
		m.state.expandedTables[key] = true
	}
	m.tree = m.state.rebuild()
	if m.cursor >= len(m.tree) {
		m.cursor = len(m.tree) - 1
	}
	if m.cursor < 0 {
		m.cursor = 0
	}
}

func (m *Model) startQuery() tea.Cmd {
	if m.busy {
		return nil
	}
	if m.active == nil {
		m.errMsg = i18n.T("No connection: select a connection in the left panel and press Enter")
		return nil
	}
	value := m.editor.Value()
	sql := strings.TrimSpace(value)
	if m.mode == modeScript {
		line, col := m.editorPosition()
		sql = statementAtCursor(value, line-1, col-1)
	}
	if sql == "" {
		m.errMsg = i18n.T("Enter a SQL query before executing")
		return nil
	}

	m.busy = true
	m.errMsg = ""
	ctx, cancel := context.WithCancel(context.Background())
	m.queryCancel = cancel
	a := m.active

	return func() tea.Msg {
		outcome, err := query.Execute(ctx, a, sql, m.resultLimit())
		return queryDoneMsg{outcome: outcome, err: err}
	}
}

func (m *Model) cancelQuery() {
	if m.queryCancel != nil {
		m.queryCancel()
		m.queryCancel = nil
	}
	m.busy = false
	m.errMsg = "Query cancelada"
}

func (m *Model) closeActive() {
	if m.active != nil {
		m.active.Close()
		m.active = nil
	}
	if m.pending != nil {
		m.pending.Close()
		m.pending = nil
	}
}

func (m *Model) handlePromptKey(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch msg.String() {
	case "esc":
		m.scriptPrompt = false
		m.errMsg = ""
	case "enter":
		path := strings.TrimSpace(m.pathInput)
		m.scriptPrompt = false
		if path == "" {
			return m, nil
		}
		return m, loadScriptCmd(path)
	case "backspace":
		if len(m.pathInput) > 0 {
			m.pathInput = m.pathInput[:len(m.pathInput)-1]
		}
	default:
		if msg.Type == tea.KeyRunes {
			m.pathInput += string(msg.Runes)
		}
	}
	return m, nil
}

func (m *Model) loadServerInfo() tea.Cmd {
	a := m.active
	if a == nil {
		return nil
	}
	return func() tea.Msg {
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		info, err := a.Info(ctx)
		return serverInfoMsg{info: info, err: err}
	}
}

func loadScriptCmd(path string) tea.Cmd {
	return func() tea.Msg {
		data, err := os.ReadFile(path)
		return scriptLoadedMsg{path: path, content: string(data), err: err}
	}
}

func (m *Model) saveConnection() tea.Cmd {
	cfg, err := m.form.config()
	if err != nil {
		m.form.setError(err)
		return nil
	}

	idx := m.editingIdx
	if m.form.editing {
		if idx < 0 || idx >= len(m.state.conns) {
			m.form.setError(fmt.Errorf("%s", i18n.T("the connection no longer exists")))
			return nil
		}
		m.state.conns[idx] = cfg
	} else {
		m.state.conns = append(m.state.conns, cfg)
		idx = len(m.state.conns) - 1
	}

	if err := config.Save(&config.File{Connections: m.state.conns}); err != nil {
		m.form.setError(err)
		return nil
	}

	m.form = nil
	m.tree = m.state.rebuild()
	for i, item := range m.tree {
		if item.kind == treeConnection && item.connIdx == idx {
			m.cursor = i
			break
		}
	}

	adapterInstance, err := adapter.New(config.Expand(cfg))
	if err != nil {
		m.errMsg = i18n.T("Connection saved, but the adapter could not be created: ") + err.Error()
		return nil
	}
	if m.active != nil {
		m.active.Close()
	}
	m.active = nil
	m.pending = adapterInstance
	m.activeIdx = idx
	m.statusMsg = i18n.T("Connecting to ") + cfg.Name + "…"
	return connectCmd(adapterInstance)
}

func (m *Model) deleteConnection() tea.Cmd {
	idx := m.deleteIdx
	if idx < 0 || idx >= len(m.state.conns) {
		return nil
	}
	name := m.state.conns[idx].Name
	m.state.conns = append(m.state.conns[:idx], m.state.conns[idx+1:]...)

	if err := config.Save(&config.File{Connections: m.state.conns}); err != nil {
		m.errMsg = i18n.T("Could not delete the connection: ") + err.Error()
		return nil
	}

	wasActive := m.activeIdx == idx
	if m.activeIdx > idx {
		m.activeIdx--
	}
	if wasActive {
		if m.active != nil {
			m.active.Close()
		}
		m.active = nil
		m.serverInfo = nil
	}
	m.tree = m.state.rebuild()
	m.cursor = 0
	m.statusMsg = i18n.T("Connection deleted: ") + name
	return nil
}

func testConnectionCmd(cfg adapter.Config) tea.Cmd {
	return func() tea.Msg {
		ctx, cancel := context.WithTimeout(context.Background(), 8*time.Second)
		defer cancel()
		adapterInstance, err := adapter.New(config.Expand(cfg))
		if err != nil {
			return testConnectionMsg{err: err}
		}
		defer adapterInstance.Close()
		if err := adapterInstance.Connect(ctx); err != nil {
			return testConnectionMsg{err: err}
		}
		detail := cfg.Type
		if info, err := adapterInstance.Info(ctx); err == nil && info.Engine != "" {
			detail = info.Engine
			if i := strings.Index(info.Version, ","); i > 0 {
				detail += " " + info.Version[:i]
			}
		}
		return testConnectionMsg{detail: detail}
	}
}

func connectCmd(a adapter.Adapter) tea.Cmd {
	return func() tea.Msg {
		ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
		defer cancel()
		if err := a.Connect(ctx); err != nil {
			return connectDoneMsg{err: err}
		}
		return connectDoneMsg{}
	}
}

func (m *Model) loadMetadataCmd(kind string, idx int, schema, table string) tea.Cmd {
	a := m.active
	return func() tea.Msg {
		ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
		defer cancel()

		switch kind {
		case "schemas":
			names, err := a.ListSchemas(ctx)
			return metadataMsg{kind: kind, connIdx: idx, names: names, err: err}
		case "tables":
			names, err := a.ListTables(ctx, schema)
			return metadataMsg{kind: kind, connIdx: idx, schema: schema, names: names, err: err}
		case "columns":
			columns, err := a.ListColumns(ctx, schema, table)
			return metadataMsg{kind: kind, connIdx: idx, schema: schema, table: table, columns: columns, err: err}
		default:
			return metadataMsg{err: fmt.Errorf("unknown metadata kind %q", kind)}
		}
	}
}
