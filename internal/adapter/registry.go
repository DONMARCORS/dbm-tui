package adapter

import (
	"fmt"
	"sort"
)

// Factory builds an Adapter instance from a saved connection config.
// It must not open the network connection; that happens in Connect.
type Factory func(cfg Config) (Adapter, error)

var registry = make(map[string]Factory)

// Register makes a driver available under the given type name.
// Driver packages call this from init().
func Register(kind string, factory Factory) {
	registry[kind] = factory
}

// New creates an adapter for the connection. A saved "plugin" field takes
// precedence over the built-in type and selects an external plugin factory.
func New(cfg Config) (Adapter, error) {
	kind := cfg.Type
	if cfg.Plugin != "" {
		kind = "plugin:" + cfg.Plugin
		if _, ok := registry[kind]; !ok {
			if _, exists := registry["wasm:"+cfg.Plugin]; exists {
				kind = "wasm:" + cfg.Plugin
			}
		}
	}
	factory, ok := registry[kind]
	if !ok {
		return nil, fmt.Errorf("unsupported database type %q (available: %v)", kind, Supported())
	}
	return factory(cfg)
}

// Supported returns the sorted list of registered engine identifiers.
func Supported() []string {
	kinds := make([]string, 0, len(registry))
	for kind := range registry {
		kinds = append(kinds, kind)
	}
	sort.Strings(kinds)
	return kinds
}
