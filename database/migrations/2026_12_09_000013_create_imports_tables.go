package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createImportsTables(ctx context.Context) error {
	err := schema.Create(ctx, "imports", func(table *schema.Blueprint) {
		table.ID()
		table.String("source")
		table.String("name")
		table.String("status").Default("running")
		table.ForeignID("user_id").Nullable().Constrained().NullOnDelete()
		table.JSON("options")
		table.Text("credentials").Nullable()
		table.Text("file_path").Nullable()
		table.BigInteger("file_size").Default(0)
		table.JSON("cursor").Nullable()
		table.Double("progress").Default(0)
		table.Integer("created").Default(0)
		table.Integer("updated").Default(0)
		table.Integer("skipped").Default(0)
		table.Integer("suppressed").Default(0)
		table.JSON("breakdown")
		table.JSON("owners").Nullable()
		table.Text("error").Nullable()
		table.Timestamp("started_at")
		table.Timestamp("finished_at").Nullable()
		table.Timestamps()
	})
	if err != nil {
		return err
	}

	return schema.Create(ctx, "import_skips", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("import_id").Constrained().CascadeOnDelete()
		table.String("record")
		table.String("type")
		table.String("source_id").Nullable()
		table.String("reason")
		table.Text("detail").Nullable()
		table.JSON("row").Nullable()
		table.Timestamp("created_at")

		table.Index("import_id", "reason")
	})
}
