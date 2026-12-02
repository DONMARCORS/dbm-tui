// Package postgres implements the adapter for PostgreSQL using pgx's native
// protocol instead of database/sql. This gives us proper type decoding,
// COPY support later on, and clean context cancellation.
package postgres

import (
	"context"
	"fmt"
	"time"

	"github.com/DONMARCORS/dbm-tui/internal/adapter"
	"github.com/DONMARCORS/dbm-tui/internal/tunnel"

	"github.com/jackc/pgx/v5"
)

func init() {
	adapter.Register("postgres", func(cfg adapter.Config) (adapter.Adapter, error) {
		return &pgAdapter{cfg: cfg}, nil
	})
}

type pgAdapter struct {
	cfg    adapter.Config
	conn   *pgx.Conn
	tunnel *tunnel.Tunnel
}

func (a *pgAdapter) Kind() string { return "postgres" }

func (a *pgAdapter) Name() string {
	if a.cfg.Name != "" {
		return a.cfg.Name
	}
	return a.cfg.Database
}

func (a *pgAdapter) config() (*pgx.ConnConfig, error) {
	if dsn := a.cfg.Options["dsn"]; dsn != "" {
		return pgx.ParseConfig(dsn)
	}

	// Start from environment-derived defaults, then override with the saved
	// connection fields. This also honours PGHOST/PGUSER/etc. for partial configs.
	cc, err := pgx.ParseConfig("")
	if err != nil {
		return nil, err
	}
	if a.cfg.Host != "" {
		cc.Host = a.cfg.Host
	}
	if a.cfg.Port > 0 {
		cc.Port = uint16(a.cfg.Port)
	}
	if a.cfg.Database != "" {
		cc.Database = a.cfg.Database
	}
	if a.cfg.User != "" {
		cc.User = a.cfg.User
	}
	if a.cfg.Password != "" {
		cc.Password = a.cfg.Password
	}

	if mode := a.cfg.Options["sslmode"]; mode == "disable" {
		cc.TLSConfig = nil
	} else if cc.Host == "localhost" || cc.Host == "127.0.0.1" {
		// Local development servers almost never have TLS configured.
		cc.TLSConfig = nil
	}

	if advanced := a.cfg.Advanced; advanced.ConnectTimeout > 0 {
		cc.ConnectTimeout = time.Duration(advanced.ConnectTimeout) * time.Second
	}
	if name := a.cfg.Advanced.ApplicationName; name != "" {
		if cc.RuntimeParams == nil {
			cc.RuntimeParams = make(map[string]string)
		}
		cc.RuntimeParams["application_name"] = name
	}
	if mode := a.cfg.Advanced.TLSMode; mode != "" {
		parsed, err := pgx.ParseConfig("sslmode=" + mode)
		if err != nil {
			return nil, fmt.Errorf("tls_mode %q: %w", mode, err)
		}
		cc.TLSConfig = parsed.TLSConfig
	}
	return cc, nil
}

func (a *pgAdapter) Connect(ctx context.Context) error {
	cc, err := a.config()
	if err != nil {
		return fmt.Errorf("postgres config: %w", err)
	}
	if a.cfg.SSH != nil && a.cfg.SSH.Enabled {
		if a.cfg.Options["dsn"] != "" {
			return fmt.Errorf("Custom DSN and SSH tunnel cannot be combined: use host and port")
		}
		port := a.cfg.Port
		if port == 0 {
			port = 5432
		}
		t, host, localPort, err := tunnel.Start(ctx, *a.cfg.SSH, a.cfg.Host, port)
		if err != nil {
			return err
		}
		a.tunnel = t
		cc.Host = host
		cc.Port = uint16(localPort)
	}

	conn, err := pgx.ConnectConfig(ctx, cc)
	if err != nil {
		if a.tunnel != nil {
			a.tunnel.Close()
			a.tunnel = nil
		}
		return fmt.Errorf("connect postgres: %w", err)
	}
	a.conn = conn
	return nil
}

func (a *pgAdapter) Close() error {
	if a.tunnel != nil {
		a.tunnel.Close()
		a.tunnel = nil
	}
	if a.conn == nil {
		return nil
	}
	err := a.conn.Close(context.Background())
	a.conn = nil
	return err
}

func (a *pgAdapter) Query(ctx context.Context, sql string, maxRows int) (*adapter.Result, error) {
	if seconds := a.cfg.Advanced.QueryTimeout; seconds > 0 {
		var cancel context.CancelFunc
		ctx, cancel = context.WithTimeout(ctx, time.Duration(seconds)*time.Second)
		defer cancel()
	}
	rows, err := a.conn.Query(ctx, sql)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	res := &adapter.Result{}
	typeMap := a.conn.TypeMap()
	for _, fd := range rows.FieldDescriptions() {
		col := adapter.Column{Name: fd.Name}
		if t, ok := typeMap.TypeForOID(fd.DataTypeOID); ok {
			col.Type = t.Name
		}
		res.Columns = append(res.Columns, col)
	}

	for rows.Next() {
		values, err := rows.Values()
		if err != nil {
			return nil, err
		}
		row := make([]any, len(values))
		for i, v := range values {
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

func (a *pgAdapter) Info(ctx context.Context) (*adapter.ServerInfo, error) {
	var version, database, user, host string
	var port int
	err := a.conn.QueryRow(ctx, `SELECT version(), current_database(), current_user,
		COALESCE(inet_server_addr()::text, ''), COALESCE(inet_server_port(), 0)`).
		Scan(&version, &database, &user, &host, &port)
	if err != nil {
		return nil, err
	}
	info := &adapter.ServerInfo{
		Engine:   "PostgreSQL",
		Version:  version,
		Database: database,
		User:     user,
		Host:     host,
		Port:     port,
	}
	if a.tunnel != nil && a.cfg.SSH != nil {
		info.Host = a.cfg.Host
		info.Details = map[string]string{"via_ssh": a.cfg.SSH.Host}
	}
	return info, nil
}

func (a *pgAdapter) ListSchemas(ctx context.Context) ([]string, error) {
	return scanStrings(ctx, a.conn, `SELECT schema_name
		FROM information_schema.schemata
		WHERE schema_name NOT IN ('pg_catalog', 'information_schema', 'pg_toast')
		ORDER BY schema_name`)
}

func (a *pgAdapter) ListTables(ctx context.Context, schema string) ([]string, error) {
	return scanStrings(ctx, a.conn, `SELECT table_name
		FROM information_schema.tables
		WHERE table_schema = $1 AND table_type = 'BASE TABLE'
		ORDER BY table_name`, schema)
}

func (a *pgAdapter) ListColumns(ctx context.Context, schema, table string) ([]adapter.ColumnInfo, error) {
	rows, err := a.conn.Query(ctx, `SELECT c.column_name, c.data_type, c.is_nullable,
		COALESCE(k.is_primary, false)
		FROM information_schema.columns c
		LEFT JOIN (
			SELECT kcu.table_schema, kcu.table_name, kcu.column_name, true AS is_primary
			FROM information_schema.key_column_usage kcu
			JOIN information_schema.table_constraints tc
			  ON tc.constraint_name = kcu.constraint_name
			 AND tc.constraint_schema = kcu.constraint_schema
			WHERE tc.constraint_type = 'PRIMARY KEY'
		) k ON k.table_schema = c.table_schema
		   AND k.table_name = c.table_name
		   AND k.column_name = c.column_name
		WHERE c.table_schema = $1 AND c.table_name = $2
		ORDER BY c.ordinal_position`, schema, table)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var out []adapter.ColumnInfo
	for rows.Next() {
		var col adapter.ColumnInfo
		var nullable string
		if err := rows.Scan(&col.Name, &col.Type, &nullable, &col.PrimaryKey); err != nil {
			return nil, err
		}
		col.Nullable = nullable == "YES"
		out = append(out, col)
	}
	return out, rows.Err()
}

func scanStrings(ctx context.Context, conn *pgx.Conn, sql string, args ...any) ([]string, error) {
	rows, err := conn.Query(ctx, sql, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var out []string
	for rows.Next() {
		var s string
		if err := rows.Scan(&s); err != nil {
			return nil, err
		}
		out = append(out, s)
	}
	return out, rows.Err()
}
