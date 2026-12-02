package ui

import "testing"

func TestStatementAtCursor(t *testing.T) {
	value := "-- comentario;\nSELECT 1;\nSELECT 'a;b' AS x;\nSELECT 3"

	tests := []struct {
		name     string
		line     int
		col      int
		expected string
	}{
		{"primera sentencia", 1, 3, "SELECT 1;"},
		{"punto y coma dentro de string", 2, 8, "SELECT 'a;b' AS x;"},
		{"last one without semicolon", 3, 2, "SELECT 3"},
		{"en limite de sentencia", 1, 9, "SELECT 'a;b' AS x;"},
		{"fuera de rango", 99, 0, "SELECT 3"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := statementAtCursor(value, tt.line, tt.col); got != tt.expected {
				t.Fatalf("statementAtCursor(%d,%d) = %q, want %q", tt.line, tt.col, got, tt.expected)
			}
		})
	}
}

func TestStatementAtCursorIgnoresBlockComments(t *testing.T) {
	value := "SELECT 1; /* ; */ SELECT 2;"
	if got := statementAtCursor(value, 0, 20); got != "SELECT 2;" {
		t.Fatalf("got %q, want SELECT 2;", got)
	}
}
