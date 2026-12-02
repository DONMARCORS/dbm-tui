package export_test

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/DONMARCORS/dbm-tui/internal/adapter"
	"github.com/DONMARCORS/dbm-tui/internal/export"
)

func sample() *adapter.Result {
	return &adapter.Result{
		Columns: []adapter.Column{{Name: "id", Type: "INTEGER"}, {Name: "name", Type: "TEXT"}},
		Rows:    [][]any{{int64(1), "Ana, A."}, {int64(2), "Bob"}},
	}
}

func TestCSV(t *testing.T) {
	data, err := export.CSV(sample())
	if err != nil {
		t.Fatal(err)
	}
	text := string(data)
	for _, want := range []string{"id,name\n", "1,\"Ana, A.\"\n", "2,Bob\n"} {
		if !strings.Contains(text, want) {
			t.Fatalf("CSV missing %q: %q", want, text)
		}
	}
}

func TestJSON(t *testing.T) {
	data, err := export.JSON(sample())
	if err != nil {
		t.Fatal(err)
	}
	var rows []map[string]string
	if err := json.Unmarshal(data, &rows); err != nil {
		t.Fatal(err)
	}
	if len(rows) != 2 || rows[0]["name"] != "Ana, A." || rows[1]["id"] != "2" {
		t.Fatalf("unexpected JSON: %s", data)
	}
}
