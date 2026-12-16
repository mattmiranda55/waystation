package actions

import (
	"context"
	"errors"
	"fmt"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/queue"

	"app/models"
)

const BroadcastStallInterval = 15 * time.Minute
const uncertainDelivery = "Delivery is unknown. Check the provider’s activity before closing this review."

func dispatchRecipients(ctx context.Context, broadcastID int64) error {
	var lastID int64
	for {
		ids, err := db.Table("broadcast_recipients").WhereEq("broadcast_id", broadcastID).
			WhereEq("status", models.RecipientQueued).Where("id", ">", lastID).
			OrderBy("id").Limit(batchSize).Pluck[int64](ctx, "id")
		if err == nil && len(ids) == 0 {
			return nil
		}
		if err == nil {
			_, err = queue.Dispatch(ctx, SendBroadcastBatch{BroadcastID: broadcastID, RecipientIDs: ids})
		}
		if err != nil {
			remaining := db.Table("broadcast_recipients").WhereEq("broadcast_id", broadcastID).
				WhereEq("status", models.RecipientQueued).Where("id", ">", lastID)
			return recordDispatchFailure(ctx, remaining, err)
		}
		lastID = ids[len(ids)-1]
	}
}

func recordDispatchFailure(ctx context.Context, pending *db.Query, cause error) error {
	_, err := pending.Update(ctx, db.Values{
		"work_at": nil, "detail": "Queue dispatch stopped. The scheduler will retry.",
	})
	return errors.Join(cause, err)
}

func RecoverBroadcasts(ctx context.Context) error {
	ids, err := db.Table("broadcasts").WhereEq("status", models.BroadcastSending).Pluck[int64](ctx, "id")
	if err != nil {
		return err
	}
	var errs []error
	for _, id := range ids {
		if err := recoverBroadcast(ctx, id); err != nil {
			errs = append(errs, fmt.Errorf("recover broadcast %d: %w", id, err))
		}
	}

	return errors.Join(errs...)
}

func StalledRecipients(q *db.Query, now time.Time) *db.Query {
	return q.WhereGroup(func(q *db.Query) *db.Query {
		return q.WhereNull("work_at").OrWhere("work_at", "<=", now.Add(-BroadcastStallInterval))
	})
}

func recoverBroadcast(ctx context.Context, id int64) error {
	now := date.Now(ctx)
	stale := func(status models.RecipientStatus) *db.Query {
		return StalledRecipients(db.Table("broadcast_recipients").WhereEq("broadcast_id", id).WhereEq("status", status), now)
	}
	if _, err := stale(models.RecipientSending).Update(ctx, db.Values{
		"status": string(models.RecipientReview), "detail": uncertainDelivery,
	}); err != nil {
		return err
	}

	for range 10 {
		ids, err := stale(models.RecipientQueued).OrderBy("work_at").OrderBy("id").Limit(batchSize).Pluck[int64](ctx, "id")
		if err != nil {
			return err
		}
		if len(ids) == 0 {
			break
		}
		claimed, err := stale(models.RecipientQueued).WhereIn("id", ids).Update(ctx, db.Values{
			"work_at": now, "detail": "Waiting for a worker after a recovery attempt.",
		})
		if err != nil {
			return err
		}
		if claimed > 0 {
			if _, err := queue.Dispatch(ctx, SendBroadcastBatch{BroadcastID: id, RecipientIDs: ids}); err != nil {
				pending := db.Table("broadcast_recipients").WhereEq("broadcast_id", id).
					WhereEq("status", models.RecipientQueued).WhereIn("id", ids)
				return recordDispatchFailure(ctx, pending, err)
			}
		}
	}
	return finishBroadcast(ctx, id)
}

func CloseDeliveryReview(ctx context.Context, recipient *models.BroadcastRecipient) (bool, error) {
	changed := false
	err := db.Transaction(ctx, func(tx context.Context) error {
		count, err := db.Table("broadcast_recipients").WhereEq("id", recipient.ID).
			WhereEq("broadcast_id", recipient.BroadcastID).WhereEq("status", models.RecipientReview).
			Update(tx, db.Values{"status": string(models.RecipientUnknown), "detail": "Review closed without resending."})
		if err != nil || count == 0 {
			return err
		}
		changed = true
		return finishBroadcast(tx, recipient.BroadcastID)
	})
	return changed, err
}
