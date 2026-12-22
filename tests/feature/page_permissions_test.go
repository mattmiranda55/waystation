package feature_test

import (
	"testing"

	"app/database/factories"
	"app/models"
	"app/tests"
)

func TestContactsListMarksWhichContactsTheViewerCanEdit(t *testing.T) {
	client := tests.New(t)
	setUp(client)
	member := client.Create(factories.User)
	company := client.Create(factories.Company, func(company *models.Company) { company.Name = "Northwind" })
	client.Create(factories.Contact.State(factories.ContactOwnedBy(member)), func(contact *models.Contact) {
		contact.CompanyID = &company.ID
	})
	other := client.Create(factories.User)
	client.Create(factories.Contact.State(factories.ContactOwnedBy(other)))

	as := client.ActingAs(&member)
	as.Get("/contacts?owners[]="+itoa(member.ID)).AssertProp("contacts.data.0.can_edit", true)
	as.Get("/contacts?owners[]="+itoa(other.ID)).AssertProp("contacts.data.0.can_edit", false)
	as.Get("/contacts?companies[]="+itoa(company.ID)).
		AssertProp("filterCompanies.0.name", "Northwind").
		AssertPropMissing("companies")
}

func TestContactPagesSayWhatTheViewerCanDo(t *testing.T) {
	client := tests.New(t)
	setUp(client)
	owner, other := client.Create(factories.User), client.Create(factories.User)
	contact := client.Create(factories.Contact.State(factories.ContactOwnedBy(owner)))
	client.Create(factories.Task, func(task *models.Task) {
		task.ContactID, task.AssigneeID, task.CompletedAt = &contact.ID, owner.ID, nil
	})
	path := "/contacts/" + itoa(contact.ID)

	client.ActingAs(&owner).Get(path).AssertProp("tasks.0.can_complete", true)
	client.ActingAs(&other).Get(path).AssertProp("tasks.0.can_complete", false)
}

func TestRejectedLeadsShowTheirReason(t *testing.T) {
	client := tests.New(t)
	setUp(client)
	admin := client.Create(factories.User.State(factories.Admin))
	lead := client.Create(factories.Lead)
	as := client.ActingAs(&admin)

	as.Get("/leads").AssertProp("leads.data.0.rejection", nil)
	as.PatchJSON("/lead-status", map[string]any{"leads": []int64{lead.ID}, "status": "rejected", "reason": "Other", "note": "Wrong country"})
	as.Get("/leads?status=rejected").
		AssertProp("leads.data.0.rejection.reason", "Other").
		AssertProp("leads.data.0.rejection.note", "Wrong country")
}

func TestSequencePagesSayWhatTheViewerCanDo(t *testing.T) {
	client := tests.New(t)
	setUp(client)
	owner, rep, other := client.Create(factories.User), client.Create(factories.User), client.Create(factories.User)
	contact := client.Create(factories.Contact.State(factories.ContactOwnedBy(rep)))
	sequence := sendingSequence(t, client, owner, models.SequenceStep{Type: models.TaskStep, Title: "Call"})
	enroll(t, client, sequence, contact)
	path := "/sequences/" + itoa(sequence.ID)

	for _, viewer := range []struct {
		user            models.User
		edits, unenroll bool
	}{{owner, true, true}, {rep, false, true}, {other, false, false}} {
		client.ActingAs(&viewer.user).Get(path).
			AssertProp("sequence.can_edit", viewer.edits).
			AssertProp("enrollments.data.0.can_unenroll", viewer.unenroll)
		client.ActingAs(&viewer.user).Get("/contacts/"+itoa(contact.ID)).
			AssertProp("enrollments.0.can_unenroll", viewer.unenroll)
	}
}
