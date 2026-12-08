package jobs

import (
	"context"
	"log/slog"
)

type LogTaskActivity struct {
	TaskID int64  `json:"task_id"`
	Title  string `json:"title"`
	Action string `json:"action"`
}

func (j LogTaskActivity) Handle(ctx context.Context) error {
	slog.InfoContext(ctx, "task activity",
		"task_id", j.TaskID,
		"title", j.Title,
		"action", j.Action,
	)
	return nil
}
