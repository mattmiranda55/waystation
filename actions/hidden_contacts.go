package actions

import (
	"context"
	"slices"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/models"
)

// SetLeadStatus moves the leads to a status, then hides or shows their contacts to match.
func SetLeadStatus(ctx context.Context, leads []models.InboundLead, values db.Values, user *models.User) error {
	contactIDs := make([]int64, len(leads))
	for i, lead := range leads {
		contactIDs[i] = lead.ContactID
	}

	return db.Transaction(ctx, func(tx context.Context) error {
		changing := model.Query[models.InboundLead]().WhereIn("id", model.Keys(leads)).WhereNe("status", values["status"])
		if _, err := changing.Update(tx, db.Values{"status_changed_at": date.Now(tx)}); err != nil {
			return err
		}
		if _, err := model.Query[models.InboundLead]().WhereIn("id", model.Keys(leads)).Update(tx, values); err != nil {
			return err
		}

		return syncHidden(tx, contactIDs, &user.ID)
	})
}

// syncHidden hides the contacts that came in as a lead and have only rejected leads, and shows the others. Contacts
// that were in Waystation before their first lead always stay visible.
func syncHidden(ctx context.Context, contactIDs []int64, userID *int64) error {
	rejected, err := db.Table("contacts").
		WhereIn("id", contactIDs).
		WhereIn("id", db.Table("leads").Select("contact_id").WhereEq("existing", false)).
		WhereNotIn("id", db.Table("leads").Select("contact_id").WhereNe("status", models.RejectedLead)).
		Pluck[int64](ctx, "id")
	if err != nil {
		return err
	}

	contacts, err := model.Query[models.Contact]().WhereIn("id", contactIDs).LockForUpdate().Get(ctx)
	if err != nil {
		return err
	}
	for _, contact := range contacts {
		hide := slices.Contains(rejected, contact.ID)
		switch {
		case hide && contact.HiddenAt == nil:
			err = hideContact(ctx, &contact, userID)
		case !hide && contact.HiddenAt != nil:
			err = showContact(ctx, &contact, userID)
		}
		if err != nil {
			return err
		}
	}

	return nil
}

func hideContact(ctx context.Context, contact *models.Contact, userID *int64) error {
	now := date.Now(ctx)
	listIDs, err := db.Table("list_members").WhereEq("contact_id", contact.ID).Pluck[int64](ctx, "list_id")
	if err != nil {
		return err
	}
	for _, listID := range listIDs {
		if err := removeMembers(ctx, listID, db.Table("contacts").WhereEq("id", contact.ID), ViaLeadRejected, userID, now); err != nil {
			return err
		}
	}

	enrollments, err := model.Query[models.Enrollment]().WhereEq("contact_id", contact.ID).WhereIn("status", openStatuses).Get(ctx)
	if err != nil {
		return err
	}
	for _, enrollment := range enrollments {
		if err := Unenroll(ctx, &enrollment); err != nil {
			return err
		}
	}

	return model.Update(ctx, contact, db.Values{"hidden_at": now})
}

// showContact puts the contact back on the static lists it left when it was hidden. Segments pick it up again when
// they next refresh.
func showContact(ctx context.Context, contact *models.Contact, userID *int64) error {
	left := db.Table("list_events").Select("list_id").
		WhereEq("contact_id", contact.ID).
		WhereEq("via", ViaLeadRejected).
		WhereEq("at", *contact.HiddenAt)
	listIDs, err := db.Table("lists").WhereEq("kind", models.StaticList).WhereIn("id", left).Pluck[int64](ctx, "id")
	if err != nil {
		return err
	}
	if err := model.Update(ctx, contact, db.Values{"hidden_at": nil}); err != nil {
		return err
	}

	for _, listID := range listIDs {
		if err := addMembers(ctx, listID, db.Table("contacts").WhereEq("id", contact.ID), ViaLeadRestored, userID, date.Now(ctx)); err != nil {
			return err
		}
	}

	return nil
}
