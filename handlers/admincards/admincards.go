package admincards

import (
	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/models"
	"app/rules"
)

type CardFilters struct {
	Search       string `json:"search"`
	PartOfSpeech string `json:"part_of_speech" transform:"lowercase"`
	Topic        string `json:"topic" transform:"lowercase"`
}

func (f *CardFilters) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.PartOfSpeech, rules.PartOfSpeech()),
		rule.Field(&f.Topic, rules.ThematicTopic()),
	)
}

type StoreAdminCard struct {
	EnglishTerm       string  `json:"english_term"`
	IndonesianMeaning string  `json:"indonesian_meaning"`
	Phonetic          *string `json:"phonetic"`
	PartOfSpeech      string  `json:"part_of_speech" transform:"lowercase"`
	Topic             *string `json:"topic" transform:"lowercase"`
}

func (f *StoreAdminCard) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.EnglishTerm, rule.Required, rule.Max(200), model.Unique[models.Card]().IgnoreCase()),
		rule.Field(&f.IndonesianMeaning, rule.Required, rule.Max(255)),
		rule.Field(&f.Phonetic, rule.Max(120)),
		rule.Field(&f.PartOfSpeech, rule.Required, rules.PartOfSpeech()),
		rule.Field(&f.Topic, rules.ThematicTopic()),
	)
}

type UpdateAdminCard struct {
	EnglishTerm       validation.Sometimes[string]  `json:"english_term"`
	IndonesianMeaning validation.Sometimes[string]  `json:"indonesian_meaning"`
	Phonetic          validation.Sometimes[*string] `json:"phonetic"`
	PartOfSpeech      validation.Sometimes[string]  `json:"part_of_speech" transform:"lowercase"`
	Topic             validation.Sometimes[*string] `json:"topic" transform:"lowercase"`
}

func (f *UpdateAdminCard) Rules(r *web.Request) (validation.Rules, error) {
	card, err := model.FromRoute[models.Card](r)
	if err != nil {
		return validation.Rules{}, err
	}

	return validation.For(f,
		rule.Field(&f.EnglishTerm, rule.Required, rule.Max(200), model.Unique[models.Card]().IgnoreCase().Ignore(card)),
		rule.Field(&f.IndonesianMeaning, rule.Required, rule.Max(255)),
		rule.Field(&f.Phonetic, rule.Max(120)),
		rule.Field(&f.PartOfSpeech, rule.Required, rules.PartOfSpeech()),
		rule.Field(&f.Topic, rules.ThematicTopic()),
	), nil
}

func Index(r *web.Request) *web.Response {
	var filters CardFilters
	if err := r.QueryInto(&filters); err != nil {
		return web.Fail(err)
	}

	posFilter := models.NormalizePartOfSpeech(filters.PartOfSpeech)
	topicFilter := models.NormalizeTopic(filters.Topic)

	cards, err := model.Query[models.Card]().
		When(filters.Search != "", func(q *model.Builder[models.Card]) *model.Builder[models.Card] {
			return q.WhereGroup(func(g *model.Builder[models.Card]) *model.Builder[models.Card] {
				return g.WhereContains("english_term", filters.Search).
					OrWhereGroup(func(og *model.Builder[models.Card]) *model.Builder[models.Card] {
						return og.WhereContains("indonesian_meaning", filters.Search)
					})
			})
		}).
		When(posFilter != "", func(q *model.Builder[models.Card]) *model.Builder[models.Card] {
			return q.WhereEq("part_of_speech", posFilter)
		}).
		When(topicFilter != "", func(q *model.Builder[models.Card]) *model.Builder[models.Card] {
			return q.WhereEq("topic", topicFilter)
		}).
		OrderByDesc("id").
		Paginate(r, r.Page(15))
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Admin/Cards/Index", inertia.Props{
		"cards":         cards.WithQueryString(),
		"partsOfSpeech": models.ValidPartsOfSpeech,
		"topics":        models.ThematicTopics(),
		"filters": map[string]any{
			"search":         filters.Search,
			"part_of_speech": posFilter,
			"topic":          topicFilter,
		},
	})
}

func Store(r *web.Request) *web.Response {
	var form StoreAdminCard
	if err := r.ValidateInto(&form); err != nil {
		return web.Fail(err)
	}

	card := models.Card{
		EnglishTerm:       form.EnglishTerm,
		IndonesianMeaning: form.IndonesianMeaning,
		Phonetic:          form.Phonetic,
		PartOfSpeech:      models.NormalizePartOfSpeech(form.PartOfSpeech),
		Topic:             normalizeOptionalTopic(form.Topic),
	}
	if err := model.Create(r, &card); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", "Kosakata baru berhasil ditambahkan.")

	return web.RedirectRoute("admin.cards.index")
}

func Update(r *web.Request) *web.Response {
	card, err := model.FromRoute[models.Card](r)
	if err != nil {
		return web.Fail(err)
	}

	var form UpdateAdminCard
	if err := r.ValidateInto(&form); err != nil {
		return web.Fail(err)
	}

	values := db.Values{
		"english_term":       form.EnglishTerm,
		"indonesian_meaning": form.IndonesianMeaning,
		"phonetic":           form.Phonetic,
		"part_of_speech":     form.PartOfSpeech,
	}
	if form.PartOfSpeech.Present {
		values["part_of_speech"] = models.NormalizePartOfSpeech(form.PartOfSpeech.Value)
	}
	if form.Topic.Present {
		values["topic"] = normalizeOptionalTopic(form.Topic.Value)
	}

	if err := model.Update(r, &card, values); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", "Kosakata berhasil diperbarui.")

	return web.Back()
}

func normalizeOptionalTopic(raw *string) *string {
	if raw == nil {
		return nil
	}
	normalized := models.NormalizeTopic(*raw)
	if normalized == "" {
		return nil
	}
	return &normalized
}

func Destroy(r *web.Request) *web.Response {
	card, err := model.FromRoute[models.Card](r)
	if err != nil {
		return web.Fail(err)
	}

	if err := model.Delete(r, &card); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", "Kosakata berhasil dihapus.")

	return web.Back()
}
