package feature_test

import (
	"testing"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/laraveltest"
	"go.laravel.com/mail"
	"go.laravel.com/mailtest"
	"go.laravel.com/queuetest"

	"app/commands"
	"app/database/factories"
	"app/jobs"
	"app/mails"
	"app/models"
	"app/tests"
)

func TestDispatchTaskDueRemindersQueuesEligibleTasksOnce(t *testing.T) {
	client := tests.New(t)
	queued := queuetest.New(client)
	user := client.Create(factories.User)
	otherUser := client.Create(factories.User)
	today := date.Of(client.Now())
	tomorrow := today.AddDays(1)
	task := createReminderTestTask(t, client, user, "Prepare release notes", tomorrow, false)

	createReminderTestTask(t, client, user, "Completed task", tomorrow, true)
	createReminderTestTask(t, client, user, "Due today", today, false)
	otherTask := createReminderTestTask(t, client, otherUser, "Other user's task", tomorrow, false)

	if err := commands.DispatchTaskDueReminders(client.Context()); err != nil {
		t.Fatalf("expected due reminders to be dispatched: %v", err)
	}

	queued.AssertPushedTimes[jobs.SendTaskDueReminder](2)
	queued.AssertPushed(func(job queuetest.Job[jobs.SendTaskDueReminder]) bool {
		return job.Job.TaskID == task.ID && job.Job.DueDate == tomorrow
	})
	queued.AssertPushed(func(job queuetest.Job[jobs.SendTaskDueReminder]) bool {
		return job.Job.TaskID == otherTask.ID && job.Job.DueDate == tomorrow
	})
	client.AssertDatabaseCount("task_reminders", 2)

	if err := commands.DispatchTaskDueReminders(client.Context()); err != nil {
		t.Fatalf("expected repeated dispatch to succeed: %v", err)
	}

	queued.AssertPushedTimes[jobs.SendTaskDueReminder](2)
	client.AssertDatabaseCount("task_reminders", 2)
}

func TestSendTaskDueReminderEmailsCurrentTaskOwner(t *testing.T) {
	client := tests.New(t)
	emails := mailtest.New(client)
	user := client.Create(factories.User)
	dueDate := date.Of(client.Now()).AddDays(1)
	task := createReminderTestTask(t, client, user, "Prepare release notes", dueDate, false)

	client.Attempt(jobs.SendTaskDueReminder{
		TaskID:  task.ID,
		DueDate: dueDate,
	}).AssertSucceeded()

	emails.AssertSent(func(reminder mails.TaskDueReminder, email *mail.Email) bool {
		return reminder.TaskTitle == task.Title &&
			reminder.DueDate == dueDate &&
			email.HasTo(user.Email)
	})
}

func TestSendTaskDueReminderSkipsIneligibleTasks(t *testing.T) {
	client := tests.New(t)
	emails := mailtest.New(client)
	user := client.Create(factories.User)
	dueDate := date.Of(client.Now()).AddDays(1)
	completed := createReminderTestTask(t, client, user, "Completed task", dueDate, true)
	rescheduled := createReminderTestTask(t, client, user, "Rescheduled task", dueDate, false)

	_, err := db.Table("tasks").WhereEq("id", rescheduled.ID).Update(client.Context(), db.Values{
		"due_date": dueDate.AddDays(1),
	})
	if err != nil {
		t.Fatalf("expected task to be rescheduled: %v", err)
	}

	for _, task := range []models.Task{completed, rescheduled} {
		client.Attempt(jobs.SendTaskDueReminder{
			TaskID:  task.ID,
			DueDate: dueDate,
		}).AssertSucceeded()
	}

	emails.AssertNothingSent()
}

func createReminderTestTask(
	t *testing.T,
	client *laraveltest.Client,
	user models.User,
	title string,
	dueDate date.Date,
	completed bool,
) models.Task {
	t.Helper()

	now := client.Now()
	task, err := db.Table("tasks").InsertReturning[models.Task](client.Context(), db.Values{
		"user_id":    user.ID,
		"title":      title,
		"priority":   "medium",
		"due_date":   dueDate,
		"completed":  completed,
		"created_at": now,
		"updated_at": now,
	})
	if err != nil {
		t.Fatalf("expected task to be created: %v", err)
	}

	return task
}
