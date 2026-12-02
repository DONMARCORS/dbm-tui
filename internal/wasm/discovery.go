package wasm

import (
	"context"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"github.com/DONMARCORS/dbm-tui/internal/adapter"
)

// Discover scans dir for *.wasm plugins and registers each one as an adapter
// under "wasm:<name>". A missing directory simply means there are no plugins.
func Discover(dir string) []string {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil
	}

	var names []string
	for _, entry := range entries {
		if entry.IsDir() || !strings.EqualFold(filepath.Ext(entry.Name()), ".wasm") {
			continue
		}
		path := filepath.Join(dir, entry.Name())
		probe, err := NewAdapter(context.Background(), path, adapter.Config{})
		if err != nil {
			continue
		}
		name := strings.TrimPrefix(probe.Kind(), "wasm:")
		probe.Close()
		if name == "" {
			continue
		}

		pluginPath := path
		adapter.Register("wasm:"+name, func(cfg adapter.Config) (adapter.Adapter, error) {
			return NewAdapter(context.Background(), pluginPath, cfg)
		})
		names = append(names, name)
	}
	sort.Strings(names)
	return names
}
