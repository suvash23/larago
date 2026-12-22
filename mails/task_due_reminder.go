package mails

import (
	"fmt"

	"go.laravel.com/date"
	"go.laravel.com/mail"
)

type TaskDueReminder struct {
	TaskTitle string
	DueDate   date.Date
}

func (m TaskDueReminder) Build() mail.Message {
	return mail.Message{
		Subject: "A task is due tomorrow",
		Text: fmt.Sprintf(
			"Reminder: %q is due tomorrow, on %s.",
			m.TaskTitle,
			m.DueDate.Format("January 2, 2006"),
		),
	}
}
