package feature_test

import (
	"fmt"
	"net/url"
	"testing"

	"go.laravel.com/laraveltest"

	"app/database/factories"
	"app/models"
	"app/tests"
)

type orgChart struct {
	manager, lead, rep, peer, otherManager, otherRep models.User
}

// buildOrg makes two teams. The manager leads a team lead, whose rep reports to them, and a peer who reports
// to the manager directly. The other manager has one rep.
func buildOrg(client *laraveltest.Client) orgChart {
	reportingTo := func(manager models.User) func(*models.User) {
		return func(user *models.User) { user.ManagerID = &manager.ID }
	}
	var org orgChart
	org.manager = client.Create(factories.User.State(factories.Manager))
	org.lead = client.Create(factories.User.State(factories.Manager), reportingTo(org.manager))
	org.rep = client.Create(factories.User, reportingTo(org.lead))
	org.peer = client.Create(factories.User, reportingTo(org.manager))
	org.otherManager = client.Create(factories.User.State(factories.Manager))
	org.otherRep = client.Create(factories.User, reportingTo(org.otherManager))

	return org
}

func TestManagersEditTheContactsTheirTeamOwns(t *testing.T) {
	client := tests.New(t)
	org := buildOrg(client)
	ownedBy := func(user models.User) models.Contact {
		return client.Create(factories.Contact.State(factories.ContactOwnedBy(user)))
	}
	edit := func(user models.User, contact models.Contact, allowed bool) {
		t.Helper()
		res := client.ActingAs(&user).From("/contacts").Patch(fmt.Sprintf("/contacts/%d", contact.ID), url.Values{"job_title": {"CFO"}})
		if allowed {
			res.AssertRedirect("/contacts")
		} else {
			res.AssertForbidden()
		}
	}

	edit(org.manager, ownedBy(org.rep), true)
	edit(org.manager, ownedBy(org.peer), true)
	edit(org.manager, client.Create(factories.Contact), true)
	edit(org.manager, ownedBy(org.otherRep), false)
	edit(org.manager, ownedBy(org.otherManager), false)
	edit(org.lead, ownedBy(org.rep), true)
	edit(org.lead, ownedBy(org.peer), false)
	edit(org.rep, ownedBy(org.peer), false)

	admin := client.Create(factories.User.State(factories.Admin))
	edit(admin, ownedBy(org.otherRep), true)

	client.ActingAs(&org.manager).Patch("/contact-owner", url.Values{
		"contacts[]": {itoa(ownedBy(org.rep).ID), itoa(ownedBy(org.otherRep).ID)},
		"owner_id":   {itoa(org.peer.ID)},
	}).AssertForbidden()
	client.ActingAs(&org.manager).From("/contacts").Patch("/contact-owner", url.Values{
		"contacts[]": {itoa(ownedBy(org.rep).ID)},
		"owner_id":   {itoa(org.peer.ID)},
	}).AssertFlash("toast.title", "1 contact now owned by "+org.peer.Name)
}

func TestTheTeamTaskViewCoversTheManagersTree(t *testing.T) {
	client := tests.New(t)
	setUp(client)
	client.TravelTo(monday)
	org := buildOrg(client)
	for _, user := range []models.User{org.manager, org.lead, org.rep, org.peer, org.otherRep} {
		client.Create(factories.Task.For("assignee", user), func(task *models.Task) { task.DueAt = new(monday) })
	}

	client.ActingAs(&org.manager).Get("/tasks?team=true").AssertProp("counts.today", 4)
	client.ActingAs(&org.lead).Get("/tasks?team=true").AssertProp("counts.today", 2)
	client.ActingAs(&org.rep).Get("/tasks?team=true").AssertProp("counts.today", 1).AssertProp("canViewTeam", false)

	admin := client.Create(factories.User.State(factories.Admin))
	client.ActingAs(&admin).Get("/tasks?team=true").AssertProp("counts.today", 5)
}
