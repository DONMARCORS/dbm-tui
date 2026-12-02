package ui

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/DONMARCORS/dbm-tui/internal/adapter"
	"github.com/DONMARCORS/dbm-tui/internal/config"
)

func setEntry(f *connectionForm, key, value string) {
	for i := range f.entries {
		if f.entries[i].key == key {
			f.entries[i].input.SetValue(value)
			return
		}
	}
}

func TestConnectionFormValidation(t *testing.T) {
	f := newConnectionForm(adapter.Config{}, false)

	if _, err := f.config(); err == nil || !strings.Contains(err.Error(), "name") {
		t.Fatalf("missing name should fail, got %v", err)
	}

	setEntry(f, "name", "local")
	if _, err := f.config(); err == nil || !strings.Contains(err.Error(), "host") {
		t.Fatalf("missing host should fail, got %v", err)
	}

	setEntry(f, "host", "localhost")
	setEntry(f, "port", "abc")
	if _, err := f.config(); err == nil || !strings.Contains(err.Error(), "port") {
		t.Fatalf("invalid port should fail, got %v", err)
	}

	setEntry(f, "port", "5432")
	setEntry(f, "sslmode", "require")
	setEntry(f, "dsn", "postgres://localhost/app")
	cfg, err := f.config()
	if err != nil {
		t.Fatal(err)
	}
	if cfg.Port != 5432 || cfg.Options["sslmode"] != "require" || cfg.Options["dsn"] == "" {
		t.Fatalf("unexpected config: %+v", cfg)
	}
}

func TestConnectionFormSQLiteFields(t *testing.T) {
	f := newConnectionForm(adapter.Config{}, false)
	f.cycleKind(3) // postgres -> sqlite
	if f.kind() != "sqlite" {
		t.Fatalf("kind = %q, want sqlite", f.kind())
	}
	setEntry(f, "name", "demo")
	if _, err := f.config(); err == nil || !strings.Contains(err.Error(), "path") {
		t.Fatalf("missing path should fail, got %v", err)
	}
	setEntry(f, "path", "/tmp/demo.db")
	cfg, err := f.config()
	if err != nil {
		t.Fatal(err)
	}
	if cfg.Type != "sqlite" || cfg.Path != "/tmp/demo.db" || cfg.Host != "" {
		t.Fatalf("unexpected config: %+v", cfg)
	}
}

func setAdvanced(f *advancedForm, key, value string) {
	for i := range f.entries {
		if f.entries[i].key == key {
			f.entries[i].input.SetValue(value)
			return
		}
	}
}

func TestAdvancedFormApply(t *testing.T) {
	cfg := adapter.Config{Name: "remota", Type: "postgres"}
	f := newAdvancedForm(&cfg)

	setAdvanced(f, "ssh_enabled", "yes")
	setAdvanced(f, "ssh_host", "bastion.ejemplo.com")
	setAdvanced(f, "ssh_port", "2222")
	setAdvanced(f, "ssh_auth", "key")
	setAdvanced(f, "ssh_key", "~/.ssh/id_ed25519")
	setAdvanced(f, "connect_timeout", "5")
	setAdvanced(f, "query_timeout", "45")
	setAdvanced(f, "tls_mode", "require")
	setAdvanced(f, "application_name", "dbm-test")

	if err := f.apply(); err != nil {
		t.Fatal(err)
	}
	if cfg.SSH == nil || !cfg.SSH.Enabled || cfg.SSH.Port != 2222 || cfg.SSH.Auth != "key" {
		t.Fatalf("SSH config = %+v", cfg.SSH)
	}
	if cfg.Advanced.ConnectTimeout != 5 || cfg.Advanced.QueryTimeout != 45 ||
		cfg.Advanced.TLSMode != "require" || cfg.Advanced.ApplicationName != "dbm-test" {
		t.Fatalf("advanced config = %+v", cfg.Advanced)
	}

	setAdvanced(f, "ssh_auth", "password")
	setAdvanced(f, "ssh_password", "")
	if err := f.apply(); err == nil {
		t.Fatal("password auth without password should fail")
	}

	setAdvanced(f, "ssh_enabled", "no")
	if err := f.apply(); err != nil {
		t.Fatal(err)
	}
	if cfg.SSH != nil {
		t.Fatalf("SSH should be nil when disabled, got %+v", cfg.SSH)
	}
}

func TestBasicFormKeepsAdvancedConfig(t *testing.T) {
	advanced := adapter.Config{
		Name: "remota",
		Type: "postgres",
		Host: "localhost",
		SSH:  &adapter.SSHConfig{Enabled: true, Host: "bastion"},
		Advanced: adapter.AdvancedConfig{
			QueryTimeout: 12,
		},
	}
	f := newConnectionForm(adapter.Config{}, false)
	f.applyConfig(advanced)

	cfg, err := f.config()
	if err != nil {
		t.Fatal(err)
	}
	if cfg.SSH == nil || !cfg.SSH.Enabled || cfg.SSH.Host != "bastion" {
		t.Fatalf("SSH lost: %+v", cfg.SSH)
	}
	if cfg.Advanced.QueryTimeout != 12 {
		t.Fatalf("Advanced lost: %+v", cfg.Advanced)
	}
}

func TestSaveAndDeleteConnectionKeepPlaceholders(t *testing.T) {
	path := filepath.Join(t.TempDir(), "connections.yml")
	t.Setenv("DBM_CONFIG", path)

	m := New(&config.File{}, "")
	m.width, m.height = 120, 40
	m.ready = true
	m.setSizes()

	m.form = newConnectionForm(adapter.Config{}, false)
	setEntry(m.form, "name", "segura")
	setEntry(m.form, "type", "postgres")
	setEntry(m.form, "host", "localhost")
	setEntry(m.form, "port", "5432")
	setEntry(m.form, "password", "${DB_PASSWORD}")

	if cmd := m.saveConnection(); cmd != nil {
		if m.pending != nil {
			m.pending.Close()
		}
	}
	if len(m.state.conns) != 1 || m.state.conns[0].Name != "segura" {
		t.Fatalf("connections = %+v", m.state.conns)
	}

	raw, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(raw), "${DB_PASSWORD}") {
		t.Fatalf("secret was expanded on save: %s", raw)
	}

	m.deleteIdx = 0
	m.deleteConnection()
	if len(m.state.conns) != 0 {
		t.Fatalf("connections after delete = %+v", m.state.conns)
	}
	raw, err = os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(raw), "segura") {
		t.Fatalf("deleted connection still on disk: %s", raw)
	}
}
