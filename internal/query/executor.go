// Package query wraps statement execution with timing and row limiting.
package query

import (
	"context"
	"fmt"
	"strconv"
	"time"

	"github.com/DONMARCORS/dbm-tui/internal/adapter"
)

// DefaultMaxRows bounds result sets so a stray SELECT never freezes the TUI.
const DefaultMaxRows = 1000

// Outcome is the result of one executed statement.
type Outcome struct {
	Result    *adapter.Result
	Duration  time.Duration
	Truncated bool
}

// Execute runs sql through a and measures how long it took.
func Execute(ctx context.Context, a adapter.Adapter, sql string, maxRows int) (*Outcome, error) {
	start := time.Now()
	res, err := a.Query(ctx, sql, maxRows)
	if err != nil {
		return nil, err
	}
	return &Outcome{
		Result:    res,
		Duration:  time.Since(start),
		Truncated: maxRows > 0 && len(res.Rows) >= maxRows,
	}, nil
}

// FormatValue renders a driver value for display in the results table.
func FormatValue(v any) string {
	switch x := v.(type) {
	case nil:
		return "NULL"
	case string:
		return x
	case []byte:
		return string(x)
	case time.Time:
		return x.Format(time.RFC3339)
	case bool:
		return strconv.FormatBool(x)
	case float64:
		return strconv.FormatFloat(x, 'f', -1, 64)
	case float32:
		return strconv.FormatFloat(float64(x), 'f', -1, 32)
	default:
		return fmt.Sprint(v)
	}
}
