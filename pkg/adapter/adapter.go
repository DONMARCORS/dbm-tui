// Package adapter is the public contract for anyone extending dbm with a new
// database engine. The implementation lives in internal/adapter; these aliases
// let external modules import a stable path without reaching into internal/.
package adapter

import (
	"context"

	core "github.com/DONMARCORS/dbm-tui/internal/adapter"
)

type (
	Column         = core.Column
	Result         = core.Result
	ColumnInfo     = core.ColumnInfo
	ServerInfo     = core.ServerInfo
	SSHConfig      = core.SSHConfig
	AdvancedConfig = core.AdvancedConfig
	Config         = core.Config
	Adapter        = core.Adapter
	Factory        = core.Factory
)

// New creates a registered adapter from a config.
func New(cfg Config) (Adapter, error) { return core.New(cfg) }

// Register makes a driver available under the given type name.
func Register(kind string, factory Factory) { core.Register(kind, factory) }

// Supported returns the sorted list of registered engine identifiers.
func Supported() []string { return core.Supported() }

// Normalize converts driver-specific values to display-friendly values.
func Normalize(v any) any { return core.Normalize(v) }

// NoopAdapter is a minimal Adapter implementation useful for tests and for
// plugin authors who only implement a subset of the interface.
type NoopAdapter struct {
	KindValue string
	NameValue string
}

func (a *NoopAdapter) Kind() string                      { return a.KindValue }
func (a *NoopAdapter) Name() string                      { return a.NameValue }
func (a *NoopAdapter) Connect(ctx context.Context) error { return nil }
func (a *NoopAdapter) Close() error                      { return nil }
func (a *NoopAdapter) Query(ctx context.Context, sql string, maxRows int) (*Result, error) {
	return &Result{}, nil
}
func (a *NoopAdapter) ListSchemas(ctx context.Context) ([]string, error) { return nil, nil }
func (a *NoopAdapter) ListTables(ctx context.Context, schema string) ([]string, error) {
	return nil, nil
}
func (a *NoopAdapter) ListColumns(ctx context.Context, schema, table string) ([]ColumnInfo, error) {
	return nil, nil
}
func (a *NoopAdapter) Info(ctx context.Context) (*ServerInfo, error) {
	return &ServerInfo{Engine: a.KindValue}, nil
}

var _ Adapter = (*NoopAdapter)(nil)
