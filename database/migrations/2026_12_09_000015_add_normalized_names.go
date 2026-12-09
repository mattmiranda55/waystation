package migrations

import (
	"context"
	"strings"

	"go.laravel.com/db"
	"go.laravel.com/schema"
)

// Lowercase copies of names give case-insensitive lookups and sorts that run the same on every database.
func addNormalizedNames(ctx context.Context) error {
	for _, table := range []string{"tags", "companies"} {
		err := schema.Alter(ctx, table, func(table *schema.Blueprint) {
			table.String("normalized_name").Default("")
			table.Index("normalized_name")
		})
		if err != nil {
			return err
		}
	}
	err := schema.Alter(ctx, "contacts", func(table *schema.Blueprint) {
		table.String("sort_name").Default("")
		table.Index("sort_name")
	})
	if err != nil {
		return err
	}

	type named struct {
		ID   int64   `db:"id"`
		Name *string `db:"name"`
	}
	for _, table := range []string{"tags", "companies"} {
		for rows, err := range db.Table(table).Select("id", "name").ChunkByID[named](ctx, 500, "id") {
			if err != nil {
				return err
			}
			for _, row := range rows {
				if _, err := db.Table(table).WhereEq("id", row.ID).Update(ctx, db.Values{"normalized_name": strings.ToLower(*row.Name)}); err != nil {
					return err
				}
			}
		}
	}

	type contact struct {
		ID    int64   `db:"id"`
		Name  *string `db:"name"`
		Email string  `db:"email"`
	}
	for rows, err := range db.Table("contacts").Select("id", "name", "email").ChunkByID[contact](ctx, 500, "id") {
		if err != nil {
			return err
		}
		for _, row := range rows {
			sortName := row.Email
			if row.Name != nil && *row.Name != "" {
				sortName = *row.Name
			}
			if _, err := db.Table("contacts").WhereEq("id", row.ID).Update(ctx, db.Values{"sort_name": strings.ToLower(sortName)}); err != nil {
				return err
			}
		}
	}

	return nil
}
