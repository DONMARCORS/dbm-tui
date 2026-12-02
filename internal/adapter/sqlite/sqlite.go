// Package sqlite implements the adapter for SQLite using the pure-Go
// modernc.org/sqlite driver, so dbm stays a single static binary.
package sqlite

import (
	"context"
	"database/sql"
	"fmt"
	"path/filepath"
	"strings"
	"time"

	"github.com/DONMARCORS/dbm-tui/internal/adapter"

	_ "modernc.org/sqlite"
)

func init() {
	adapter.Register("sqlite", func(cfg adapter.Config) (adapter.Adapter, error) {
		return &sqliteAdapter{cfg: cfg}, nil
	})
}

type sqliteAdapter struct {
	cfg adapter.Config
	db  *sql.DB
}

func (a *sqliteAdapter) Kind() string { return "sqlite" }

func (a *sqliteAdapter) Name() string {
	if a.cfg.Name != "" {
		return a.cfg.Name
	}
	if a.cfg.Path != "" {
		return a.cfg.Path
	}
	return ":memory:"
}

func (a *sqliteAdapter) dsn() string {
	if dsn := a.cfg.Options["dsn"]; dsn != "" {
		return dsn
	}
	if a.cfg.Path != "" {
		return a.cfg.Path
	}
	return ":memory:"
}

func (a *sqliteAdapter) Connect(ctx context.Context) error {
	db, err := sql.Open("sqlite", a.dsn())
	if err != nil {
		return fmt.Errorf("connect sqlite: %w", err)
	}
	// Required for in-memory databases and for consistent PRAGMA state.
	db.SetMaxOpenConns(1)

	if err := db.PingContext(ctx); err != nil {
		db.Close()
		return fmt.Errorf("ping sqlite: %w", err)
	}
	a.db = db
	return nil
}

func (a *sqliteAdapter) Close() error {
	if a.db == nil {
		return nil
	}
	err := a.db.Close()
	a.db = nil
	return err
}

func (a *sqliteAdapter) Query(ctx context.Context, sql string, maxRows int) (*adapter.Result, error) {
	if seconds := a.cfg.Advanced.QueryTimeout; seconds > 0 {
		var cancel context.CancelFunc
		ctx, cancel = context.WithTimeout(ctx, time.Duration(seconds)*time.Second)
		defer cancel()
	}
	rows, err := a.db.QueryContext(ctx, sql)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	res := &adapter.Result{}
	columnTypes, err := rows.ColumnTypes()
	if err != nil {
		return nil, err
	}
	for _, ct := range columnTypes {
		res.Columns = append(res.Columns, adapter.Column{
			Name: ct.Name(),
			Type: ct.DatabaseTypeName(),
		})
	}

	for rows.Next() {
		raw := make([]any, len(res.Columns))
		ptrs := make([]any, len(res.Columns))
		for i := range raw {
			ptrs[i] = &raw[i]
		}
		if err := rows.Scan(ptrs...); err != nil {
			return nil, err
		}
		row := make([]any, len(raw))
		for i, v := range raw {
			row[i] = adapter.Normalize(v)
		}
		res.Rows = append(res.Rows, row)
		if maxRows > 0 && len(res.Rows) >= maxRows {
			break
		}
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return res, nil
}

func (a *sqliteAdapter) Info(ctx context.Context) (*adapter.ServerInfo, error) {
	var version string
	if err := a.db.QueryRowContext(ctx, "SELECT sqlite_version()").Scan(&version); err != nil {
		return nil, err
	}
	path := a.cfg.Path
	if path == "" {
		path = ":memory:"
	}
	return &adapter.ServerInfo{
		Engine:   "SQLite",
		Version:  version,
		Database: filepath.Base(path),
		User:     "local",
		Host:     "local file",
		Details:  map[string]string{"path": path},
	}, nil
}

func (a *sqliteAdapter) ListSchemas(ctx context.Context) ([]string, error) {
	rows, err := a.db.QueryContext(ctx, "PRAGMA database_list")
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var out []string
	for rows.Next() {
		var seq int
		var name string
		var file sql.NullString
		if err := rows.Scan(&seq, &name, &file); err != nil {
			return nil, err
		}
		out = append(out, name)
	}
	return out, rows.Err()
}

func (a *sqliteAdapter) ListTables(ctx context.Context, schema string) ([]string, error) {
	source := "sqlite_master"
	if schema != "" && schema != "main" {
		source = quoteIdent(schema) + ".sqlite_master"
	}
	q := "SELECT name FROM " + source +
		" WHERE type = 'table' AND name NOT LIKE 'sqlite_%' ORDER BY name"
	rows, err := a.db.QueryContext(ctx, q)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var out []string
	for rows.Next() {
		var name string
		if err := rows.Scan(&name); err != nil {
			return nil, err
		}
		out = append(out, name)
	}
	return out, rows.Err()
}

func (a *sqliteAdapter) ListColumns(ctx context.Context, schema, table string) ([]adapter.ColumnInfo, error) {
	schema = strings.TrimSpace(schema)
	if schema == "" {
		schema = "main"
	}
	q := "PRAGMA " + quoteIdent(schema) + ".table_info(" + quoteIdent(table) + ")"
	rows, err := a.db.QueryContext(ctx, q)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var out []adapter.ColumnInfo
	for rows.Next() {
		var cid, notNull, pk int
		var name, typ string
		var def sql.NullString
		if err := rows.Scan(&cid, &name, &typ, &notNull, &def, &pk); err != nil {
			return nil, err
		}
		out = append(out, adapter.ColumnInfo{
			Name:       name,
			Type:       typ,
			Nullable:   notNull == 0,
			PrimaryKey: pk != 0,
		})
	}
	return out, rows.Err()
}

func quoteIdent(name string) string {
	return `"` + strings.ReplaceAll(name, `"`, `""`) + `"`
}
