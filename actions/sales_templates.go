package actions

import (
	"context"
	"fmt"
	"slices"
	"strings"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"

	"app/models"
)

type SalesTemplateDraft struct {
	Name    string               `json:"name"`
	Subject string               `json:"subject"`
	Body    string               `json:"body"`
	TagIDs  []int64              `json:"tag_ids"`
	Match   *models.SegmentRules `json:"rules"`
}

func (f *SalesTemplateDraft) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Name, rule.Message(rule.Required, "Give the template a name."), rule.Max(255)),
		rule.Field(&f.Subject, rule.Max(998)),
		rule.Field(&f.Body, rule.Max(100_000)),
	)
}

// SaveSalesTemplateDraft stores the edits. Subject and body go to the draft and reach sequences only when published.
func SaveSalesTemplateDraft(ctx context.Context, template *models.SalesTemplate, form *SalesTemplateDraft) error {
	var rules *db.JSON[models.SegmentRules]
	if form.Match != nil && len(form.Match.Groups) > 0 {
		fields, err := SegmentFields(ctx)
		if err != nil {
			return err
		}
		if err := checkRulesUnder("rules", *form.Match, fields); err != nil {
			return err
		}
		rules = new(db.NewJSON(*form.Match))
	}
	tagIDs := slices.Compact(slices.Sorted(slices.Values(form.TagIDs)))
	if len(tagIDs) > 0 {
		found, err := db.Table("tags").WhereIn("id", tagIDs).Count(ctx)
		if err != nil {
			return err
		}
		if found != len(tagIDs) {
			return invalid("tag_ids", "One of these tags was deleted. Pick the tags again.")
		}
	}

	return db.Transaction(ctx, func(tx context.Context) error {
		err := model.Update(tx, template, db.Values{
			"name":          strings.TrimSpace(form.Name),
			"draft_subject": form.Subject,
			"draft_body":    form.Body,
			"rules":         rules,
		})
		if err != nil {
			return err
		}
		_, err = model.Sync(tx, template, "tags", tagIDs)
		return err
	})
}

func LatestSalesTemplateVersion(ctx context.Context, templateID int64) (*models.SalesTemplateVersion, error) {
	version, err := model.Query[models.SalesTemplateVersion]().WhereEq("sales_template_id", templateID).OrderByDesc("number").First(ctx)
	if db.IsNotFound(err) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}

	return &version, nil
}

// PublishSalesTemplate makes the draft the next version.
func PublishSalesTemplate(ctx context.Context, template *models.SalesTemplate, user *models.User, now time.Time) (*models.SalesTemplateVersion, error) {
	if strings.TrimSpace(template.DraftSubject) == "" {
		return nil, invalid("subject", "Add a subject before publishing.")
	}
	if strings.TrimSpace(template.DraftBody) == "" {
		return nil, invalid("body", "Write the message before publishing.")
	}

	var version models.SalesTemplateVersion
	err := db.Transaction(ctx, func(tx context.Context) error {
		latest, err := LatestSalesTemplateVersion(tx, template.ID)
		if err != nil {
			return err
		}
		number := 1
		if latest != nil {
			if latest.Subject == template.DraftSubject && latest.Body == template.DraftBody {
				return invalid("subject", fmt.Sprintf("Nothing changed since version %d.", latest.Number))
			}
			number = latest.Number + 1
		}
		version = models.SalesTemplateVersion{
			SalesTemplateID: template.ID,
			Number:          number,
			Subject:         template.DraftSubject,
			Body:            template.DraftBody,
			PublishedByID:   &user.ID,
			CreatedAt:       now,
		}
		if err := model.Create(tx, &version); err != nil {
			return err
		}
		return model.Update(tx, template, db.Values{"updated_at": now})
	})

	return &version, err
}

// ShareSalesTemplate moves a private template into the bank. Only published templates can be shared, so the bank
// never holds a template a sequence can't send.
func ShareSalesTemplate(ctx context.Context, template *models.SalesTemplate, now time.Time) error {
	if template.Shared {
		return invalid("template", "This template is already in the bank.")
	}
	latest, err := LatestSalesTemplateVersion(ctx, template.ID)
	if err != nil {
		return err
	}
	if latest == nil {
		return invalid("template", "Publish the template before sharing it.")
	}

	return model.Update(ctx, template, db.Values{"shared": true, "shared_at": now})
}

// CopySalesTemplate gives the user a private copy to edit. A copy of someone else's template starts from its
// published version, and a copy of the user's own starts from the draft.
func CopySalesTemplate(ctx context.Context, source *models.SalesTemplate, user *models.User) (*models.SalesTemplate, error) {
	subject, body := source.DraftSubject, source.DraftBody
	if source.OwnerID != user.ID {
		latest, err := LatestSalesTemplateVersion(ctx, source.ID)
		if err != nil {
			return nil, err
		}
		if latest == nil {
			return nil, invalid("template", "This template has nothing published to copy.")
		}
		subject, body = latest.Subject, latest.Body
	}
	tagIDs, err := db.Table("sales_template_tag").WhereEq("sales_template_id", source.ID).Pluck[int64](ctx, "tag_id")
	if err != nil {
		return nil, err
	}

	copied := models.SalesTemplate{
		OwnerID:      user.ID,
		Name:         "Copy of " + source.Name,
		DraftSubject: subject,
		DraftBody:    body,
		Rules:        source.Rules,
		CopiedFromID: &source.ID,
	}
	err = db.Transaction(ctx, func(tx context.Context) error {
		if err := model.Create(tx, &copied); err != nil {
			return err
		}
		if len(tagIDs) == 0 {
			return nil
		}
		return model.Attach(tx, &copied, "tags", tagIDs...)
	})

	return &copied, err
}

// SalesTemplateMatch says why a template is recommended for a contact.
type SalesTemplateMatch struct {
	Tags  []string `json:"tags"`
	Rules bool     `json:"rules"`
}

func (m SalesTemplateMatch) Score() int {
	if m.Rules {
		return len(m.Tags) + 1
	}

	return len(m.Tags)
}

// MatchSalesTemplates finds which templates suit the contact, by shared tags or by field rules the contact meets
// now. Templates that match nothing are left out.
func MatchSalesTemplates(ctx context.Context, templates []models.SalesTemplate, contactID int64, now time.Time) (map[int64]SalesTemplateMatch, error) {
	contactTags, err := db.Table("contact_tag").WhereEq("contact_id", contactID).Pluck[int64](ctx, "tag_id")
	if err != nil {
		return nil, err
	}
	fields, err := SegmentFields(ctx)
	if err != nil {
		return nil, err
	}

	matches := map[int64]SalesTemplateMatch{}
	for _, template := range templates {
		match := SalesTemplateMatch{}
		for _, tag := range template.Tags {
			if slices.Contains(contactTags, tag.ID) {
				match.Tags = append(match.Tags, tag.Name)
			}
		}
		if template.Rules != nil && len(template.Rules.V.Groups) > 0 {
			if _, missing := missingConditionField(template.Rules.V, fields); !missing {
				filter, err := rulesFilter(template.Rules.V, fields, now, dripConditionFilter)
				if err != nil {
					return nil, err
				}
				match.Rules, err = db.Table("contacts").WhereEq("id", contactID).Scope(filter).Exists(ctx)
				if err != nil {
					return nil, err
				}
			}
		}
		if match.Score() > 0 {
			matches[template.ID] = match
		}
	}

	return matches, nil
}
