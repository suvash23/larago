package models

import (
	"context"
	"time"

	"go.laravel.com/auth"
	"go.laravel.com/date"
)

type Task struct {
	ID        int64      `json:"id"`
	UserID    *int64     `json:"user_id"`
	Title     string     `json:"title"`
	Priority  string     `json:"priority"`
	DueDate   *date.Date `json:"due_date"`
	Completed bool       `json:"completed"`
	CreatedAt time.Time  `json:"created_at"`
	UpdatedAt time.Time  `json:"updated_at"`
}

func UpdateTask(task *Task) auth.Ability[User] {
	return func(_ context.Context, user *User) error {
		if !ownsTask(task, user) {
			return auth.DenyAsNotFound()
		}
		return nil
	}
}

func ToggleTask(task *Task) auth.Ability[User] {
	return func(_ context.Context, user *User) error {
		if !ownsTask(task, user) {
			return auth.DenyAsNotFound()
		}
		return nil
	}
}

func DeleteTask(task *Task) auth.Ability[User] {
	return func(_ context.Context, user *User) error {
		if !ownsTask(task, user) {
			return auth.DenyAsNotFound()
		}
		return nil
	}
}

func ownsTask(task *Task, user *User) bool {
	return task.UserID != nil && *task.UserID == user.ID
}
