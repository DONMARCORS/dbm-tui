// Package mysql implements the adapter for MySQL and MariaDB on top of
// database/sql and the official Go driver.
package mysql

import (
	"context"
	"database/sql"
	"fmt"
	"net"
	"strconv"
	"strings"
	"time"

	"github.com/DONMARCORS/dbm-tui/internal/adapter"
	"github.com/DONMARCORS/dbm-tui/internal/tunnel"

	"github.com/go-sql-driver/mysql"
)

func init() {
	factory := func(cfg adapter.Config) (adapter.Adapter, error) {
		return &myAdapter{cfg: cfg}, nil
	}
	adapter.Register("mysql", factory)
	adapter.Register("mariadb", factory)
}

type myAdapter struct {
	cfg    adapter.Config
	db     *sql.DB
	tunnel *tunnel.Tunnel
}

func (a *myAdapter) Kind() string { return "mysql" }

func (a *myAdapter) Name() string {
	if a.cfg.Name != "" {
		return a.cfg.Name
	}
	return a.cfg.Database
}

func (a *myAdapter) dsn(host string, port int) string {
	if custom := a.cfg.Options["dsn"]; custom != "" {
		return custom
	}

	mc := mysql.NewConfig()
	mc.User = a.cfg.User
	mc.Passwd = a.cfg.Password
	mc.Net = "tcp"
	if port == 0 {
		port = 3306
	}
	if host != "" {
		mc.Addr = net.JoinHostPort(host, strconv.Itoa(port))
	}
	mc.DBName = a.cfg.Database
	mc.ParseTime = true

	if advanced := a.cfg.Advanced; advanced.ConnectTimeout > 0 {
		mc.Timeout = time.Duration(advanced.ConnectTimeout) * time.Second
	}
	if seconds := a.cfg.Advanced.QueryTimeout; seconds > 0 {
		mc.ReadTimeout = time.Duration(seconds) * time.Second
		mc.WriteTimeout = time.Duration(seconds) * time.Second
	}
	if name := a.cfg.Advanced.ApplicationName; name != "" {
		mc.ConnectionAttributes = "application_name:" + name
	}
	switch mode := a.cfg.Advanced.TLSMode; mode {
	case "":
	case "disable":
		mc.TLSConfig = ""
	case "require", "verify-ca", "verify-full":
		mc.TLSConfig = "true"
	default:
		mc.TLSConfig = mode
	}
	return mc.FormatDSN()
}

func (a *myAdapter) Connect(ctx context.Context) error {
	host, port := a.cfg.Host, a.cfg.Port
	if a.cfg.SSH != nil && a.cfg.SSH.Enabled {
		if a.cfg.Options["dsn"] != "" {
			return fmt.Errorf("Custom DSN and SSH tunnel cannot be combined: use host and port")
		}
		if port == 0 {
			port = 3306
		}
		t, localHost, localPort, err := tunnel.Start(ctx, *a.cfg.SSH, host, port)
		if err != nil {
			return err
		}
		a.tunnel = t
		host, port = localHost, localPort
	}

	db, err := sql.Open("mysql", a.dsn(host, port))
	if err != nil {
		if a.tunnel != nil {
			a.tunnel.Close()
			a.tunnel = nil
		}
		return fmt.Errorf("connect mysql: %w", err)
	}
	// A single session keeps metadata lookups predictable and avoids surprises
	// with session-scoped state (variables, temp tables) in an interactive tool.
	db.SetMaxOpenConns(1)

	pingCtx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()
	if err := db.PingContext(pingCtx); err != nil {
		db.Close()
		if a.tunnel != nil {
			a.tunnel.Close()
			a.tunnel = nil
		}
		return fmt.Errorf("ping mysql: %w", err)
	}
	a.db = db
	return nil
}

func (a *myAdapter) Close() error {
	if a.tunnel != nil {
		a.tunnel.Close()
		a.tunnel = nil
	}
	if a.db == nil {
		return nil
	}
	err := a.db.Close()
	a.db = nil
	return err
}

func (a *myAdapter) Query(ctx context.Context, sql string, maxRows int) (*adapter.Result, error) {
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

func (a *myAdapter) Info(ctx context.Context) (*adapter.ServerInfo, error) {
	var version, database, user, host string
	var port int
	err := a.db.QueryRowContext(ctx, `SELECT VERSION(), COALESCE(DATABASE(), ''), USER(), @@hostname, @@port`).
		Scan(&version, &database, &user, &host, &port)
	if err != nil {
		return nil, err
	}
	info := &adapter.ServerInfo{
		Engine:   "MySQL",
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

func (a *myAdapter) ListSchemas(ctx context.Context) ([]string, error) {
	rows, err := a.db.QueryContext(ctx, "SHOW DATABASES")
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

func (a *myAdapter) ListTables(ctx context.Context, schema string) ([]string, error) {
	rows, err := a.db.QueryContext(ctx, "SHOW FULL TABLES FROM "+quoteIdent(schema))
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var out []string
	for rows.Next() {
		var name, typ string
		if err := rows.Scan(&name, &typ); err != nil {
			return nil, err
		}
		if strings.EqualFold(typ, "BASE TABLE") {
			out = append(out, name)
		}
	}
	return out, rows.Err()
}

func (a *myAdapter) ListColumns(ctx context.Context, schema, table string) ([]adapter.ColumnInfo, error) {
	q := "SHOW COLUMNS FROM " + quoteIdent(schema) + "." + quoteIdent(table)
	rows, err := a.db.QueryContext(ctx, q)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var out []adapter.ColumnInfo
	for rows.Next() {
		var field, typ, nullable, key string
		var def, extra sql.NullString
		if err := rows.Scan(&field, &typ, &nullable, &key, &def, &extra); err != nil {
			return nil, err
		}
		out = append(out, adapter.ColumnInfo{
			Name:       field,
			Type:       typ,
			Nullable:   strings.EqualFold(nullable, "YES"),
			PrimaryKey: strings.EqualFold(key, "PRI"),
		})
	}
	return out, rows.Err()
}

func quoteIdent(name string) string {
	return "`" + strings.ReplaceAll(name, "`", "``") + "`"
}
