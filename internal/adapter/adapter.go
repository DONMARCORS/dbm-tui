// Package adapter defines the common contract that every database driver
// implementation must satisfy. The UI only talks to this interface, so adding
// support for a new engine never requires touching the TUI code.
package adapter

import "context"

// Column is a result-set column as returned by Query.
type Column struct {
	Name string
	Type string
}

// Result holds an in-memory, bounded result set.
type Result struct {
	Columns []Column
	Rows    [][]any
}

// ServerInfo describes the connected server, used by the help/info overlay.
type ServerInfo struct {
	Engine   string
	Version  string
	Database string
	User     string
	Host     string
	Port     int
	Details  map[string]string
}

// ColumnInfo describes a table column from the database catalog.
type ColumnInfo struct {
	Name       string
	Type       string
	Nullable   bool
	PrimaryKey bool
}

// SSHConfig describes an SSH tunnel used to reach the database server.
type SSHConfig struct {
	Enabled    bool   `yaml:"enabled"`
	Host       string `yaml:"host"`
	Port       int    `yaml:"port"`
	User       string `yaml:"user"`
	Auth       string `yaml:"auth"` // auto | key | password | agent
	Password   string `yaml:"password"`
	KeyPath    string `yaml:"key_path"`
	Passphrase string `yaml:"passphrase"`
	KnownHosts string `yaml:"known_hosts"`
	Insecure   bool   `yaml:"insecure"`
}

// AdvancedConfig holds timeouts, TLS and application identity.
type AdvancedConfig struct {
	ConnectTimeout  int    `yaml:"connect_timeout"`
	QueryTimeout    int    `yaml:"query_timeout"`
	MaxRows         int    `yaml:"max_rows"`
	TLSMode         string `yaml:"tls_mode"`
	ApplicationName string `yaml:"application_name"`
}

// Config describes a saved connection entry in connections.yml.
type Config struct {
	Name     string            `yaml:"name"`
	Type     string            `yaml:"type"`
	Host     string            `yaml:"host"`
	Port     int               `yaml:"port"`
	Database string            `yaml:"database"`
	User     string            `yaml:"user"`
	Password string            `yaml:"password"`
	Path     string            `yaml:"path"`
	Options  map[string]string `yaml:"options"`
	Plugin   string            `yaml:"plugin,omitempty"`
	SSH      *SSHConfig        `yaml:"ssh,omitempty"`
	Advanced AdvancedConfig    `yaml:"advanced,omitempty"`
}

// Adapter is implemented by every supported database engine.
type Adapter interface {
	// Kind returns the engine identifier (postgres, mysql, sqlite).
	Kind() string
	// Name returns the user-defined connection name.
	Name() string
	// Connect opens the connection and verifies it is usable.
	Connect(ctx context.Context) error
	// Close releases the connection. It is safe to call more than once.
	Close() error
	// Query executes a statement and returns at most maxRows rows.
	// If maxRows <= 0 there is no limit.
	Query(ctx context.Context, sql string, maxRows int) (*Result, error)
	// ListSchemas returns the available schemas/databases.
	ListSchemas(ctx context.Context) ([]string, error)
	// ListTables returns the base tables in a schema.
	ListTables(ctx context.Context, schema string) ([]string, error)
	// ListColumns returns the columns of a table.
	ListColumns(ctx context.Context, schema, table string) ([]ColumnInfo, error)
	// Info returns version and connection details for the active session.
	Info(ctx context.Context) (*ServerInfo, error)
}
