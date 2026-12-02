// Package export serializes query results to CSV and JSON.
package export

import (
	"bytes"
	"encoding/csv"
	"encoding/json"

	"github.com/DONMARCORS/dbm-tui/internal/adapter"
	"github.com/DONMARCORS/dbm-tui/internal/query"
)

// CSV renders a result set with a header row and RFC 4180 quoting.
func CSV(result *adapter.Result) ([]byte, error) {
	var buffer bytes.Buffer
	writer := csv.NewWriter(&buffer)

	if result != nil {
		header := make([]string, len(result.Columns))
		for i, column := range result.Columns {
			header[i] = column.Name
		}
		if len(header) > 0 {
			if err := writer.Write(header); err != nil {
				return nil, err
			}
		}
		for _, row := range result.Rows {
			values := make([]string, len(result.Columns))
			for i := range values {
				if i < len(row) {
					values[i] = query.FormatValue(row[i])
				}
			}
			if err := writer.Write(values); err != nil {
				return nil, err
			}
		}
	}
	writer.Flush()
	return buffer.Bytes(), writer.Error()
}

// JSON renders a result set as an array of objects keyed by column name.
func JSON(result *adapter.Result) ([]byte, error) {
	rows := make([]map[string]string, 0)
	if result != nil {
		for _, row := range result.Rows {
			item := make(map[string]string, len(result.Columns))
			for i, column := range result.Columns {
				if i < len(row) {
					item[column.Name] = query.FormatValue(row[i])
				}
			}
			rows = append(rows, item)
		}
	}
	return json.MarshalIndent(rows, "", "  ")
}
