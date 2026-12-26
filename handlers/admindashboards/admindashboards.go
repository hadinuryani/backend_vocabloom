package admindashboards

import (
	"time"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/actions"
	"app/models"
)

type PosStat struct {
	Key   string `json:"key"`
	Count int    `json:"count"`
}

func Show(r *web.Request) *web.Response {
	now := date.Now(r)
	loc, startOfToday, sevenDaysAgo := actions.UserDayBounds(nil, now)

	usersCount, err := model.Query[models.User]().Count(r)
	if err != nil {
		return web.Fail(err)
	}

	bucketStats, err := actions.LoadCardBucketStats(r)
	if err != nil {
		return web.Fail(err)
	}

	reviewsCount, err := model.Query[models.ReviewLog]().Count(r)
	if err != nil {
		return web.Fail(err)
	}

	type reviewTimestampRow struct {
		ReviewedAt time.Time `db:"reviewed_at"`
	}
	var recentLogs []reviewTimestampRow
	if err := db.Table("review_logs").
		Select("reviewed_at").
		WhereGe("reviewed_at", sevenDaysAgo).
		GetInto(r, &recentLogs); err != nil {
		return web.Fail(err)
	}

	posStats := make([]PosStat, 0, len(models.ValidPartsOfSpeech))
	for _, k := range models.ValidPartsOfSpeech {
		posStats = append(posStats, PosStat{Key: k, Count: bucketStats.PosCounts[k]})
	}

	dayCounts := make(map[string]int, 7)
	reviewsToday := 0
	for _, l := range recentLogs {
		dayCounts[l.ReviewedAt.In(loc).Format("2006-01-02")]++
		if !l.ReviewedAt.Before(startOfToday) {
			reviewsToday++
		}
	}

	weeklyActivity := actions.BuildWeeklyActivity(startOfToday, dayCounts)

	recentCards, err := model.Query[models.Card]().
		OrderByDesc("id").
		Limit(6).
		Get(r)
	if err != nil {
		return web.Fail(err)
	}

	topLearners, err := model.Query[models.User]().
		WithCount("progresses").
		OrderByDesc("current_streak").
		OrderBy("id").
		Limit(5).
		Get(r)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Admin/Dashboard", inertia.Props{
		"stats": map[string]any{
			"users_count":   usersCount,
			"pos_count":     len(models.ValidPartsOfSpeech),
			"cards_count":   bucketStats.Total,
			"reviews_count": reviewsCount,
			"reviews_today": reviewsToday,
		},
		"posStats":       posStats,
		"weeklyActivity": weeklyActivity,
		"recentCards":    recentCards,
		"topLearners":    topLearners,
	})
}
