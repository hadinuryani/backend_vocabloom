package quizquestions

import (
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions"
	"app/models"
	"app/rules"
)

type QuizFilter struct {
	PartOfSpeech string `json:"part_of_speech" transform:"lowercase"`
	Topic        string `json:"topic" transform:"lowercase"`
	Direction    string `json:"direction" transform:"lowercase"`
	Limit        int    `json:"limit"`
}

func (f *QuizFilter) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.PartOfSpeech, rules.PartOfSpeech()),
		rule.Field(&f.Topic, rules.ThematicTopic()),
		rule.Field(&f.Direction, rules.StudyDirection()),
		rule.Field(&f.Limit, rule.Between(0, 30)),
	)
}

func Index(r *web.Request) *web.Response {
	var filters QuizFilter
	if err := r.QueryInto(&filters); err != nil {
		return web.Fail(err)
	}

	res, err := actions.BuildQuizQuestions(
		r,
		models.CurrentUser(r),
		filters.PartOfSpeech,
		filters.Topic,
		filters.Direction,
		filters.Limit,
	)
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(res)
}
