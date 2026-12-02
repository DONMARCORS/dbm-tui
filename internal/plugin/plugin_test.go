package plugin_test

import (
	"bufio"
	"context"
	"encoding/json"
	"fmt"
	"os"
	"testing"
	"time"

	"github.com/DONMARCORS/dbm-tui/internal/adapter"
	"github.com/DONMARCORS/dbm-tui/internal/plugin"
	"github.com/DONMARCORS/dbm-tui/pkg/adaptertest"
	"github.com/DONMARCORS/dbm-tui/pkg/pluginapi"
)

// The test binary doubles as a fake plugin process when this env var is set.
func TestMain(m *testing.M) {
	if os.Getenv("DBM_FAKE_PLUGIN") == "1" {
		serveFakePlugin()
		return
	}
	os.Exit(m.Run())
}

func serveFakePlugin() {
	scanner := bufio.NewScanner(os.Stdin)
	writer := bufio.NewWriter(os.Stdout)
	defer writer.Flush()

	for scanner.Scan() {
		var request pluginapi.Request
		if err := json.Unmarshal(scanner.Bytes(), &request); err != nil {
			continue
		}
		response := pluginapi.Response{JSONRPC: "2.0", ID: request.ID}
		result := fakeResult(request)
		if err, ok := result.(error); ok {
			response.Error = &pluginapi.Error{Code: 1, Message: err.Error()}
		} else {
			encoded, _ := json.Marshal(result)
			response.Result = encoded
		}
		line, _ := json.Marshal(response)
		fmt.Fprintln(writer, string(line))
		writer.Flush()
	}
}

func fakeResult(request pluginapi.Request) any {
	switch request.Method {
	case pluginapi.MethodInitialize:
		return pluginapi.InitializeResult{
			Protocol:     pluginapi.ProtocolVersion,
			Name:         "fake",
			Kind:         "fake-db",
			Capabilities: []string{"query", "catalog"},
		}
	case pluginapi.MethodDescribe:
		return pluginapi.DescribeResult{Name: "fake", Kind: "fake-db"}
	case pluginapi.MethodConnect, pluginapi.MethodClose, pluginapi.MethodShutdown:
		return struct{}{}
	case pluginapi.MethodQuery:
		return pluginapi.QueryResult{
			Columns: []pluginapi.ColumnDTO{{Name: "id", Type: "INTEGER"}, {Name: "name", Type: "TEXT"}},
			Rows:    [][]any{{float64(1), "uno"}, {float64(2), "dos"}},
		}
	case pluginapi.MethodListSchemas:
		return pluginapi.ListResult{Items: []string{"main"}}
	case pluginapi.MethodListTables:
		return pluginapi.ListResult{Items: []string{"items"}}
	case pluginapi.MethodListColumns:
		return pluginapi.ListColumnsResult{Columns: []pluginapi.ColumnInfoDTO{
			{Name: "id", Type: "INTEGER", PrimaryKey: true},
			{Name: "name", Type: "TEXT", Nullable: true},
		}}
	case pluginapi.MethodInfo:
		return pluginapi.InfoResult{
			Engine: "FakeDB", Version: "1.0", Database: "fake",
			User: "test", Host: "local", Port: 0,
		}
	default:
		return fmt.Errorf("unknown method: %s", request.Method)
	}
}

func TestRPCAdapterConformance(t *testing.T) {
	executable, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	factory := func(cfg adapter.Config) (adapter.Adapter, error) {
		return plugin.NewAdapterWithEnv(executable, cfg, []string{"DBM_FAKE_PLUGIN=1"})
	}
	adaptertest.Run(t, factory, adaptertest.Config{
		Config: adapter.Config{Name: "fake", Type: "plugin", Plugin: "fake"},
	})
}

func TestPluginRegistryRouting(t *testing.T) {
	executable, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	adapter.Register("plugin:fake", func(cfg adapter.Config) (adapter.Adapter, error) {
		return plugin.NewAdapterWithEnv(executable, cfg, []string{"DBM_FAKE_PLUGIN=1"})
	})

	a, err := adapter.New(adapter.Config{Name: "fake", Type: "sqlite", Plugin: "fake"})
	if err != nil {
		t.Fatal(err)
	}
	defer a.Close()
	if a.Kind() != "plugin:fake" {
		t.Fatalf("kind = %q, want plugin:fake", a.Kind())
	}

	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	res, err := a.Query(ctx, "SELECT * FROM items", 0)
	if err != nil {
		t.Fatal(err)
	}
	if len(res.Rows) != 2 {
		t.Fatalf("rows = %d, want 2", len(res.Rows))
	}
}
