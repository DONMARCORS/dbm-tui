package adapter

import (
	"fmt"
	"unicode/utf8"
)

// Normalize converts driver-specific values into display-friendly Go values.
// Raw byte slices become strings when they contain valid UTF-8, otherwise
// they are rendered as a hex literal.
func Normalize(v any) any {
	switch x := v.(type) {
	case []byte:
		if utf8.Valid(x) {
			return string(x)
		}
		return fmt.Sprintf("0x%x", x)
	default:
		return v
	}
}
