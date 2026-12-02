// Package adaptertest provides a conformance suite that every dbm adapter
// (built-in or third-party plugin) can run from its own tests:
//
//	func TestAdapter(t *testing.T) {
//		adaptertest.Run(t, factory, adaptertest.Config{...})
//	}
package adaptertest

import (
	"context"
	"testing"

	"github.com/DONMARCORS/dbm-tui/pkg/adapter"
)

// Config holds the connection used by the conformance suite.
type Config struct {
	Config   adapter.Config
	SetupSQL []string
	ProbeSQL string
}

// Run exercises the basic contract an Adapter must satisfy.
func Run(t *testing.T, factory adapter.Factory, cfg Config) {
	t.Helper()
	if factory == nil {
		t.Fatal("nil adapter factory")
	}
	if cfg.ProbeSQL == "" {
		cfg.ProbeSQL = "SELECT 1"
	}

	a, err := factory(cfg.Config)
	if err != nil {
		t.Fatalf("factory: %v", err)
	}
	if a.Kind() == "" || a.Name() == "" {
		t.Fatalf("Kind()=%q Name()=%q must not be empty", a.Kind(), a.Name())
	}

	ctx := context.Background()
	if err := a.Connect(ctx); err != nil {
		t.Fatalf("Connect: %v", err)
	}
	t.Cleanup(func() { a.Close() })

	for _, sql := range cfg.SetupSQL {
		if _, err := a.Query(ctx, sql, 0); err != nil {
			t.Fatalf("setup %q: %v", sql, err)
		}
	}

	t.Run("query", func(t *testing.T) {
		res, err := a.Query(ctx, cfg.ProbeSQL, 1)
		if err != nil {
			t.Fatalf("Query: %v", err)
		}
		if res == nil || len(res.Columns) == 0 {
			t.Fatal("query returned no columns")
		}
		if len(res.Rows) != 1 {
			t.Fatalf("rows = %d, want 1 (maxRows=1)", len(res.Rows))
		}
		if len(res.Rows[0]) != len(res.Columns) {
			t.Fatalf("row has %d values, want %d", len(res.Rows[0]), len(res.Columns))
		}
	})

	t.Run("catalog", func(t *testing.T) {
		schemas, err := a.ListSchemas(ctx)
		if err != nil {
			t.Fatalf("ListSchemas: %v", err)
		}
		if len(schemas) == 0 {
			t.Skip("no schemas available")
		}
		tables, err := a.ListTables(ctx, schemas[0])
		if err != nil {
			t.Fatalf("ListTables(%q): %v", schemas[0], err)
		}
		if len(tables) > 0 {
			columns, err := a.ListColumns(ctx, schemas[0], tables[0])
			if err != nil {
				t.Fatalf("ListColumns(%q.%q): %v", schemas[0], tables[0], err)
			}
			if len(columns) == 0 {
				t.Fatalf("table %q has no columns", tables[0])
			}
		}
	})

	t.Run("info", func(t *testing.T) {
		info, err := a.Info(ctx)
		if err != nil {
			t.Fatalf("Info: %v", err)
		}
		if info == nil || info.Engine == "" {
			t.Fatal("Info returned no engine")
		}
	})

	t.Run("close is idempotent", func(t *testing.T) {
		if err := a.Close(); err != nil {
			t.Fatalf("first Close: %v", err)
		}
		if err := a.Close(); err != nil {
			t.Fatalf("second Close: %v", err)
		}
	})
}
