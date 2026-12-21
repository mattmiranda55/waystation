package seeders

import (
	"context"
	"fmt"
	"math/rand/v2"
	"strings"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/actions"
	"app/models"
)

var sampleCompanies = []struct {
	name, domain, industry string
}{
	{"Northwind", "northwind.io", "Logistics"},
	{"Contoso", "contoso.com", "Software"},
	{"Fabrikam", "fabrikam.com", "Manufacturing"},
	{"Tailspin Toys", "tailspintoys.com", "Retail"},
	{"Adatum", "adatum.com", "Healthcare"},
	{"Litware", "litware.com", "Software"},
	{"Woodgrove Bank", "woodgrovebank.com", "Finance"},
	{"Proseware", "proseware.com", "Education"},
}

var (
	firstNames = []string{"Javier", "Dana", "Priya", "Tom", "Lena", "Peter", "Sam", "Marta", "Hannah", "Tomas", "Laura", "Sofia", "Daniel", "Rasmus", "Aiko", "Omar", "Grace", "Lucas", "Nadia", "Ivan"}
	lastNames  = []string{"Alvarez", "Kim", "Raman", "Becker", "Fischer", "Okafor", "Ortiz", "Ruiz", "Novak", "Silva", "Bianchi", "Herrera", "Moreau", "Lindqvist", "Tanaka", "Haddad", "Lee", "Costa", "Petrov", "Walsh"}
	jobTitles  = []string{"Head of IT", "Operations Manager", "CFO", "Procurement Lead", "Marketing Director", "Software Engineer", "Office Manager", "VP Sales"}
	tagNames   = []string{"Partner", "Enterprise", "EU", "Trial", "Champion", "Webinar 2026"}
	noteBodies = []string{
		"Asked for written confirmation that their data stays in the EU before renewing.",
		"Met at the logistics expo. Interested in the API and the Slack integration.",
		"Prefers email over calls. Budget review happens in March.",
		"Wants a demo for the rest of the operations team next month.",
	}
)

// crm fills the dev database with companies, contacts, notes and tasks to click through.
func crm(ctx context.Context, users []models.User) error {
	random := rand.New(rand.NewPCG(1, 2))
	now := time.Now()

	for _, field := range []models.CustomField{
		{Entity: models.ContactField, Key: "phone", Label: "Phone", Type: models.TextField},
		{Entity: models.ContactField, Key: "country", Label: "Country", Type: models.TextField},
		{Entity: models.CompanyField, Key: "industry", Label: "Industry", Type: models.TextField},
	} {
		if err := model.Create(ctx, &field); err != nil {
			return err
		}
	}

	pickUser := func() *models.User { return &users[random.IntN(len(users))] }
	used := map[string]bool{}

	newContact := func(domain string, company *models.Company) (models.Contact, error) {
		var first, last string
		for {
			first, last = firstNames[random.IntN(len(firstNames))], lastNames[random.IntN(len(lastNames))]
			if !used[first+last+domain] {
				used[first+last+domain] = true
				break
			}
		}

		email := fmt.Sprintf("%s.%s@%s", strings.ToLower(first), strings.ToLower(last), domain)
		stage := models.LifecycleStages[random.IntN(len(models.LifecycleStages)-1)]
		owner := pickUser()
		lastActivityAt := now.Add(-time.Duration(random.IntN(60*24)) * time.Hour)
		createdAt := lastActivityAt.Add(-time.Duration(random.IntN(90*24)+1) * time.Hour)

		contact := models.Contact{
			Email:           email,
			NormalizedEmail: email,
			Name:            new(first + " " + last),
			JobTitle:        new(jobTitles[random.IntN(len(jobTitles))]),
			OwnerID:         &owner.ID,
			LifecycleStage:  stage,
			Source:          new("HubSpot import"),
			CustomFields:    db.NewJSON(map[string]any{"phone": fmt.Sprintf("+1 555 01%02d", random.IntN(100)), "country": "United States"}),
			LastActivity:    new("Lifecycle stage set to " + stage.Label()),
			LastActivityAt:  &lastActivityAt,
			CreatedAt:       createdAt,
		}
		if company != nil {
			contact.CompanyID = &company.ID
		}
		if err := model.Create(ctx, &contact); err != nil {
			return contact, err
		}

		if err := model.Create(ctx, &models.LifecycleChange{ContactID: contact.ID, ToStage: models.Lead, UserID: &owner.ID, ChangedAt: contact.CreatedAt}); err != nil {
			return contact, err
		}
		if stage != models.Lead {
			from := models.Lead
			if err := model.Create(ctx, &models.LifecycleChange{ContactID: contact.ID, FromStage: &from, ToStage: stage, UserID: &owner.ID, ChangedAt: lastActivityAt}); err != nil {
				return contact, err
			}
		}

		tags := []string{}
		for _, tag := range tagNames {
			if random.IntN(5) == 0 {
				tags = append(tags, tag)
			}
		}
		if err := actions.SyncTags(ctx, &contact, tags); err != nil {
			return contact, err
		}

		if random.IntN(3) == 0 {
			author := pickUser()
			if _, err := actions.AddNote(ctx, &contact, author, noteBodies[random.IntN(len(noteBodies))]); err != nil {
				return contact, err
			}
		}

		if random.IntN(6) == 0 {
			task := models.Task{
				AssigneeID: users[0].ID,
				ContactID:  &contact.ID,
				Type:       []models.TaskType{models.CallTask, models.EmailTask, models.TodoTask}[random.IntN(3)],
				Title:      "Follow up with " + first,
				DueAt:      new(now.Add(time.Duration(random.IntN(14*24)-3*24) * time.Hour)),
			}
			if err := model.Create(ctx, &task); err != nil {
				return contact, err
			}
		}

		return contact, nil
	}

	for _, sample := range sampleCompanies {
		owner := pickUser()
		company := models.Company{
			Name:         sample.name,
			Domain:       new(sample.domain),
			OwnerID:      &owner.ID,
			CustomFields: db.NewJSON(map[string]any{"industry": sample.industry}),
		}
		if err := model.Create(ctx, &company); err != nil {
			return err
		}

		var head *models.Contact
		for range 4 + random.IntN(6) {
			contact, err := newContact(sample.domain, &company)
			if err != nil {
				return err
			}
			if head == nil {
				head = &contact
				continue
			}
			if err := model.Update(ctx, &contact, db.Values{"reports_to_id": head.ID}); err != nil {
				return err
			}
		}
	}

	for _, domain := range []string{"gmail.com", "outlook.com"} {
		for range 6 {
			if _, err := newContact(domain, nil); err != nil {
				return err
			}
		}
	}

	if err := lists(ctx, users, random); err != nil {
		return err
	}

	if err := emailPreferences(ctx, users); err != nil {
		return err
	}

	return broadcasts(ctx, users)
}

// emailPreferences adds subscription types, a few opt-outs and suppressions from the last few weeks.
func emailPreferences(ctx context.Context, users []models.User) error {
	types := []models.SubscriptionType{
		{Name: "Newsletter", Description: new("Monthly roundup of product news, guides and customer stories.")},
		{Name: "Product updates", Description: new("Release notes and changes that affect how you use the product.")},
		{Name: "Events and webinars", Description: new("Invites to webinars, meetups and conferences we attend.")},
	}
	for i := range types {
		if err := model.Create(ctx, &types[i]); err != nil {
			return err
		}
	}

	contacts, err := model.Query[models.Contact]().OrderBy("id").Get(ctx)
	if err != nil {
		return err
	}

	now := date.Now(ctx)
	for i, contact := range contacts {
		switch {
		case i%9 == 4:
			if err := actions.SetSubscription(ctx, contact.ID, types[2].ID, false, "Preference center"); err != nil {
				return err
			}
		case i%23 == 7:
			if _, err := actions.Suppress(ctx, actions.NewSuppression{
				Email:      contact.Email,
				Reason:     models.Unsubscribed,
				SourceType: models.UnsubscribeSource,
				Detail:     new("Unsubscribed from all email"),
			}); err != nil {
				return err
			}
		case i%31 == 11:
			if _, err := actions.Suppress(ctx, actions.NewSuppression{
				Email:      contact.Email,
				Reason:     models.HardBounce,
				SourceType: models.DeliverySource,
				Detail:     new("550 5.1.1 The email account that you tried to reach does not exist"),
			}); err != nil {
				return err
			}
		}
	}

	for _, email := range []string{"abuse-desk@example.org", "old-billing@example.net"} {
		if _, err := actions.Suppress(ctx, actions.NewSuppression{
			Email:      email,
			Reason:     models.Manual,
			SourceType: models.ManualSource,
			User:       &users[0],
			Note:       new("Asked us by phone to stop all email."),
			Detail:     new("Asked us by phone to stop all email."),
		}); err != nil {
			return err
		}
	}

	type suppressed struct {
		ID    int64  `db:"id"`
		Email string `db:"email"`
	}
	rows, err := db.Table("suppressions").Select("id", "email").OrderBy("id").Get[suppressed](ctx)
	if err != nil {
		return err
	}
	for _, row := range rows {
		at := now.AddDate(0, 0, -int(row.ID*37%70))
		if _, err := db.Table("suppressions").WhereEq("id", row.ID).Update(ctx, db.Values{"suppressed_at": at}); err != nil {
			return err
		}
		if _, err := db.Table("suppression_events").WhereEq("email", row.Email).Update(ctx, db.Values{"at": at}); err != nil {
			return err
		}
	}

	return nil
}

// lists adds two static lists whose members joined over the last ten weeks, and two segments.
func lists(ctx context.Context, users []models.User, random *rand.Rand) error {
	ids, err := model.Query[models.Contact]().OrderBy("id").Pluck[int64](ctx, "id")
	if err != nil {
		return err
	}

	for _, static := range []struct {
		name, description string
		share             int
	}{
		{"Newsletter", "Main newsletter audience.", 2},
		{"Webinar: data residency", "Registrants for the November webinar.", 5},
	} {
		list := models.List{Name: static.name, Kind: models.StaticList, Description: new(static.description), OwnerID: users[0].ID}
		if err := model.Create(ctx, &list); err != nil {
			return err
		}

		members := []int64{}
		for _, id := range ids {
			if random.IntN(static.share) == 0 {
				members = append(members, id)
			}
		}
		if _, err := actions.AddToList(ctx, &list, members, &users[random.IntN(len(users))]); err != nil {
			return err
		}

		for _, contactID := range members {
			joinedAt := list.CreatedAt.Add(-time.Duration(random.Float64() * float64(70*24*time.Hour)))
			if _, err := db.Table("list_members").WhereEq("list_id", list.ID).WhereEq("contact_id", contactID).Update(ctx, db.Values{"joined_at": joinedAt}); err != nil {
				return err
			}
			if _, err := db.Table("list_events").WhereEq("list_id", list.ID).WhereEq("contact_id", contactID).Update(ctx, db.Values{"at": joinedAt}); err != nil {
				return err
			}
		}
		if _, err := db.Table("lists").WhereEq("id", list.ID).Update(ctx, db.Values{"created_at": list.CreatedAt.AddDate(0, 0, -75)}); err != nil {
			return err
		}
	}

	for _, segment := range []struct {
		name  string
		rules models.SegmentRules
	}{
		{"Customers", models.SegmentRules{Match: models.MatchAll, Groups: []models.ConditionGroup{{
			Match:      models.MatchAll,
			Conditions: []models.Condition{{Field: "lifecycle_stage", Operator: "in", Value: []string{"customer", "evangelist"}}},
		}}}},
		{"EU partners", models.SegmentRules{Match: models.MatchAll, Groups: []models.ConditionGroup{{
			Match: models.MatchAll,
			Conditions: []models.Condition{
				{Field: "tags", Operator: "all", Value: []string{"EU", "Partner"}},
				{Field: "lifecycle_stage", Operator: "not_in", Value: []string{"other"}},
			},
		}}}},
	} {
		list := models.List{Name: segment.name, Kind: models.SegmentList, OwnerID: users[1].ID, Rules: new(db.NewJSON(segment.rules))}
		if err := model.Create(ctx, &list); err != nil {
			return err
		}
		if err := actions.RefreshSegment(ctx, &list); err != nil {
			return err
		}
	}

	return nil
}
