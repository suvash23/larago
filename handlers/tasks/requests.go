package tasks

import (
	"context"
	"fmt"
	"strings"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
)

type StoreTask struct {
	Title    string `json:"title"`
	Priority string `json:"priority"`
	DueDate  string `json:"due_date"`
}

func (f *StoreTask) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Title, rule.Required, rule.Min(5), rule.Max(255), notRepeatedRule{}),
		rule.Field(&f.Priority, rule.In("low", "medium", "high")),
	)
}

func (f StoreTask) values(now time.Time) db.Values {
	priority := strings.TrimSpace(f.Priority)
	if priority == "" {
		priority = "medium"
	}

	var dueDate any
	if d := strings.TrimSpace(f.DueDate); d != "" {
		if parsed, err := time.Parse("2006-01-02", d); err == nil {
			dueDate = parsed
		}
	}

	return db.Values{
		"title":      strings.TrimSpace(f.Title),
		"priority":   priority,
		"due_date":   dueDate,
		"updated_at": now,
	}
}

type notRepeatedRule struct{}

func (notRepeatedRule) Validate(_ context.Context, field validation.Field) error {
	s := strings.TrimSpace(fmt.Sprint(field.Value))
	if s == "" {
		return nil
	}

	var first rune
	for i, r := range s {
		if i == 0 {
			first = r
			continue
		}
		if r != first {
			return nil
		}
	}

	return &validation.Failure{Message: "The :attribute cannot be a single repeated character."}
}
