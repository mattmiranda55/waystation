package migrations

import (
	"context"
	"strings"

	"go.laravel.com/db"
	"go.laravel.com/schema"
)

func addSequence(table string) func(context.Context) error {
	return func(ctx context.Context) error {
		return schema.Alter(ctx, table, func(table *schema.Blueprint) {
			table.ForeignID("sequence_id").Nullable().Constrained().NullOnDelete()
		})
	}
}

func addDomainToSuppressionsTable(ctx context.Context) error {
	return schema.Alter(ctx, "suppressions", func(table *schema.Blueprint) {
		table.String("domain").Default("").Index()
	})
}

func fillSuppressionDomains(ctx context.Context) error {
	type suppression struct {
		ID    int64  `db:"id"`
		Email string `db:"email"`
	}
	for rows, err := range db.Table("suppressions").Select("id", "email").ChunkByID[suppression](ctx, 1000, "id") {
		if err != nil {
			return err
		}
		ids := map[string][]int64{}
		for _, row := range rows {
			_, domain, _ := strings.Cut(row.Email, "@")
			ids[domain] = append(ids[domain], row.ID)
		}
		for domain, matching := range ids {
			if _, err := db.Table("suppressions").WhereIn("id", matching).Update(ctx, db.Values{"domain": domain}); err != nil {
				return err
			}
		}
	}

	return nil
}
