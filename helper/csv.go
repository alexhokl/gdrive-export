package helper

import (
	"encoding/csv"
	"io"
)

// WriteCSV writes rows as CSV. Rows shorter than the widest row are padded
// with empty cells, as the Google Sheets API leaves out trailing empty cells.
func WriteCSV(w io.Writer, rows [][]string) error {
	width := 0
	for _, row := range rows {
		width = max(width, len(row))
	}

	writer := csv.NewWriter(w)
	for _, row := range rows {
		padded := row
		if len(row) < width {
			padded = make([]string, width)
			copy(padded, row)
		}
		if err := writer.Write(padded); err != nil {
			return err
		}
	}
	writer.Flush()
	return writer.Error()
}
