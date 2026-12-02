package plugin

import (
	"os"
	"path/filepath"
	"runtime"
	"sort"
	"strings"

	"github.com/DONMARCORS/dbm-tui/internal/adapter"
)

// Discover scans dir for plugin executables and registers each one as an
// adapter under the name "plugin:<name>". It returns the discovered names.
// A missing directory simply means there are no plugins.
func Discover(dir string) []string {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil
	}

	var names []string
	for _, entry := range entries {
		if entry.IsDir() {
			continue
		}
		path := filepath.Join(dir, entry.Name())
		if !isExecutable(entry, path) {
			continue
		}

		client, err := Start(path)
		if err != nil {
			continue
		}
		info := client.InitInfo()
		client.Close()
		if info.Name == "" {
			continue
		}

		name := info.Name
		pluginPath := path
		adapter.Register("plugin:"+name, func(cfg adapter.Config) (adapter.Adapter, error) {
			return NewAdapter(pluginPath, cfg)
		})
		names = append(names, name)
	}
	sort.Strings(names)
	return names
}

func isExecutable(entry os.DirEntry, path string) bool {
	if runtime.GOOS == "windows" {
		return strings.EqualFold(filepath.Ext(path), ".exe")
	}
	info, err := entry.Info()
	if err != nil {
		return false
	}
	return info.Mode()&0o111 != 0
}
