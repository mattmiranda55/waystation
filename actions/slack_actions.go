package actions

import (
	"context"
	"fmt"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/slack"

	"app/models"
)

// AssignLeads gives each lead's contact the new owner and marks the leads as reassigned by the user.
func AssignLeads(ctx context.Context, leads []models.InboundLead, owner *models.User, by *models.User) error {
	contactIDs := make([]int64, len(leads))
	for i, lead := range leads {
		contactIDs[i] = lead.ContactID
	}

	return db.Transaction(ctx, func(ctx context.Context) error {
		if err := Reassign(ctx, contactIDs, owner); err != nil {
			return err
		}
		_, err := model.Query[models.InboundLead]().WhereIn("id", model.Keys(leads)).Update(ctx, db.Values{
			"routing": models.Reassigned, "routing_rule_id": nil, "routing_label": by.Name,
		})
		if err != nil {
			return err
		}
		if owner.ID != by.ID {
			if err := notifyLeads(ctx, owner.ID, contactIDs); err != nil {
				return err
			}
		}
		for _, lead := range leads {
			if err := NotifySlack(ctx, models.SlackLeadAssigned, lead.ID, ""); err != nil {
				return err
			}
		}

		return nil
	})
}

const UnknownSlackUser = "Waystation doesn't know your Slack email. Ask an admin to check People in Settings, Slack."

// slackActor is the Waystation user who clicked, after checking admins left the button on. It replies and
// returns nil when the click can't go ahead.
func slackActor(ctx context.Context, interaction *slack.Interaction, action string) (*models.User, *models.Settings, error) {
	settings, err := models.CurrentSettings(ctx)
	if err != nil {
		return nil, nil, err
	}
	if !settings.AllowsSlack(action) {
		return nil, nil, interaction.Reply(ctx, slack.Message{Text: "An admin turned this button off in Waystation."})
	}
	user, err := SlackUserFor(ctx, interaction.UserID)
	if err != nil {
		return nil, nil, err
	}
	if user == nil {
		return nil, nil, interaction.Reply(ctx, slack.Message{Text: UnknownSlackUser})
	}

	return user, settings, nil
}

func slackDone(ctx context.Context, interaction *slack.Interaction, event string, subjectID int64, note slack.Markdown) error {
	message, err := SlackEventMessage(ctx, event, subjectID, "", note)
	if err != nil {
		return err
	}

	return interaction.Update(ctx, message)
}

// ClaimLead makes the person who clicked the owner of a lead nobody owns yet.
type ClaimLead struct {
	LeadID int64 `json:"lead_id"`
}

func (a ClaimLead) Handle(ctx context.Context, interaction *slack.Interaction) error {
	user, _, err := slackActor(ctx, interaction, models.ClaimLeadAction)
	if user == nil {
		return err
	}
	lead, err := model.Query[models.InboundLead]().With("contact").Find(ctx, a.LeadID)
	if db.IsNotFound(err) {
		return interaction.Reply(ctx, slack.Message{Text: "This lead was deleted."})
	}
	if err != nil {
		return err
	}
	// Two people can click Claim at once, so the owner is checked again with the contact locked.
	taken := ""
	err = db.Transaction(ctx, func(ctx context.Context) error {
		contact, err := model.Query[models.Contact]().With("owner").LockForUpdate().Find(ctx, lead.ContactID)
		if err != nil {
			return err
		}
		if contact.Owner != nil {
			taken = contact.Owner.Name
			return nil
		}

		return AssignLeads(ctx, []models.InboundLead{lead}, user, user)
	})
	if err != nil {
		return err
	}
	if taken != "" {
		return interaction.Reply(ctx, slack.Message{Text: slack.Markdownf("%s already owns this lead.", taken)})
	}
	who, err := slackName(ctx, user)
	if err != nil {
		return err
	}

	return slackDone(ctx, interaction, models.SlackLeadCreated, lead.ID, slack.Markdownf("Claimed by %s at %s", who, slack.Date(date.Now(ctx))))
}

// AssignLead gives a lead to the Slack user picked from the menu.
type AssignLead struct {
	LeadID int64  `json:"lead_id"`
	Event  string `json:"event"`
}

func (a AssignLead) Handle(ctx context.Context, interaction *slack.Interaction) error {
	user, _, err := slackActor(ctx, interaction, models.AssignLeadAction)
	if user == nil {
		return err
	}
	lead, err := model.Query[models.InboundLead]().With("contact").Find(ctx, a.LeadID)
	if db.IsNotFound(err) {
		return interaction.Reply(ctx, slack.Message{Text: "This lead was deleted."})
	}
	if err != nil {
		return err
	}
	owner, problem, err := pickedOwner(ctx, interaction, user, lead.Contact)
	if owner == nil {
		return replyOr(ctx, interaction, problem, err)
	}

	if err := AssignLeads(ctx, []models.InboundLead{lead}, owner, user); err != nil {
		return err
	}
	who, err := slackName(ctx, user)
	if err != nil {
		return err
	}

	return slackDone(ctx, interaction, a.Event, lead.ID, slack.Markdownf("Assigned by %s at %s", who, slack.Date(date.Now(ctx))))
}

// pickedOwner is the Waystation user picked from a users menu, once the person who clicked may hand the contact
// over. Otherwise it returns what to tell them.
func pickedOwner(ctx context.Context, interaction *slack.Interaction, user *models.User, contact *models.Contact) (*models.User, slack.Markdown, error) {
	if err := models.UpdateContact(contact)(ctx, user); err != nil {
		return nil, slack.Markdownf("You can't reassign %s. Only people who can edit the contact can.", contact.DisplayName()), nil
	}
	owner, err := SlackUserFor(ctx, interaction.SelectedUser)
	if err != nil {
		return nil, "", err
	}
	if owner == nil {
		return nil, "That person isn't an active Waystation user, or their Slack email doesn't match one.", nil
	}

	return owner, "", nil
}

func replyOr(ctx context.Context, interaction *slack.Interaction, problem slack.Markdown, err error) error {
	if err != nil {
		return err
	}

	return interaction.Reply(ctx, slack.Message{Text: problem})
}

// AssignContact gives the contact from a lookup reply to the Slack user picked from the menu.
type AssignContact struct {
	ContactID int64 `json:"contact_id"`
}

func (a AssignContact) Handle(ctx context.Context, interaction *slack.Interaction) error {
	user, _, err := slackActor(ctx, interaction, models.AssignLeadAction)
	if user == nil {
		return err
	}
	contact, err := model.Find[models.Contact](ctx, a.ContactID)
	if db.IsNotFound(err) {
		return interaction.Reply(ctx, slack.Message{Text: "This contact was deleted."})
	}
	if err != nil {
		return err
	}
	owner, problem, err := pickedOwner(ctx, interaction, user, &contact)
	if owner == nil {
		return replyOr(ctx, interaction, problem, err)
	}

	if err := Reassign(ctx, []int64{contact.ID}, owner); err != nil {
		return err
	}
	message, err := SlackLookup(ctx, &contact, slack.Markdownf("Assigned to %s", owner.Name))
	if err != nil {
		return err
	}

	return interaction.Update(ctx, message)
}

// CompleteTask marks an overdue task done.
type CompleteTask struct {
	TaskID int64 `json:"task_id"`
}

func (a CompleteTask) Handle(ctx context.Context, interaction *slack.Interaction) error {
	user, _, err := slackActor(ctx, interaction, models.CompleteTaskAction)
	if user == nil {
		return err
	}
	task, err := model.Find[models.Task](ctx, a.TaskID)
	if db.IsNotFound(err) {
		return interaction.Reply(ctx, slack.Message{Text: "This task was deleted."})
	}
	if err != nil {
		return err
	}
	if err := models.UpdateTask(&task)(ctx, user); err != nil {
		return interaction.Reply(ctx, slack.Message{Text: "You can only complete your own tasks, or your team's if you manage it."})
	}

	if task.CompletedAt == nil {
		err := db.Transaction(ctx, func(ctx context.Context) error {
			if err := model.Update(ctx, &task, db.Values{"completed_at": date.Now(ctx)}); err != nil {
				return err
			}

			return ContinueAfterTask(ctx, &task)
		})
		if err != nil {
			return err
		}
	}
	who, err := slackName(ctx, user)
	if err != nil {
		return err
	}

	return slackDone(ctx, interaction, models.SlackTaskOverdue, task.ID, slack.Markdownf("Completed by %s at %s", who, slack.Date(date.Now(ctx))))
}

var slackSkipReasons = map[SkipReason]string{
	SkipNotOwner:   "you can't edit them",
	SkipInSequence: "they're already in %s",
	SkipSuppressed: "their address is suppressed",
	SkipNoMailbox:  "their owner hasn't connected a mailbox",
}

// EnrollContact enrolls a contact in the sequence picked from the menu.
type EnrollContact struct {
	ContactID  int64 `json:"contact_id"`
	SequenceID int64 `json:"sequence_id"`
}

func (a EnrollContact) Handle(ctx context.Context, interaction *slack.Interaction) error {
	user, _, err := slackActor(ctx, interaction, models.EnrollAction)
	if user == nil {
		return err
	}
	contact, err := model.Query[models.Contact]().With("owner").Find(ctx, a.ContactID)
	if db.IsNotFound(err) {
		return interaction.Reply(ctx, slack.Message{Text: "This contact was deleted."})
	}
	if err != nil {
		return err
	}
	sequence, err := model.Query[models.Sequence]().WhereEq("status", models.SequenceActive).Find(ctx, a.SequenceID)
	if db.IsNotFound(err) {
		return interaction.Reply(ctx, slack.Message{Text: "That sequence isn't active any more."})
	}
	if err != nil {
		return err
	}

	enrolled, err := Enroll(ctx, &sequence, db.Table("contacts").WhereEq("contacts.id", contact.ID), date.Now(ctx), user)
	if err != nil {
		return err
	}
	if enrolled == 1 {
		return interaction.Reply(ctx, slack.Message{Text: slack.Markdownf("Enrolled %s in %s.", contact.DisplayName(), sequence.Name)})
	}

	skips, err := EnrollmentSkips(ctx, []models.Contact{contact}, user)
	if err != nil {
		return err
	}
	skip := skips[contact.ID]
	reason, known := slackSkipReasons[skip.Reason]
	if !known {
		reason = "their lead was rejected, or they were just enrolled"
	}
	if skip.Reason == SkipInSequence {
		reason = fmt.Sprintf(reason, skip.Detail)
	}

	return interaction.Reply(ctx, slack.Message{Text: slack.Markdownf("%s wasn't enrolled: %s.", contact.DisplayName(), reason)})
}
