package actions

import (
	"context"
	"fmt"
	"strconv"
	"strings"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/notification"
	"go.laravel.com/queue"
	"go.laravel.com/slack"
	"go.laravel.com/urls"

	"app/models"
)

// SlackPost is a message for one Slack channel.
type SlackPost struct {
	Message slack.Message
}

func (n SlackPost) Messages(notification.Routes) (notification.Messages, error) {
	return notification.Messages{Channels: []any{n.Message}}, nil
}

// NotifySlack queues a post of the event to each channel with an active rule for it.
func NotifySlack(ctx context.Context, event string, subjectID int64, text string) error {
	if !SlackReady(ctx) {
		return nil
	}
	rules, err := db.Table("slack_rules").WhereEq("event", event).WhereEq("active", true).Pluck[int64](ctx, "id")
	if err != nil {
		return err
	}
	for _, ruleID := range rules {
		if _, err := queue.Dispatch(ctx, PostSlackEvent{RuleID: ruleID, SubjectID: subjectID, Text: text}); err != nil {
			return err
		}
	}

	return nil
}

// PostSlackEvent posts one event to the channel of one rule. Text carries what isn't stored, like a reply's preview.
type PostSlackEvent struct {
	RuleID    int64  `json:"rule_id"`
	SubjectID int64  `json:"subject_id"`
	Text      string `json:"text"`
}

func (j PostSlackEvent) Handle(ctx context.Context) error {
	rule, err := model.Find[models.SlackRule](ctx, j.RuleID)
	if db.IsNotFound(err) {
		return nil
	}
	if err != nil || !rule.Active || !SlackReady(ctx) {
		return err
	}

	message, err := SlackEventMessage(ctx, rule.Event, j.SubjectID, j.Text, "")
	if db.IsNotFound(err) {
		return nil
	}
	if err != nil {
		return err
	}

	return PostToSlack(ctx, &rule, message)
}

// PostToSlack sends the message to the rule's channel and notes when it last posted.
func PostToSlack(ctx context.Context, rule *models.SlackRule, message slack.Message) error {
	routes := notification.Routes{"slack": slack.Route{Channel: rule.ChannelID}}
	if err := notification.Send(ctx, SlackPost{Message: message}, routes); err != nil {
		return err
	}
	_, err := db.Table("slack_rules").WhereEq("id", rule.ID).Update(ctx, db.Values{"last_posted_at": date.Now(ctx)})

	return err
}

// SlackEventMessage builds the message for an event about one record, with an optional note under it.
func SlackEventMessage(ctx context.Context, event string, subjectID int64, text string, note slack.Markdown) (slack.Message, error) {
	settings, err := models.CurrentSettings(ctx)
	if err != nil {
		return slack.Message{}, err
	}

	var card slackCard
	switch event {
	case models.SlackLeadCreated, models.SlackLeadAssigned:
		card, err = leadCard(ctx, settings, event, subjectID)
	case models.SlackReplyReceived:
		card, err = replyCard(ctx, settings, subjectID, text)
	case models.SlackCampaignSent:
		card, err = campaignCard(ctx, subjectID)
	case models.SlackSuppressionAdded:
		card, err = suppressionCard(ctx, subjectID)
	case models.SlackTaskOverdue:
		card, err = taskCard(ctx, settings, subjectID)
	default:
		return slack.Message{}, fmt.Errorf("actions: no Slack message for %q", event)
	}
	if err != nil {
		return slack.Message{}, err
	}
	if note != "" {
		card.context = note
		links := []slack.Element{}
		for _, element := range card.buttons {
			if button, ok := element.(slack.Button); ok && button.URL != "" {
				links = append(links, button)
			}
		}
		card.buttons = links
	}

	return card.message(), nil
}

// slackCard is the shape every Waystation message in Slack shares: a bold title, an optional quote, fields,
// buttons and a line of small print.
type slackCard struct {
	title   slack.Markdown
	text    slack.Markdown
	fields  []slack.Field
	buttons []slack.Element
	context slack.Markdown
}

func (c slackCard) message() slack.Message {
	text := "*" + c.title + "*"
	if c.text != "" {
		text += "\n" + c.text
	}
	blocks := []slack.Block{slack.Section{Text: text, Fields: c.fields}}
	if len(c.buttons) > 0 {
		blocks = append(blocks, slack.Actions{Elements: c.buttons})
	}
	if c.context != "" {
		blocks = append(blocks, slack.Context{Elements: []slack.ContextElement{c.context}})
	}

	return slack.Message{Text: c.title, Blocks: blocks}
}

func field(label string, value slack.Markdown) slack.Field {
	return slack.Field{Label: slack.Escape(label), Value: value}
}

func openButton(ctx context.Context, label, path string) slack.Button {
	return slack.Button{Label: label, URL: urls.To(ctx, path)}
}

func contactName(contact *models.Contact) slack.Markdown {
	if contact.Company == nil {
		return slack.Escape(contact.DisplayName())
	}

	return slack.Markdownf("%s, %s", contact.DisplayName(), contact.Company.Name)
}

func ownerName(ctx context.Context, owner *models.User) (slack.Markdown, error) {
	if owner == nil {
		return "Unassigned", nil
	}

	return slackName(ctx, owner)
}

func leadCard(ctx context.Context, settings *models.Settings, event string, leadID int64) (slackCard, error) {
	lead, err := model.Query[models.InboundLead]().With("contact.company", "contact.owner", "lead_source").Find(ctx, leadID)
	if err != nil {
		return slackCard{}, err
	}
	contact := lead.Contact
	owner, err := ownerName(ctx, contact.Owner)
	if err != nil {
		return slackCard{}, err
	}
	company := "None"
	if contact.Company != nil {
		company = contact.Company.Name
	}

	card := slackCard{}
	if event == models.SlackLeadCreated {
		card.title = slack.Markdownf("New lead: %s", contact.DisplayName())
		if contact.Company != nil {
			card.title = slack.Markdownf("New lead: %s at %s", contact.DisplayName(), company)
		}
		card.fields = []slack.Field{field("Email", slack.Escape(contact.Email)), field("Source", slack.Escape(lead.LeadSource.Name))}
		if contact.JobTitle != nil {
			card.fields = append(card.fields, field("Job title", slack.Escape(*contact.JobTitle)))
		}
		card.fields = append(card.fields, field("Owner", owner))
		if lead.Routing == models.RoutedByRule && lead.RoutingLabel != nil {
			card.context = slack.Markdownf("Routed by %s", *lead.RoutingLabel)
		}
		if contact.OwnerID == nil && settings.AllowsSlack(models.ClaimLeadAction) {
			card.buttons = append(card.buttons, slack.Button{Label: "Claim", Action: ClaimLead{LeadID: lead.ID}, Style: slack.Primary})
		}
	} else {
		card.title = slack.Markdownf("%s was assigned to %s", contact.DisplayName(), owner)
		assignedBy := map[models.LeadRouting]string{
			models.RoutedFallback: "Fallback owner",
			models.ExistingOwner:  "Existing owner",
		}[lead.Routing]
		if lead.RoutingLabel != nil {
			assignedBy = *lead.RoutingLabel
		}
		if lead.Routing == models.Reassigned && lead.RoutingLabel != nil {
			assignedBy = "Reassigned by " + *lead.RoutingLabel
		}
		card.fields = []slack.Field{
			field("Company", slack.Escape(company)),
			field("Source", slack.Escape(lead.LeadSource.Name)),
			field("Assigned by", slack.Escape(assignedBy)),
		}
	}
	if settings.AllowsSlack(models.AssignLeadAction) {
		placeholder := "Assign to…"
		if contact.OwnerID != nil {
			placeholder = "Reassign to…"
		}
		card.buttons = append(card.buttons, slack.UsersSelect{Placeholder: placeholder, Action: AssignLead{LeadID: lead.ID, Event: event}})
	}
	card.buttons = append(card.buttons, openButton(ctx, "Open in Waystation", fmt.Sprintf("/contacts/%d", contact.ID)))

	return card, nil
}

func replyCard(ctx context.Context, settings *models.Settings, enrollmentID int64, text string) (slackCard, error) {
	enrollment, err := model.Query[models.Enrollment]().With("sequence", "contact.company", "contact.owner").Find(ctx, enrollmentID)
	if err != nil {
		return slackCard{}, err
	}
	contact := enrollment.Contact
	owner, err := ownerName(ctx, contact.Owner)
	if err != nil {
		return slackCard{}, err
	}
	company := "None"
	if contact.Company != nil {
		company = contact.Company.Name
	}
	if runes := []rune(text); len(runes) > 500 {
		text = string(runes[:500]) + "…"
	}

	card := slackCard{
		title:  slack.Markdownf("%s replied to %s", contact.DisplayName(), enrollment.Sequence.Name),
		text:   slack.Escape(text),
		fields: []slack.Field{field("Company", slack.Escape(company)), field("Owner", owner)},
	}
	if enrollment.Sequence.StopOnReply {
		card.context = "Unenrolled from the sequence after the reply"
	}
	if settings.AllowsSlack(models.EnrollAction) {
		enroll, err := enrollMenu(ctx, contact.ID)
		if err != nil {
			return slackCard{}, err
		}
		card.buttons = append(card.buttons, enroll...)
	}
	card.buttons = append(card.buttons, openButton(ctx, "Open in Waystation", fmt.Sprintf("/contacts/%d", contact.ID)))

	return card, nil
}

// enrollMenu lists up to 100 active sequences to enroll the contact in, or nothing when there are none.
func enrollMenu(ctx context.Context, contactID int64) ([]slack.Element, error) {
	sequences, err := model.Query[models.Sequence]().WhereEq("status", models.SequenceActive).OrderBy("name").Limit(100).Get(ctx)
	if err != nil || len(sequences) == 0 {
		return nil, err
	}
	options := make([]slack.Option, len(sequences))
	for i, sequence := range sequences {
		options[i] = slack.Option{Label: sequence.Name, Action: EnrollContact{ContactID: contactID, SequenceID: sequence.ID}}
	}

	return []slack.Element{slack.Select{Placeholder: "Enroll in sequence…", Options: options}}, nil
}

func campaignCard(ctx context.Context, campaignID int64) (slackCard, error) {
	campaign, err := model.Query[models.Campaign]().With("list", "sent_by").Find(ctx, campaignID)
	if err != nil {
		return slackCard{}, err
	}
	audience, sender := "None", "None"
	if campaign.List != nil {
		audience = campaign.List.Name
	}
	if campaign.SentBy != nil {
		sender = campaign.SentBy.Name
	}

	return slackCard{
		title: slack.Markdownf("%s was sent", campaign.Name),
		fields: []slack.Field{
			field("Sent to", slack.Escape(audience)),
			field("Recipients", slack.Escape(thousands(campaign.RecipientsCount))),
			field("Skipped", slack.Escape(thousands(campaign.SkippedCount)+" suppressed or opted out")),
			field("Sent by", slack.Escape(sender)),
		},
		buttons: []slack.Element{openButton(ctx, "View report", fmt.Sprintf("/campaigns/%d", campaign.ID))},
	}, nil
}

func suppressionCard(ctx context.Context, suppressionID int64) (slackCard, error) {
	suppression, err := model.Find[models.Suppression](ctx, suppressionID)
	if err != nil {
		return slackCard{}, err
	}

	card := slackCard{
		title:   slack.Markdownf("%s was suppressed", suppression.Email),
		fields:  []slack.Field{field("Reason", slack.Escape(humanize(string(suppression.Reason)))), field("Source", slack.Escape(suppression.SourceName))},
		buttons: []slack.Element{openButton(ctx, "View suppression", fmt.Sprintf("/suppressions/%d", suppression.ID))},
	}
	if suppression.Detail != nil {
		card.text = slack.Escape(*suppression.Detail)
	}
	contact, err := model.Query[models.Contact]().With("company").WhereEq("normalized_email", suppression.Email).First(ctx)
	if err == nil {
		card.fields = append(card.fields, field("Contact", contactName(&contact)))
	} else if !db.IsNotFound(err) {
		return slackCard{}, err
	}

	return card, nil
}

func taskCard(ctx context.Context, settings *models.Settings, taskID int64) (slackCard, error) {
	task, err := model.Query[models.Task]().With("assignee", "contact.company").Find(ctx, taskID)
	if err != nil {
		return slackCard{}, err
	}
	assignee, err := slackName(ctx, task.Assignee)
	if err != nil {
		return slackCard{}, err
	}

	card := slackCard{title: slack.Markdownf("Overdue: %s", task.Title)}
	if task.CompletedAt != nil {
		card.title = slack.Markdownf("Done: %s", task.Title)
	}
	if task.Contact != nil {
		card.fields = append(card.fields, field("Contact", contactName(task.Contact)))
	}
	card.fields = append(card.fields, field("Assignee", assignee))
	if task.DueAt != nil {
		card.fields = append(card.fields, field("Due", slack.Date(*task.DueAt)))
	}
	if task.CompletedAt == nil && settings.AllowsSlack(models.CompleteTaskAction) {
		card.buttons = append(card.buttons, slack.Button{Label: "Complete task", Action: CompleteTask{TaskID: task.ID}, Style: slack.Primary})
	}
	open := "/tasks"
	if task.ContactID != nil {
		open = fmt.Sprintf("/contacts/%d", *task.ContactID)
	}
	card.buttons = append(card.buttons, openButton(ctx, "Open in Waystation", open))

	return card, nil
}

func thousands(n int) string {
	digits := strconv.Itoa(n)
	var out strings.Builder
	for i, digit := range digits {
		if i > 0 && (len(digits)-i)%3 == 0 {
			out.WriteByte(',')
		}
		out.WriteRune(digit)
	}

	return out.String()
}

// PostOverdueTasks posts each task that went overdue in the last day, once. Older ones are left out, so turning
// the rule on doesn't flood the channel.
func PostOverdueTasks(ctx context.Context) error {
	if !SlackReady(ctx) {
		return nil
	}
	watched, err := db.Table("slack_rules").WhereEq("event", models.SlackTaskOverdue).WhereEq("active", true).Exists(ctx)
	if err != nil || !watched {
		return err
	}

	now := date.Now(ctx)
	tasks, err := db.Table("tasks").
		WhereNull("completed_at").
		WhereNull("overdue_posted_at").
		WhereLt("due_at", now).
		WhereGe("due_at", now.Add(-24*time.Hour)).
		OrderBy("id").
		Pluck[int64](ctx, "id")
	if err != nil {
		return err
	}
	for _, id := range tasks {
		err := db.Transaction(ctx, func(ctx context.Context) error {
			if _, err := db.Table("tasks").WhereEq("id", id).Update(ctx, db.Values{"overdue_posted_at": now}); err != nil {
				return err
			}

			return NotifySlack(ctx, models.SlackTaskOverdue, id, "")
		})
		if err != nil {
			return err
		}
	}

	return nil
}
