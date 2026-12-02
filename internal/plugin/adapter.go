package plugin

import (
	"context"
	"time"

	"github.com/DONMARCORS/dbm-tui/internal/adapter"
	"github.com/DONMARCORS/dbm-tui/pkg/pluginapi"
)

// Caller abstracts the transport used to invoke a plugin method. Both the
// JSON-RPC process client and the WASM module implement it.
type Caller interface {
	Call(ctx context.Context, method string, params, result any) error
	Close() error
}

// rpcAdapter implements adapter.Adapter by delegating to a plugin Caller.
type rpcAdapter struct {
	caller    Caller
	cfg       adapter.Config
	name      string
	kind      string
	connected bool
}

// NewAdapterFromCaller builds an Adapter on top of any plugin Caller.
func NewAdapterFromCaller(caller Caller, cfg adapter.Config, name, kind string) adapter.Adapter {
	return &rpcAdapter{caller: caller, cfg: cfg, name: name, kind: kind}
}

// NewAdapter starts the plugin at path and returns an Adapter backed by it.
func NewAdapter(path string, cfg adapter.Config) (adapter.Adapter, error) {
	return NewAdapterWithEnv(path, cfg, nil)
}

// NewAdapterWithEnv is like NewAdapter with extra environment for the child.
func NewAdapterWithEnv(path string, cfg adapter.Config, env []string) (adapter.Adapter, error) {
	client, err := StartWithEnv(path, env)
	if err != nil {
		return nil, err
	}
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	var desc pluginapi.DescribeResult
	if err := client.Call(ctx, pluginapi.MethodDescribe, struct{}{}, &desc); err != nil {
		client.Close()
		return nil, err
	}
	name := desc.Name
	if name == "" {
		name = client.InitInfo().Name
	}
	return NewAdapterFromCaller(client, cfg, name, "plugin:"+name), nil
}

func (a *rpcAdapter) Kind() string { return a.kind }
func (a *rpcAdapter) Name() string {
	if a.cfg.Name != "" {
		return a.cfg.Name
	}
	return a.name
}

func (a *rpcAdapter) call(ctx context.Context, method string, params, result any) error {
	return a.caller.Call(ctx, method, params, result)
}

func (a *rpcAdapter) Connect(ctx context.Context) error {
	params := pluginapi.ConnectParams{Config: toDTO(a.cfg)}
	if err := a.call(ctx, pluginapi.MethodConnect, params, nil); err != nil {
		return err
	}
	a.connected = true
	return nil
}

func (a *rpcAdapter) Close() error {
	if a.caller == nil {
		return nil
	}
	if a.connected {
		ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
		_ = a.call(ctx, pluginapi.MethodClose, struct{}{}, nil)
		cancel()
	}
	a.connected = false
	return a.caller.Close()
}

func (a *rpcAdapter) Query(ctx context.Context, sql string, maxRows int) (*adapter.Result, error) {
	params := pluginapi.QueryParams{SQL: sql, MaxRows: maxRows}
	var raw pluginapi.QueryResult
	if err := a.call(ctx, pluginapi.MethodQuery, params, &raw); err != nil {
		return nil, err
	}
	result := &adapter.Result{}
	for _, col := range raw.Columns {
		result.Columns = append(result.Columns, adapter.Column{Name: col.Name, Type: col.Type})
	}
	for _, row := range raw.Rows {
		if maxRows > 0 && len(result.Rows) >= maxRows {
			break
		}
		result.Rows = append(result.Rows, row)
	}
	return result, nil
}

func (a *rpcAdapter) ListSchemas(ctx context.Context) ([]string, error) {
	var result pluginapi.ListResult
	if err := a.call(ctx, pluginapi.MethodListSchemas, struct{}{}, &result); err != nil {
		return nil, err
	}
	return result.Items, nil
}

func (a *rpcAdapter) ListTables(ctx context.Context, schema string) ([]string, error) {
	var result pluginapi.ListResult
	params := pluginapi.ListParams{Schema: schema}
	if err := a.call(ctx, pluginapi.MethodListTables, params, &result); err != nil {
		return nil, err
	}
	return result.Items, nil
}

func (a *rpcAdapter) ListColumns(ctx context.Context, schema, table string) ([]adapter.ColumnInfo, error) {
	var result pluginapi.ListColumnsResult
	params := pluginapi.ListParams{Schema: schema, Table: table}
	if err := a.call(ctx, pluginapi.MethodListColumns, params, &result); err != nil {
		return nil, err
	}
	columns := make([]adapter.ColumnInfo, 0, len(result.Columns))
	for _, col := range result.Columns {
		columns = append(columns, adapter.ColumnInfo{
			Name:       col.Name,
			Type:       col.Type,
			Nullable:   col.Nullable,
			PrimaryKey: col.PrimaryKey,
		})
	}
	return columns, nil
}

func (a *rpcAdapter) Info(ctx context.Context) (*adapter.ServerInfo, error) {
	var result pluginapi.InfoResult
	if err := a.call(ctx, pluginapi.MethodInfo, struct{}{}, &result); err != nil {
		return nil, err
	}
	return &adapter.ServerInfo{
		Engine:   result.Engine,
		Version:  result.Version,
		Database: result.Database,
		User:     result.User,
		Host:     result.Host,
		Port:     result.Port,
		Details:  result.Details,
	}, nil
}

func toDTO(cfg adapter.Config) pluginapi.ConfigDTO {
	dto := pluginapi.ConfigDTO{
		Name:     cfg.Name,
		Type:     cfg.Type,
		Host:     cfg.Host,
		Port:     cfg.Port,
		Database: cfg.Database,
		User:     cfg.User,
		Password: cfg.Password,
		Path:     cfg.Path,
		Options:  cfg.Options,
		Advanced: pluginapi.AdvancedDTO{
			ConnectTimeout:  cfg.Advanced.ConnectTimeout,
			QueryTimeout:    cfg.Advanced.QueryTimeout,
			MaxRows:         cfg.Advanced.MaxRows,
			TLSMode:         cfg.Advanced.TLSMode,
			ApplicationName: cfg.Advanced.ApplicationName,
		},
	}
	if cfg.SSH != nil {
		dto.SSH = &pluginapi.SSHDTO{
			Enabled:    cfg.SSH.Enabled,
			Host:       cfg.SSH.Host,
			Port:       cfg.SSH.Port,
			User:       cfg.SSH.User,
			Auth:       cfg.SSH.Auth,
			Password:   cfg.SSH.Password,
			KeyPath:    cfg.SSH.KeyPath,
			Passphrase: cfg.SSH.Passphrase,
			KnownHosts: cfg.SSH.KnownHosts,
			Insecure:   cfg.SSH.Insecure,
		}
	}
	return dto
}

var _ adapter.Adapter = (*rpcAdapter)(nil)
