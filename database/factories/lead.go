package factories

import (
	"time"

	"go.laravel.com/db"
	"go.laravel.com/factory"

	"app/models"
)

var LeadSource = factory.New(func(fake *factory.Faker) models.LeadSource {
	return models.LeadSource{Name: fake.Company(), Kind: models.APISource}
})

// LeadKey gives an API source the key it signs in with.
func LeadKey(key string) func(*factory.Faker, *models.LeadSource) {
	return func(_ *factory.Faker, source *models.LeadSource) {
		source.KeyHash, source.KeyHint = new(models.HashToken(key)), new(key[:8])
	}
}

var Lead = factory.New(func(fake *factory.Faker) models.InboundLead {
	return models.InboundLead{
		Routing:    models.RoutedFallback,
		Fields:     db.NewJSON([]models.LeadField{{Label: "Message", Value: fake.Sentence()}}),
		ReceivedAt: fake.Past(24 * time.Hour),
	}
}).For("contact", Contact).For("lead_source", LeadSource)

var Form = factory.New(func(fake *factory.Faker) models.Form {
	return models.Form{
		Name:   fake.Sentence(),
		Kind:   models.FormSource,
		Status: models.ActiveForm,
		Fields: db.NewJSON([]models.FormField{
			{Key: "email", Label: "Work email", Required: true},
			{Key: "first_name", Label: "First name"},
		}),
		Subscriptions:  db.NewJSON([]models.FormSubscription{}),
		LifecycleStage: models.Lead,
		AfterSubmit:    "message",
		SuccessMessage: "Thanks.",
		SubmitLabel:    "Send",
		AllowedDomains: db.NewJSON([]string{}),
	}
}).For("created_by", User)
