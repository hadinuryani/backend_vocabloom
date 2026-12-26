package topics

import (
	"go.laravel.com/web"

	"app/actions"
	"app/models"
)

type TopicCatalogItem struct {
	models.TopicInfo
	CardCount int `json:"card_count"`
}

func Index(r *web.Request) *web.Response {
	stats, err := actions.LoadCardBucketStats(r)
	if err != nil {
		return web.Fail(err)
	}

	items := make([]TopicCatalogItem, 0, len(models.AllTopics))
	for _, topic := range models.AllTopics {
		count := stats.TopicCounts[topic.ID]
		if topic.PartOfSpeechKey != "" {
			count = stats.PosCounts[topic.PartOfSpeechKey]
		}
		items = append(items, TopicCatalogItem{
			TopicInfo: topic,
			CardCount: count,
		})
	}

	return web.JSON(map[string]any{
		"topics": items,
		"total":  len(items),
	})
}
