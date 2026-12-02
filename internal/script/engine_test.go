package script_test

import (
	"strings"
	"testing"

	"github.com/DONMARCORS/dbm-tui/internal/script"
)

func TestLoadAndRunCommand(t *testing.T) {
	engine := script.New(func(sql string, maxRows int) ([]map[string]any, error) {
		return []map[string]any{{"id": 1, "name": "Ana"}}, nil
	})

	err := engine.LoadString("ejemplo.star", `
def hola():
    log("hola desde starlark")

register_command(name="hola", help="Saluda", fn=hola)

def rows():
    rows = query("SELECT * FROM users", max_rows=10)
    log(format(rows[0]["name"]))

register_command(name="rows", help="Shows rows", fn=rows)
`)
	if err != nil {
		t.Fatal(err)
	}

	names := engine.CommandNames()
	if len(names) != 2 || names[0] != "hola" || names[1] != "rows" {
		t.Fatalf("commands = %v", names)
	}
	if engine.HelpFor("hola") != "Saluda" {
		t.Fatalf("help = %q", engine.HelpFor("hola"))
	}
	if got := engine.Matches("ho"); len(got) != 1 || got[0] != "hola" {
		t.Fatalf("matches = %v", got)
	}

	out, err := engine.Run("hola")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(out, "hola desde starlark") {
		t.Fatalf("output = %q", out)
	}

	out, err = engine.Run("rows")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(out, "Ana") {
		t.Fatalf("output = %q", out)
	}

	if _, err := engine.Run("no_existe"); err == nil {
		t.Fatal("unknown command should fail")
	}
}

func TestScriptCannotAccessFilesystem(t *testing.T) {
	engine := script.New(nil)
	err := engine.LoadString("malo.star", `
def malo():
    open("/etc/passwd").read()

register_command(name="malo", help="malo", fn=malo)
`)
	if err != nil {
		return // detected at load time, which is even better
	}
	if _, err := engine.Run("malo"); err == nil {
		t.Fatal("open() should not be available")
	}
}
