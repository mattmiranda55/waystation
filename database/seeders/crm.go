package seeders

import (
	"context"
	"fmt"
	"math/rand/v2"
	"strings"
	"time"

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

	return nil
}
