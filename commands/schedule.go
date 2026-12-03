package commands

import (
	"context"

	"go.laravel.com/schedule"

	"app/jobs"
)

func Schedule(ctx context.Context, s *schedule.Schedule) {
	s.Command("inspire").Hourly()

	// 08:00 UTC: yesterday's changes, one email per user.
	s.Job(jobs.SendDailyDigests{}).Name("daily-digest").DailyAt("08:00").OnOneRunner()

	// Requeue workflow runs whose wake-up got lost, and drop finished ones.
	s.Command("workflow:recover").EveryFiveMinutes()
	s.Command("workflow:prune").Daily()
}
