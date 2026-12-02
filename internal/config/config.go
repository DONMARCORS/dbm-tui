// Package config loads and saves the list of saved database connections.
package config

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"runtime"

	"github.com/DONMARCORS/dbm-tui/internal/adapter"

	"gopkg.in/yaml.v3"
)

// File is the on-disk shape of connections.yml.
type File struct {
	Connections []adapter.Config `yaml:"connections"`
}

var envVarPattern = regexp.MustCompile(`\$\{([A-Za-z_][A-Za-z0-9_]*)\}`)

// Path returns the platform-appropriate location of the connection file.
// DBM_CONFIG overrides it. On Linux XDG_CONFIG_HOME is honoured, on macOS we
// use ~/.config for consistency with other CLI tools, and on Windows the
// standard %APPDATA% directory.
func Path() (string, error) {
	if p := os.Getenv("DBM_CONFIG"); p != "" {
		return p, nil
	}

	var dir string
	switch runtime.GOOS {
	case "windows":
		base, err := os.UserConfigDir()
		if err != nil {
			return "", fmt.Errorf("resolve application data directory: %w", err)
		}
		dir = filepath.Join(base, "dbm")
	case "darwin":
		home, err := os.UserHomeDir()
		if err != nil {
			return "", fmt.Errorf("resolve home directory: %w", err)
		}
		dir = filepath.Join(home, ".config", "dbm")
	default:
		if xdg := os.Getenv("XDG_CONFIG_HOME"); xdg != "" {
			dir = filepath.Join(xdg, "dbm")
		} else {
			home, err := os.UserHomeDir()
			if err != nil {
				return "", fmt.Errorf("resolve home directory: %w", err)
			}
			dir = filepath.Join(home, ".config", "dbm")
		}
	}
	return filepath.Join(dir, "connections.yml"), nil
}

// Load reads the config file without expanding environment variables. Keeping
// the raw values in memory is essential: saving the file from the TUI must not
// write already-expanded secrets in plain text. Use Expand when connecting.
func Load() (*File, error) {
	path, err := Path()
	if err != nil {
		return nil, err
	}

	file := &File{}
	data, err := os.ReadFile(path)
	if errors.Is(err, os.ErrNotExist) {
		return file, nil
	}
	if err != nil {
		return nil, fmt.Errorf("read %s: %w", path, err)
	}
	if err := yaml.Unmarshal(data, file); err != nil {
		return nil, fmt.Errorf("parse %s: %w", path, err)
	}
	return file, nil
}

// Expand returns a copy of cfg with ${VARIABLE} placeholders replaced by the
// corresponding environment values. The original configuration is untouched.
func Expand(cfg adapter.Config) adapter.Config {
	out := cfg
	out.Name = expand(cfg.Name)
	out.Host = expand(cfg.Host)
	out.Database = expand(cfg.Database)
	out.User = expand(cfg.User)
	out.Password = expand(cfg.Password)
	out.Path = expand(cfg.Path)
	if len(cfg.Options) > 0 {
		out.Options = make(map[string]string, len(cfg.Options))
		for key, value := range cfg.Options {
			out.Options[key] = expand(value)
		}
	}
	if cfg.SSH != nil {
		ssh := *cfg.SSH
		ssh.Host = expand(cfg.SSH.Host)
		ssh.User = expand(cfg.SSH.User)
		ssh.Password = expand(cfg.SSH.Password)
		ssh.KeyPath = expand(cfg.SSH.KeyPath)
		ssh.Passphrase = expand(cfg.SSH.Passphrase)
		ssh.KnownHosts = expand(cfg.SSH.KnownHosts)
		out.SSH = &ssh
	}
	out.Advanced.TLSMode = expand(cfg.Advanced.TLSMode)
	out.Advanced.ApplicationName = expand(cfg.Advanced.ApplicationName)
	return out
}

// Save writes the config file, creating its parent directory if needed.
func Save(file *File) error {
	path, err := Path()
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		return fmt.Errorf("create config directory: %w", err)
	}
	data, err := yaml.Marshal(file)
	if err != nil {
		return fmt.Errorf("marshal config: %w", err)
	}
	if err := os.WriteFile(path, data, 0o600); err != nil {
		return fmt.Errorf("write %s: %w", path, err)
	}
	return nil
}

func expand(s string) string {
	return envVarPattern.ReplaceAllStringFunc(s, func(match string) string {
		name := envVarPattern.FindStringSubmatch(match)[1]
		return os.Getenv(name)
	})
}
