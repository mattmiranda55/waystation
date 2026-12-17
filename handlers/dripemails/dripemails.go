// Package dripemails adds, changes and removes the emails in a drip campaign.
package dripemails

import (
	"context"

	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/queue"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions"
	"app/models"
)

type EmailForm struct {
	DelayAmount int              `json:"delay_amount"`
	DelayUnit   models.DelayUnit `json:"delay_unit"`
	Before      bool             `json:"before"`
	Subject     string           `json:"subject"`
	Preheader   string           `json:"preheader"`
	TemplateID  *int64           `json:"template_id"`

	Condition         *models.SegmentRules   `json:"condition"`
	VariantKind       models.DripVariantKind `json:"variant_kind"`
	VariantSubject    string                 `json:"variant_subject"`
	VariantPreheader  string                 `json:"variant_preheader"`
	VariantTemplateID *int64                 `json:"variant_template_id"`
}

func (f *EmailForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.DelayAmount, rule.Min(0).Message("Enter 0 or more."), rule.Max(3650)),
		rule.Field(&f.DelayUnit, rule.Required, rule.In(models.Hours, models.Days, models.Weeks)),
		rule.Field(&f.Subject, rule.Message(rule.Required, "Add a subject line."), rule.Max(255)),
		rule.Field(&f.Preheader, rule.Max(255)),
		rule.Field(&f.TemplateID, rule.Exists("templates", "id").Message("Choose a template.")),
		rule.Field(&f.VariantKind, rule.In(models.WholeEmailVariant, models.SectionsVariant)),
		rule.Field(&f.VariantSubject, rule.Max(255)),
		rule.Field(&f.VariantPreheader, rule.Max(255)),
		rule.Field(&f.VariantTemplateID, rule.Exists("templates", "id").Message("Choose a template.")),
	)
}

func (f *EmailForm) condition() *db.JSON[models.SegmentRules] {
	if f.Condition == nil {
		return nil
	}

	return new(db.NewJSON(*f.Condition))
}

func (f *EmailForm) values(drip *models.DripCampaign) db.Values {
	minutes := models.DelayMinutes(f.DelayAmount, f.DelayUnit)
	if f.Before && drip.StartType != models.AfterJoining {
		minutes = -minutes
	}

	return db.Values{
		"delay_amount":        f.DelayAmount,
		"delay_unit":          string(f.DelayUnit),
		"delay_minutes":       minutes,
		"subject":             f.Subject,
		"preheader":           f.Preheader,
		"template_id":         f.TemplateID,
		"condition":           f.condition(),
		"variant_kind":        string(f.VariantKind),
		"variant_subject":     f.VariantSubject,
		"variant_preheader":   f.VariantPreheader,
		"variant_template_id": f.VariantTemplateID,
	}
}

func Store(r *web.Request) *web.Response {
	drip, form, failed := load(r)
	if failed != nil {
		return failed
	}

	values := form.values(&drip)
	email := models.DripEmail{
		DripCampaignID:    drip.ID,
		DelayAmount:       form.DelayAmount,
		DelayUnit:         form.DelayUnit,
		DelayMinutes:      values["delay_minutes"].(int),
		Subject:           form.Subject,
		Preheader:         form.Preheader,
		TemplateID:        form.TemplateID,
		Condition:         form.condition(),
		VariantKind:       form.VariantKind,
		VariantSubject:    form.VariantSubject,
		VariantPreheader:  form.VariantPreheader,
		VariantTemplateID: form.VariantTemplateID,
	}

	return save(r, &drip, "Email added", func(ctx context.Context) error {
		return model.Create(ctx, &email)
	})
}

func Update(r *web.Request) *web.Response {
	drip, form, failed := load(r)
	if failed != nil {
		return failed
	}
	email, err := model.Query[models.DripEmail]().WhereEq("drip_campaign_id", drip.ID).FromRoute(r, "email")
	if err != nil {
		return web.Fail(err)
	}

	return save(r, &drip, "Email saved", func(ctx context.Context) error {
		return model.Update(ctx, &email, form.values(&drip))
	})
}

func Destroy(r *web.Request) *web.Response {
	drip, err := model.FromRoute[models.DripCampaign](r, "drip_campaign")
	if err != nil {
		return web.Fail(err)
	}
	if drip.Status == models.DripArchived {
		return web.Invalid("email", "This drip campaign is archived, so it can't be changed.")
	}
	if drip.Locked {
		return web.Invalid("email", "This drip campaign is locked. Unlock it to make changes.")
	}
	email, err := model.Query[models.DripEmail]().WhereEq("drip_campaign_id", drip.ID).FromRoute(r, "email")
	if err != nil {
		return web.Fail(err)
	}

	return save(r, &drip, "Email removed", func(ctx context.Context) error {
		return model.Delete(ctx, &email)
	})
}

func load(r *web.Request) (models.DripCampaign, *EmailForm, *web.Response) {
	drip, err := model.FromRoute[models.DripCampaign](r, "drip_campaign")
	if err != nil {
		return drip, nil, web.Fail(err)
	}
	if drip.Status == models.DripArchived {
		return drip, nil, web.Invalid("subject", "This drip campaign is archived, so it can't be changed.")
	}
	if drip.Locked {
		return drip, nil, web.Invalid("subject", "This drip campaign is locked. Unlock it to make changes.")
	}
	form, err := r.Validate[EmailForm]()
	if err != nil {
		return drip, nil, web.Fail(err)
	}
	if form.Condition == nil {
		form.VariantKind = models.WholeEmailVariant
	}
	if form.Condition == nil || form.VariantKind == models.SectionsVariant {
		form.VariantSubject, form.VariantPreheader, form.VariantTemplateID = "", "", nil
	}
	if form.Condition != nil {
		fields, err := actions.SegmentFields(r)
		if err != nil {
			return drip, nil, web.Fail(err)
		}
		if err := actions.CheckDripCondition(*form.Condition, fields); err != nil {
			return drip, nil, web.Fail(err)
		}
		if form.VariantKind == "" {
			return drip, nil, web.Invalid("variant_kind", "Choose what contacts who match get.")
		}
		if form.VariantKind == models.WholeEmailVariant && form.VariantSubject == "" {
			return drip, nil, web.Invalid("variant_subject", "Add a subject line.")
		}
	}

	return drip, &form, nil
}

// save applies the change and, once the drip campaign is under way, reworks when each contact's next email is due.
func save(r *web.Request, drip *models.DripCampaign, title string, change func(context.Context) error) *web.Response {
	err := db.Transaction(r, func(ctx context.Context) error {
		if err := change(ctx); err != nil {
			return err
		}
		if err := model.Update(ctx, drip, db.Values{"updated_by_id": models.CurrentUser(r).ID}); err != nil {
			return err
		}
		if drip.Status == models.DripDraft {
			return nil
		}

		return db.AfterCommit(ctx, func(ctx context.Context) error {
			_, err := queue.Dispatch(ctx, actions.RescheduleDrip{DripCampaignID: drip.ID})
			return err
		})
	})
	if err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", map[string]string{"title": title, "color": "success"})

	return web.Back()
}
