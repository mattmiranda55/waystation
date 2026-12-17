// Package salestemplates is the bank of sequence emails and each rep's private templates.
package salestemplates

import (
	"cmp"
	"context"
	"fmt"
	"slices"
	"strings"
	"time"

	"go.laravel.com/auth"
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
	View          string `json:"view"`
	Search        string `json:"search"`
	Contact       int64  `json:"contact"`
	ContactSearch string `json:"contact_search"`
}

func (f *Filters) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.View, rule.In("bank", "mine")))
}

type row struct {
	ID          int64                       `json:"id"`
	Name        string                      `json:"name"`
	Subject     string                      `json:"subject"`
	Owner       *props.Ref                  `json:"owner"`
	Shared      bool                        `json:"shared"`
	Version     *int                        `json:"version"`
	Unpublished bool                        `json:"unpublished"`
	Tags        []string                    `json:"tags"`
	HasRules    bool                        `json:"has_rules"`
	UpdatedAt   time.Time                   `json:"updated_at"`
	CanEdit     bool                        `json:"can_edit"`
	Match       *actions.SalesTemplateMatch `json:"match"`
}

// published keeps templates that have at least one version.
func published(q *model.Builder[models.SalesTemplate]) *model.Builder[models.SalesTemplate] {
	return q.WhereExists(db.Table("sales_template_versions").WhereColumn("sales_template_versions.sales_template_id", "=", "sales_templates.id"))
}

func Index(r *web.Request) *web.Response {
	filters := Filters{View: "bank"}
	if err := r.QueryInto(&filters); err != nil {
		return web.Fail(err)
	}
	user := models.CurrentUser(r)

	bank := published(model.Query[models.SalesTemplate]().WhereEq("shared", true))
	mine := model.Query[models.SalesTemplate]().WhereEq("owner_id", user.ID)
	bankCount, err := bank.Count(r)
	if err != nil {
		return web.Fail(err)
	}
	mineCount, err := mine.Count(r)
	if err != nil {
		return web.Fail(err)
	}

	query := bank
	if filters.View == "mine" {
		query = mine
	}
	if search := strings.TrimSpace(filters.Search); search != "" {
		pattern := "%" + search + "%"
		query = query.WhereGroup(func(q *model.Builder[models.SalesTemplate]) *model.Builder[models.SalesTemplate] {
			return q.WhereLike("name", pattern, false).OrWhereLike("draft_subject", pattern, false)
		})
	}
	templates, err := query.With("owner", "tags").OrderBy("name").Get(r)
	if err != nil {
		return web.Fail(err)
	}

	rows, err := rowsFor(r, user, templates)
	if err != nil {
		return web.Fail(err)
	}

	var contact *props.Ref
	if filters.Contact != 0 {
		found, err := model.Find[models.Contact](r, filters.Contact)
		if err != nil {
			return web.Fail(err)
		}
		contact = &props.Ref{ID: found.ID, Name: found.DisplayName()}
		matches, err := actions.MatchSalesTemplates(r, templates, found.ID, time.Now())
		if err != nil {
			return web.Fail(err)
		}
		for i := range rows {
			if match, ok := matches[rows[i].ID]; ok {
				rows[i].Match = &match
			}
		}
		slices.SortStableFunc(rows, func(a, b row) int {
			return cmp.Compare(score(b), score(a))
		})
	}

	canCreateShared, err := auth.Allows(r, user, models.CreateSharedSalesTemplate)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("SalesTemplates/Index", inertia.Props{
		"filters":         filters,
		"counts":          map[string]int{"bank": bankCount, "mine": mineCount},
		"templates":       rows,
		"contact":         contact,
		"canCreateShared": canCreateShared,
		"contactOptions": inertia.Optional(func(ctx context.Context) ([]map[string]any, error) {
			return contactOptions(ctx, filters.ContactSearch)
		}),
	})
}

func score(row row) int {
	if row.Match == nil {
		return 0
	}

	return row.Match.Score()
}

func rowsFor(ctx context.Context, user *models.User, templates []models.SalesTemplate) ([]row, error) {
	ids := make([]int64, len(templates))
	for i, template := range templates {
		ids[i] = template.ID
	}
	versions, err := model.Query[models.SalesTemplateVersion]().WhereIn("sales_template_id", ids).OrderBy("number").Get(ctx)
	if err != nil {
		return nil, err
	}
	latest := map[int64]models.SalesTemplateVersion{}
	for _, version := range versions {
		latest[version.SalesTemplateID] = version
	}

	rows := make([]row, len(templates))
	for i, template := range templates {
		canEdit, err := auth.Allows(ctx, user, models.UpdateSalesTemplate(&template))
		if err != nil {
			return nil, err
		}
		tags := make([]string, len(template.Tags))
		for j, tag := range template.Tags {
			tags[j] = tag.Name
		}
		rows[i] = row{
			ID:          template.ID,
			Name:        DisplayName(template.Name),
			Subject:     template.DraftSubject,
			Owner:       props.UserRef(template.Owner),
			Shared:      template.Shared,
			Unpublished: true,
			Tags:        tags,
			HasRules:    template.Rules != nil && len(template.Rules.V.Groups) > 0,
			UpdatedAt:   template.UpdatedAt,
			CanEdit:     canEdit,
		}
		if version, ok := latest[template.ID]; ok {
			rows[i].Version = &version.Number
			rows[i].Unpublished = version.Subject != template.DraftSubject || version.Body != template.DraftBody
			if template.OwnerID != user.ID && !canEdit {
				rows[i].Subject = version.Subject
			}
		}
	}

	return rows, nil
}

func contactOptions(ctx context.Context, search string) ([]map[string]any, error) {
	q := model.Query[models.Contact]().OrderBy("sort_name").Limit(20)
	if search = strings.TrimSpace(search); search != "" {
		pattern := "%" + search + "%"
		q = q.WhereGroup(func(q *model.Builder[models.Contact]) *model.Builder[models.Contact] {
			return q.WhereLike("name", pattern, false).OrWhereLike("email", pattern, false)
		})
	}
	contacts, err := q.Get(ctx)
	if err != nil {
		return nil, err
	}
	options := make([]map[string]any, len(contacts))
	for i, contact := range contacts {
		options[i] = map[string]any{"id": contact.ID, "name": contact.DisplayName(), "email": contact.Email}
	}

	return options, nil
}

type NewTemplate struct {
	Shared bool `json:"shared"`
}

func (f *NewTemplate) Rules() validation.Rules {
	return validation.For(f)
}

// Store starts an empty template and opens the editor. Only admins and managers start one in the bank.
func Store(r *web.Request) *web.Response {
	form, err := r.Validate[NewTemplate]()
	if err != nil {
		return web.Fail(err)
	}
	user := models.CurrentUser(r)
	template := models.SalesTemplate{OwnerID: user.ID}
	if form.Shared {
		if err := auth.Authorize(r, models.CreateSharedSalesTemplate); err != nil {
			return web.Fail(err)
		}
		now := time.Now()
		template.Shared = true
		template.SharedAt = &now
	}
	if err := model.Create(r, &template); err != nil {
		return web.Fail(err)
	}

	return web.Redirect(fmt.Sprintf("/sales-templates/%d/edit", template.ID))
}

// Find loads a template the current user may see.
func Find(r *web.Request) (models.SalesTemplate, error) {
	template, err := model.Query[models.SalesTemplate]().With("owner", "tags").FromRoute(r, "sales_template")
	if err != nil {
		return template, err
	}

	return template, auth.Authorize(r, models.ViewSalesTemplate(&template))
}

func Show(r *web.Request) *web.Response {
	template, err := Find(r)
	if err != nil {
		return web.Fail(err)
	}
	canEdit, err := auth.Allows(r, models.CurrentUser(r), models.UpdateSalesTemplate(&template))
	if err != nil {
		return web.Fail(err)
	}
	if canEdit {
		return web.Redirect(fmt.Sprintf("/sales-templates/%d/edit", template.ID))
	}
	versions, err := versionRows(r, template.ID)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("SalesTemplates/Show", inertia.Props{
		"template": summary(&template),
		"versions": versions,
	})
}

func Edit(r *web.Request) *web.Response {
	template, err := Find(r)
	if err != nil {
		return web.Fail(err)
	}
	if err := auth.Authorize(r, models.UpdateSalesTemplate(&template)); err != nil {
		return web.Fail(err)
	}
	versions, err := versionRows(r, template.ID)
	if err != nil {
		return web.Fail(err)
	}
	tags, err := model.Query[models.Tag]().OrderBy("normalized_name").Get(r)
	if err != nil {
		return web.Fail(err)
	}
	tagOptions := make([]props.Ref, len(tags))
	for i, tag := range tags {
		tagOptions[i] = props.Ref{ID: tag.ID, Name: tag.Name}
	}
	fields, err := actions.SegmentFields(r)
	if err != nil {
		return web.Fail(err)
	}
	mergeFields, err := actions.SequenceMergeFields(r)
	if err != nil {
		return web.Fail(err)
	}
	tagIDs := make([]int64, len(template.Tags))
	for i, tag := range template.Tags {
		tagIDs[i] = tag.ID
	}
	var rules *models.SegmentRules
	if template.Rules != nil {
		rules = &template.Rules.V
	}

	return inertia.Render("SalesTemplates/Edit", inertia.Props{
		"template": summary(&template),
		"draft": map[string]any{
			"name":    template.Name,
			"subject": template.DraftSubject,
			"body":    template.DraftBody,
			"tag_ids": tagIDs,
			"rules":   rules,
		},
		"versions":    versions,
		"tags":        tagOptions,
		"fields":      fields,
		"mergeFields": mergeFields,
	})
}

func Update(r *web.Request) *web.Response {
	template, err := Find(r)
	if err != nil {
		return web.Fail(err)
	}
	if err := auth.Authorize(r, models.UpdateSalesTemplate(&template)); err != nil {
		return web.Fail(err)
	}
	form, err := r.Validate[actions.SalesTemplateDraft]()
	if err != nil {
		return web.Fail(err)
	}
	if err := actions.SaveSalesTemplateDraft(r, &template, &form); err != nil {
		return web.Fail(err)
	}
	inertia.Flash(r, "toast", map[string]string{"title": "Draft saved", "color": "success"})

	return web.Back()
}

// Destroy deletes a private template. Templates in the bank stay, since sequences may send them.
func Destroy(r *web.Request) *web.Response {
	template, err := Find(r)
	if err != nil {
		return web.Fail(err)
	}
	if err := auth.Authorize(r, models.UpdateSalesTemplate(&template)); err != nil {
		return web.Fail(err)
	}
	if template.Shared {
		return web.Fail(&web.InputError{Fields: validation.Errors{{Field: "template", Messages: []string{"Templates in the bank can't be deleted."}}}})
	}
	if err := model.Delete(r, &template); err != nil {
		return web.Fail(err)
	}
	inertia.Flash(r, "toast", map[string]string{"title": "Deleted " + DisplayName(template.Name)})

	return web.Redirect("/sales-templates?view=mine")
}

func summary(template *models.SalesTemplate) map[string]any {
	tags := make([]string, len(template.Tags))
	for i, tag := range template.Tags {
		tags[i] = tag.Name
	}

	return map[string]any{
		"id":        template.ID,
		"name":      DisplayName(template.Name),
		"shared":    template.Shared,
		"owner":     props.UserRef(template.Owner),
		"tags":      tags,
		"has_rules": template.Rules != nil && len(template.Rules.V.Groups) > 0,
	}
}

type versionRow struct {
	Number      int        `json:"number"`
	Subject     string     `json:"subject"`
	Body        string     `json:"body"`
	PublishedBy *props.Ref `json:"published_by"`
	CreatedAt   time.Time  `json:"created_at"`
	Sent        int        `json:"sent"`
	Replied     int        `json:"replied"`
}

func versionRows(ctx context.Context, templateID int64) ([]versionRow, error) {
	versions, err := model.Query[models.SalesTemplateVersion]().With("published_by").
		WhereEq("sales_template_id", templateID).OrderByDesc("number").Get(ctx)
	if err != nil {
		return nil, err
	}
	rows := make([]versionRow, len(versions))
	for i, version := range versions {
		rows[i] = versionRow{
			Number:      version.Number,
			Subject:     version.Subject,
			Body:        version.Body,
			PublishedBy: props.UserRef(version.PublishedBy),
			CreatedAt:   version.CreatedAt,
		}
		sent := func() *db.Query {
			return db.Table("sequence_messages").WhereEq("sales_template_id", templateID).WhereEq("template_version", version.Number)
		}
		if rows[i].Sent, err = sent().Count(ctx); err != nil {
			return nil, err
		}
		if rows[i].Replied, err = sent().WhereNotNull("replied_at").Count(ctx); err != nil {
			return nil, err
		}
	}

	return rows, nil
}

func DisplayName(name string) string {
	if name == "" {
		return "Untitled template"
	}

	return name
}
