package config

import (
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"github.com/DONMARCORS/dbm-tui/internal/adapter"
)

func TestPathFollowsXDGOnLinux(t *testing.T) {
	if runtime.GOOS != "linux" {
		t.Skip("Linux only")
	}
	dir := t.TempDir()
	t.Setenv("XDG_CONFIG_HOME", dir)
	t.Setenv("DBM_CONFIG", "")

	path, err := Path()
	if err != nil {
		t.Fatal(err)
	}
	want := filepath.Join(dir, "dbm", "connections.yml")
	if path != want {
		t.Fatalf("path = %q, want %q", path, want)
	}
}

func TestPathOverride(t *testing.T) {
	custom := filepath.Join(t.TempDir(), "otro.yml")
	t.Setenv("DBM_CONFIG", custom)
	path, err := Path()
	if err != nil {
		t.Fatal(err)
	}
	if path != custom {
		t.Fatalf("path = %q, want %q", path, custom)
	}
}

func TestLoadKeepsRawPlaceholders(t *testing.T) {
	t.Setenv("DBM_TEST_PASSWORD", "super-secreto")

	input := `connections:
  - name: local
    type: postgres
    host: localhost
    user: ${DBM_TEST_PASSWORD}
    password: ${DBM_TEST_PASSWORD}
`
	path := filepath.Join(t.TempDir(), "connections.yml")
	if err := os.WriteFile(path, []byte(input), 0o600); err != nil {
		t.Fatal(err)
	}
	t.Setenv("DBM_CONFIG", path)

	file, err := Load()
	if err != nil {
		t.Fatal(err)
	}
	if len(file.Connections) != 1 {
		t.Fatalf("connections = %d, want 1", len(file.Connections))
	}
	if file.Connections[0].Password != "${DBM_TEST_PASSWORD}" {
		t.Fatalf("password = %q, want raw placeholder", file.Connections[0].Password)
	}

	expanded := Expand(file.Connections[0])
	if expanded.Password != "super-secreto" {
		t.Fatalf("expanded password = %q, want super-secreto", expanded.Password)
	}
	if file.Connections[0].Password != "${DBM_TEST_PASSWORD}" {
		t.Fatal("Expand mutated the original config")
	}

	if err := Save(file); err != nil {
		t.Fatal(err)
	}
	saved, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(saved), "${DBM_TEST_PASSWORD}") {
		t.Fatalf("Save wrote an expanded secret: %s", saved)
	}
}

func TestSSHAndAdvancedRoundTrip(t *testing.T) {
	t.Setenv("DBM_SSH_PASS", "secret-value")
	t.Setenv("DBM_KEY_PASS", "passphrase-secreta")

	cfg := adapter.Config{
		Name: "remota",
		Type: "postgres",
		Host: "10.0.0.5",
		Port: 5432,
		SSH: &adapter.SSHConfig{
			Enabled:    true,
			Host:       "bastion.ejemplo.com",
			Port:       22,
			User:       "deploy",
			Auth:       "key",
			KeyPath:    "~/.ssh/id_ed25519",
			Passphrase: "${DBM_KEY_PASS}",
			Password:   "${DBM_SSH_PASS}",
			Insecure:   false,
		},
		Advanced: adapter.AdvancedConfig{
			ConnectTimeout:  7,
			QueryTimeout:    30,
			TLSMode:         "require",
			ApplicationName: "dbm-test",
		},
	}

	path := filepath.Join(t.TempDir(), "connections.yml")
	t.Setenv("DBM_CONFIG", path)
	if err := Save(&File{Connections: []adapter.Config{cfg}}); err != nil {
		t.Fatal(err)
	}

	loaded, err := Load()
	if err != nil {
		t.Fatal(err)
	}
	if len(loaded.Connections) != 1 {
		t.Fatalf("connections = %d, want 1", len(loaded.Connections))
	}
	got := loaded.Connections[0]
	if got.SSH == nil || !got.SSH.Enabled || got.SSH.Host != "bastion.ejemplo.com" {
		t.Fatalf("SSH lost on save: %+v", got.SSH)
	}
	if got.SSH.Passphrase != "${DBM_KEY_PASS}" || got.SSH.Password != "${DBM_SSH_PASS}" {
		t.Fatalf("SSH secrets were expanded: %+v", got.SSH)
	}
	if got.Advanced.QueryTimeout != 30 || got.Advanced.ApplicationName != "dbm-test" {
		t.Fatalf("Advanced lost on save: %+v", got.Advanced)
	}

	expanded := Expand(got)
	if expanded.SSH.Passphrase != "passphrase-secreta" || expanded.SSH.Password != "secret-value" {
		t.Fatalf("Expand failed: %+v", expanded.SSH)
	}
	if got.SSH.Passphrase != "${DBM_KEY_PASS}" {
		t.Fatal("Expand mutated the original")
	}
}
