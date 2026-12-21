package models

import "time"

type TaskActivity struct {
	ID        int64     `json:"id"`
	UserID    int64     `json:"user_id"`
	TaskID    int64     `json:"task_id"`
	TaskTitle string    `json:"task_title"`
	Action    string    `json:"action"`
	CreatedAt time.Time `json:"created_at"`
}
