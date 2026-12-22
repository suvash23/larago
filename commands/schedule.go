package commands

import (
	"context"

	"go.laravel.com/schedule"
)

func Schedule(ctx context.Context, s *schedule.Schedule) {
	s.Command("inspire").Hourly()
	s.Command("tasks:cleanup").Daily()
	s.Call("dispatch-task-due-reminders", DispatchTaskDueReminders).DailyAt("08:00")
}
