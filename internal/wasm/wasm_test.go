package wasm

import (
	"context"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/DONMARCORS/dbm-tui/internal/adapter"
	"github.com/DONMARCORS/dbm-tui/pkg/pluginapi"
)

func TestPackUnpack(t *testing.T) {
	if got := pack(1024, 98); got != 4398046511104+98 {
		t.Fatalf("pack = %d", got)
	}
	ptr, length := unpack(pack(1024, 98))
	if ptr != 1024 || length != 98 {
		t.Fatalf("unpack = (%d, %d)", ptr, length)
	}
}

func TestLoadAndCall(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	module, err := Load(ctx, filepath.Join("testdata", "fake.wasm"))
	if err != nil {
		t.Fatal(err)
	}
	defer module.Close()

	var info pluginapi.InitializeResult
	if err := module.Call(ctx, pluginapi.MethodInitialize, struct{}{}, &info); err != nil {
		t.Fatal(err)
	}
	if info.Name != "wasmfake" || info.Protocol != pluginapi.ProtocolVersion {
		t.Fatalf("info = %+v", info)
	}
}

func TestWASMAdapterAndDiscovery(t *testing.T) {
	dir := t.TempDir()
	data, err := os.ReadFile(filepath.Join("testdata", "fake.wasm"))
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "fake.wasm"), data, 0o600); err != nil {
		t.Fatal(err)
	}

	names := Discover(dir)
	if len(names) != 1 || names[0] != "wasmfake" {
		t.Fatalf("discovered = %v", names)
	}

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	a, err := adapter.New(adapter.Config{Name: "w", Type: "plugin", Plugin: "wasmfake"})
	if err != nil {
		t.Fatal(err)
	}
	defer a.Close()
	if a.Kind() != "wasm:wasmfake" {
		t.Fatalf("kind = %q", a.Kind())
	}
	if err := a.Connect(ctx); err != nil {
		t.Fatal(err)
	}
	if err := a.Close(); err != nil {
		t.Fatal(err)
	}

	// Load directly as well, to exercise the constructor path.
	direct, err := NewAdapter(ctx, filepath.Join(dir, "fake.wasm"), adapter.Config{})
	if err != nil {
		t.Fatal(err)
	}
	direct.Close()
}
