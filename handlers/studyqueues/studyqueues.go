package studyqueues

import (
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions"
	"app/models"
	"app/rules"
)

type QueueFilter struct {
	Direction    string `json:"direction"`
	PartOfSpeech string `json:"part_of_speech" transform:"lowercase"`
	Topic        string `json:"topic" transform:"lowercase"`
}

func (f *QueueFilter) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Direction, rules.StudyDirection()),
		rule.Field(&f.PartOfSpeech, rules.PartOfSpeech()),
		rule.Field(&f.Topic, rules.ThematicTopic()),
	)
}

func Show(r *web.Request) *web.Response {
	var filters QueueFilter
	if err := r.QueryInto(&filters); err != nil {
		return web.Fail(err)
	}

	queue, err := actions.BuildStudyQueue(
		r,
		models.CurrentUser(r),
		filters.Direction,
		filters.PartOfSpeech,
		filters.Topic,
	)
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(queue)
}
