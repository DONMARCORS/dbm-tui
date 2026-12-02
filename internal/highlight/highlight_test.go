package highlight_test

import (
	"strings"
	"testing"

	"github.com/DONMARCORS/dbm-tui/internal/highlight"
)

func TestSQLProducesANSI(t *testing.T) {
	out := highlight.SQL("SELECT id FROM users WHERE name = 'Ana';")
	if !strings.Contains(out, "\x1b[") {
		t.Fatalf("no ANSI colours in %q", out)
	}
	if !strings.Contains(out, "SELECT") || !strings.Contains(out, "users") {
		t.Fatalf("highlighted text lost content: %q", out)
	}
	if strings.HasSuffix(out, "\n") {
		t.Fatal("trailing newline was not trimmed")
	}
}
