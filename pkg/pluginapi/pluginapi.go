// Package pluginapi defines the wire protocol shared by out-of-process
// (JSON-RPC over stdio) and in-process WASM database plugins.
//
// Messages are newline-delimited JSON-RPC 2.0 objects. A plugin receives a
// Request on stdin and writes one Response per request to stdout.
package pluginapi

import "encoding/json"

// ProtocolVersion is bumped whenever the method set or payload shapes change.
const ProtocolVersion = 1

type Request struct {
	JSONRPC string          `json:"jsonrpc"`
	ID      int             `json:"id"`
	Method  string          `json:"method"`
	Params  json.RawMessage `json:"params,omitempty"`
}

type Response struct {
	JSONRPC string          `json:"jsonrpc"`
	ID      int             `json:"id"`
	Result  json.RawMessage `json:"result,omitempty"`
	Error   *Error          `json:"error,omitempty"`
}

type Error struct {
	Code    int    `json:"code"`
	Message string `json:"message"`
}

func (e *Error) Error() string { return e.Message }

type InitializeResult struct {
	Protocol     int      `json:"protocol"`
	Name         string   `json:"name"`
	Kind         string   `json:"kind"`
	Capabilities []string `json:"capabilities"`
}

type DescribeResult struct {
	Name string `json:"name"`
	Kind string `json:"kind"`
}

type ConnectParams struct {
	Config ConfigDTO `json:"config"`
}

type ConfigDTO struct {
	Name     string            `json:"name"`
	Type     string            `json:"type"`
	Host     string            `json:"host"`
	Port     int               `json:"port"`
	Database string            `json:"database"`
	User     string            `json:"user"`
	Password string            `json:"password"`
	Path     string            `json:"path"`
	Options  map[string]string `json:"options,omitempty"`
	SSH      *SSHDTO           `json:"ssh,omitempty"`
	Advanced AdvancedDTO       `json:"advanced"`
}

type SSHDTO struct {
	Enabled    bool   `json:"enabled"`
	Host       string `json:"host"`
	Port       int    `json:"port"`
	User       string `json:"user"`
	Auth       string `json:"auth"`
	Password   string `json:"password"`
	KeyPath    string `json:"key_path"`
	Passphrase string `json:"passphrase"`
	KnownHosts string `json:"known_hosts"`
	Insecure   bool   `json:"insecure"`
}

type AdvancedDTO struct {
	ConnectTimeout  int    `json:"connect_timeout"`
	QueryTimeout    int    `json:"query_timeout"`
	MaxRows         int    `json:"max_rows"`
	TLSMode         string `json:"tls_mode"`
	ApplicationName string `json:"application_name"`
}

type QueryParams struct {
	SQL     string `json:"sql"`
	MaxRows int    `json:"max_rows"`
}

type ColumnDTO struct {
	Name string `json:"name"`
	Type string `json:"type"`
}

type QueryResult struct {
	Columns []ColumnDTO `json:"columns"`
	Rows    [][]any     `json:"rows"`
}

type ListParams struct {
	Schema string `json:"schema,omitempty"`
	Table  string `json:"table,omitempty"`
}

type ListResult struct {
	Items []string `json:"items"`
}

type ColumnInfoDTO struct {
	Name       string `json:"name"`
	Type       string `json:"type"`
	Nullable   bool   `json:"nullable"`
	PrimaryKey bool   `json:"primary_key"`
}

type ListColumnsResult struct {
	Columns []ColumnInfoDTO `json:"columns"`
}

type InfoResult struct {
	Engine   string            `json:"engine"`
	Version  string            `json:"version"`
	Database string            `json:"database"`
	User     string            `json:"user"`
	Host     string            `json:"host"`
	Port     int               `json:"port"`
	Details  map[string]string `json:"details,omitempty"`
}

// Method names understood by every plugin.
const (
	MethodInitialize  = "initialize"
	MethodDescribe    = "describe"
	MethodConnect     = "connect"
	MethodQuery       = "query"
	MethodListSchemas = "list_schemas"
	MethodListTables  = "list_tables"
	MethodListColumns = "list_columns"
	MethodInfo        = "info"
	MethodClose       = "close"
	MethodShutdown    = "shutdown"
)
