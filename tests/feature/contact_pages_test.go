package feature_test

import (
	"fmt"
	"net/url"
	"slices"
	"testing"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/webtest"

	"app/database/factories"
	"app/models"
	"app/tests"
)

func TestGuestsCannotSeeContacts(t *testing.T) {
	client := tests.New(t)

	client.Get("/contacts").AssertRedirect("/login")
}

func TestTheContactListCanBeSearchedAndFiltered(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	company := client.Create(factories.Company, func(company *models.Company) { company.Name = "Northwind" })
	tag := client.Create(factories.Tag, func(tag *models.Tag) { tag.Name = "Partner" })
	match := client.Create(factories.Contact.State(factories.AtCompany(company)).Attach("tags", tag), func(contact *models.Contact) {
		contact.LifecycleStage = models.MQL
	})
	client.Create(factories.Contact.State(factories.AtCompany(company)), func(contact *models.Contact) {
		contact.LifecycleStage = models.MQL
	})
	client.Create(factories.Contact.Attach("tags", tag), func(contact *models.Contact) {
		contact.LifecycleStage = models.Lead
	})

	client.ActingAs(&user).Get("/contacts?search=north&stage=mql&tags[]=Partner").
		AssertOK().
		AssertInertia("Contacts/Index").
		AssertProp("contacts.total", 1).
		AssertProp("contacts.data.0.id", match.ID).
		AssertProp("contacts.data.0.company.name", "Northwind").
		AssertProp("contacts.data.0.tags", []string{"Partner"}).
		AssertProp("stageCounts", []map[string]any{{"stage": "mql", "count": 1}})
}

func TestTheContactListIgnoresAnUnknownSort(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)

	client.ActingAs(&user).Get("/contacts?sort=password&per_page=7").
		AssertOK().
		AssertProp("filters.sort", "-last_activity_at").
		AssertProp("filters.per_page", 25)
}

func TestAContactCanBeCreatedFromTheList(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)

	res := client.ActingAs(&user).Post("/contacts", url.Values{
		"email":           {"Grace@Example.com"},
		"name":            {"Grace Lee"},
		"lifecycle_stage": {"lead"},
	})

	contact, err := model.Query[models.Contact]().WhereEq("normalized_email", "grace@example.com").First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	res.AssertRedirect(fmt.Sprintf("/contacts/%d", contact.ID)).AssertFlash("toast.title", "Contact created")

	if *contact.OwnerID != user.ID || *contact.LastActivity != "Contact created" {
		t.Errorf("the new contact is %+v", contact)
	}
}

func TestADuplicateEmailIsRejected(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	existing := client.Create(factories.Contact)

	client.ActingAs(&user).From("/contacts").Post("/contacts", url.Values{"email": {existing.Email}}).
		AssertRedirectBackWithErrors("email")
}

func TestAContactPageShowsItsTimeline(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User, func(user *models.User) { user.Name = "Priya Shah" })
	company := client.Create(factories.Company)
	manager := client.Create(factories.Contact.State(factories.AtCompany(company)))
	contact := client.Create(factories.Contact.State(factories.AtCompany(company)), func(contact *models.Contact) {
		contact.ReportsToID = &manager.ID
	})
	client.Create(factories.Note.For("contact", contact), func(note *models.Note) {
		note.Body = "Wants a demo."
		note.UserID = &user.ID
	})
	client.Create(factories.Task.For("assignee", user), func(task *models.Task) {
		task.ContactID = &contact.ID
		task.Title = "Call back"
	})

	client.ActingAs(&user).Get(fmt.Sprintf("/contacts/%d", contact.ID)).
		AssertOK().
		AssertInertia("Contacts/Show").
		AssertProp("contact.reports_to.id", manager.ID).
		AssertProp("colleagues.0.id", manager.ID).
		AssertProp("tasks.0.title", "Call back").
		AssertInertiaMatches(func(props *webtest.JSON) {
			props.Count("activity", 2).Where[[]any]("activity", func(items []any) bool {
				return slices.ContainsFunc(items, func(item any) bool {
					note := item.(map[string]any)
					return note["type"] == "note" && note["detail"] == "Wants a demo." && note["actor"] == "Priya Shah"
				})
			}).Etc()
		})
}

func TestChangingTheStageRecordsItOnTheTimeline(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	contact := client.Create(factories.Contact.State(factories.ContactOwnedBy(user)))
	page := fmt.Sprintf("/contacts/%d", contact.ID)

	as := client.ActingAs(&user)

	as.From(page).Patch(page, url.Values{"lifecycle_stage": {"sql"}}).AssertRedirect(page)

	as.Get(page).
		AssertProp("contact.lifecycle_stage", "sql").
		AssertProp("activity.0.title", "Lifecycle stage changed from Subscriber to SQL")

	contact, err := model.Find[models.Contact](client.Context(), contact.ID)
	if err != nil {
		t.Fatal(err)
	}
	if *contact.LastActivity != "Lifecycle stage set to SQL" {
		t.Errorf("the last activity is %q", *contact.LastActivity)
	}
}

func TestMembersCannotEditOtherPeoplesContactsFromThePage(t *testing.T) {
	client := tests.New(t)
	member := client.Create(factories.User)
	contact := client.Create(factories.Contact)

	client.ActingAs(&member).Patch(fmt.Sprintf("/contacts/%d", contact.ID), url.Values{"job_title": {"CFO"}}).
		AssertForbidden()
	client.ActingAs(&member).Delete(fmt.Sprintf("/contacts/%d", contact.ID)).AssertForbidden()
}

func TestANoteCanBeAddedFromTheContactPage(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User, func(user *models.User) { user.Name = "Ana Costa" })
	contact := client.Create(factories.Contact)
	page := fmt.Sprintf("/contacts/%d", contact.ID)

	as := client.ActingAs(&user)

	as.From(page).Post(page+"/notes", url.Values{"body": {"Sending pricing tomorrow."}}).
		AssertRedirect(page)

	as.Get(page).
		AssertProp("activity.0.detail", "Sending pricing tomorrow.").
		AssertProp("activity.0.actor", "Ana Costa")
}

func TestContactsCanBeGivenANewOwnerInBulk(t *testing.T) {
	client := tests.New(t)
	admin := client.Create(factories.User.State(factories.Admin))
	owner := client.Create(factories.User, func(user *models.User) { user.Name = "Leo Martins" })
	first := client.Create(factories.Contact)
	second := client.Create(factories.Contact)

	client.ActingAs(&admin).From("/contacts").Patch("/contact-owner", url.Values{
		"contacts[]": {fmt.Sprint(first.ID), fmt.Sprint(second.ID)},
		"owner_id":   {fmt.Sprint(owner.ID)},
	}).AssertRedirect("/contacts").AssertFlash("toast.title", "2 contacts now owned by Leo Martins")

	owned, err := model.Query[models.Contact]().WhereEq("owner_id", owner.ID).Count(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if owned != 2 {
		t.Errorf("%d contacts are owned by the new owner, want 2", owned)
	}
}

func TestMembersCannotTakeOverOtherPeoplesContacts(t *testing.T) {
	client := tests.New(t)
	member := client.Create(factories.User)
	contact := client.Create(factories.Contact)

	client.ActingAs(&member).Patch("/contact-owner", url.Values{
		"contacts[]": {fmt.Sprint(contact.ID)},
		"owner_id":   {fmt.Sprint(member.ID)},
	}).AssertForbidden()
}

func TestATaskCanBeCompletedAndReopened(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	contact := client.Create(factories.Contact)
	task := client.Create(factories.Task.For("assignee", user), func(task *models.Task) { task.ContactID = &contact.ID })
	page := fmt.Sprintf("/contacts/%d", contact.ID)
	completion := fmt.Sprintf("/tasks/%d/completion", task.ID)

	as := client.ActingAs(&user)

	as.From(page).Post(completion, nil).AssertRedirect(page)
	as.Get(page).AssertProp("tasks", []any{})

	as.From(page).Delete(completion).AssertRedirect(page)
	as.Get(page).AssertProp("tasks.0.id", task.ID)
}

func TestAContactCanBeDeleted(t *testing.T) {
	client := tests.New(t)
	admin := client.Create(factories.User.State(factories.Admin))
	contact := client.Create(factories.Contact, func(contact *models.Contact) { contact.Name = new("Dana Kim") })

	as := client.ActingAs(&admin)

	as.Delete(fmt.Sprintf("/contacts/%d", contact.ID)).
		AssertRedirect("/contacts").
		AssertFlash("toast.title", "Deleted Dana Kim")

	as.Get(fmt.Sprintf("/contacts/%d", contact.ID)).AssertNotFound()
}

func TestPeopleEditAContactsPropertiesAndCustomFields(t *testing.T) {
	client := tests.New(t)
	owner := client.Create(factories.User)
	other := client.Create(factories.User)
	company := client.Create(factories.Company)
	client.Create(factories.CustomField, func(field *models.CustomField) {
		field.Key, field.Type = "renewal", models.DateField
	})
	contact := client.Create(factories.Contact.State(factories.ContactOwnedBy(owner)))
	page := fmt.Sprintf("/contacts/%d", contact.ID)

	client.ActingAs(&other).Get(page).AssertProp("can_edit", false)

	as := client.ActingAs(&owner)
	as.PatchJSON(page, map[string]any{"custom_fields": map[string]any{"renewal": "soon"}}).AssertInvalid("custom_fields.renewal")
	as.From(page).PatchJSON(page, map[string]any{
		"email": "New@Example.com", "name": "Grace Lee", "company_id": company.ID, "tags": []string{"Partner"},
		"custom_fields": map[string]any{"renewal": "2027-03-01"},
	}).AssertRedirect(page)

	as.Get(page).
		AssertProp("can_edit", true).
		AssertProp("contact.email", "new@example.com").
		AssertProp("contact.company.id", company.ID).
		AssertProp("contact.tags", []string{"Partner"}).
		AssertProp("fields.0.value", "2027-03-01")
}

func TestNotesAreEditedByTheirAuthor(t *testing.T) {
	client := tests.New(t)
	setUp(client)
	author := client.Create(factories.User)
	other := client.Create(factories.User)
	contact := client.Create(factories.Contact)
	elsewhere := client.Create(factories.Contact)
	note := client.Create(factories.Note.For("contact", contact), func(note *models.Note) { note.UserID = &author.ID })
	path := "/contacts/" + itoa(contact.ID)
	notePath := path + "/notes/" + itoa(note.ID)

	client.ActingAs(&other).Get(path).AssertProp("activity.0.note_id", nil)
	client.ActingAs(&other).Patch(notePath, url.Values{"body": {"Changed"}}).AssertForbidden()
	client.ActingAs(&other).Delete(notePath).AssertForbidden()

	as := client.ActingAs(&author)
	as.Get(path).AssertProp("activity.0.note_id", note.ID)
	as.Patch("/contacts/"+itoa(elsewhere.ID)+"/notes/"+itoa(note.ID), url.Values{"body": {"Changed"}}).AssertNotFound()
	as.From(path).Patch(notePath, url.Values{"body": {""}}).AssertRedirectBackWithErrors("body")
	as.From(path).Patch(notePath, url.Values{"body": {"Changed"}}).AssertRedirect(path)
	client.AssertDatabaseHas("notes", db.Values{"id": note.ID, "body": "Changed"})
	as.From(path).Delete(notePath).AssertRedirect(path)
	client.AssertDatabaseMissing("notes", db.Values{"id": note.ID})
}

func TestSearchFindsContactsAndCompanies(t *testing.T) {
	client := tests.New(t)
	setUp(client)
	user := client.Create(factories.User)
	name := "Dana Whitfield"
	contact := client.Create(factories.Contact, func(contact *models.Contact) {
		contact.Name = &name
		contact.Email = "dana@acme.test"
	})
	hiddenAt := time.Now()
	client.Create(factories.Contact, func(contact *models.Contact) {
		contact.Email = "spam@acme.test"
		contact.HiddenAt = &hiddenAt
	})
	domain := "acme.test"
	company := client.Create(factories.Company, func(company *models.Company) {
		company.Name = "Acme"
		company.Domain = &domain
	})

	client.Get("/search?q=acme").AssertRedirect("/login")
	as := client.ActingAs(&user)
	as.Get("/search?q=ACME").
		AssertJSONPath("contacts.0.id", contact.ID).
		AssertJSONPath("contacts.0.name", "Dana Whitfield").
		AssertJSONPath("companies.0.id", company.ID).
		AssertJSONCount("contacts", 1)
	as.Get("/search?q=whitfield").AssertJSONCount("contacts", 1).AssertJSONCount("companies", 0)
	as.Get("/search?q=").AssertJSONCount("contacts", 0)
}
