package actions

import (
	"context"
	"fmt"
	"strings"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/models"
)

// SyncTags gives the contact exactly these tags, creating any that don't exist. Names match case-insensitively.
func SyncTags(ctx context.Context, contact *models.Contact, names []string) error {
	tags := []models.Tag{}
	seen := map[string]bool{}

	for _, name := range names {
		name = strings.TrimSpace(name)
		key := strings.ToLower(name)
		if name == "" || seen[key] {
			continue
		}
		seen[key] = true

		tag, err := findOrCreateTag(ctx, name)
		if err != nil {
			return err
		}
		tags = append(tags, tag)
	}

	if _, err := model.Sync(ctx, contact, "tags", model.Keys(tags)); err != nil {
		return fmt.Errorf("syncing tags for contact %d: %w", contact.ID, err)
	}
	contact.Tags = tags

	return nil
}

func RecordLifecycleChange(ctx context.Context, contact *models.Contact, from *models.LifecycleStage, user *models.User) error {
	change := models.LifecycleChange{
		ContactID: contact.ID,
		FromStage: from,
		ToStage:   contact.LifecycleStage,
		UserID:    &user.ID,
		ChangedAt: date.Now(ctx),
	}

	return model.Create(ctx, &change)
}

// UnlinkReports detaches the contacts that report to this one, for when it moves to another company.
func UnlinkReports(ctx context.Context, contact *models.Contact) error {
	_, err := model.Query[models.Contact]().
		WhereEq("reports_to_id", contact.ID).
		Update(ctx, db.Values{"reports_to_id": nil})

	return err
}

func findOrCreateTag(ctx context.Context, name string) (models.Tag, error) {
	tag, err := model.Query[models.Tag]().WhereRaw("lower(name) = ?", strings.ToLower(name)).First(ctx)
	if err == nil {
		return tag, nil
	}
	if !db.IsNotFound(err) {
		return tag, err
	}

	tag = models.Tag{Name: name}

	return tag, model.Create(ctx, &tag)
}
