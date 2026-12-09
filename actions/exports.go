package actions

import (
	"encoding/csv"
	"io"
	"strings"
)

// CSVWriter writes rows for spreadsheets. Cells that start like a formula get a leading quote so Excel shows them as text.
type CSVWriter struct {
	*csv.Writer
}

func NewCSVWriter(w io.Writer) CSVWriter {
	return CSVWriter{csv.NewWriter(w)}
}

func (w CSVWriter) WriteRow(cells []string) error {
	safe := make([]string, len(cells))
	for i, cell := range cells {
		safe[i] = cell
		if cell != "" && strings.ContainsRune("=+-@\t\r", rune(cell[0])) {
			safe[i] = "'" + cell
		}
	}

	return w.Write(safe)
}
