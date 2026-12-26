package seeders

import (
	"context"
	_ "embed"
	"encoding/json"
	"fmt"
	"slices"
	"strings"

	"time"

	laravel "go.laravel.com"
	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/hash"
	"go.laravel.com/model"

	"app/models"
)

//go:embed vocab_2000.json
var vocab2000JSON []byte

var All = []laravel.Seeder{
	{Name: "database", Run: database, WithoutEvents: true},
}

type seedCard struct {
	Term     string  `json:"term"`
	Meaning  string  `json:"meaning"`
	Phonetic string  `json:"phonetic"`
	Pos      string  `json:"pos"`
	Topic    *string `json:"topic"`
}

func database(ctx context.Context) error {
	now := date.Now(ctx)
	pw, err := hash.Make(ctx, "password")
	if err != nil {
		return err
	}

	_, err = model.Query[models.User]().WhereEq("email", "admin@vocabloom.app").First(ctx)
	if db.IsNotFound(err) {
		adminUser := models.User{
			Name:             "Admin Vocabloom",
			Email:            "admin@vocabloom.app",
			EmailVerifiedAt:  &now,
			Password:         pw,
			IsAdmin:          true,
			StudyDirection:   models.DirectionMixed,
			DailyNewLimit:    10,
			DailyReviewLimit: 50,
		}
		if err := model.Create(ctx, &adminUser); err != nil {
			return err
		}
	} else if err != nil {
		return err
	}

	existingCards, err := model.Query[models.Card]().OrderBy("id").Get(ctx)
	if err != nil {
		return err
	}
	isFreshSeed := len(existingCards) == 0
	existingByTerm := make(map[string]models.Card, len(existingCards))
	for _, c := range existingCards {
		existingByTerm[strings.ToLower(strings.TrimSpace(c.EnglishTerm))] = c
	}

	yesterday := now.Add(-24 * time.Hour)
	demoUser, err := model.Query[models.User]().WhereEq("email", "demo@vocabloom.app").First(ctx)
	if db.IsNotFound(err) {
		demoUser = models.User{
			Name:             "Ahmad Learner",
			Email:            "demo@vocabloom.app",
			EmailVerifiedAt:  &now,
			Password:         pw,
			StudyDirection:   models.DirectionMixed,
			DailyNewLimit:    10,
			DailyReviewLimit: 50,
			CurrentStreak:    4,
			LongestStreak:    7,
			QuizPoints:       180,
			LastStudiedAt:    &yesterday,
		}
		if err := model.Create(ctx, &demoUser); err != nil {
			return err
		}
	} else if err != nil {
		return err
	}

	communityLearners := []struct {
		name   string
		email  string
		points int
		streak int
	}{
		{name: "Siti Rahma", email: "siti.rahma@vocabloom.app", points: 420, streak: 12},
		{name: "Budi Santoso", email: "budi.santoso@vocabloom.app", points: 310, streak: 8},
		{name: "Citra Dewi", email: "citra.dewi@vocabloom.app", points: 240, streak: 6},
		{name: "Rizky Pratama", email: "rizky.pratama@vocabloom.app", points: 160, streak: 5},
		{name: "Nadia Putri", email: "nadia.putri@vocabloom.app", points: 90, streak: 3},
	}
	for _, peer := range communityLearners {
		_, peerErr := model.Query[models.User]().WhereEq("email", peer.email).First(ctx)
		if db.IsNotFound(peerErr) {
			peerUser := models.User{
				Name:             peer.name,
				Email:            peer.email,
				EmailVerifiedAt:  &now,
				Password:         pw,
				StudyDirection:   models.DirectionMixed,
				DailyNewLimit:    10,
				DailyReviewLimit: 50,
				CurrentStreak:    peer.streak,
				LongestStreak:    peer.streak,
				QuizPoints:       peer.points,
				LastStudiedAt:    &yesterday,
			}
			if err := model.Create(ctx, &peerUser); err != nil {
				return err
			}
		} else if peerErr != nil {
			return peerErr
		}
	}

	var entries []seedCard
	if err := json.Unmarshal(vocab2000JSON, &entries); err != nil {
		return fmt.Errorf("decode embedded vocab_2000.json: %w", err)
	}

	rows := make([]db.Values, 0, len(entries))
	type cardSync struct {
		id       int64
		term     string
		phonetic string
		pos      string
		topic    *string
		meaning  string
	}
	var syncs []cardSync

	legacyTermByNew := map[string]string{
		"wake up":             "wake",
		"brush teeth":         "brush",
		"browse the internet": "browse internet",
		"pack a bag":          "pack bag",
		"set an alarm":        "set alarm",
		"wash your face":      "wash face",
		"read a book":         "read book",
		"take out the trash":  "take out trash",
		"feed the pet":        "feed pet",
		"iced tea":            "ice tea",
	}

	for _, entry := range entries {
		pos := models.NormalizePartOfSpeech(entry.Pos)
		if !models.IsValidPartOfSpeech(pos) {
			return fmt.Errorf("invalid part_of_speech %q for %q", entry.Pos, entry.Term)
		}
		var topic *string
		if entry.Topic != nil && *entry.Topic != "" {
			normalized := models.NormalizeTopic(*entry.Topic)
			if !models.IsValidThematicTopic(normalized) {
				return fmt.Errorf("invalid topic %q for %q", *entry.Topic, entry.Term)
			}
			topic = &normalized
		}

		normTerm := strings.ToLower(strings.TrimSpace(entry.Term))
		existing, exists := existingByTerm[normTerm]
		if !exists {
			if legacyKey, hasLegacy := legacyTermByNew[normTerm]; hasLegacy {
				if legacyCard, foundLegacy := existingByTerm[legacyKey]; foundLegacy {
					existing = legacyCard
					exists = true
				}
			}
		}
		if exists {
			existingTopic := ""
			if existing.Topic != nil {
				existingTopic = *existing.Topic
			}
			desiredTopic := ""
			if topic != nil {
				desiredTopic = *topic
			}
			existingPhonetic := ""
			if existing.Phonetic != nil {
				existingPhonetic = *existing.Phonetic
			}
			if existing.EnglishTerm != entry.Term ||
				existing.PartOfSpeech != pos ||
				existingPhonetic != entry.Phonetic ||
				existingTopic != desiredTopic ||
				existing.IndonesianMeaning != entry.Meaning {
				syncs = append(syncs, cardSync{
					id:       existing.ID,
					term:     entry.Term,
					phonetic: entry.Phonetic,
					pos:      pos,
					topic:    topic,
					meaning:  entry.Meaning,
				})
			}
			continue
		}

		rows = append(rows, db.Values{
			"english_term":       entry.Term,
			"indonesian_meaning": entry.Meaning,
			"phonetic":           entry.Phonetic,
			"part_of_speech":     pos,
			"topic":              topic,
			"created_at":         now,
			"updated_at":         now,
		})
	}

	if len(rows) > 0 || len(syncs) > 0 {
		if err := db.Transaction(ctx, func(ctx context.Context) error {
			for chunk := range slices.Chunk(rows, 200) {
				if err := db.Table("cards").Insert(ctx, chunk...); err != nil {
					return fmt.Errorf("batch insert seed cards: %w", err)
				}
			}
			for _, item := range syncs {
				if _, err := db.Table("cards").WhereEq("id", item.id).Update(ctx, db.Values{
					"english_term":       item.term,
					"phonetic":           item.phonetic,
					"part_of_speech":     item.pos,
					"topic":              item.topic,
					"indonesian_meaning": item.meaning,
					"updated_at":         now,
				}); err != nil {
					return fmt.Errorf("sync seeded card metadata: %w", err)
				}
			}
			return nil
		}); err != nil {
			return err
		}
	}

	if !isFreshSeed {
		return nil
	}

	seededCards, err := model.Query[models.Card]().OrderBy("id").Limit(15).Get(ctx)
	if err != nil {
		return err
	}

	if len(seededCards) >= 11 {
		sampleProgress := []models.UserCardProgress{
			{
				UserID:         demoUser.ID,
				CardID:         seededCards[0].ID, // thrive -> bloom
				Stage:          models.StageBloom,
				EaseFactor:     2.65,
				Stability:      28.0,
				IntervalDays:   25,
				Repetitions:    5,
				DueAt:          now.Add(18 * 24 * time.Hour),
				LastReviewedAt: &yesterday,
			},
			{
				UserID:         demoUser.ID,
				CardID:         seededCards[8].ID, // resilient -> bud
				Stage:          models.StageBud,
				EaseFactor:     2.5,
				Stability:      7.0,
				IntervalDays:   7,
				Repetitions:    3,
				DueAt:          now.Add(-2 * time.Hour),
				LastReviewedAt: &yesterday,
			},
			{
				UserID:         demoUser.ID,
				CardID:         seededCards[10].ID, // vivid -> sprout
				Stage:          models.StageSprout,
				EaseFactor:     2.35,
				Stability:      1.0,
				IntervalDays:   1,
				Repetitions:    1,
				DueAt:          now.Add(-30 * time.Minute),
				LastReviewedAt: &yesterday,
			},
			{
				UserID:         demoUser.ID,
				CardID:         seededCards[9].ID, // reluctant -> wilted
				Stage:          models.StageSprout,
				EaseFactor:     2.1,
				Stability:      1.0,
				IntervalDays:   1,
				Repetitions:    1,
				Lapses:         1,
				DueAt:          now.Add(-48 * time.Hour),
				LastReviewedAt: &yesterday,
			},
		}
		for i := range sampleProgress {
			if err := model.Create(ctx, &sampleProgress[i]); err != nil {
				return err
			}
		}
	}

	return nil
}
