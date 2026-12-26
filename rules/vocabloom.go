package rules

import (
	"context"
	"strings"
	"time"

	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"

	"app/models"
)

func PartOfSpeech() rule.Check {
	return rule.In(models.ValidPartsOfSpeech...)
}

func ThematicTopic() rule.Check {
	return rule.In(models.ValidThematicTopicIDs()...)
}

func StudyDirection() rule.Check {
	return rule.In(models.DirectionEnToId, models.DirectionIdToEn, models.DirectionMixed)
}

func ReviewDirection() rule.Check {
	return rule.In(models.DirectionEnToId, models.DirectionIdToEn)
}

func ReviewMode() rule.Check {
	return rule.In(models.ModeFlip, models.ModeCloze, models.ModeTyping, models.ModeQuiz)
}

// RFC3339Timestamp ensures an optional or provided string parses as RFC3339 / RFC3339Nano.
func RFC3339Timestamp() validation.Rule {
	return rule.Func(func(_ context.Context, field validation.Field) error {
		raw := strings.TrimSpace(field.String())
		if raw == "" {
			return nil
		}
		if _, err := time.Parse(time.RFC3339Nano, raw); err != nil {
			return field.Fail("The :attribute must be a valid RFC3339 timestamp.")
		}
		return nil
	})
}
