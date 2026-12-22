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
	s.Call("start-due-broadcasts", actions.StartDueBroadcasts).EveryMinute().WithoutOverlapping()
	s.Call("recover-broadcasts", actions.RecoverBroadcasts).EveryFiveMinutes().WithoutOverlapping()
	s.Call("advance-due-enrollments", actions.AdvanceDueEnrollments).EveryMinute().WithoutOverlapping()
	s.Call("send-due-drip-emails", actions.SendDueDripEmails).EveryMinute().WithoutOverlapping()
	s.Call("reschedule-date-drips", actions.RescheduleDateDrips).Hourly().WithoutOverlapping()
	s.Call("check-inboxes", actions.CheckInboxes).EveryFiveMinutes().WithoutOverlapping()
	s.Call("renew-mail-subscriptions", actions.RenewMailSubscriptions).Hourly().WithoutOverlapping()
	s.Call("post-overdue-tasks", actions.PostOverdueTasks).EveryFiveMinutes().WithoutOverlapping()
	s.Call("prune-embed-sessions", actions.PruneEmbedSessions).Hourly().WithoutOverlapping()
	s.Call("prune-notifications", actions.PruneNotifications).Daily().WithoutOverlapping()
	s.Call("prune-oauth", actions.PruneOAuth).Hourly().WithoutOverlapping()
}
