package actions

import (
	"context"
	"fmt"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/models"
)

// notificationDays is how long notifications are kept, read or not.
const notificationDays = 90

// Notify adds an entry behind the user's bell. Leave detail empty when the title says it all.
func Notify(ctx context.Context, userID int64, kind models.NotificationKind, title, detail, path string) error {
	notification := models.Notification{UserID: userID, Kind: kind, Title: truncate(title, 255), Path: path}
	if detail != "" {
		notification.Detail = &detail
	}

	return model.Create(ctx, &notification)
}

func notifyLeads(ctx context.Context, ownerID int64, contactIDs []int64) error {
	if len(contactIDs) == 0 {
		return nil
	}
	if len(contactIDs) > 1 {
		return Notify(ctx, ownerID, models.LeadNotice, fmt.Sprintf("%d leads were assigned to you", len(contactIDs)), "", fmt.Sprintf("/leads?owners[]=%d", ownerID))
	}
	contact, err := model.Find[models.Contact](ctx, contactIDs[0])
	if err != nil {
		return err
	}
	detail := ""
	if contact.Name != nil {
		detail = contact.Email
	}

	return Notify(ctx, ownerID, models.LeadNotice, contact.DisplayName()+" was assigned to you as a lead", detail, fmt.Sprintf("/contacts/%d", contact.ID))
}

// PruneNotifications deletes the ones past the days they're kept, for the daily schedule.
func PruneNotifications(ctx context.Context) error {
	_, err := db.Table("user_notifications").Where("created_at", "<", date.Now(ctx).AddDate(0, 0, -notificationDays)).Delete(ctx)

	return err
}
