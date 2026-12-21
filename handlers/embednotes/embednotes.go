// Package embednotes adds notes to a contact from an embedded contact view.
package embednotes

import (
	"fmt"

	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/actions"
	"app/handlers/contactnotes"
	"app/models"
)

func Store(r *web.Request) *web.Response {
	user := models.CurrentUser(r)
	if user == nil {
		return web.Fail(&actions.EmbedRefusal{Message: "Read-only views can't add notes."})
	}
	contact, err := model.FromRoute[models.Contact](r, "contact")
	if err != nil {
		return web.Fail(err)
	}
	form, err := r.Validate[contactnotes.NewNote]()
	if err != nil {
		return web.Fail(err)
	}

	if _, err := actions.AddNote(r, &contact, user, form.Body); err != nil {
		return web.Fail(err)
	}

	// Embedded views send no Referer, so this names the page to go back to.
	return web.Redirect(fmt.Sprintf("/embed/contacts/%d", contact.ID))
}
