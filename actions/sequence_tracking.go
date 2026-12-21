package actions

import (
	"context"
	"strings"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/models"
)

func SequenceMessageByToken(ctx context.Context, token string) (models.SequenceMessage, error) {
	return model.Query[models.SequenceMessage]().WhereEq("token", token).First(ctx)
}

// RecordSequenceOpen counts an open the same way broadcasts do.
func RecordSequenceOpen(ctx context.Context, message *models.SequenceMessage, userAgent string) error {
	now := date.Now(ctx)
	machine := userAgent == "" || machineAgents.MatchString(userAgent) || now.Sub(message.SentAt) < 10*time.Second

	return db.Transaction(ctx, func(ctx context.Context) error {
		current, err := model.Query[models.SequenceMessage]().LockForUpdate().Find(ctx, message.ID)
		if err != nil {
			return err
		}
		if current.OpenedAt == nil {
			return model.Update(ctx, &current, db.Values{"opened_at": now, "machine_open": machine})
		}
		if current.MachineOpen && !machine {
			return model.Update(ctx, &current, db.Values{"machine_open": false})
		}

		return nil
	})
}

// RecordSequenceClick counts a click on the message's link at position (from 1) and returns where it goes.
func RecordSequenceClick(ctx context.Context, message *models.SequenceMessage, position int) (target string, ok bool, err error) {
	if message.Links == nil || position < 1 || position > len(message.Links.V) {
		return "", false, nil
	}
	target = message.Links.V[position-1]
	if !strings.HasPrefix(target, "https://") && !strings.HasPrefix(target, "http://") {
		return "", false, nil
	}

	now := date.Now(ctx)
	err = db.Transaction(ctx, func(ctx context.Context) error {
		current, err := model.Query[models.SequenceMessage]().LockForUpdate().Find(ctx, message.ID)
		if err != nil {
			return err
		}
		values := db.Values{"clicks": current.Clicks + 1, "machine_open": false}
		if current.ClickedAt == nil {
			values["clicked_at"] = now
		}
		if current.OpenedAt == nil {
			values["opened_at"] = now
		}

		return model.Update(ctx, &current, values)
	})

	return target, err == nil, err
}

type MessageCounts struct {
	Sent    int `json:"sent"`
	Opened  int `json:"opened"`
	Clicked int `json:"clicked"`
	Replied int `json:"replied"`
}

// CountMessages counts the sequence messages that were sent, opened by a person, clicked and replied to.
func CountMessages(ctx context.Context, messages *db.Query) (MessageCounts, error) {
	var counts MessageCounts
	queries := map[*int]*db.Query{
		&counts.Sent:    messages,
		&counts.Opened:  messages.WhereNotNull("opened_at").WhereEq("machine_open", false),
		&counts.Clicked: messages.WhereNotNull("clicked_at"),
		&counts.Replied: messages.WhereNotNull("replied_at"),
	}
	for count, query := range queries {
		n, err := query.Count(ctx)
		if err != nil {
			return counts, err
		}
		*count = n
	}

	return counts, nil
}
