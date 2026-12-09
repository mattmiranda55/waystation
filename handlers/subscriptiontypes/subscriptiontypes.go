package subscriptiontypes

import (
	"time"

	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/models"
)

type row struct {
	ID              int64      `json:"id"`
	Name            string     `json:"name"`
	Description     *string    `json:"description"`
	SubscribedCount int        `json:"subscribed_count"`
	OptedOutCount   int        `json:"opted_out_count"`
	CampaignCount   int        `json:"campaign_count"`
	LastSentAt      *time.Time `json:"last_sent_at"`
	CreatedAt       time.Time  `json:"created_at"`
}

func Index(r *web.Request) *web.Response {
	types, err := model.Query[models.SubscriptionType]().OrderBy("name").Get(r)
	if err != nil {
		return web.Fail(err)
	}

	sendable, err := db.Table("contacts").
		WhereRaw("normalized_email not in (select email from suppressions)").
		Count(r)
	if err != nil {
		return web.Fail(err)
	}

	type optOuts struct {
		SubscriptionTypeID int64
		Count              int
	}
	counts, err := db.Select[optOuts](r, `
		select subscription_type_id, count(*)::int as count
		from contact_subscriptions
		join contacts on contacts.id = contact_subscriptions.contact_id
		where not subscribed and contacts.normalized_email not in (select email from suppressions)
		group by subscription_type_id`)
	if err != nil {
		return web.Fail(err)
	}
	optedOut := map[int64]int{}
	for _, count := range counts {
		optedOut[count.SubscriptionTypeID] = count.Count
	}

	rows := make([]row, len(types))
	for i, subscriptionType := range types {
		rows[i] = row{
			ID:              subscriptionType.ID,
			Name:            subscriptionType.Name,
			Description:     subscriptionType.Description,
			SubscribedCount: sendable - optedOut[subscriptionType.ID],
			OptedOutCount:   optedOut[subscriptionType.ID],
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
