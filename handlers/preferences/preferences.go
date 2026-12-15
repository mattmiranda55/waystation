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
	reader, err := actions.ReaderByToken(r, r.PathValue("token"))
	if err != nil {
		return web.Fail(err)
	}

	types := []actions.Subscription{}
	if reader.Contact != nil {
		types, err = actions.Subscriptions(r, reader.Contact)
		if err != nil {
			return web.Fail(err)
		}
	}

	suppression, err := actions.FindSuppression(r, reader.Email)
	if err != nil {
		return web.Fail(err)
	}

	return render(r, &reader.Token, reader.Email, types, suppression != nil && suppression.Reason == models.Unsubscribed)
}

type Choices struct {
	Subscriptions map[string]bool `json:"subscriptions"`
}

func Update(r *web.Request) *web.Response {
	reader, err := actions.ReaderByToken(r, r.PathValue("token"))
	if err != nil {
		return web.Fail(err)
	}

	var form Choices
	if err := r.BindInto(&form); err != nil {
		return web.Fail(err)
	}

	if reader.Contact == nil {
		return web.Invalid("subscriptions", "This link can only manage email for the original address. Reload this page.")
	}
	choices := map[int64]bool{}
	for id, subscribed := range form.Subscriptions {
		typeID, err := strconv.ParseInt(id, 10, 64)
		if err != nil {
			return web.Invalid("subscriptions", "Choose from the email types listed.")
		}
		choices[typeID] = subscribed
	}
	if err := actions.SetPreferences(r, reader, choices); err != nil {
		return web.Fail(err)
	}

	return web.Back()
}

// Preview uses the install's policy for contacts without saved choices.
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
