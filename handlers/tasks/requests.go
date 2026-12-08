package tasks

import (
	"context"
	"fmt"
	"strings"

	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
)

type StoreTask struct {
	Title string `json:"title"`
}

func (f *StoreTask) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Title, rule.Required, rule.Min(5), rule.Max(255), notRepeatedRule{}),
	)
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
