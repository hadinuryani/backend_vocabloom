package cards

import (
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions"
	"app/models"
	"app/rules"
)

type CardFilter struct {
	PartOfSpeech string `json:"part_of_speech" transform:"lowercase"`
	Topic        string `json:"topic" transform:"lowercase"`
	Limit        int    `json:"limit"`
}

func (f *CardFilter) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.PartOfSpeech, rules.PartOfSpeech()),
		rule.Field(&f.Topic, rules.ThematicTopic()),
		rule.Field(&f.Limit, rule.Between(0, 10000)),
	)
}

func Index(r *web.Request) *web.Response {
	var filters CardFilter
	if err := r.QueryInto(&filters); err != nil {
		return web.Fail(err)
	}

	user := models.CurrentUser(r)
	query := model.Query[models.Card]()
	posFilter := models.NormalizePartOfSpeech(filters.PartOfSpeech)
	if posFilter != "" {
		query = query.WhereEq("part_of_speech", posFilter)
	}
	topicFilter := models.NormalizeTopic(filters.Topic)
	if topicFilter != "" {
		query = query.WhereEq("topic", topicFilter)
	}
	query = query.OrderBy("id")
	if filters.Limit > 0 {
		query = query.Limit(filters.Limit)
	}

	allCards, err := query.Get(r)
	if err != nil {
		return web.Fail(err)
	}

	enriched, err := actions.EnrichCardsWithProgress(r, user.ID, allCards)
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(map[string]any{
		"cards": enriched,
	})
}
