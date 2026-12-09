// Package importskips downloads an import's skipped records as CSV.
package importskips

import (
	"fmt"
	"io"

	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/actions"
	"app/models"
)

func Index(r *web.Request) *web.Response {
	imp, err := model.FromRoute[models.Import](r, "import")
	if err != nil {
		return web.Fail(err)
	}

	columns := []string{"Reason", "Detail", "Record", "Type"}
	withSourceID := imp.Source != models.CSVImport
	if withSourceID {
		columns = append(columns, imp.Source.Label()+" ID")
	}
	skips := model.Query[models.ImportSkip]().WhereEq("import_id", imp.ID).LazyByID(r, 1000)

	return web.StreamDownload(fmt.Sprintf("import-%d-skipped.csv", imp.ID), func(w io.Writer) error {
		rows := actions.NewCSVWriter(w)
		if err := rows.WriteRow(append(columns, imp.Options.V.Header...)); err != nil {
			return err
		}

		for skip, err := range skips {
			if err != nil {
				return err
			}
			row := []string{skip.Reason.Label(), value(skip.Detail), skip.Record, skip.Type}
			if withSourceID {
				row = append(row, value(skip.SourceID))
			}
			if skip.Row != nil {
				row = append(row, skip.Row.V...)
			}
			if err := rows.WriteRow(row); err != nil {
				return err
			}
		}
		rows.Flush()

		return rows.Error()
	})
}

func value(text *string) string {
	if text == nil {
		return ""
	}

	return *text
}
