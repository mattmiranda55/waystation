// Package preferences is the public page where a contact chooses which emails they get.
package preferences

import (
	"strconv"

	"go.laravel.com/inertia"
	"go.laravel.com/web"

	"app/actions"
	"app/models"
)

func Show(r *web.Request) *web.Response {
	recipient, err := actions.RecipientByToken(r, r.PathValue("token"))
	if err != nil {
		return web.Fail(err)
	}

	types := []actions.Subscription{}
	if recipient.Contact != nil {
		types, err = actions.Subscriptions(r, recipient.Contact)
		if err != nil {
			return web.Fail(err)
		}
	}

	suppression, err := actions.FindSuppression(r, recipient.Email)
	if err != nil {
		return web.Fail(err)
	}

	return render(r, &recipient.Token, recipient.Email, types, suppression != nil && suppression.Reason == models.Unsubscribed)
}

type Choices struct {
	Subscriptions map[string]bool `json:"subscriptions"`
}

func Update(r *web.Request) *web.Response {
	recipient, err := actions.RecipientByToken(r, r.PathValue("token"))
	if err != nil {
		return web.Fail(err)
	}

	var form Choices
	if err := r.BindInto(&form); err != nil {
		return web.Fail(err)
	}

	if recipient.Contact != nil {
		choices := map[int64]bool{}
		for id, subscribed := range form.Subscriptions {
			typeID, err := strconv.ParseInt(id, 10, 64)
			if err != nil {
				return web.Invalid("subscriptions", "Choose from the email types listed.")
			}
			choices[typeID] = subscribed
		}
		if err := actions.SetPreferences(r, recipient.Contact.ID, choices); err != nil {
			return web.Fail(err)
		}
	}

	return web.Back()
}

// Preview shows the preference center as contacts see it, with every type subscribed. Nothing on it saves.
func Preview(r *web.Request) *web.Response {
	types, err := actions.Subscriptions(r, &models.Contact{CreatedAt: models.CurrentUser(r).CreatedAt})
	if err != nil {
		return web.Fail(err)
	}

	return render(r, nil, models.CurrentUser(r).Email, types, false)
}

func render(r *web.Request, token *string, email string, types []actions.Subscription, unsubscribed bool) *web.Response {
	settings, err := models.CurrentSettings(r)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Preferences/Show", inertia.Props{
		"token":               token,
		"organization":        map[string]any{"name": settings.OrganizationName},
		"contact":             map[string]string{"email": email},
		"subscriptionTypes":   types,
		"unsubscribedFromAll": unsubscribed,
	})
}
