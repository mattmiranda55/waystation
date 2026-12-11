package commands

import (
	"context"

	"go.laravel.com/schedule"

	"app/actions"
)

func Schedule(ctx context.Context, s *schedule.Schedule) {
	s.Command("inspire").Hourly()
	s.Call("refresh-segments", actions.RefreshSegments).Hourly().WithoutOverlapping()
	s.Call("check-sending-domains", actions.CheckSendingDomains).Hourly().WithoutOverlapping()
	s.Call("start-due-campaigns", actions.StartDueCampaigns).EveryMinute().WithoutOverlapping()
	s.Call("advance-due-enrollments", actions.AdvanceDueEnrollments).EveryMinute().WithoutOverlapping()
}
