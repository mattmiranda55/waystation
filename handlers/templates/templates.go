package templates

import (
	"fmt"
	"strings"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions"
	"app/models"
	"app/support/props"
)

type Filters struct {
	Search string `json:"search"`
}

type row struct {
	ID              int64      `json:"id"`
	Name            string     `json:"name"`
	Subject         string     `json:"subject"`
	HasTextPart     bool       `json:"has_text_part"`
	BroadcastsCount int        `json:"broadcasts_count"`
	UpdatedAt       time.Time  `json:"updated_at"`
	UpdatedBy       *props.Ref `json:"updated_by"`
}

func Index(r *web.Request) *web.Response {
	var filters Filters
	if err := r.QueryInto(&filters); err != nil {
		return web.Fail(err)
	}

	query := model.Query[models.Template]().With("updated_by").WithCount("broadcasts").OrderByDesc("updated_at")
	if search := strings.TrimSpace(filters.Search); search != "" {
		pattern := "%" + search + "%"
		query = query.WhereGroup(func(q *model.Builder[models.Template]) *model.Builder[models.Template] {
			return q.WhereLike("name", pattern, false).OrWhereLike("subject", pattern, false)
		})
	}

	templates, err := query.Get(r)
	if err != nil {
		return web.Fail(err)
	}

	rows := make([]row, len(templates))
	for i, template := range templates {
		rows[i] = row{
			ID:              template.ID,
			Name:            template.Name,
			Subject:         template.Subject,
			HasTextPart:     strings.TrimSpace(template.Text) != "",
			BroadcastsCount: *template.BroadcastsCount,
			UpdatedAt:       template.UpdatedAt,
			UpdatedBy:       props.UserRef(template.UpdatedBy),
		}
	}

	return inertia.Render("Templates/Index", inertia.Props{"filters": filters, "templates": rows})
}

func Create(r *web.Request) *web.Response {
	return edit(r, &models.Template{HTML: starterHTML, Text: starterText})
}

func Edit(r *web.Request) *web.Response {
	template, err := model.Query[models.Template]().With("updated_by").FromRoute(r, "template")
	if err != nil {
		return web.Fail(err)
	}

	return edit(r, &template)
}

type TemplateForm struct {
	Name    string  `json:"name"`
	Subject *string `json:"subject"`
	HTML    *string `json:"html"`
	Text    *string `json:"text"`
}

func (f *TemplateForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Name, rule.Message(rule.Required, "Give the template a name."), rule.Max(255)),
		rule.Field(&f.Subject, rule.Max(255)),
		rule.Field(&f.HTML, rule.Max(1_000_000)),
		rule.Field(&f.Text, rule.Max(1_000_000)),
	)
}

func (f *TemplateForm) values(user *models.User) db.Values {
	return db.Values{
		"name":          f.Name,
		"subject":       text(f.Subject),
		"html":          text(f.HTML),
		"text":          text(f.Text),
		"updated_by_id": user.ID,
	}
}

func Store(r *web.Request) *web.Response {
	form, err := validate(r)
	if err != nil {
		return web.Fail(err)
	}

	user := models.CurrentUser(r)
	template := models.Template{
		Name:        form.Name,
		Subject:     text(form.Subject),
		HTML:        text(form.HTML),
		Text:        text(form.Text),
		UpdatedByID: &user.ID,
	}
	if err := model.Create(r, &template); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", map[string]string{"title": "Template saved", "color": "success"})

	return web.Redirect(fmt.Sprintf("/templates/%d/edit", template.ID))
}

func Update(r *web.Request) *web.Response {
	template, err := model.FromRoute[models.Template](r, "template")
	if err != nil {
		return web.Fail(err)
	}

	form, err := validate(r)
	if err != nil {
		return web.Fail(err)
	}

	if err := model.Update(r, &template, form.values(models.CurrentUser(r))); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", map[string]string{"title": "Template saved", "color": "success"})

	return web.Back()
}

func Destroy(r *web.Request) *web.Response {
	template, err := model.FromRoute[models.Template](r, "template")
	if err != nil {
		return web.Fail(err)
	}

	inBroadcasts, err := db.Table("broadcasts").WhereEq("template_id", template.ID).Exists(r)
	if err != nil {
		return web.Fail(err)
	}
	inDrips, err := db.Table("drip_emails").WhereEq("template_id", template.ID).OrWhereEq("variant_template_id", template.ID).Exists(r)
	if err != nil {
		return web.Fail(err)
	}
	if inBroadcasts || inDrips {
		users := "broadcasts"
		if !inBroadcasts {
			users = "drip campaigns"
		}
		inertia.Flash(r, "toast", map[string]string{
			"title":       template.Name + " is used by " + users,
			"description": "Duplicate it to make a version you can change, or remove it from those " + users + " first.",
			"color":       "error",
		})

		return web.Back()
	}

	if err := model.Delete(r, &template); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", map[string]string{"title": "Deleted " + template.Name})

	return web.Redirect("/templates")
}

func validate(r *web.Request) (TemplateForm, error) {
	form, err := r.Validate[TemplateForm]()
	if err != nil {
		return form, err
	}

	if err := actions.SendyTags(r, form.Subject, form.HTML, form.Text); err != nil {
		return form, err
	}
	fields, err := actions.MergeFields(r)
	if err != nil {
		return form, err
	}
	if unknown := actions.UnknownMergeTags(fields, text(form.Subject), text(form.HTML), text(form.Text)); len(unknown) > 0 {
		return form, actions.Invalid("html", fmt.Sprintf("{{%s}} isn't a merge field. Pick one from Insert merge field.", unknown[0]))
	}
	if problem := actions.SectionProblem(text(form.HTML)); problem != "" {
		return form, actions.Invalid("html", problem)
	}
	if problem := actions.SectionHTMLProblem(text(form.HTML)); problem != "" {
		return form, actions.Invalid("html", problem)
	}
	if problem := actions.SectionProblem(text(form.Text)); problem != "" {
		return form, actions.Invalid("html", "In the plain-text version: "+problem)
	}

	return form, nil
}

func edit(r *web.Request, template *models.Template) *web.Response {
	fields, err := actions.MergeFields(r)
	if err != nil {
		return web.Fail(err)
	}
	for i, field := range fields {
		if field.Key == "email.subject" {
			fields[i].Sample = template.Subject
		}
	}

	var id *int64
	var updatedAt *time.Time
	type activeBroadcast struct {
		ID     int64                  `json:"id"`
		Name   string                 `json:"name"`
		Status models.BroadcastStatus `json:"status"`
	}
	broadcastsCount := 0
	active := []activeBroadcast{}
	if template.ID != 0 {
		id, updatedAt = &template.ID, &template.UpdatedAt

		count, err := db.Table("broadcasts").WhereEq("template_id", template.ID).Count(r)
		if err != nil {
			return web.Fail(err)
		}
		broadcastsCount = int(count)

		active, err = db.Table("broadcasts").
			Select("id", "name", "status").
			WhereEq("template_id", template.ID).
			WhereEq("status", models.BroadcastDraft).
			OrderBy("name").
			Get[activeBroadcast](r)
		if err != nil {
			return web.Fail(err)
		}
	}

	return inertia.Render("Templates/Edit", inertia.Props{
		"template": map[string]any{
			"id":                id,
			"name":              template.Name,
			"subject":           template.Subject,
			"html":              template.HTML,
			"text":              template.Text,
			"broadcasts_count":  broadcastsCount,
			"active_broadcasts": active,
			"updated_at":        updatedAt,
			"updated_by":        props.UserRef(template.UpdatedBy),
		},
		"testRecipients": actions.TestRecipients(models.CurrentUser(r)),
		"mergeFields":    fields,
	})
}

func text(value *string) string {
	if value == nil {
		return ""
	}

	return *value
}

const starterHTML = `<!doctype html>
<html>
<body style="margin:0;font-family:Helvetica,Arial,sans-serif;color:#17191a">
  <div style="max-width:600px;margin:0 auto;padding:32px 24px;font-size:15px;line-height:1.6">
    <p>Hi {{contact.first_name}},</p>
    <p></p>
    <p style="margin-top:40px;font-size:12px;color:#7a807c">
      <a href="{{preferences_url}}" style="color:#7a807c">Email preferences</a> &middot;
      <a href="{{unsubscribe_url}}" style="color:#7a807c">Unsubscribe</a>
    </p>
  </div>
</body>
</html>
`

const starterText = `Hi {{contact.first_name}},



--
Email preferences: {{preferences_url}}
Unsubscribe: {{unsubscribe_url}}
`
