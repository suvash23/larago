package models

import (
	"time"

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
