package migrations

import (
	"context"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/schema"
)

func addHiddenAtToContacts(ctx context.Context) error {
	return schema.Alter(ctx, "contacts", func(table *schema.Blueprint) {
		table.Timestamp("hidden_at").Nullable().Index()
	})
}

// hideContactsOfRejectedLeads hides the contacts whose leads were all rejected before contacts could be hidden, and
// takes them off their lists the way rejecting a lead does.
func hideContactsOfRejectedLeads(ctx context.Context) error {
	now := time.Now().UTC().Truncate(time.Second)
	_, err := db.Table("contacts").
		WhereIn("id", db.Table("leads").Select("contact_id").WhereEq("existing", false)).
		WhereNotIn("id", db.Table("leads").Select("contact_id").WhereNe("status", "rejected")).
		Update(ctx, db.Values{"hidden_at": now})
	if err != nil {
		return err
	}

	type member struct {
		ListID    int64   `db:"list_id"`
		ContactID int64   `db:"contact_id"`
		Name      *string `db:"name"`
		Email     string  `db:"email"`
	}
	members, err := db.Table("list_members").
		Join("contacts", "contacts.id", "=", "list_members.contact_id").
		WhereNotNull("contacts.hidden_at").
		Select("list_members.list_id", "list_members.contact_id", "contacts.name", "contacts.email").
		Get[member](ctx)
	if err != nil {
		return err
	}
	for _, member := range members {
		err := db.Table("list_events").Insert(ctx, db.Values{
			"list_id": member.ListID, "contact_id": member.ContactID, "contact_name": member.Name, "contact_email": member.Email,
			"action": "left", "via": "Lead rejected", "at": now,
		})
		if err != nil {
			return err
		}
	}
	_, err = db.Table("list_members").
		WhereIn("contact_id", db.Table("contacts").Select("id").WhereNotNull("hidden_at")).
		Delete(ctx)

	return err
}
