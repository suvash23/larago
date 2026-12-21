package events

import (
	"fmt"

	"go.laravel.com/broadcast"
)

type TaskUpdated struct {
	UserID    int64  `json:"user_id"`
	TaskID    int64  `json:"task_id"`
	TaskTitle string `json:"task_title"`
	Action    string `json:"action"`
}

func (e TaskUpdated) BroadcastOn() []broadcast.Channel {
	return []broadcast.Channel{
		broadcast.Private(fmt.Sprintf("tasks.%d", e.UserID)),
	}
}
