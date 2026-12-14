package commands

import (
	"context"

	"go.laravel.com/schedule"

	"app/actions"
)

func Schedule(ctx context.Context, s *schedule.Schedule) {
	s.Command("inspire").Hourly()
	s.Call("refresh-segments", actions.RefreshSegments).Hourly().WithoutOverlapping()
	s.Call("recover-imports", actions.RecoverImports).EveryFiveMinutes().WithoutOverlapping()
	s.Call("check-sending-domains", actions.CheckSendingDomains).Hourly().WithoutOverlapping()
	s.Call("start-due-campaigns", actions.StartDueCampaigns).EveryMinute().WithoutOverlapping()
	s.Call("recover-campaigns", actions.RecoverCampaigns).EveryFiveMinutes().WithoutOverlapping()
	s.Call("advance-due-enrollments", actions.AdvanceDueEnrollments).EveryMinute().WithoutOverlapping()
	s.Call("check-inboxes", actions.CheckInboxes).EveryFiveMinutes().WithoutOverlapping()
	s.Call("renew-mail-subscriptions", actions.RenewMailSubscriptions).Hourly().WithoutOverlapping()
	s.Call("post-overdue-tasks", actions.PostOverdueTasks).EveryFiveMinutes().WithoutOverlapping()
}
