package actions

import (
	"context"
	"fmt"
	"strings"

	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/slack"
	"go.laravel.com/urls"

	"app/models"
)

const SlackCommand = "/waystation"

// SlackSearch answers the slash command: a contact by email or name, or a company by domain or name.
func SlackSearch(ctx context.Context, input string) (slack.Message, error) {
	input = strings.TrimSpace(input)
	if input == "" {
		return slack.Message{Text: slack.Markdownf("Add an email, a name or a company to look up, like `%s ana@example.com`.", SlackCommand)}, nil
	}

	if strings.Contains(input, "@") {
		contact, err := model.Query[models.Contact]().WhereEq("normalized_email", models.NormalizeEmail(input)).First(ctx)
		if err == nil {
			return SlackLookup(ctx, &contact, "")
		}
		if !db.IsNotFound(err) {
			return slack.Message{}, err
		}

		return slack.Message{Text: slack.Markdownf("No contact has the email %s.", input)}, nil
	}

	if !strings.Contains(input, " ") && strings.Contains(input, ".") {
		company, err := model.Query[models.Company]().With("owner").WhereEq("domain", strings.ToLower(input)).First(ctx)
		if err == nil {
			return companyLookup(ctx, &company)
		}
		if !db.IsNotFound(err) {
			return slack.Message{}, err
		}
	}

	pattern := "%" + input + "%"
	contacts, err := model.Query[models.Contact]().WhereNull("hidden_at").WhereLike("name", pattern, false).OrderBy("sort_name").Limit(6).Get(ctx)
	if err != nil {
		return slack.Message{}, err
	}
	if len(contacts) == 1 {
		return SlackLookup(ctx, &contacts[0], "")
	}
	companies, err := model.Query[models.Company]().With("owner").WhereLike("name", pattern, false).OrderBy("normalized_name").Limit(6).Get(ctx)
	if err != nil {
		return slack.Message{}, err
	}
	if len(contacts) == 0 && len(companies) == 1 {
		return companyLookup(ctx, &companies[0])
	}
	if len(contacts) == 0 && len(companies) == 0 {
		return slack.Message{Text: slack.Markdownf("Nothing in Waystation matches %s.", input)}, nil
	}

	return slackMatches(ctx, input, contacts, companies), nil
}

func slackMatches(ctx context.Context, input string, contacts []models.Contact, companies []models.Company) slack.Message {
	lines := []string{}
	for _, contact := range contacts[:min(len(contacts), 5)] {
		lines = append(lines, string(slack.Markdownf("%s  %s", slack.Link(urls.To(ctx, fmt.Sprintf("/contacts/%d", contact.ID)), contact.DisplayName()), contact.Email)))
	}
	for _, company := range companies[:min(len(companies), 5)] {
		lines = append(lines, string(slack.Markdownf("%s  Company", slack.Link(urls.To(ctx, fmt.Sprintf("/companies/%d", company.ID)), company.Name))))
	}
	card := slackCard{
		title:   slack.Markdownf("Matches for %s", input),
		text:    slack.Markdown(strings.Join(lines, "\n")),
		context: "Search by email to open one contact",
	}

	return card.message()
}

// SlackLookup is the reply to a contact lookup, with an optional note in place of the usual small print.
func SlackLookup(ctx context.Context, contact *models.Contact, note slack.Markdown) (slack.Message, error) {
	err := model.Load(ctx, contact, "company", "owner")
	if err != nil {
		return slack.Message{}, err
	}
	settings, err := models.CurrentSettings(ctx)
	if err != nil {
		return slack.Message{}, err
	}
	owner, err := ownerName(ctx, contact.Owner)
	if err != nil {
		return slack.Message{}, err
	}

	sequence := "None active"
	enrollment, err := model.Query[models.Enrollment]().With("sequence").WhereEq("contact_id", contact.ID).WhereIn("status", openStatuses).First(ctx)
	if err == nil {
		sequence = enrollment.Sequence.Name
	} else if !db.IsNotFound(err) {
		return slack.Message{}, err
	}
	email := "Not suppressed"
	suppression, err := model.Query[models.Suppression]().WhereEq("email", contact.NormalizedEmail).First(ctx)
	if err == nil {
		email = "Suppressed, " + strings.ToLower(humanize(string(suppression.Reason)))
	} else if !db.IsNotFound(err) {
		return slack.Message{}, err
	}

	about := []string{}
	if contact.JobTitle != nil && contact.Company != nil {
		about = append(about, *contact.JobTitle+" at "+contact.Company.Name)
	} else if contact.JobTitle != nil {
		about = append(about, *contact.JobTitle)
	} else if contact.Company != nil {
		about = append(about, contact.Company.Name)
	}
	about = append(about, contact.Email)

	card := slackCard{
		title: slack.Escape(contact.DisplayName()),
		text:  slack.Escape(strings.Join(about, ". ")),
		fields: []slack.Field{
			field("Lifecycle stage", slack.Escape(contact.LifecycleStage.Label())),
			field("Owner", owner),
			field("Sequence", slack.Escape(sequence)),
			field("Email", slack.Escape(email)),
		},
		context: note,
	}
	if card.context == "" && contact.LastActivity != nil && contact.LastActivityAt != nil {
		card.context = slack.Markdownf("Last activity: %s, %s", *contact.LastActivity, slack.Date(*contact.LastActivityAt))
	}
	if settings.AllowsSlack(models.AssignLeadAction) {
		card.buttons = append(card.buttons, slack.UsersSelect{Placeholder: "Assign to…", Action: AssignContact{ContactID: contact.ID}})
	}
	if settings.AllowsSlack(models.EnrollAction) {
		enroll, err := enrollMenu(ctx, contact.ID)
		if err != nil {
			return slack.Message{}, err
		}
		card.buttons = append(card.buttons, enroll...)
	}
	card.buttons = append(card.buttons, openButton(ctx, "Open in Waystation", fmt.Sprintf("/contacts/%d", contact.ID)))

	return card.message(), nil
}

func companyLookup(ctx context.Context, company *models.Company) (slack.Message, error) {
	owner, err := ownerName(ctx, company.Owner)
	if err != nil {
		return slack.Message{}, err
	}
	contacts, err := db.Table("contacts").WhereNull("hidden_at").WhereEq("company_id", company.ID).Count(ctx)
	if err != nil {
		return slack.Message{}, err
	}
	card := slackCard{
		title:   slack.Escape(company.Name),
		fields:  []slack.Field{field("Owner", owner), field("Contacts", slack.Escape(thousands(contacts)))},
		buttons: []slack.Element{openButton(ctx, "Open in Waystation", fmt.Sprintf("/companies/%d", company.ID))},
	}
	if company.Domain != nil {
		card.text = slack.Escape(*company.Domain)
	}

	return card.message(), nil
}
