package actions

import (
	"context"
	"maps"

	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/models"
)

// WebVersion renders the email a broadcast recipient or drip delivery was sent, for reading in a browser. ok is
// false when the token matches nothing that was sent. A drip email is rebuilt from its current template, since
// deliveries don't keep their body.
func WebVersion(ctx context.Context, token string) (body string, ok bool, err error) {
	location, err := InstallLocation(ctx)
	if err != nil {
		return "", false, err
	}

	recipient, err := RecipientByToken(ctx, token)
	if err == nil {
		if recipient.Broadcast.HTML == nil || recipient.SentAt == nil {
			return "", false, nil
		}
		values := RecipientValues(ctx, recipient.Broadcast, &recipient)
		maps.Copy(values, DateValues(recipient.SentAt.In(location)))

		return Merge(*recipient.Broadcast.HTML, values, true), true, nil
	}
	if !db.IsNotFound(err) {
		return "", false, err
	}

	delivery, err := DeliveryByToken(ctx, token)
	if db.IsNotFound(err) {
		return "", false, nil
	}
	if err != nil || delivery.DripEmailID == nil || delivery.SentAt == nil {
		return "", false, err
	}
	email, err := model.Query[models.DripEmail]().With("template", "variant_template").Find(ctx, *delivery.DripEmailID)
	if db.IsNotFound(err) {
		return "", false, nil
	}
	if err != nil {
		return "", false, err
	}
	matched := delivery.Variant != nil && *delivery.Variant == models.MatchedVariant
	template := email.Template
	if matched && email.VariantKind == models.WholeEmailVariant {
		template = email.VariantTemplate
	}
	if template == nil {
		return "", false, nil
	}
	values := marketingValues(ctx, delivery.Contact, delivery.Email, delivery.Subject, delivery.Token)
	maps.Copy(values, DateValues(delivery.SentAt.In(location)))

	return Merge(Sections(template.HTML, matched), values, true), true, nil
}
