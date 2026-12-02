package wasm

import (
	"context"
	"fmt"
	"time"

	"github.com/DONMARCORS/dbm-tui/internal/adapter"
	"github.com/DONMARCORS/dbm-tui/internal/plugin"
	"github.com/DONMARCORS/dbm-tui/pkg/pluginapi"
)

// NewAdapter loads a WASM plugin and returns an Adapter backed by it.
func NewAdapter(ctx context.Context, path string, cfg adapter.Config) (adapter.Adapter, error) {
	module, err := Load(ctx, path)
	if err != nil {
		return nil, err
	}

	callCtx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()

	var info pluginapi.InitializeResult
	if err := module.Call(callCtx, pluginapi.MethodInitialize, struct{}{}, &info); err != nil {
		module.Close()
		return nil, err
	}
	if info.Protocol != pluginapi.ProtocolVersion {
		module.Close()
		return nil, fmt.Errorf("WASM plugin %s uses protocol %d, expected %d", path, info.Protocol, pluginapi.ProtocolVersion)
	}

	var desc pluginapi.DescribeResult
	if err := module.Call(callCtx, pluginapi.MethodDescribe, struct{}{}, &desc); err != nil {
		module.Close()
		return nil, err
	}
	name := desc.Name
	if name == "" {
		name = info.Name
	}
	if name == "" {
		module.Close()
		return nil, fmt.Errorf("plugin WASM %s returned no name", path)
	}
	return plugin.NewAdapterFromCaller(module, cfg, name, "wasm:"+name), nil
}
