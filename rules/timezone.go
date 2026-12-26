package rules

import (
	"context"

	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"

	"app/models"
)

// ValidTimezone ensures an optional or provided timezone matches an IANA location.
func ValidTimezone() validation.Rule {
	return rule.Func(func(_ context.Context, field validation.Field) error {
		if field.String() == "" {
			return nil
		}
		if !models.IsValidTimezone(field.String()) {
			return field.Fail("The :attribute must be a valid IANA timezone.")
		}
		return nil
	})
}
