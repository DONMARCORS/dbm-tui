package sqlite_test

import (
	"context"
	"path/filepath"
	"testing"

	"github.com/DONMARCORS/dbm-tui/internal/adapter"
	_ "github.com/DONMARCORS/dbm-tui/internal/adapter/sqlite"
)

func setup(t *testing.T) adapter.Adapter {
	t.Helper()
	path := filepath.Join(t.TempDir(), "test.db")
	a, err := adapter.New(adapter.Config{Name: "test", Type: "sqlite", Path: path})
	if err != nil {
		t.Fatal(err)
	}
	ctx := context.Background()
	if err := a.Connect(ctx); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { a.Close() })

	for _, stmt := range []string{
		`CREATE TABLE users (id INTEGER PRIMARY KEY, name TEXT NOT NULL, email TEXT)`,
		`INSERT INTO users (name, email) VALUES ('Ana', 'ana@example.com')`,
		`INSERT INTO users (name, email) VALUES ('Bob', NULL)`,
	} {
		res, err := a.Query(ctx, stmt, 0)
		if err != nil {
			t.Fatalf("setup statement %q: %v", stmt, err)
		}
		if res == nil {
			t.Fatalf("setup statement %q returned nil result", stmt)
		}
	}
	return a
}

func TestQueryAndLimit(t *testing.T) {
	a := setup(t)
	res, err := a.Query(context.Background(), `SELECT id, name, email FROM users ORDER BY id`, 1)
	if err != nil {
		t.Fatal(err)
	}
	if len(res.Columns) != 3 {
		t.Fatalf("columns = %d, want 3", len(res.Columns))
	}
	if len(res.Rows) != 1 {
		t.Fatalf("rows = %d, want 1 (limit)", len(res.Rows))
	}
	if got := res.Rows[0][1]; got != "Ana" {
		t.Fatalf("name = %v, want Ana", got)
	}
	if got := res.Rows[0][2]; got != "ana@example.com" {
		t.Fatalf("email = %v, want ana@example.com", got)
	}

	all, err := a.Query(context.Background(), `SELECT email FROM users WHERE name = 'Bob'`, 0)
	if err != nil {
		t.Fatal(err)
	}
	if got := all.Rows[0][0]; got != nil {
		t.Fatalf("Bob email = %v, want nil", got)
	}
}

func TestInfo(t *testing.T) {
	a := setup(t)
	info, err := a.Info(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if info.Engine != "SQLite" {
		t.Fatalf("engine = %q, want SQLite", info.Engine)
	}
	if info.Version == "" {
		t.Fatal("empty version")
	}
	if info.Details["path"] == "" {
		t.Fatal("missing file path in details")
	}
}

func TestCatalog(t *testing.T) {
	a := setup(t)
	ctx := context.Background()

	schemas, err := a.ListSchemas(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if len(schemas) == 0 || schemas[0] != "main" {
		t.Fatalf("schemas = %v, want main", schemas)
	}

	tables, err := a.ListTables(ctx, "main")
	if err != nil {
		t.Fatal(err)
	}
	if len(tables) != 1 || tables[0] != "users" {
		t.Fatalf("tables = %v, want [users]", tables)
	}

	columns, err := a.ListColumns(ctx, "main", "users")
	if err != nil {
		t.Fatal(err)
	}
	if len(columns) != 3 {
		t.Fatalf("columns = %d, want 3", len(columns))
	}
	if !columns[0].PrimaryKey || columns[0].Name != "id" {
		t.Fatalf("first column = %+v, want id as PK", columns[0])
	}
	if columns[1].Nullable {
		t.Fatalf("name column should be NOT NULL")
	}
}
