package ui

import (
	"strings"
	"unicode/utf8"
)

type statementSpan struct {
	start int
	end   int
}

// statementAtCursor returns the SQL statement (including its trailing ';')
// that contains the cursor at the given 0-based line and column. Quotes and
// comments are skipped so a ';' inside a string or comment is not a separator.
func statementAtCursor(value string, line, col int) string {
	if strings.TrimSpace(value) == "" {
		return ""
	}

	offset := lineStartOffset(value, line) + col
	spans := splitStatements(value)
	for _, span := range spans {
		if offset >= span.start && offset < span.end {
			return strings.TrimSpace(value[span.start:span.end])
		}
	}
	// In a gap (e.g. right after a ';'), use the following statement.
	for _, span := range spans {
		if span.start >= offset {
			return strings.TrimSpace(value[span.start:span.end])
		}
	}
	if len(spans) > 0 {
		last := spans[len(spans)-1]
		return strings.TrimSpace(value[last.start:last.end])
	}
	return strings.TrimSpace(value)
}

func lineStartOffset(value string, line int) int {
	offset := 0
	for i, part := range strings.Split(value, "\n") {
		if i >= line {
			break
		}
		offset += len(part) + 1
	}
	return offset
}

func splitStatements(value string) []statementSpan {
	var spans []statementSpan
	start := 0

	var quote rune
	inLineComment := false
	inBlockComment := false
	escaped := false
	hasToken := false

	for i := 0; i < len(value); {
		r, size := utf8.DecodeRuneInString(value[i:])
		next := byte(0)
		if i+size < len(value) {
			next = value[i+size]
		}

		switch {
		case inLineComment:
			if r == '\n' {
				inLineComment = false
			}
		case inBlockComment:
			if r == '*' && next == '/' {
				inBlockComment = false
				i += size
			}
		case quote != 0:
			if escaped {
				escaped = false
			} else if r == '\\' && quote != '`' {
				escaped = true
			} else if r == quote {
				quote = 0
			}
		default:
			switch {
			case r == '-' && next == '-':
				inLineComment = true
				i += size
			case r == '/' && next == '*':
				inBlockComment = true
				i += size
			case r == ' ' || r == '\t' || r == '\n' || r == '\r':
				// whitespace before the first token is not part of the statement
			case r == '\'' || r == '"' || r == '`':
				if !hasToken {
					start, hasToken = i, true
				}
				quote = r
			case r == ';':
				if hasToken {
					spans = append(spans, statementSpan{start: start, end: i + 1})
					start, hasToken = i+1, false
				}
			default:
				if !hasToken {
					start, hasToken = i, true
				}
			}
		}
		i += size
	}

	if hasToken {
		spans = append(spans, statementSpan{start: start, end: len(value)})
	}
	return spans
}
