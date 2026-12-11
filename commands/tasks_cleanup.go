package commands

import (
	"context"
	"fmt"

	"go.laravel.com/console"
	"go.laravel.com/db"
)

// TasksCleanup deletes all completed tasks from the database.
type TasksCleanup struct{}

func (*TasksCleanup) Name() string        { return "tasks:cleanup" }
func (*TasksCleanup) Description() string { return "Delete all completed tasks" }

func (*TasksCleanup) Run(ctx context.Context, c *console.Console) error {
	deleted, err := db.Table("tasks").WhereEq("completed", true).Delete(ctx)
	if err != nil {
		return err
	}

	c.Info(fmt.Sprintf("Deleted %d completed task(s).", deleted))
	return nil
}
