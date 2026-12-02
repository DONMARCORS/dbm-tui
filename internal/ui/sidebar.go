package ui

import (
	"strconv"
	"strings"

	"github.com/DONMARCORS/dbm-tui/internal/adapter"
)

import "github.com/DONMARCORS/dbm-tui/internal/i18n"

type treeKind int

const (
	treeConnection treeKind = iota
	treeSchema
	treeTable
	treeColumn
)

type treeItem struct {
	label      string
	kind       treeKind
	connIdx    int
	schema     string
	table      string
	expandable bool
	expanded   bool
}

// browserState keeps the catalog data loaded so far. The visible tree is
// rebuilt from it after every metadata message.
type browserState struct {
	conns []adapter.Config

	expandedConns   map[int]bool
	expandedSchemas map[string]bool
	expandedTables  map[string]bool

	schemas map[int][]string
	tables  map[string][]string
	columns map[string][]adapter.ColumnInfo
}

func newBrowserState(conns []adapter.Config) *browserState {
	return &browserState{
		conns:           conns,
		expandedConns:   make(map[int]bool),
		expandedSchemas: make(map[string]bool),
		expandedTables:  make(map[string]bool),
		schemas:         make(map[int][]string),
		tables:          make(map[string][]string),
		columns:         make(map[string][]adapter.ColumnInfo),
	}
}

func schemaKey(idx int, schema string) string {
	return strconv.Itoa(idx) + "|" + schema
}

func tableKey(idx int, schema, table string) string {
	return strconv.Itoa(idx) + "|" + schema + "|" + table
}

func (s *browserState) rebuild() []treeItem {
	var out []treeItem
	for i, conn := range s.conns {
		name := conn.Name
		if name == "" {
			name = conn.Type
		}
		connOpen := s.expandedConns[i]
		out = append(out, treeItem{
			label:      name + " [" + connectionTypeLabel(conn) + "]",
			kind:       treeConnection,
			connIdx:    i,
			expandable: true,
			expanded:   connOpen,
		})
		if !connOpen {
			continue
		}

		for _, schema := range s.schemas[i] {
			sKey := schemaKey(i, schema)
			schemaOpen := s.expandedSchemas[sKey]
			out = append(out, treeItem{
				label:      indent(1) + arrow(schemaOpen) + " " + schema,
				kind:       treeSchema,
				connIdx:    i,
				schema:     schema,
				expandable: true,
				expanded:   schemaOpen,
			})
			if !schemaOpen {
				continue
			}

			for _, table := range s.tables[sKey] {
				tKey := tableKey(i, schema, table)
				tableOpen := s.expandedTables[tKey]
				out = append(out, treeItem{
					label:      indent(2) + arrow(tableOpen) + " " + table,
					kind:       treeTable,
					connIdx:    i,
					schema:     schema,
					table:      table,
					expandable: true,
					expanded:   tableOpen,
				})
				if !tableOpen {
					continue
				}
				for _, col := range s.columns[tKey] {
					marker := " "
					if col.PrimaryKey {
						marker = "◆"
					}
					out = append(out, treeItem{
						label:   indent(3) + marker + " " + col.Name + " " + mutedStyle.Render(col.Type),
						kind:    treeColumn,
						connIdx: i,
						schema:  schema,
						table:   table,
					})
				}
			}
		}
	}
	return out
}

func (m *Model) renderSidebar(w, h int) string {
	if len(m.tree) == 0 {
		msg := "There are no saved connections.\n\n" +
			"Edit ~/.config/dbm/connections.yml\n" +
			i18n.T("or set DBM_CONFIG to another path.")
		return fitLines(mutedStyle.Render(msg), w, h)
	}

	lines := make([]string, 0, len(m.tree))
	for i, item := range m.tree {
		label := item.label
		if item.kind == treeConnection {
			label = arrow(item.expanded) + " " + m.connectionStatus(item.connIdx) + " " + label
		}
		line := truncateVisible(label, w)
		if i == m.cursor && m.focus == panelSidebar {
			line = selectedStyle.Render(line)
		}
		lines = append(lines, line)
	}
	return fitLines(strings.Join(lines, "\n"), w, h)
}

func arrow(open bool) string {
	if open {
		return "▾"
	}
	return "▸"
}

func indent(depth int) string {
	return strings.Repeat("  ", depth)
}

// connectionTypeLabel returns the full engine name shown in the connection
// tree. Type names are identifiers, so they are not translated.
func connectionTypeLabel(cfg adapter.Config) string {
	switch cfg.Type {
	case "postgres":
		return "PostgreSQL"
	case "mysql":
		return "MySQL"
	case "mariadb":
		return "MariaDB"
	case "sqlite":
		return "SQLite"
	case "plugin":
		if cfg.Plugin != "" {
			return "Plugin: " + cfg.Plugin
		}
		return "Plugin"
	default:
		return cfg.Type
	}
}

func (m *Model) connectionStatus(idx int) string {
	if m.active != nil && m.activeIdx == idx {
		if m.errMsg != "" {
			return errorStyle.Render("✗")
		}
		return accentStyle.Render("●")
	}
	return mutedStyle.Render("○")
}
