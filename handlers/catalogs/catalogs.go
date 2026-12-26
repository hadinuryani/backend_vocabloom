package catalogs

import (
	"strings"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/models"
	"app/rules"
)

type CatalogFilter struct {
	UpdatedSince string `json:"updated_since"`
}

func (f *CatalogFilter) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.UpdatedSince, rules.RFC3339Timestamp()),
	)
}

func Index(r *web.Request) *web.Response {
	var filters CatalogFilter
	if err := r.QueryInto(&filters); err != nil {
		return web.Fail(err)
	}

	serverTime := date.Now(r).UTC()
	totalCards, err := model.Query[models.Card]().Count(r)
	if err != nil {
		return web.Fail(err)
	}

	query := model.Query[models.Card]().OrderBy("updated_at").OrderBy("id")
	hasSince := false
	if rawSince := strings.TrimSpace(filters.UpdatedSince); rawSince != "" {
		since, err := time.Parse(time.RFC3339Nano, rawSince)
		if err != nil {
			return web.Fail(err)
		}
		hasSince = true
		query = query.WhereGt("updated_at", since.UTC())
	}

	cards, err := query.Get(r)
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(map[string]any{
		"cards":       cards,
		"server_time": serverTime.Format(time.RFC3339Nano),
		"total_cards": totalCards,
		"is_delta":    hasSince,
	})
}
