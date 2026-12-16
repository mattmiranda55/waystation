package models

import (
	"time"
)

const (
	SlackLeadCreated      = "lead.created"
	SlackLeadAssigned     = "lead.assigned"
	SlackReplyReceived    = "reply.received"
	SlackBroadcastSent    = "broadcast.sent"
	SlackSuppressionAdded = "suppression.added"
	SlackTaskOverdue      = "task.overdue"
)

type SlackEvent struct {
	Value string `json:"value"`
	Label string `json:"label"`
}

var SlackEvents = []SlackEvent{
	{SlackLeadCreated, "New lead"},
	{SlackLeadAssigned, "Lead assigned"},
	{SlackReplyReceived, "Reply received"},
	{SlackBroadcastSent, "Broadcast sent"},
	{SlackSuppressionAdded, "Suppression added"},
	{SlackTaskOverdue, "Task overdue"},
}

// The buttons Slack messages can carry. Admins turn each one off or on.
const (
	ClaimLeadAction    = "claim_lead"
	AssignLeadAction   = "assign_lead"
	CompleteTaskAction = "complete_task"
	EnrollAction       = "enroll"
)

// SlackRule posts one event to one channel.
type SlackRule struct {
	ID           int64      `json:"id"`
	Event        string     `json:"event"`
	ChannelID    string     `json:"channel"`
	ChannelName  string     `json:"channel_name"`
	Active       bool       `json:"active" db:",default"`
	LastPostedAt *time.Time `json:"last_posted_at"`
	CreatedAt    time.Time  `json:"created_at"`
	UpdatedAt    time.Time  `json:"updated_at"`
}

// SlackUser is someone in the Slack workspace, matched to the Waystation user with the same email.
type SlackUser struct {
	ID        int64     `json:"id"`
	SlackID   string    `json:"slack_id"`
	Name      string    `json:"name"`
	Handle    string    `json:"handle"`
	Email     *string   `json:"email"`
	UserID    *int64    `json:"user_id"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`

	User *User `json:"user,omitzero" model:"belongs_to"`
}

func SlackEventLabel(value string) string {
	for _, event := range SlackEvents {
		if event.Value == value {
			return event.Label
		}
	}

	return value
}

func SlackEventValues() []string {
	values := make([]string, len(SlackEvents))
	for i, event := range SlackEvents {
		values[i] = event.Value
	}

	return values
}
