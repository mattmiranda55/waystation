package subscriptiontypes

import (
	"time"

	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions"
	"app/models"
)

type row struct {
	ID              int64      `json:"id"`
	Name            string     `json:"name"`
	Description     *string    `json:"description"`
	SubscribedCount int        `json:"subscribed_count"`
	OptedOutCount   int        `json:"opted_out_count"`
	BroadcastCount  int        `json:"broadcast_count"`
	LastSentAt      *time.Time `json:"last_sent_at"`
	CreatedAt       time.Time  `json:"created_at"`
}

func Index(r *web.Request) *web.Response {
	types, err := model.Query[models.SubscriptionType]().OrderBy("name").Get(r)
	if err != nil {
		return web.Fail(err)
	}

	unsuppressed := db.Table("contacts").Select("id").WhereNull("hidden_at").WhereNotIn("normalized_email", db.Table("suppressions").Select("email"))
	eligible := map[int64]int{}
	optedOut := map[int64]int{}
	broadcasts := map[int64]int{}
	lastSent := map[int64]*time.Time{}
	for _, subscriptionType := range types {
		eligible[subscriptionType.ID], err = db.Table("contacts").Scope(actions.MarketingAudience(subscriptionType.ID)).Count(r)
		if err != nil {
			return web.Fail(err)
		}
		optedOut[subscriptionType.ID], err = db.Table("contact_subscriptions").
			WhereEq("subscription_type_id", subscriptionType.ID).
			WhereEq("subscribed", false).
			WhereIn("contact_id", unsuppressed).
			Count(r)
		if err != nil {
			return web.Fail(err)
		}

		started := model.Query[models.Broadcast]().WhereEq("subscription_type_id", subscriptionType.ID).WhereNotNull("started_at")
		broadcasts[subscriptionType.ID], err = started.Count(r)
		if err != nil {
			return web.Fail(err)
		}
		if broadcasts[subscriptionType.ID] > 0 {
			latest, err := started.OrderByDesc("started_at").First(r)
			if err != nil {
				return web.Fail(err)
			}
			lastSent[subscriptionType.ID] = latest.StartedAt
		}
	}

	rows := make([]row, len(types))
	for i, subscriptionType := range types {
		rows[i] = row{
			ID:              subscriptionType.ID,
			Name:            subscriptionType.Name,
			Description:     subscriptionType.Description,
			SubscribedCount: eligible[subscriptionType.ID],
			OptedOutCount:   optedOut[subscriptionType.ID],
			BroadcastCount:  broadcasts[subscriptionType.ID],
			LastSentAt:      lastSent[subscriptionType.ID],
			CreatedAt:       subscriptionType.CreatedAt,
		}
	}

	unsubscribed, err := db.Table("suppressions").WhereEq("reason", models.Unsubscribed).Count(r)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Settings/SubscriptionTypes", inertia.Props{
		"subscriptionTypes":   rows,
		"unsubscribedFromAll": unsubscribed,
	})
}

type TypeForm struct {
	Name        string  `json:"name"`
	Description *string `json:"description"`
}

func (f *TypeForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Name, rule.Message(rule.Required, "Enter a name contacts will recognize."), rule.Max(255)),
		rule.Field(&f.Description, rule.Max(1000)),
	)
}

func Store(r *web.Request) *web.Response {
	form, err := r.Validate[TypeForm]()
	if err != nil {
		return web.Fail(err)
	}

	subscriptionType := models.SubscriptionType{Name: form.Name, Description: form.Description}
	if err := model.Create(r, &subscriptionType); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", map[string]string{"title": subscriptionType.Name + " created", "color": "success"})

	return web.Back()
}

func Update(r *web.Request) *web.Response {
	subscriptionType, err := model.FromRoute[models.SubscriptionType](r, "subscription_type")
	if err != nil {
		return web.Fail(err)
	}

	form, err := r.Validate[TypeForm]()
	if err != nil {
		return web.Fail(err)
	}

	if err := model.Update(r, &subscriptionType, db.Values{"name": form.Name, "description": form.Description}); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", map[string]string{"title": subscriptionType.Name + " saved", "color": "success"})

	return web.Back()
}

// Destroy deletes a type nothing sends to, along with what contacts chose for it.
func Destroy(r *web.Request) *web.Response {
	subscriptionType, err := model.FromRoute[models.SubscriptionType](r, "subscription_type")
	if err != nil {
		return web.Fail(err)
	}
	reason, err := actions.SubscriptionTypeInUse(r, subscriptionType.ID)
	if err != nil {
		return web.Fail(err)
	}
	if reason != "" {
		inertia.Flash(r, "toast", map[string]string{"title": subscriptionType.Name + " wasn't deleted", "description": reason, "color": "error"})
		return web.Back()
	}
	if err := model.Delete(r, &subscriptionType); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", map[string]string{"title": subscriptionType.Name + " deleted", "color": "neutral"})

	return web.Back()
}
