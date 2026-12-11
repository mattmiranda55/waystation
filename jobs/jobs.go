package jobs

import "app/actions"

var All = []any{
	actions.SendCampaignBatch{},
	actions.DeliverWebhook{},
	actions.RecordIncomingEvents{},
	actions.ImportStep{},
	actions.AdvanceEnrollment{},
	actions.CheckInbox{},
}
