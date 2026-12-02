// Package highlight renders SQL with ANSI colours for the TUI preview.
package highlight

import (
	"bytes"
	"strings"

	"github.com/alecthomas/chroma/v2/formatters"
	"github.com/alecthomas/chroma/v2/lexers"
	"github.com/alecthomas/chroma/v2/styles"
)

// SQL returns src highlighted with terminal colours. It is used as a read-only
// preview; editing still happens in the plain textarea.
func SQL(src string) string {
	lexer := lexers.Get("sql")
	if lexer == nil {
		return src
	}
	style := styles.Get("monokai")
	if style == nil {
		style = styles.Fallback
	}
	formatter := formatters.Get("terminal256")
	if formatter == nil {
		formatter = formatters.Fallback
	}

	iterator, err := lexer.Tokenise(nil, src)
	if err != nil {
		return src
	}
	var buffer bytes.Buffer
	if err := formatter.Format(&buffer, style, iterator); err != nil {
		return src
	}
	return strings.TrimRight(buffer.String(), "\n")
}
