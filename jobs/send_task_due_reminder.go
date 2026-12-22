package jobs

import (
	"context"
	"fmt"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/mail"
	"go.laravel.com/model"

	"app/mails"
	"app/models"
)

type SendTaskDueReminder struct {
	TaskID  int64     `json:"task_id"`
	DueDate date.Date `json:"due_date"`
}

func (j SendTaskDueReminder) Handle(ctx context.Context) error {
	tasks, err := db.Table("tasks").
		WhereEq("id", j.TaskID).
		WhereEq("due_date", j.DueDate).
		WhereEq("completed", false).
		WhereNotNull("user_id").
		Get[models.Task](ctx)
	if err != nil {
		return fmt.Errorf("load task %d for due reminder: %w", j.TaskID, err)
	}
	if len(tasks) == 0 {
		return nil
	}

	task := tasks[0]
	if task.UserID == nil {
		return nil
	}

	user, err := model.Find[models.User](ctx, *task.UserID)
	if err != nil {
		return fmt.Errorf("load owner for task %d: %w", task.ID, err)
	}

	return mail.To(mail.Addr(user.Email, user.Name)).Send(ctx, mails.TaskDueReminder{
		TaskTitle: task.Title,
		DueDate:   j.DueDate,
	})
}
