// Package wasm hosts database plugins compiled to WebAssembly. It uses
// wazero (pure Go), so dbm stays static and cross-platform.
//
// ABI: the module exports "memory", alloc(i32)->i32, dealloc(i32,i32) and
// invoke(i32,i32)->i64. invoke receives a JSON pluginapi.Request and returns
// a packed pointer (high 32 bits) and length (low 32 bits) of a JSON
// pluginapi.Response in the module's linear memory.
package wasm

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"sync"

	"github.com/DONMARCORS/dbm-tui/pkg/pluginapi"
	"github.com/tetratelabs/wazero"
	"github.com/tetratelabs/wazero/api"
)

type Module struct {
	runtime wazero.Runtime
	module  api.Module
	memory  api.Memory
	alloc   api.Function
	dealloc api.Function
	invoke  api.Function

	mu     sync.Mutex
	nextID int
}

// Load compiles and instantiates the WASM file at path.
func Load(ctx context.Context, path string) (*Module, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	runtime := wazero.NewRuntime(ctx)
	compiled, err := runtime.CompileModule(ctx, data)
	if err != nil {
		runtime.Close(ctx)
		return nil, fmt.Errorf("compilar %s: %w", path, err)
	}
	module, err := runtime.InstantiateModule(ctx, compiled, wazero.NewModuleConfig())
	if err != nil {
		runtime.Close(ctx)
		return nil, fmt.Errorf("instanciar %s: %w", path, err)
	}

	memory := module.Memory()
	if memory == nil {
		runtime.Close(ctx)
		return nil, fmt.Errorf("%s no exporta memory", path)
	}
	alloc := module.ExportedFunction("alloc")
	dealloc := module.ExportedFunction("dealloc")
	invoke := module.ExportedFunction("invoke")
	if alloc == nil || dealloc == nil || invoke == nil {
		runtime.Close(ctx)
		return nil, fmt.Errorf("%s no exporta alloc/dealloc/invoke", path)
	}

	return &Module{
		runtime: runtime,
		module:  module,
		memory:  memory,
		alloc:   alloc,
		dealloc: dealloc,
		invoke:  invoke,
	}, nil
}

// Call sends a request to the module and decodes its response.
func (m *Module) Call(ctx context.Context, method string, params, result any) error {
	m.mu.Lock()
	defer m.mu.Unlock()

	m.nextID++
	var rawParams json.RawMessage
	if params != nil {
		encoded, err := json.Marshal(params)
		if err != nil {
			return err
		}
		rawParams = encoded
	}
	request := pluginapi.Request{JSONRPC: "2.0", ID: m.nextID, Method: method, Params: rawParams}
	data, err := json.Marshal(request)
	if err != nil {
		return err
	}

	results, err := m.alloc.Call(ctx, uint64(len(data)))
	if err != nil {
		return err
	}
	ptr := uint32(results[0])
	if !m.memory.Write(ptr, data) {
		return fmt.Errorf("could not write the request to WASM memory")
	}

	packed, err := m.invoke.Call(ctx, uint64(ptr), uint64(len(data)))
	if err != nil {
		return err
	}
	responsePtr, responseLen := unpack(packed[0])
	if responseLen == 0 {
		return fmt.Errorf("empty WASM response")
	}
	responseBytes, ok := m.memory.Read(responsePtr, responseLen)
	if !ok {
		return fmt.Errorf("could not leer la respuesta WASM")
	}
	_, _ = m.dealloc.Call(ctx, uint64(ptr), uint64(len(data)))
	defer m.dealloc.Call(ctx, uint64(responsePtr), uint64(responseLen))

	var response pluginapi.Response
	if err := json.Unmarshal(responseBytes, &response); err != nil {
		return fmt.Errorf("invalid WASM response: %w", err)
	}
	if response.Error != nil {
		return response.Error
	}
	if result != nil && len(response.Result) > 0 {
		return json.Unmarshal(response.Result, result)
	}
	return nil
}

// Close releases the WASM runtime.
func (m *Module) Close() error {
	return m.runtime.Close(context.Background())
}

func pack(ptr, length uint32) uint64 {
	return uint64(ptr)<<32 | uint64(length)
}

func unpack(value uint64) (uint32, uint32) {
	return uint32(value >> 32), uint32(value)
}
