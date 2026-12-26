package actions

import (
	"context"
	"fmt"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/db"

	"app/models"
)

type StageCounts struct {
	Seed   int `json:"seed"`
	Sprout int `json:"sprout"`
	Bud    int `json:"bud"`
	Bloom  int `json:"bloom"`
	Wilted int `json:"wilted"`
	Total  int `json:"total"`
}

type DayActivity struct {
	Date  string `json:"date"`
	Label string `json:"label"`
	Count int    `json:"count"`
}

type LeechAlert struct {
	CardID            int64   `json:"card_id"`
	EnglishTerm       string  `json:"english_term"`
	IndonesianMeaning string  `json:"indonesian_meaning"`
	Lapses            int     `json:"lapses"`
	MnemonicHint      *string `json:"mnemonic_hint"`
}

type TreeGrowth struct {
	Level          int    `json:"level"`
	MaxLevel       int    `json:"max_level"`
	Name           string `json:"name"`
	LearnedCount   int    `json:"learned_count"`
	TotalCount     int    `json:"total_count"`
	MasteryPercent int    `json:"mastery_percent"`
}

type GardenTodaySummary struct {
	ReviewedToday    int `json:"reviewed_today"`
	NewLearnedToday  int `json:"new_learned_today"`
	DueNowCount      int `json:"due_now_count"`
	DailyNewLimit    int `json:"daily_new_limit"`
	DailyReviewLimit int `json:"daily_review_limit"`
	AccuracyPercent  int `json:"accuracy_percent"`
}

type GardenStreakSummary struct {
	CurrentStreak int  `json:"current_streak"`
	LongestStreak int  `json:"longest_streak"`
	StudiedToday  bool `json:"studied_today"`
}

type GardenOverview struct {
	User                       *models.User        `json:"user"`
	Counts                     StageCounts         `json:"counts"`
	Today                      GardenTodaySummary  `json:"today"`
	Streak                     GardenStreakSummary `json:"streak"`
	WeeklyActivity             []DayActivity       `json:"weekly_activity"`
	Leeches                    []LeechAlert        `json:"leeches"`
	PartOfSpeechCounts         map[string]int      `json:"part_of_speech_counts"`
	PartOfSpeechLearnedCounts  map[string]int      `json:"part_of_speech_learned_counts"`
	TopicCounts                map[string]int      `json:"topic_counts"`
	TopicLearnedCounts         map[string]int      `json:"topic_learned_counts"`
	TreeGrowth                 TreeGrowth          `json:"tree_growth"`
}

type progressWithCardMeta struct {
	CardID            int64     `db:"card_id"`
	Stage             string    `db:"stage"`
	DueAt             time.Time `db:"due_at"`
	Lapses            int       `db:"lapses"`
	IsLeech           bool      `db:"is_leech"`
	PersonalMnemonic  *string   `db:"personal_mnemonic"`
	PartOfSpeech      string    `db:"part_of_speech"`
	Topic             *string   `db:"topic"`
	EnglishTerm       string    `db:"english_term"`
	IndonesianMeaning string    `db:"indonesian_meaning"`
	MnemonicHint      *string   `db:"mnemonic_hint"`
}

type reviewLogSummary struct {
	Rating        int       `db:"rating"`
	PreviousStage string    `db:"previous_stage"`
	ReviewedAt    time.Time `db:"reviewed_at"`
}

func NewPosCountMap() map[string]int {
	counts := make(map[string]int, len(models.ValidPartsOfSpeech))
	for _, k := range models.ValidPartsOfSpeech {
		counts[k] = 0
	}
	return counts
}

func NewTopicCountMap() map[string]int {
	topics := models.ThematicTopics()
	counts := make(map[string]int, len(topics))
	for _, topic := range topics {
		counts[topic.ID] = 0
	}
	return counts
}

func BuildWeeklyActivity(startOfToday time.Time, dayCounts map[string]int) []DayActivity {
	weekdayLabels := [...]string{"Min", "Sen", "Sel", "Rab", "Kam", "Jum", "Sab"}
	weekly := make([]DayActivity, 0, 7)
	for i := 6; i >= 0; i-- {
		d := startOfToday.AddDate(0, 0, -i)
		key := d.Format("2006-01-02")
		weekly = append(weekly, DayActivity{
			Date:  key,
			Label: weekdayLabels[int(d.Weekday())],
			Count: dayCounts[key],
		})
	}
	return weekly
}

// BuildGardenOverview aggregates the learner's vocabulary mastery, 10-level tree growth,
// leeches, and 7-day study activity using a single pass over progress and recent review logs.
func BuildGardenOverview(ctx context.Context, user *models.User) (*GardenOverview, error) {
	now := date.Now(ctx)

	bucketStats, err := LoadCardBucketStats(ctx)
	if err != nil {
		return nil, err
	}

	progressRows, err := db.Select[progressWithCardMeta](ctx, `
		SELECT p.card_id, p.stage, p.due_at, p.lapses, p.is_leech, p.personal_mnemonic,
		       c.part_of_speech, c.topic, c.english_term, c.indonesian_meaning, c.mnemonic_hint
		FROM user_card_progress p
		INNER JOIN cards c ON c.id = p.card_id
		WHERE p.user_id = ?
	`, user.ID)
	if err != nil {
		return nil, fmt.Errorf("query garden progress rows: %w", err)
	}

	counts, dueNow, posLearnedCounts, topicLearnedCounts, leeches := summarizeCardProgress(progressRows, bucketStats.Total, now)

	reviewedToday, newLearnedToday, accuracy, weekly, err := summarizeGardenActivity(ctx, user, now)
	if err != nil {
		return nil, err
	}

	return &GardenOverview{
		User:   user,
		Counts: counts,
		Today: GardenTodaySummary{
			ReviewedToday:    reviewedToday,
			NewLearnedToday:  newLearnedToday,
			DueNowCount:      dueNow,
			DailyNewLimit:    user.DailyNewLimit,
			DailyReviewLimit: user.DailyReviewLimit,
			AccuracyPercent:  accuracy,
		},
		Streak: GardenStreakSummary{
			CurrentStreak: user.CurrentStreak,
			LongestStreak: user.LongestStreak,
			StudiedToday:  reviewedToday > 0,
		},
		WeeklyActivity:            weekly,
		Leeches:                   leeches,
		PartOfSpeechCounts:        bucketStats.PosCounts,
		PartOfSpeechLearnedCounts: posLearnedCounts,
		TopicCounts:               bucketStats.TopicCounts,
		TopicLearnedCounts:        topicLearnedCounts,
		TreeGrowth:                computeTreeGrowth(counts),
	}, nil
}

func summarizeCardProgress(
	progressRows []progressWithCardMeta,
	totalCards int,
	now time.Time,
) (StageCounts, int, map[string]int, map[string]int, []LeechAlert) {
	posLearnedCounts := NewPosCountMap()
	topicLearnedCounts := NewTopicCountMap()
	counts := StageCounts{Total: totalCards}
	dueNow := 0
	leeches := make([]LeechAlert, 0)

	for _, p := range progressRows {
		if !p.DueAt.After(now) {
			dueNow++
		}

		effStage := models.UserCardProgress{
			Stage: p.Stage,
			DueAt: p.DueAt,
		}.EffectiveStage(now)

		switch effStage {
		case models.StageBloom:
			counts.Bloom++
		case models.StageBud:
			counts.Bud++
		case models.StageWilted:
			counts.Wilted++
		default:
			counts.Sprout++
		}

		if effStage == models.StageSprout || effStage == models.StageBud || effStage == models.StageBloom {
			posKey := models.NormalizePartOfSpeech(p.PartOfSpeech)
			if _, ok := posLearnedCounts[posKey]; ok {
				posLearnedCounts[posKey]++
			}
			if p.Topic != nil && *p.Topic != "" {
				topicKey := models.NormalizeTopic(*p.Topic)
				if _, ok := topicLearnedCounts[topicKey]; ok {
					topicLearnedCounts[topicKey]++
				}
			}
		}

		if p.IsLeech {
			mnemonic := p.PersonalMnemonic
			if mnemonic == nil {
				mnemonic = p.MnemonicHint
			}
			leeches = append(leeches, LeechAlert{
				CardID:            p.CardID,
				EnglishTerm:       p.EnglishTerm,
				IndonesianMeaning: p.IndonesianMeaning,
				Lapses:            p.Lapses,
				MnemonicHint:      mnemonic,
			})
		}
	}

	if counts.Total > len(progressRows) {
		counts.Seed = counts.Total - len(progressRows)
	}

	return counts, dueNow, posLearnedCounts, topicLearnedCounts, leeches
}

func summarizeGardenActivity(
	ctx context.Context,
	user *models.User,
	now time.Time,
) (reviewedToday int, newLearnedToday int, accuracy int, weekly []DayActivity, err error) {
	loc, startOfToday, sevenDaysAgo := UserDayBounds(user, now)
	logs, err := db.Select[reviewLogSummary](ctx, `
		SELECT rating, previous_stage, reviewed_at
		FROM review_logs
		WHERE user_id = ? AND reviewed_at >= ?
	`, user.ID, sevenDaysAgo)
	if err != nil {
		return 0, 0, 0, nil, fmt.Errorf("query garden review logs: %w", err)
	}

	goodOrBetter := 0
	dayCounts := make(map[string]int, 7)

	for _, l := range logs {
		dayCounts[l.ReviewedAt.In(loc).Format("2006-01-02")]++
		if l.Rating >= models.RatingHard {
			goodOrBetter++
		}
		if !l.ReviewedAt.Before(startOfToday) {
			reviewedToday++
			if l.PreviousStage == models.StageSeed {
				newLearnedToday++
			}
		}
	}

	accuracy = 100
	if len(logs) > 0 {
		accuracy = (goodOrBetter * 100) / len(logs)
	}

	return reviewedToday, newLearnedToday, accuracy, BuildWeeklyActivity(startOfToday, dayCounts), nil
}

func computeTreeGrowth(counts StageCounts) TreeGrowth {
	learned := counts.Sprout + counts.Bud + counts.Bloom
	percent := 0
	if counts.Total > 0 {
		percent = minInt(100, (learned*100)/counts.Total)
	}

	treeTiers := [...]struct {
		minPercent int
		level      int
		name       string
	}{
		{90, 10, "Pohon Vocabloom Agung"},
		{80, 9, "Pohon Berbunga"},
		{70, 8, "Pohon Rindang"},
		{60, 7, "Pohon Rimba"},
		{50, 6, "Pohon Muda"},
		{40, 5, "Tanaman Ranting"},
		{30, 4, "Bibit Berdaun"},
		{20, 3, "Tunas Muda"},
		{10, 2, "Tunas Tumbuh"},
		{0, 1, "Tunas Awal"},
	}

	level, name := 1, "Tunas Awal"
	for _, tier := range treeTiers {
		if percent >= tier.minPercent {
			level = tier.level
			name = tier.name
			break
		}
	}

	return TreeGrowth{
		Level:          level,
		MaxLevel:       10,
		Name:           name,
		LearnedCount:   learned,
		TotalCount:     counts.Total,
		MasteryPercent: percent,
	}
}
