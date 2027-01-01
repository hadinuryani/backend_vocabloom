package feature_test

import (
	"encoding/json"
	"strings"
	"testing"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/actions"
	"app/database/factories"
	"app/database/seeders"
	"app/models"
	"app/tests"
)

func decodeBody(t *testing.T, body string, dest any) {
	t.Helper()
	if err := json.Unmarshal([]byte(body), dest); err != nil {
		t.Fatalf("failed to decode json %q: %v", body, err)
	}
}

func TestProtectedEndpointsRequireBearerToken(t *testing.T) {
	client := tests.New(t)

	client.GetJSON("/api/v1/garden").AssertUnauthorized()
	client.GetJSON("/api/v1/cards").AssertUnauthorized()
	client.GetJSON("/api/v1/study/queue").AssertUnauthorized()
}

func TestUserCanRegisterLoginAndUpdateStudyPreferences(t *testing.T) {
	client := tests.New(t)

	regResp := client.PostJSON("/api/v1/register", map[string]any{
		"name":            "Siti Rahma",
		"email":           "Siti@Example.com",
		"password":        "secret1234",
		"study_direction": "id_to_en",
		"device_name":     "Flutter Android",
	}).AssertCreated()

	client.AssertDatabaseHas("users", db.Values{
		"email":           "siti@example.com",
		"study_direction": "id_to_en",
	})

	var regBody struct {
		Token string      `json:"token"`
		User  models.User `json:"user"`
	}
	decodeBody(t, regResp.Body, &regBody)
	if regBody.Token == "" {
		t.Fatal("expected registration response to include bearer token")
	}

	client.WithToken(regBody.Token).
		PatchJSON("/api/v1/me", map[string]any{
			"study_direction": "en_to_id",
			"daily_new_limit": 15,
		}).
		AssertOK()

	client.AssertDatabaseHas("users", db.Values{
		"id":              regBody.User.ID,
		"study_direction": "en_to_id",
		"daily_new_limit": 15,
	})

	client.PostJSON("/api/v1/login", map[string]any{
		"email":    "siti@example.com",
		"password": "wrong-password",
	}).AssertUnprocessable()

	client.PostJSON("/api/v1/login", map[string]any{
		"email":    "siti@example.com",
		"password": "secret1234",
	}).AssertOK()
}

func TestSRSStudyFlowPromotesCardThroughBloomStages(t *testing.T) {
	client := tests.New(t)
	user := tests.Create(t, client, factories.User)
	token, err := actions.IssueToken(client.Context(), &user, "Study Test")
	if err != nil {
		t.Fatal(err)
	}

	card := tests.Create(t, client, factories.Card)

	queueResp := client.WithToken(token).
		GetJSON("/api/v1/study/queue").
		AssertOK()

	var queue actions.StudyQueueResponse
	decodeBody(t, queueResp.Body, &queue)
	if len(queue.Items) != 1 || !queue.Items[0].IsNew {
		t.Fatalf("expected 1 new seed card in queue, got %+v", queue.Items)
	}

	// 1st review (Easy -> 4 days -> Bud stage)
	rev1 := client.WithToken(token).
		PostJSON("/api/v1/study/reviews", map[string]any{
			"card_id":     card.ID,
			"rating":      models.RatingEasy,
			"direction":   models.DirectionEnToId,
			"review_mode": models.ModeFlip,
			"duration_ms": 2800,
		}).
		AssertOK()

	var res1 actions.ReviewResult
	decodeBody(t, rev1.Body, &res1)
	if res1.Progress.Stage != models.StageBud {
		t.Fatalf("expected bud stage after easy first review, got %s", res1.Progress.Stage)
	}

	// Travel 5 days forward so card becomes due again, then review Easy twice to reach Bloom (>= 21 days)
	client.Travel(5 * 24 * time.Hour)
	client.WithToken(token).
		PostJSON("/api/v1/study/reviews", map[string]any{
			"card_id":     card.ID,
			"rating":      models.RatingEasy,
			"direction":   models.DirectionIdToEn,
			"review_mode": models.ModeFlip,
		}).
		AssertOK()

	client.Travel(8 * 24 * time.Hour)
	rev3 := client.WithToken(token).
		PostJSON("/api/v1/study/reviews", map[string]any{
			"card_id":     card.ID,
			"rating":      models.RatingEasy,
			"direction":   models.DirectionIdToEn,
			"review_mode": models.ModeFlip,
		}).
		AssertOK()

	var res3 actions.ReviewResult
	decodeBody(t, rev3.Body, &res3)
	if res3.Progress.Stage != models.StageBloom || res3.Progress.IntervalDays < 21 {
		t.Fatalf("expected bloom stage (>=21d), got stage=%s interval=%d", res3.Progress.Stage, res3.Progress.IntervalDays)
	}

	gardenResp := client.WithToken(token).
		GetJSON("/api/v1/garden").
		AssertOK()

	var garden struct {
		Counts struct {
			Bloom int `json:"bloom"`
		} `json:"counts"`
		TreeGrowth struct {
			Level          int    `json:"level"`
			MaxLevel       int    `json:"max_level"`
			Name           string `json:"name"`
			LearnedCount   int    `json:"learned_count"`
			TotalCount     int    `json:"total_count"`
			MasteryPercent int    `json:"mastery_percent"`
		} `json:"tree_growth"`
	}
	decodeBody(t, gardenResp.Body, &garden)
	if garden.Counts.Bloom != 1 {
		t.Fatalf("expected 1 bloomed card in garden, got %d", garden.Counts.Bloom)
	}
	if garden.TreeGrowth.Level != 10 || garden.TreeGrowth.MaxLevel != 10 || garden.TreeGrowth.MasteryPercent != 100 || garden.TreeGrowth.Name != "Pohon Vocabloom Agung" {
		t.Fatalf("expected Level 10 Pohon Vocabloom Agung at 100%% mastery, got %+v", garden.TreeGrowth)
	}
}

func TestStreakAndDailyCountsFollowUserTimezoneAcrossUTCMidnight(t *testing.T) {
	client := tests.New(t)
	user := tests.Create(t, client, factories.User, func(u *models.User) {
		u.Timezone = "Asia/Jakarta"
	})
	token, err := actions.IssueToken(client.Context(), &user, "TZ Test")
	if err != nil {
		t.Fatal(err)
	}

	c1 := tests.Create(t, client, factories.Card, func(c *models.Card) {
		c.EnglishTerm = "dawn"
		c.IndonesianMeaning = "fajar"
		c.PartOfSpeech = models.PosNoun
	})
	c2 := tests.Create(t, client, factories.Card, func(c *models.Card) {
		c.EnglishTerm = "morning"
		c.IndonesianMeaning = "pagi"
		c.PartOfSpeech = models.PosNoun
	})
	c3 := tests.Create(t, client, factories.Card, func(c *models.Card) {
		c.EnglishTerm = "midnight"
		c.IndonesianMeaning = "tengah malam"
		c.PartOfSpeech = models.PosNoun
	})

	// 2026-12-25 18:00 UTC == 2026-12-26 01:00 WIB (Day 1 in WIB)
	client.TravelTo(time.Date(2026, 12, 25, 18, 0, 0, 0, time.UTC))
	rev1 := client.WithToken(token).
		PostJSON("/api/v1/study/reviews", map[string]any{
			"card_id":     c1.ID,
			"rating":      models.RatingGood,
			"direction":   models.DirectionEnToId,
			"review_mode": models.ModeFlip,
		}).
		AssertOK()
	var res1 actions.ReviewResult
	decodeBody(t, rev1.Body, &res1)
	if res1.CurrentStreak != 1 || res1.PartOfSpeech != models.PosNoun {
		t.Fatalf("expected streak=1 and part_of_speech=noun, got streak=%d pos=%q", res1.CurrentStreak, res1.PartOfSpeech)
	}

	// 2026-12-26 04:00 UTC == 2026-12-26 11:00 WIB (UTC crossed midnight, still SAME WIB day!)
	client.TravelTo(time.Date(2026, 12, 26, 4, 0, 0, 0, time.UTC))
	rev2 := client.WithToken(token).
		PostJSON("/api/v1/study/reviews", map[string]any{
			"card_id":     c2.ID,
			"rating":      models.RatingGood,
			"direction":   models.DirectionEnToId,
			"review_mode": models.ModeFlip,
		}).
		AssertOK()
	var res2 actions.ReviewResult
	decodeBody(t, rev2.Body, &res2)
	if res2.CurrentStreak != 1 {
		t.Fatalf("expected streak to remain 1 on same WIB calendar day, got %d", res2.CurrentStreak)
	}
	client.WithToken(token).
		GetJSON("/api/v1/garden").
		AssertOK().
		AssertJSONPath("today.reviewed_today", 2)

	// 2026-12-26 18:00 UTC == 2026-12-27 01:00 WIB (UTC still Dec 26, NEXT day in WIB!)
	client.TravelTo(time.Date(2026, 12, 26, 18, 0, 0, 0, time.UTC))
	rev3 := client.WithToken(token).
		PostJSON("/api/v1/study/reviews", map[string]any{
			"card_id":     c3.ID,
			"rating":      models.RatingGood,
			"direction":   models.DirectionEnToId,
			"review_mode": models.ModeFlip,
		}).
		AssertOK()
	var res3 actions.ReviewResult
	decodeBody(t, rev3.Body, &res3)
	if res3.CurrentStreak != 2 || res3.LongestStreak != 2 {
		t.Fatalf("expected streak=2 on next WIB day, got current=%d longest=%d", res3.CurrentStreak, res3.LongestStreak)
	}
	client.WithToken(token).
		GetJSON("/api/v1/garden").
		AssertOK().
		AssertJSONPath("today.reviewed_today", 1)

	// Profile rejects invalid timezone and accepts valid IANA timezone
	client.WithToken(token).
		PatchJSON("/api/v1/me", map[string]any{"timezone": "Invalid/Zone"}).
		AssertUnprocessable().
		AssertInvalid("timezone")
	client.WithToken(token).
		PatchJSON("/api/v1/me", map[string]any{"timezone": "Asia/Tokyo"}).
		AssertOK().
		AssertJSONPath("user.timezone", "Asia/Tokyo")
}

func TestStudyQueueFiltersByPartOfSpeech(t *testing.T) {
	client := tests.New(t)
	user := tests.Create(t, client, factories.User)
	token, err := actions.IssueToken(client.Context(), &user, "POS Test")
	if err != nil {
		t.Fatal(err)
	}

	tests.Create(t, client, factories.Card, func(c *models.Card) {
		c.EnglishTerm = "thrive"
		c.IndonesianMeaning = "tumbuh subur"
		c.PartOfSpeech = "verb"
	})
	tests.Create(t, client, factories.Card, func(c *models.Card) {
		c.EnglishTerm = "breakthrough"
		c.IndonesianMeaning = "terobosan"
		c.PartOfSpeech = "noun"
	})
	tests.Create(t, client, factories.Card, func(c *models.Card) {
		c.EnglishTerm = "vivid"
		c.IndonesianMeaning = "jelas, hidup"
		c.PartOfSpeech = "adjective"
	})

	verbResp := client.WithToken(token).
		GetJSON("/api/v1/study/queue?part_of_speech=verb").
		AssertOK()

	var verbQueue actions.StudyQueueResponse
	decodeBody(t, verbResp.Body, &verbQueue)
	if len(verbQueue.Items) != 1 || verbQueue.Items[0].Card.EnglishTerm != "thrive" {
		t.Fatalf("expected only verb card 'thrive', got %+v", verbQueue.Items)
	}

	nounResp := client.WithToken(token).
		GetJSON("/api/v1/study/queue?part_of_speech=noun").
		AssertOK()

	var nounQueue actions.StudyQueueResponse
	decodeBody(t, nounResp.Body, &nounQueue)
	if len(nounQueue.Items) != 1 || nounQueue.Items[0].Card.EnglishTerm != "breakthrough" {
		t.Fatalf("expected only noun card 'breakthrough', got %+v", nounQueue.Items)
	}

	// Optional query filters in Laravel Go leniently drop invalid values and fall back to all cards
	fallbackResp := client.WithToken(token).
		GetJSON("/api/v1/study/queue?part_of_speech=invalid").
		AssertOK()

	var fallbackQueue actions.StudyQueueResponse
	decodeBody(t, fallbackResp.Body, &fallbackQueue)
	if len(fallbackQueue.Items) != 3 {
		t.Fatalf("expected lenient fallback to 3 cards, got %d", len(fallbackQueue.Items))
	}
}

func TestQuizCardsEndpointAndQuizReviewSubmission(t *testing.T) {
	client := tests.New(t)
	user := tests.Create(t, client, factories.User)
	token, err := actions.IssueToken(client.Context(), &user, "Quiz Test")
	if err != nil {
		t.Fatal(err)
	}

	verbCard := tests.Create(t, client, factories.Card, func(c *models.Card) {
		c.EnglishTerm = "mitigate"
		c.IndonesianMeaning = "meredakan"
		c.PartOfSpeech = models.PosVerb
	})
	tests.Create(t, client, factories.Card, func(c *models.Card) {
		c.EnglishTerm = "breakthrough"
		c.IndonesianMeaning = "terobosan"
		c.PartOfSpeech = models.PosNoun
	})

	cardsResp := client.WithToken(token).
		GetJSON("/api/v1/cards").
		AssertOK()

	var cardsPayload struct {
		Cards []actions.CardWithProgress `json:"cards"`
	}
	decodeBody(t, cardsResp.Body, &cardsPayload)
	if len(cardsPayload.Cards) != 2 {
		t.Fatalf("expected 2 cards from GET /api/v1/cards, got %d", len(cardsPayload.Cards))
	}

	verbOnlyResp := client.WithToken(token).
		GetJSON("/api/v1/cards?part_of_speech=verb").
		AssertOK()
	var verbPayload struct {
		Cards []actions.CardWithProgress `json:"cards"`
	}
	decodeBody(t, verbOnlyResp.Body, &verbPayload)
	if len(verbPayload.Cards) != 1 || verbPayload.Cards[0].EnglishTerm != "mitigate" {
		t.Fatalf("expected 1 verb card from filtered /api/v1/cards, got %+v", verbPayload.Cards)
	}

	quizReview := client.WithToken(token).
		PostJSON("/api/v1/study/reviews", map[string]any{
			"card_id":     verbCard.ID,
			"rating":      models.RatingGood,
			"direction":   models.DirectionEnToId,
			"review_mode": models.ModeQuiz,
			"duration_ms": 1450,
		}).
		AssertOK()

	var result actions.ReviewResult
	decodeBody(t, quizReview.Body, &result)
	if result.EffectiveStage != models.StageSprout {
		t.Fatalf("expected sprout stage after first quiz review, got %s", result.EffectiveStage)
	}
}

func TestDatabaseSeederSeeds2000UniqueCardsAcrossAllPOS(t *testing.T) {
	client := tests.New(t)

	if err := seeders.All[0].Run(client.Context()); err != nil {
		t.Fatalf("failed running database seeder: %v", err)
	}

	allCards, err := model.Query[models.Card]().OrderBy("id").Get(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if len(allCards) != 4090 {
		t.Fatalf("expected 4090 seeded cards, got %d", len(allCards))
	}

	seen := make(map[string]struct{}, len(allCards))
	posCounts := make(map[string]int, 5)
	for _, c := range allCards {
		key := strings.ToLower(strings.TrimSpace(c.EnglishTerm))
		if _, dup := seen[key]; dup {
			t.Fatalf("duplicate seeded english_term found: %q", c.EnglishTerm)
		}
		seen[key] = struct{}{}
		posCounts[c.PartOfSpeech]++
	}

	wantPOS := map[string]int{
		models.PosNoun:      2317,
		models.PosVerb:      669,
		models.PosAdjective: 679,
		models.PosAdverb:    232,
		models.PosIdiom:     193,
	}
	for pos, want := range wantPOS {
		if posCounts[pos] != want {
			t.Fatalf("expected %d cards for %s, got %d", want, pos, posCounts[pos])
		}
	}

	// Re-running seeder must be strictly idempotent without adding duplicates
	if err := seeders.All[0].Run(client.Context()); err != nil {
		t.Fatalf("re-running seeder failed: %v", err)
	}
	recount, err := model.Query[models.Card]().Count(client.Context())
	if err != nil || recount != 4090 {
		t.Fatalf("expected idempotent count 4090, got %d (err=%v)", recount, err)
	}

	// Verify demo learner endpoints handle all 4090 cards and 51 topics cleanly without SQL variable limits
	demoUser, err := model.Query[models.User]().WhereEq("email", "demo@vocabloom.app").First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	token, err := actions.IssueToken(client.Context(), &demoUser, "Scale Check")
	if err != nil {
		t.Fatal(err)
	}

	client.WithToken(token).
		GetJSON("/api/v1/garden").
		AssertOK().
		AssertJSONPath("counts.total", 4090).
		AssertJSONPath("part_of_speech_counts.noun", 2317).
		AssertJSONPath("part_of_speech_counts.verb", 669).
		AssertJSONPath("part_of_speech_counts.adjective", 679).
		AssertJSONPath("part_of_speech_counts.adverb", 232).
		AssertJSONPath("part_of_speech_counts.idiom", 193)

	topicsResp := client.GetJSON("/api/v1/topics").AssertOK()
	var topicsPayload struct {
		Total  int `json:"total"`
		Topics []struct {
			ID              string `json:"id"`
			PartOfSpeechKey string `json:"part_of_speech_key"`
			CardCount       int    `json:"card_count"`
		} `json:"topics"`
	}
	decodeBody(t, topicsResp.Body, &topicsPayload)
	if topicsPayload.Total != len(models.AllTopics) || len(topicsPayload.Topics) != 51 {
		t.Fatalf("expected 51 topics, got total=%d len=%d", topicsPayload.Total, len(topicsPayload.Topics))
	}
	for _, topic := range topicsPayload.Topics {
		if topic.CardCount < 17 {
			t.Fatalf("expected enriched >=17 card_count for topic %q, got %d", topic.ID, topic.CardCount)
		}
	}

	fruitsResp := client.WithToken(token).
		GetJSON("/api/v1/cards?topic=fruits").
		AssertOK()
	var fruitsPayload struct {
		Cards []actions.CardWithProgress `json:"cards"`
	}
	decodeBody(t, fruitsResp.Body, &fruitsPayload)
	if len(fruitsPayload.Cards) != 89 {
		t.Fatalf("expected 89 fruits cards from GET /api/v1/cards?topic=fruits, got %d", len(fruitsPayload.Cards))
	}

	animalsResp := client.WithToken(token).
		GetJSON("/api/v1/cards?topic=animals").
		AssertOK()
	var animalsPayload struct {
		Cards []actions.CardWithProgress `json:"cards"`
	}
	decodeBody(t, animalsResp.Body, &animalsPayload)
	if len(animalsPayload.Cards) != 151 {
		t.Fatalf("expected 151 animals cards from GET /api/v1/cards?topic=animals, got %d", len(animalsPayload.Cards))
	}

	colorsResp := client.WithToken(token).
		GetJSON("/api/v1/cards?topic=colors").
		AssertOK()
	var colorsPayload struct {
		Cards []actions.CardWithProgress `json:"cards"`
	}
	decodeBody(t, colorsResp.Body, &colorsPayload)
	if len(colorsPayload.Cards) != 84 {
		t.Fatalf("expected 84 colors cards from GET /api/v1/cards?topic=colors, got %d", len(colorsPayload.Cards))
	}

	foodResp := client.WithToken(token).
		GetJSON("/api/v1/cards?topic=food").
		AssertOK()
	var foodPayload struct {
		Cards []actions.CardWithProgress `json:"cards"`
	}
	decodeBody(t, foodResp.Body, &foodPayload)
	if len(foodPayload.Cards) != 127 {
		t.Fatalf("expected 127 food cards from GET /api/v1/cards?topic=food, got %d", len(foodPayload.Cards))
	}

	drinksResp := client.WithToken(token).
		GetJSON("/api/v1/cards?topic=drinks").
		AssertOK()
	var drinksPayload struct {
		Cards []actions.CardWithProgress `json:"cards"`
	}
	decodeBody(t, drinksResp.Body, &drinksPayload)
	if len(drinksPayload.Cards) != 78 {
		t.Fatalf("expected 78 drinks cards from GET /api/v1/cards?topic=drinks, got %d", len(drinksPayload.Cards))
	}

	vegetablesResp := client.WithToken(token).
		GetJSON("/api/v1/cards?topic=vegetables").
		AssertOK()
	var vegetablesPayload struct {
		Cards []actions.CardWithProgress `json:"cards"`
	}
	decodeBody(t, vegetablesResp.Body, &vegetablesPayload)
	if len(vegetablesPayload.Cards) != 94 {
		t.Fatalf("expected 94 vegetables cards from GET /api/v1/cards?topic=vegetables, got %d", len(vegetablesPayload.Cards))
	}

	clothingResp := client.WithToken(token).
		GetJSON("/api/v1/cards?topic=clothing").
		AssertOK()
	var clothingPayload struct {
		Cards []actions.CardWithProgress `json:"cards"`
	}
	decodeBody(t, clothingResp.Body, &clothingPayload)
	if len(clothingPayload.Cards) != 101 {
		t.Fatalf("expected 101 clothing cards from GET /api/v1/cards?topic=clothing, got %d", len(clothingPayload.Cards))
	}

	familyResp := client.WithToken(token).
		GetJSON("/api/v1/cards?topic=family").
		AssertOK()
	var familyPayload struct {
		Cards []actions.CardWithProgress `json:"cards"`
	}
	decodeBody(t, familyResp.Body, &familyPayload)
	if len(familyPayload.Cards) != 93 {
		t.Fatalf("expected 93 family cards from GET /api/v1/cards?topic=family, got %d", len(familyPayload.Cards))
	}

	schoolResp := client.WithToken(token).
		GetJSON("/api/v1/cards?topic=school").
		AssertOK()
	var schoolPayload struct {
		Cards []actions.CardWithProgress `json:"cards"`
	}
	decodeBody(t, schoolResp.Body, &schoolPayload)
	if len(schoolPayload.Cards) != 105 {
		t.Fatalf("expected 105 school cards from GET /api/v1/cards?topic=school, got %d", len(schoolPayload.Cards))
	}

	transportationResp := client.WithToken(token).
		GetJSON("/api/v1/cards?topic=transportation").
		AssertOK()
	var transportationPayload struct {
		Cards []actions.CardWithProgress `json:"cards"`
	}
	decodeBody(t, transportationResp.Body, &transportationPayload)
	if len(transportationPayload.Cards) != 93 {
		t.Fatalf("expected 93 transportation cards from GET /api/v1/cards?topic=transportation, got %d", len(transportationPayload.Cards))
	}

	furnitureResp := client.WithToken(token).
		GetJSON("/api/v1/cards?topic=furniture").
		AssertOK()
	var furniturePayload struct {
		Cards []actions.CardWithProgress `json:"cards"`
	}
	decodeBody(t, furnitureResp.Body, &furniturePayload)
	if len(furniturePayload.Cards) != 93 {
		t.Fatalf("expected 93 furniture cards from GET /api/v1/cards?topic=furniture, got %d", len(furniturePayload.Cards))
	}

	housePartsResp := client.WithToken(token).
		GetJSON("/api/v1/cards?topic=house_parts").
		AssertOK()
	var housePartsPayload struct {
		Cards []actions.CardWithProgress `json:"cards"`
	}
	decodeBody(t, housePartsResp.Body, &housePartsPayload)
	if len(housePartsPayload.Cards) != 93 {
		t.Fatalf("expected 93 house_parts cards from GET /api/v1/cards?topic=house_parts, got %d", len(housePartsPayload.Cards))
	}

	for topicID, expectedCount := range map[string]int{
		"buildings":   90,
		"utensils":    77,
		"cooking":     59,
		"weather":     53,
		"taste":       49,
		"body_parts":  76,
		"occupations": 73,
		"personality": 50,
		"country":     54,
		"politics":    45,
	} {
		resp := client.WithToken(token).
			GetJSON("/api/v1/cards?topic=" + topicID).
			AssertOK()
		var payload struct {
			Cards []actions.CardWithProgress `json:"cards"`
		}
		decodeBody(t, resp.Body, &payload)
		if len(payload.Cards) != expectedCount {
			t.Fatalf("expected %d %s cards, got %d", expectedCount, topicID, len(payload.Cards))
		}
	}

	numbersResp := client.WithToken(token).
		GetJSON("/api/v1/cards?topic=numbers").
		AssertOK()
	var numbersPayload struct {
		Cards []actions.CardWithProgress `json:"cards"`
	}
	decodeBody(t, numbersResp.Body, &numbersPayload)
	if len(numbersPayload.Cards) != 56 {
		t.Fatalf("expected 56 numbers cards from GET /api/v1/cards?topic=numbers, got %d", len(numbersPayload.Cards))
	}

	pronounsResp := client.WithToken(token).
		GetJSON("/api/v1/cards?topic=grammar_pronoun").
		AssertOK()
	var pronounsPayload struct {
		Cards []actions.CardWithProgress `json:"cards"`
	}
	decodeBody(t, pronounsResp.Body, &pronounsPayload)
	if len(pronounsPayload.Cards) != 51 {
		t.Fatalf("expected 51 pronoun cards from GET /api/v1/cards?topic=grammar_pronoun, got %d", len(pronounsPayload.Cards))
	}

	fruitsQueueResp := client.WithToken(token).
		GetJSON("/api/v1/study/queue?topic=fruits").
		AssertOK()
	var fruitsQueue actions.StudyQueueResponse
	decodeBody(t, fruitsQueueResp.Body, &fruitsQueue)
	if len(fruitsQueue.Items) != 50 {
		t.Fatalf("expected 50 capped fruits cards in study queue, got %d", len(fruitsQueue.Items))
	}

	client.WithToken(token).
		GetJSON("/api/v1/study/queue").
		AssertOK()

	cardsResp := client.WithToken(token).
		GetJSON("/api/v1/cards?part_of_speech=idiom").
		AssertOK()
	var idiomPayload struct {
		Cards []actions.CardWithProgress `json:"cards"`
	}
	decodeBody(t, cardsResp.Body, &idiomPayload)
	if len(idiomPayload.Cards) != 193 {
		t.Fatalf("expected 193 idiom cards from GET /api/v1/cards, got %d", len(idiomPayload.Cards))
	}

	limitedResp := client.WithToken(token).
		GetJSON("/api/v1/cards?limit=10").
		AssertOK()
	var limitedPayload struct {
		Cards []actions.CardWithProgress `json:"cards"`
	}
	decodeBody(t, limitedResp.Body, &limitedPayload)
	if len(limitedPayload.Cards) != 10 {
		t.Fatalf("expected 10 cards from /api/v1/cards?limit=10, got %d", len(limitedPayload.Cards))
	}

	quizResp := client.WithToken(token).
		GetJSON("/api/v1/quiz/questions?part_of_speech=verb&direction=mixed").
		AssertOK()
	var quizPayload actions.QuizSessionResponse
	decodeBody(t, quizResp.Body, &quizPayload)
	if quizPayload.Total != 15 || len(quizPayload.Questions) != 15 {
		t.Fatalf("expected 15 server-generated quiz questions, got total=%d len=%d", quizPayload.Total, len(quizPayload.Questions))
	}
	for _, q := range quizPayload.Questions {
		if q.Card.PartOfSpeech != models.PosVerb {
			t.Fatalf("expected verb card in filtered quiz, got %q", q.Card.PartOfSpeech)
		}
		if len(q.Options) != 4 {
			t.Fatalf("expected 4 distinct options, got %d", len(q.Options))
		}
		if q.Options[q.CorrectIndex] != q.CorrectAnswer {
			t.Fatalf("expected options[%d]=%q to equal correct_answer=%q", q.CorrectIndex, q.Options[q.CorrectIndex], q.CorrectAnswer)
		}
	}

	topicQuizResp := client.WithToken(token).
		GetJSON("/api/v1/quiz/questions?topic=fruits&limit=5").
		AssertOK()
	var topicQuizPayload actions.QuizSessionResponse
	decodeBody(t, topicQuizResp.Body, &topicQuizPayload)
	if topicQuizPayload.Total != 5 || len(topicQuizPayload.Questions) != 5 {
		t.Fatalf("expected 5 fruits quiz questions, got %d", len(topicQuizPayload.Questions))
	}
}

func TestGuestSyncMergesReviewsWithoutOverwritingExistingProgress(t *testing.T) {
	client := tests.New(t)
	user := tests.Create(t, client, factories.User)
	token, err := actions.IssueToken(client.Context(), &user, "Guest Sync")
	if err != nil {
		t.Fatal(err)
	}

	existingCard := tests.Create(t, client, factories.Card, func(c *models.Card) {
		c.EnglishTerm = "thrive"
		c.IndonesianMeaning = "tumbuh subur"
		c.PartOfSpeech = models.PosVerb
	})
	freshCard := tests.Create(t, client, factories.Card, func(c *models.Card) {
		c.EnglishTerm = "mitigate"
		c.IndonesianMeaning = "meredakan"
		c.PartOfSpeech = models.PosVerb
	})

	// Seed existing server-side progress on 'thrive' with Bloom stage (24d interval)
	_, err = actions.RecordReview(client.Context(), &user, actions.ReviewSubmission{
		CardID:     existingCard.ID,
		Rating:     models.RatingEasy,
		Direction:  models.DirectionEnToId,
		ReviewMode: models.ModeFlip,
	})
	if err != nil {
		t.Fatal(err)
	}

	// Sync 3 guest items: 'Mitigate' (case-insensitive match -> sync), 'thrive' (already on server -> skip), 'nonexistent' (skip)
	syncResp := client.WithToken(token).
		PostJSON("/api/v1/study/sync", map[string]any{
			"reviews": []map[string]any{
				{
					"english_term": "Mitigate",
					"rating":       models.RatingGood,
					"direction":    models.DirectionEnToId,
					"review_mode":  models.ModeFlip,
					"duration_ms":  950,
				},
				{
					"english_term": "thrive",
					"rating":       models.RatingAgain,
					"direction":    models.DirectionEnToId,
					"review_mode":  models.ModeQuiz,
					"duration_ms":  700,
				},
				{
					"english_term": "unknown_word",
					"rating":       models.RatingGood,
					"direction":    models.DirectionEnToId,
					"review_mode":  models.ModeFlip,
					"duration_ms":  500,
				},
			},
		}).
		AssertOK()

	var syncPayload actions.GuestSyncResult
	decodeBody(t, syncResp.Body, &syncPayload)
	if syncPayload.SyncedCount != 1 || syncPayload.SkippedCount != 2 {
		t.Fatalf("expected synced=1 skipped=2, got synced=%d skipped=%d", syncPayload.SyncedCount, syncPayload.SkippedCount)
	}

	client.AssertDatabaseHas("user_card_progress", db.Values{
		"user_id": user.ID,
		"card_id": freshCard.ID,
		"stage":   models.StageSprout,
	})
	// Server-side 'thrive' progress must remain Bud (RatingEasy) and NOT be downgraded by RatingAgain in guest sync
	client.AssertDatabaseHas("user_card_progress", db.Values{
		"user_id": user.ID,
		"card_id": existingCard.ID,
		"stage":   models.StageBud,
	})
}

func TestPublicCatalogSnapshotAndDeltaSync(t *testing.T) {
	client := tests.New(t)
	oldTime := time.Now().UTC().Add(-2 * time.Hour)

	older := tests.Create(t, client, factories.Card, func(c *models.Card) {
		c.EnglishTerm = "older word"
		c.IndonesianMeaning = "kata lama"
		c.PartOfSpeech = models.PosNoun
	})
	if _, err := db.Table("cards").WhereEq("id", older.ID).Update(client.Context(), db.Values{
		"updated_at": oldTime,
	}); err != nil {
		t.Fatal(err)
	}

	fresh := tests.Create(t, client, factories.Card, func(c *models.Card) {
		c.EnglishTerm = "newer word"
		c.IndonesianMeaning = "kata baru"
		c.PartOfSpeech = models.PosVerb
	})

	// Full snapshot works without auth
	fullResp := client.GetJSON("/api/v1/catalog").AssertOK()
	var fullPayload struct {
		Cards      []models.Card `json:"cards"`
		ServerTime string        `json:"server_time"`
		TotalCards int64         `json:"total_cards"`
		IsDelta    bool          `json:"is_delta"`
	}
	decodeBody(t, fullResp.Body, &fullPayload)
	if fullPayload.IsDelta || fullPayload.TotalCards != 2 || len(fullPayload.Cards) != 2 || fullPayload.ServerTime == "" {
		t.Fatalf("unexpected full catalog response: %+v", fullPayload)
	}

	// Delta fetch returns only cards updated after cutoff
	cutoff := oldTime.Add(30 * time.Minute).Format(time.RFC3339Nano)
	deltaResp := client.GetJSON("/api/v1/catalog?updated_since=" + cutoff).AssertOK()
	var deltaPayload struct {
		Cards      []models.Card `json:"cards"`
		TotalCards int64         `json:"total_cards"`
		IsDelta    bool          `json:"is_delta"`
	}
	decodeBody(t, deltaResp.Body, &deltaPayload)
	if !deltaPayload.IsDelta || deltaPayload.TotalCards != 2 || len(deltaPayload.Cards) != 1 || deltaPayload.Cards[0].ID != fresh.ID {
		t.Fatalf("expected 1 delta card (%d), got %+v", fresh.ID, deltaPayload)
	}

	// Lenient optional query validation falls back to a full snapshot when updated_since is malformed
	fallbackResp := client.GetJSON("/api/v1/catalog?updated_since=not-a-timestamp").AssertOK()
	var fallbackPayload struct {
		Cards   []models.Card `json:"cards"`
		IsDelta bool          `json:"is_delta"`
	}
	decodeBody(t, fallbackResp.Body, &fallbackPayload)
	if fallbackPayload.IsDelta || len(fallbackPayload.Cards) != 2 {
		t.Fatalf("expected full snapshot fallback for corrupt cursor, got %+v", fallbackPayload)
	}
}

func TestOfflineApplySyncUpdatesExistingProgressAndChronologicalStreak(t *testing.T) {
	client := tests.New(t)
	user := tests.Create(t, client, factories.User)
	token, err := actions.IssueToken(client.Context(), &user, "Offline First Sync")
	if err != nil {
		t.Fatal(err)
	}

	card := tests.Create(t, client, factories.Card, func(c *models.Card) {
		c.EnglishTerm = "resilient"
		c.IndonesianMeaning = "tangguh"
		c.PartOfSpeech = models.PosAdjective
	})

	yesterday := time.Now().UTC().Add(-24 * time.Hour).Format(time.RFC3339Nano)
	today := time.Now().UTC().Add(-1 * time.Minute).Format(time.RFC3339Nano)

	// Offline reviews submitted out-of-order (today then yesterday); apply mode sorts chronologically & replays SM-2
	syncResp := client.WithToken(token).
		PostJSON("/api/v1/study/sync", map[string]any{
			"mode": actions.SyncModeApply,
			"reviews": []map[string]any{
				{
					"english_term": "resilient",
					"rating":       models.RatingGood,
					"direction":    models.DirectionEnToId,
					"review_mode":  models.ModeFlip,
					"duration_ms":  800,
					"reviewed_at":  today,
				},
				{
					"english_term": "resilient",
					"rating":       models.RatingGood,
					"direction":    models.DirectionEnToId,
					"review_mode":  models.ModeFlip,
					"duration_ms":  750,
					"reviewed_at":  yesterday,
				},
			},
		}).
		AssertOK()

	var syncPayload actions.GuestSyncResult
	decodeBody(t, syncResp.Body, &syncPayload)
	if syncPayload.SyncedCount != 2 || syncPayload.CurrentStreak != 2 {
		t.Fatalf("expected synced=2 and streak=2 across yesterday+today offline sync, got %+v", syncPayload)
	}

	client.AssertDatabaseHas("user_card_progress", db.Values{
		"user_id":     user.ID,
		"card_id":     card.ID,
		"repetitions": 2,
		"stage":       models.StageBud,
	})
}

func TestAuthEndpointEnforcesRateLimitAfterBurst(t *testing.T) {
	client := tests.New(t)

	for i := 0; i < 20; i++ {
		client.PostJSON("/api/v1/login", map[string]any{
			"email":    "nobody@vocabloom.app",
			"password": "wrong-password",
		}).AssertStatus(422)
	}

	client.PostJSON("/api/v1/login", map[string]any{
		"email":    "nobody@vocabloom.app",
		"password": "wrong-password",
	}).AssertStatus(429)
}

func TestQuizEarnsPointsAndLeaderboardRanksUsers(t *testing.T) {
	client := tests.New(t)

	alice := tests.Create(t, client, factories.User, func(u *models.User) {
		u.Name = "Alice Learner"
		u.QuizPoints = 150
		u.CurrentStreak = 3
	})
	bob := tests.Create(t, client, factories.User, func(u *models.User) {
		u.Name = "Bob Top"
		u.QuizPoints = 300
		u.CurrentStreak = 5
	})
	admin := tests.Create(t, client, factories.User.State(factories.Admin), func(u *models.User) {
		u.Name = "Hidden Admin"
		u.QuizPoints = 9999
	})

	_ = admin
	_ = bob

	token, err := actions.IssueToken(client.Context(), &alice, "Quiz Points")
	if err != nil {
		t.Fatal(err)
	}

	card := tests.Create(t, client, factories.Card, func(c *models.Card) {
		c.EnglishTerm = "perseverance"
		c.IndonesianMeaning = "ketekunan"
		c.PartOfSpeech = models.PosNoun
	})

	// Typing quiz awards +15 pts, MCQ quiz awards +10 pts => Alice climbs from 150 to 175
	rev1 := client.WithToken(token).
		PostJSON("/api/v1/study/reviews", map[string]any{
			"card_id":     card.ID,
			"rating":      models.RatingGood,
			"direction":   models.DirectionIdToEn,
			"review_mode": models.ModeTyping,
		}).
		AssertOK()
	var res1 actions.ReviewResult
	decodeBody(t, rev1.Body, &res1)
	if res1.EarnedPoints != 15 || res1.QuizPoints != 165 {
		t.Fatalf("expected +15 typing points (total 165), got earned=%d total=%d", res1.EarnedPoints, res1.QuizPoints)
	}

	syncResp := client.WithToken(token).
		PostJSON("/api/v1/study/sync", map[string]any{
			"mode": actions.SyncModeApply,
			"reviews": []map[string]any{
				{
					"english_term": "perseverance",
					"rating":       models.RatingGood,
					"direction":    models.DirectionEnToId,
					"review_mode":  models.ModeQuiz,
				},
			},
		}).
		AssertOK()
	var syncPayload actions.GuestSyncResult
	decodeBody(t, syncResp.Body, &syncPayload)
	if syncPayload.EarnedPoints != 10 || syncPayload.QuizPoints != 175 {
		t.Fatalf("expected +10 quiz sync points (total 175), got %+v", syncPayload)
	}

	lbResp := client.WithToken(token).GetJSON("/api/v1/leaderboard").AssertOK()
	var lbPayload struct {
		MyRank       int `json:"my_rank"`
		MyQuizPoints int `json:"my_quiz_points"`
		Entries      []struct {
			Rank       int    `json:"rank"`
			Name       string `json:"name"`
			QuizPoints int    `json:"quiz_points"`
			IsMe       bool   `json:"is_me"`
		} `json:"entries"`
	}
	decodeBody(t, lbResp.Body, &lbPayload)

	if lbPayload.MyRank != 2 || lbPayload.MyQuizPoints != 175 {
		t.Fatalf("expected Alice rank #2 with 175 pts, got rank=%d pts=%d", lbPayload.MyRank, lbPayload.MyQuizPoints)
	}
	if len(lbPayload.Entries) != 2 {
		t.Fatalf("expected 2 non-admin leaderboard entries, got %+v", lbPayload.Entries)
	}
	if lbPayload.Entries[0].Name != "Bob Top" || lbPayload.Entries[1].Name != "Alice Learner" || !lbPayload.Entries[1].IsMe {
		t.Fatalf("unexpected leaderboard order/flags: %+v", lbPayload.Entries)
	}
}

func TestOfflineSyncDeduplicatesRetriesAndLeaderboardTieBreaksOutsideTop50(t *testing.T) {
	client := tests.New(t)

	for i := 0; i < 50; i++ {
		tests.Create(t, client, factories.User, func(u *models.User) {
			u.Name = "Peer Tied"
			u.QuizPoints = 100
			u.CurrentStreak = 5
		})
	}
	ranked51 := tests.Create(t, client, factories.User, func(u *models.User) {
		u.Name = "Rank 51 User"
		u.QuizPoints = 100
		u.CurrentStreak = 1
	})

	token, err := actions.IssueToken(client.Context(), &ranked51, "Retry Sync")
	if err != nil {
		t.Fatal(err)
	}

	lbResp := client.WithToken(token).GetJSON("/api/v1/leaderboard").AssertOK()
	lbResp.AssertJSONPath("my_rank", 51)

	tests.Create(t, client, factories.Card, func(c *models.Card) {
		c.EnglishTerm = "steadfast"
		c.IndonesianMeaning = "teguh"
		c.PartOfSpeech = models.PosAdjective
	})

	reviewedAt := time.Now().UTC().Add(-2 * time.Minute).Format(time.RFC3339Nano)
	payload := map[string]any{
		"mode": actions.SyncModeApply,
		"reviews": []map[string]any{
			{
				"english_term": "steadfast",
				"rating":       models.RatingGood,
				"direction":    models.DirectionEnToId,
				"review_mode":  models.ModeQuiz,
				"reviewed_at":  reviewedAt,
			},
		},
	}

	firstSync := client.WithToken(token).PostJSON("/api/v1/study/sync", payload).AssertOK()
	var firstResult actions.GuestSyncResult
	decodeBody(t, firstSync.Body, &firstResult)
	if firstResult.SyncedCount != 1 || firstResult.EarnedPoints != 10 || firstResult.QuizPoints != 110 {
		t.Fatalf("unexpected first sync result: %+v", firstResult)
	}

	retrySync := client.WithToken(token).PostJSON("/api/v1/study/sync", payload).AssertOK()
	var retryResult actions.GuestSyncResult
	decodeBody(t, retrySync.Body, &retryResult)
	if retryResult.SyncedCount != 0 || retryResult.SkippedCount != 1 || retryResult.EarnedPoints != 0 || retryResult.QuizPoints != 110 {
		t.Fatalf("expected idempotent retry to skip duplicate review, got %+v", retryResult)
	}
}
