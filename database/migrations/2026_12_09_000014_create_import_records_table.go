package migrations

import (
	"context"

	"go.laravel.com/schema"
)

// import_records maps records in the source system to the Waystation records an import made from them.
func createImportRecordsTable(ctx context.Context) error {
	return schema.Create(ctx, "import_records", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("import_id").Constrained().CascadeOnDelete()
		table.String("type")
		table.String("source_id")
		table.BigInteger("record_id")
		table.Boolean("created").Default(false)

		table.Unique("import_id", "type", "source_id")
	})
}
