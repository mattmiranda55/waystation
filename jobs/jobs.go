package jobs

import (
	"go.laravel.com/slack"

	"app/actions"
)

var All = []any{
	actions.SendBroadcastBatch{},
	actions.DeliverWebhook{},
	actions.RecordIncomingEvents{},
	actions.ImportStep{},
	actions.AdvanceEnrollment{},
	actions.SendDripEmail{},
	actions.RescheduleDrip{},
	actions.CheckInbox{},
	actions.PostSlackEvent{},
}

var SlackActions = []slack.Action{
	actions.ClaimLead{},
	actions.AssignLead{},
	actions.AssignContact{},
	actions.CompleteTask{},
	actions.EnrollContact{},
}
