package actions

import (
	"context"
	"fmt"
	"math"
	"sort"
	"strings"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/models"
)

type IntervalPreview struct {
	Again string `json:"again"`
	Hard  string `json:"hard"`
	Good  string `json:"good"`
	Easy  string `json:"easy"`
}

type ScheduleOutcome struct {
	Stage        string
	EaseFactor   float64
	Stability    float64
	IntervalDays int
	Repetitions  int
	Lapses       int
	IsLeech      bool
	DueAt        time.Time
}

type StudyQueueItem struct {
	Card             models.Card              `json:"card"`
	Progress         *models.UserCardProgress `json:"progress"`
	EffectiveStage   string                   `json:"effective_stage"`
	Direction        string                   `json:"direction"`
	SuggestedMode    string                   `json:"suggested_mode"`
	PersonalMnemonic *string                  `json:"personal_mnemonic"`
	Intervals        IntervalPreview          `json:"intervals"`
	IsNew            bool                     `json:"is_new"`
}

type StudyQueueResponse struct {
	Items            []StudyQueueItem `json:"items"`
	DueCount         int              `json:"due_count"`
	NewCount         int              `json:"new_count"`
	ReviewedToday    int              `json:"reviewed_today"`
	DailyNewLimit    int              `json:"daily_new_limit"`
	DailyReviewLimit int              `json:"daily_review_limit"`
}

type ReviewSubmission struct {
	CardID           int64
	Rating           int
	Direction        string
	ReviewMode       string
	DurationMs       int
	PersonalMnemonic *string
	PartOfSpeech     string
}

type CardWithProgress struct {
	models.Card
	Stage            string     `json:"stage"`
	EaseFactor       float64    `json:"ease_factor"`
	Stability        float64    `json:"stability"`
	IntervalDays     int        `json:"interval_days"`
	Repetitions      int        `json:"repetitions"`
	Lapses           int        `json:"lapses"`
	IsLeech          bool       `json:"is_leech"`
	PersonalMnemonic *string    `json:"personal_mnemonic"`
	DueAt            *time.Time `json:"due_at"`
	LastReviewedAt   *time.Time `json:"last_reviewed_at"`
}

type ReviewResult struct {
	Progress       models.UserCardProgress `json:"progress"`
	PartOfSpeech   string                  `json:"part_of_speech"`
	PreviousStage  string                  `json:"previous_stage"`
	EffectiveStage string                  `json:"effective_stage"`
	NextReviewText string                  `json:"next_review_text"`
	CurrentStreak  int                     `json:"current_streak"`
	LongestStreak  int                     `json:"longest_streak"`
	EarnedPoints   int                     `json:"earned_points"`
	QuizPoints     int                     `json:"quiz_points"`
	StagePromoted  bool                    `json:"stage_promoted"`
}

func PointsForReview(rating int, reviewMode string) int {
	if rating < models.RatingGood {
		return 0
	}
	switch reviewMode {
	case models.ModeTyping:
		return 15
	case models.ModeQuiz, models.ModeCloze:
		return 10
	default:
		return 0
	}
}

func ScheduleCard(now time.Time, current *models.UserCardProgress, rating int) ScheduleOutcome {
	ef := 2.5
	reps := 0
	interval := 0
	lapses := 0
	stability := 0.0

	if current != nil {
		if current.EaseFactor >= 1.3 {
			ef = current.EaseFactor
		}
		reps = current.Repetitions
		interval = current.IntervalDays
		lapses = current.Lapses
		stability = current.Stability
	}

	var dueAt time.Time

	switch rating {
	case models.RatingAgain:
		reps = 0
		interval = 0
		if current != nil && current.Stage != models.StageSeed {
			lapses++
		}
		ef = math.Max(1.3, ef-0.2)
		stability = math.Max(0.4, stability*0.5)
		dueAt = now.Add(10 * time.Minute)

	case models.RatingHard:
		if reps == 0 {
			interval = 1
			reps = 1
		} else {
			next := int(math.Round(float64(maxInt(1, interval)) * 1.2))
			if next <= interval {
				next = interval + 1
			}
			interval = next
			reps++
		}
		ef = math.Max(1.3, ef-0.15)
		stability = float64(interval) * 0.9
		dueAt = now.Add(time.Duration(interval) * 24 * time.Hour)

	case models.RatingGood:
		switch reps {
		case 0:
			interval = 1
		case 1:
			interval = 3
		default:
			next := int(math.Round(float64(maxInt(1, interval)) * ef))
			if next <= interval {
				next = interval + 1
			}
			interval = next
		}
		reps++
		stability = float64(interval)
		dueAt = now.Add(time.Duration(interval) * 24 * time.Hour)

	default: // models.RatingEasy
		switch reps {
		case 0:
			interval = 4
		case 1:
			interval = 7
		default:
			next := int(math.Round(float64(maxInt(2, interval)) * ef * 1.3))
			if next <= interval {
				next = interval + 2
			}
			interval = next
		}
		reps++
		ef = math.Min(3.2, ef+0.15)
		stability = float64(interval) * 1.25
		dueAt = now.Add(time.Duration(interval) * 24 * time.Hour)
	}

	stage := stageForInterval(reps, interval)

	return ScheduleOutcome{
		Stage:        stage,
		EaseFactor:   math.Round(ef*100) / 100,
		Stability:    math.Round(stability*100) / 100,
		IntervalDays: interval,
		Repetitions:  reps,
		Lapses:       lapses,
		IsLeech:      lapses >= 5,
		DueAt:        dueAt,
	}
}

func PreviewIntervals(now time.Time, current *models.UserCardProgress) IntervalPreview {
	return IntervalPreview{
		Again: formatOutcomeLabel(ScheduleCard(now, current, models.RatingAgain)),
		Hard:  formatOutcomeLabel(ScheduleCard(now, current, models.RatingHard)),
		Good:  formatOutcomeLabel(ScheduleCard(now, current, models.RatingGood)),
		Easy:  formatOutcomeLabel(ScheduleCard(now, current, models.RatingEasy)),
	}
}

// UserDayBounds returns the user's timezone location, local start of today,
// and the local start of the 7-day rolling window ending today.
func UserDayBounds(user *models.User, now time.Time) (*time.Location, time.Time, time.Time) {
	loc := models.User{}.Location(now.Location())
	if user != nil {
		loc = user.Location(now.Location())
	}
	nowInLoc := now.In(loc)
	startOfToday := time.Date(nowInLoc.Year(), nowInLoc.Month(), nowInLoc.Day(), 0, 0, 0, 0, loc)
	sevenDaysAgo := startOfToday.AddDate(0, 0, -6)
	return loc, startOfToday, sevenDaysAgo
}

func BuildStudyQueue(ctx context.Context, user *models.User, directionPref string, partOfSpeech string, topic string) (*StudyQueueResponse, error) {
	now := date.Now(ctx)
	_, startOfDay, _ := UserDayBounds(user, now)

	directionPref, newLimit, reviewLimit := resolveQueuePrefs(user, directionPref)
	reviewedToday, newLearnedToday, err := countTodayReviews(ctx, user.ID, startOfDay)
	if err != nil {
		return nil, err
	}

	posFilter := models.NormalizePartOfSpeech(partOfSpeech)
	topicFilter := models.NormalizeTopic(topic)

	dueItems, err := loadDueQueueItems(ctx, user.ID, now, directionPref, posFilter, topicFilter, reviewLimit)
	if err != nil {
		return nil, err
	}

	remainingNew := maxInt(0, newLimit-newLearnedToday)
	if posFilter != "" || topicFilter != "" {
		remainingNew = maxInt(remainingNew, reviewLimit)
	}

	newItems, err := loadNewQueueItems(ctx, user.ID, now, directionPref, posFilter, topicFilter, remainingNew, len(dueItems))
	if err != nil {
		return nil, err
	}

	items := make([]StudyQueueItem, 0, len(dueItems)+len(newItems))
	items = append(items, dueItems...)
	items = append(items, newItems...)

	return &StudyQueueResponse{
		Items:            items,
		DueCount:         len(dueItems),
		NewCount:         len(newItems),
		ReviewedToday:    reviewedToday,
		DailyNewLimit:    newLimit,
		DailyReviewLimit: reviewLimit,
	}, nil
}

func resolveQueuePrefs(user *models.User, directionPref string) (direction string, newLimit int, reviewLimit int) {
	direction = directionPref
	if direction == "" {
		direction = user.StudyDirection
	}
	if direction == "" {
		direction = models.DirectionMixed
	}

	newLimit = user.DailyNewLimit
	if newLimit <= 0 {
		newLimit = 10
	}

	reviewLimit = user.DailyReviewLimit
	if reviewLimit <= 0 {
		reviewLimit = 50
	}
	return direction, newLimit, reviewLimit
}

func countTodayReviews(ctx context.Context, userID int64, startOfDay time.Time) (int, int, error) {
	type todayLogRow struct {
		PreviousStage string `db:"previous_stage"`
	}
	var todayLogs []todayLogRow
	err := db.Table("review_logs").
		Select("previous_stage").
		WhereEq("user_id", userID).
		WhereGe("reviewed_at", startOfDay).
		GetInto(ctx, &todayLogs)
	if err != nil {
		return 0, 0, fmt.Errorf("query today review logs: %w", err)
	}

	newLearnedToday := 0
	for _, log := range todayLogs {
		if log.PreviousStage == models.StageSeed {
			newLearnedToday++
		}
	}
	return len(todayLogs), newLearnedToday, nil
}

func loadDueQueueItems(
	ctx context.Context,
	userID int64,
	now time.Time,
	directionPref string,
	posFilter string,
	topicFilter string,
	reviewLimit int,
) ([]StudyQueueItem, error) {
	dueQuery := model.Query[models.UserCardProgress]().
		With("card").
		WhereEq("user_id", userID).
		WhereLe("due_at", now).
		OrderBy("due_at").
		Limit(reviewLimit)
	if posFilter != "" || topicFilter != "" {
		matchingCards := db.Table("cards").Select("id")
		if posFilter != "" {
			matchingCards = matchingCards.WhereEq("part_of_speech", posFilter)
		}
		if topicFilter != "" {
			matchingCards = matchingCards.WhereEq("topic", topicFilter)
		}
		dueQuery = dueQuery.WhereIn("card_id", matchingCards)
	}

	dueProgresses, err := dueQuery.Get(ctx)
	if err != nil {
		return nil, fmt.Errorf("query due user card progress: %w", err)
	}

	items := make([]StudyQueueItem, 0, len(dueProgresses))
	for i := range dueProgresses {
		pCopy := dueProgresses[i]
		if pCopy.Card == nil {
			continue
		}
		card := *pCopy.Card
		effStage := pCopy.EffectiveStage(now)
		items = append(items, StudyQueueItem{
			Card:             card,
			Progress:         &pCopy,
			EffectiveStage:   effStage,
			Direction:        pickDirection(directionPref, false, len(items)),
			SuggestedMode:    pickSuggestedMode(card, effStage, len(items)),
			PersonalMnemonic: effectiveMnemonic(card, &pCopy),
			Intervals:        PreviewIntervals(now, &pCopy),
			IsNew:            false,
		})
	}
	return items, nil
}

func loadNewQueueItems(
	ctx context.Context,
	userID int64,
	now time.Time,
	directionPref string,
	posFilter string,
	topicFilter string,
	remainingNew int,
	itemOffset int,
) ([]StudyQueueItem, error) {
	if remainingNew <= 0 {
		return nil, nil
	}

	startedSubquery := db.Table("user_card_progress").
		Select("card_id").
		WhereEq("user_id", userID)
	newQuery := model.Query[models.Card]().
		WhereNotIn("id", startedSubquery).
		OrderBy("id").
		Limit(remainingNew)
	if posFilter != "" {
		newQuery = newQuery.WhereEq("part_of_speech", posFilter)
	}
	if topicFilter != "" {
		newQuery = newQuery.WhereEq("topic", topicFilter)
	}

	newCards, err := newQuery.Get(ctx)
	if err != nil {
		return nil, fmt.Errorf("query new cards: %w", err)
	}

	items := make([]StudyQueueItem, 0, len(newCards))
	for _, card := range newCards {
		items = append(items, StudyQueueItem{
			Card:             card,
			Progress:         nil,
			EffectiveStage:   models.StageSeed,
			Direction:        pickDirection(directionPref, true, itemOffset+len(items)),
			SuggestedMode:    models.ModeFlip,
			PersonalMnemonic: effectiveMnemonic(card, nil),
			Intervals:        PreviewIntervals(now, nil),
			IsNew:            true,
		})
	}
	return items, nil
}

const (
	SyncModeMergeNew = "merge_new"
	SyncModeApply    = "apply"
)

type GuestSyncItem struct {
	EnglishTerm string
	Rating      int
	Direction   string
	ReviewMode  string
	DurationMs  int
	ReviewedAt  *time.Time
}

type GuestSyncResult struct {
	SyncedCount   int `json:"synced_count"`
	SkippedCount  int `json:"skipped_count"`
	CurrentStreak int `json:"current_streak"`
	LongestStreak int `json:"longest_streak"`
	EarnedPoints  int `json:"earned_points"`
	QuizPoints    int `json:"quiz_points"`
}

func applyReviewStep(
	txCtx context.Context,
	userID int64,
	cardID int64,
	currentPtr *models.UserCardProgress,
	rating int,
	direction string,
	reviewMode string,
	durationMs int,
	personalMnemonic *string,
	now time.Time,
) (models.UserCardProgress, string, ScheduleOutcome, error) {
	previousStage := models.StageSeed
	if currentPtr != nil {
		previousStage = currentPtr.EffectiveStage(now)
	}

	outcome := ScheduleCard(now, currentPtr, rating)

	var saved models.UserCardProgress
	if currentPtr == nil {
		saved = models.UserCardProgress{
			UserID:           userID,
			CardID:           cardID,
			Stage:            outcome.Stage,
			EaseFactor:       outcome.EaseFactor,
			Stability:        outcome.Stability,
			IntervalDays:     outcome.IntervalDays,
			Repetitions:      outcome.Repetitions,
			Lapses:           outcome.Lapses,
			IsLeech:          outcome.IsLeech,
			DueAt:            outcome.DueAt,
			LastReviewedAt:   &now,
			PersonalMnemonic: cleanOptionalText(personalMnemonic),
		}
		if err := model.Create(txCtx, &saved); err != nil {
			return saved, previousStage, outcome, fmt.Errorf("create card progress: %w", err)
		}
	} else {
		saved = *currentPtr
		saved.Stage = outcome.Stage
		saved.EaseFactor = outcome.EaseFactor
		saved.Stability = outcome.Stability
		saved.IntervalDays = outcome.IntervalDays
		saved.Repetitions = outcome.Repetitions
		saved.Lapses = outcome.Lapses
		saved.IsLeech = outcome.IsLeech
		saved.DueAt = outcome.DueAt
		saved.LastReviewedAt = &now
		if personalMnemonic != nil {
			saved.PersonalMnemonic = cleanOptionalText(personalMnemonic)
		}
		if err := model.Save(txCtx, &saved); err != nil {
			return saved, previousStage, outcome, fmt.Errorf("update card progress: %w", err)
		}
	}

	if direction == "" {
		direction = models.DirectionEnToId
	}
	if reviewMode == "" {
		reviewMode = models.ModeFlip
	}

	logRow := models.ReviewLog{
		UserID:        userID,
		CardID:        cardID,
		Rating:        rating,
		Direction:     direction,
		ReviewMode:    reviewMode,
		PreviousStage: previousStage,
		NewStage:      outcome.Stage,
		ScheduledDays: outcome.IntervalDays,
		DurationMs:    maxInt(0, durationMs),
		ReviewedAt:    now,
	}
	if err := model.Create(txCtx, &logRow); err != nil {
		return saved, previousStage, outcome, fmt.Errorf("create review log: %w", err)
	}

	return saved, previousStage, outcome, nil
}

func RecordReview(ctx context.Context, user *models.User, input ReviewSubmission) (*ReviewResult, error) {
	now := date.Now(ctx)
	partOfSpeech := models.NormalizePartOfSpeech(input.PartOfSpeech)

	var result *ReviewResult
	var committedUser models.User

	err := db.TransactionWithAttempts(ctx, 3, func(txCtx context.Context) error {
		lockedUser, err := model.Query[models.User]().
			WhereEq("id", user.ID).
			LockForUpdate().
			First(txCtx)
		if err != nil {
			return fmt.Errorf("lock user for review: %w", err)
		}

		if partOfSpeech == "" {
			card, err := model.Find[models.Card](txCtx, input.CardID)
			if err != nil {
				return err
			}
			partOfSpeech = models.NormalizePartOfSpeech(card.PartOfSpeech)
		}

		existing, err := model.Query[models.UserCardProgress]().
			WhereEq("user_id", lockedUser.ID).
			WhereEq("card_id", input.CardID).
			LockForUpdate().
			First(txCtx)

		var currentPtr *models.UserCardProgress
		if err == nil {
			currentPtr = &existing
		} else if !db.IsNotFound(err) {
			return fmt.Errorf("load card progress: %w", err)
		}

		saved, previousStage, outcome, err := applyReviewStep(
			txCtx,
			lockedUser.ID,
			input.CardID,
			currentPtr,
			input.Rating,
			input.Direction,
			input.ReviewMode,
			input.DurationMs,
			input.PersonalMnemonic,
			now,
		)
		if err != nil {
			return err
		}

		earnedPoints := PointsForReview(input.Rating, input.ReviewMode)
		lockedUser.QuizPoints += earnedPoints

		if err := updateStudyStreak(txCtx, &lockedUser, now); err != nil {
			return err
		}

		committedUser = lockedUser
		effective := saved.EffectiveStage(now)
		result = &ReviewResult{
			Progress:       saved,
			PartOfSpeech:   partOfSpeech,
			PreviousStage:  previousStage,
			EffectiveStage: effective,
			NextReviewText: formatOutcomeLabel(outcome),
			CurrentStreak:  lockedUser.CurrentStreak,
			LongestStreak:  lockedUser.LongestStreak,
			EarnedPoints:   earnedPoints,
			QuizPoints:     lockedUser.QuizPoints,
			StagePromoted:  stageRank(outcome.Stage) > stageRank(previousStage),
		}
		return nil
	})
	if err != nil {
		return nil, err
	}

	*user = committedUser
	return result, nil
}

// SyncBatchReviews replays offline or guest reviews inside a locked transaction.
// In SyncModeMergeNew, cards that already have server-side progress are skipped;
// in SyncModeApply, reviews apply chronologically onto existing progress for offline-first users.
func SyncBatchReviews(ctx context.Context, user *models.User, inputs []GuestSyncItem, mode string) (*GuestSyncResult, error) {
	if len(inputs) == 0 {
		return &GuestSyncResult{
			CurrentStreak: user.CurrentStreak,
			LongestStreak: user.LongestStreak,
		}, nil
	}
	if mode == "" {
		mode = SyncModeMergeNew
	}

	now := date.Now(ctx).UTC()
	ordered := sortSyncItems(inputs, now)

	var result *GuestSyncResult
	var committedUser models.User

	err := db.TransactionWithAttempts(ctx, 3, func(txCtx context.Context) error {
		lockedUser, err := model.Query[models.User]().
			WhereEq("id", user.ID).
			LockForUpdate().
			First(txCtx)
		if err != nil {
			return fmt.Errorf("lock user for guest sync: %w", err)
		}

		cardByTerm, progByCard, existedBefore, seenReviews, err := loadSyncMaps(txCtx, lockedUser.ID, ordered)
		if err != nil {
			return err
		}

		syncedCount := 0
		skippedCount := 0
		earnedPoints := 0
		for _, item := range ordered {
			norm := strings.ToLower(strings.TrimSpace(item.EnglishTerm))
			card, ok := cardByTerm[norm]
			if !ok {
				skippedCount++
				continue
			}
			if mode == SyncModeMergeNew && existedBefore[card.ID] {
				skippedCount++
				continue
			}

			var currentPtr *models.UserCardProgress
			if existing, hasLocal := progByCard[card.ID]; hasLocal {
				copyRow := existing
				currentPtr = &copyRow
			}

			stepTime, hasTime := clampedSyncTime(item.ReviewedAt, now)
			modeName := item.ReviewMode
			if modeName == "" {
				modeName = models.ModeFlip
			}
			if hasTime {
				stepKey := syncReviewKey(card.ID, modeName, stepTime)
				if seenReviews[stepKey] {
					skippedCount++
					continue
				}
				seenReviews[stepKey] = true
			} else {
				stepTime = now
			}

			saved, _, _, err := applyReviewStep(
				txCtx,
				lockedUser.ID,
				card.ID,
				currentPtr,
				item.Rating,
				item.Direction,
				item.ReviewMode,
				item.DurationMs,
				nil,
				stepTime,
			)
			if err != nil {
				return err
			}
			progByCard[card.ID] = saved
			pts := PointsForReview(item.Rating, item.ReviewMode)
			earnedPoints += pts
			lockedUser.QuizPoints += pts
			applyStreakStep(&lockedUser, stepTime)
			syncedCount++
		}

		if syncedCount > 0 {
			if err := model.Save(txCtx, &lockedUser); err != nil {
				return fmt.Errorf("save user streak: %w", err)
			}
		}

		committedUser = lockedUser
		result = &GuestSyncResult{
			SyncedCount:   syncedCount,
			SkippedCount:  skippedCount,
			CurrentStreak: lockedUser.CurrentStreak,
			LongestStreak: lockedUser.LongestStreak,
			EarnedPoints:  earnedPoints,
			QuizPoints:    lockedUser.QuizPoints,
		}
		return nil
	})
	if err != nil {
		return nil, err
	}

	*user = committedUser
	return result, nil
}

func sortSyncItems(inputs []GuestSyncItem, now time.Time) []GuestSyncItem {
	ordered := make([]GuestSyncItem, len(inputs))
	copy(ordered, inputs)
	sort.SliceStable(ordered, func(i, j int) bool {
		ti, okI := clampedSyncTime(ordered[i].ReviewedAt, now)
		tj, okJ := clampedSyncTime(ordered[j].ReviewedAt, now)
		if okI != okJ {
			return okI
		}
		if okI && okJ {
			return ti.Before(tj)
		}
		return false
	})
	return ordered
}

func syncReviewKey(cardID int64, reviewMode string, reviewedAt time.Time) string {
	return fmt.Sprintf("%d:%s:%d", cardID, reviewMode, reviewedAt.UTC().UnixMicro())
}

func loadSyncMaps(
	txCtx context.Context,
	userID int64,
	ordered []GuestSyncItem,
) (map[string]models.Card, map[int64]models.UserCardProgress, map[int64]bool, map[string]bool, error) {
	seenTerms := make(map[string]struct{}, len(ordered))
	terms := make([]string, 0, len(ordered))
	for _, item := range ordered {
		norm := strings.ToLower(strings.TrimSpace(item.EnglishTerm))
		if norm == "" {
			continue
		}
		if _, ok := seenTerms[norm]; !ok {
			seenTerms[norm] = struct{}{}
			terms = append(terms, norm)
		}
	}

	cardByTerm := make(map[string]models.Card, len(terms))
	matchedIDs := make([]int64, 0, len(terms))
	if len(terms) > 0 {
		cards, err := db.Select[models.Card](
			txCtx,
			"SELECT * FROM cards WHERE LOWER(english_term) IN (?)",
			db.In(terms),
		)
		if err != nil {
			return nil, nil, nil, nil, fmt.Errorf("lookup cards for guest sync: %w", err)
		}
		for _, card := range cards {
			cardByTerm[strings.ToLower(strings.TrimSpace(card.EnglishTerm))] = card
			matchedIDs = append(matchedIDs, card.ID)
		}
	}

	progByCard := make(map[int64]models.UserCardProgress, len(matchedIDs))
	existedBefore := make(map[int64]bool, len(matchedIDs))
	seenReviews := make(map[string]bool, len(ordered))
	if len(matchedIDs) > 0 {
		existingRows, err := model.Query[models.UserCardProgress]().
			WhereEq("user_id", userID).
			WhereIn("card_id", matchedIDs).
			LockForUpdate().
			Get(txCtx)
		if err != nil {
			return nil, nil, nil, nil, fmt.Errorf("load existing progress for guest sync: %w", err)
		}
		for _, p := range existingRows {
			progByCard[p.CardID] = p
			existedBefore[p.CardID] = true
		}

		type existingLogRow struct {
			CardID     int64     `db:"card_id"`
			ReviewMode string    `db:"review_mode"`
			ReviewedAt time.Time `db:"reviewed_at"`
		}
		var existingLogs []existingLogRow
		if err := db.Table("review_logs").
			Select("card_id", "review_mode", "reviewed_at").
			WhereEq("user_id", userID).
			WhereIn("card_id", matchedIDs).
			GetInto(txCtx, &existingLogs); err != nil {
			return nil, nil, nil, nil, fmt.Errorf("load existing review logs for guest sync: %w", err)
		}
		for _, log := range existingLogs {
			seenReviews[syncReviewKey(log.CardID, log.ReviewMode, log.ReviewedAt)] = true
		}
	}

	return cardByTerm, progByCard, existedBefore, seenReviews, nil
}

func EnrichCardsWithProgress(ctx context.Context, userID int64, cards []models.Card) ([]CardWithProgress, error) {
	if len(cards) == 0 {
		return []CardWithProgress{}, nil
	}

	now := date.Now(ctx)
	cardIDs := make([]int64, len(cards))
	for i, c := range cards {
		cardIDs[i] = c.ID
	}

	progByCard := make(map[int64]models.UserCardProgress, len(cardIDs))
	const chunkSize = 400
	for start := 0; start < len(cardIDs); start += chunkSize {
		end := minInt(start+chunkSize, len(cardIDs))
		chunk, err := model.Query[models.UserCardProgress]().
			WhereEq("user_id", userID).
			WhereIn("card_id", cardIDs[start:end]).
			Get(ctx)
		if err != nil {
			return nil, fmt.Errorf("query user card progress: %w", err)
		}
		for _, p := range chunk {
			progByCard[p.CardID] = p
		}
	}

	enriched := make([]CardWithProgress, 0, len(cards))
	for _, c := range cards {
		stage := models.StageSeed
		easeFactor := 2.5
		stability := 0.0
		interval := 0
		repetitions := 0
		lapses := 0
		isLeech := false
		var personalMnemonic *string
		var dueAt *time.Time
		var lastReviewedAt *time.Time

		if p, ok := progByCard[c.ID]; ok {
			stage = p.EffectiveStage(now)
			easeFactor = p.EaseFactor
			stability = p.Stability
			interval = p.IntervalDays
			repetitions = p.Repetitions
			lapses = p.Lapses
			isLeech = p.IsLeech
			personalMnemonic = p.PersonalMnemonic
			dueCopy := p.DueAt.UTC()
			dueAt = &dueCopy
			lastReviewedAt = p.LastReviewedAt
		}

		enriched = append(enriched, CardWithProgress{
			Card:             c,
			Stage:            stage,
			EaseFactor:       easeFactor,
			Stability:        stability,
			IntervalDays:     interval,
			Repetitions:      repetitions,
			Lapses:           lapses,
			IsLeech:          isLeech,
			PersonalMnemonic: personalMnemonic,
			DueAt:            dueAt,
			LastReviewedAt:   lastReviewedAt,
		})
	}

	return enriched, nil
}

func clampedSyncTime(ts *time.Time, now time.Time) (time.Time, bool) {
	if ts == nil || ts.IsZero() {
		return time.Time{}, false
	}
	utc := ts.UTC()
	// Accept slightly skewed clocks within 5 minutes and reject far-future or >90d stale stamps.
	if utc.After(now.Add(5 * time.Minute)) {
		return now, true
	}
	if now.Sub(utc) > 90*24*time.Hour {
		return now, true
	}
	return utc, true
}

func applyStreakStep(user *models.User, now time.Time) {
	loc := user.Location(now.Location())
	todayDate := date.Of(now.In(loc))

	if user.LastStudiedAt == nil {
		user.CurrentStreak = 1
	} else {
		prevDate := date.Of(user.LastStudiedAt.In(loc))
		daysDiff := prevDate.DaysUntil(todayDate)

		switch {
		case daysDiff <= 0:
			if user.CurrentStreak == 0 {
				user.CurrentStreak = 1
			}
		case daysDiff == 1:
			user.CurrentStreak++
		default:
			user.CurrentStreak = 1
		}
	}

	if user.CurrentStreak > user.LongestStreak {
		user.LongestStreak = user.CurrentStreak
	}
	if user.LastStudiedAt == nil || now.After(*user.LastStudiedAt) {
		t := now
		user.LastStudiedAt = &t
	}
}

func updateStudyStreak(ctx context.Context, user *models.User, now time.Time) error {
	applyStreakStep(user, now)
	if err := model.Save(ctx, user); err != nil {
		return fmt.Errorf("save user streak: %w", err)
	}
	return nil
}

func stageForInterval(reps, intervalDays int) string {
	switch {
	case reps == 0:
		return models.StageSprout
	case intervalDays >= 21:
		return models.StageBloom
	case intervalDays >= 3:
		return models.StageBud
	default:
		return models.StageSprout
	}
}

func stageRank(stage string) int {
	switch stage {
	case models.StageBloom:
		return 4
	case models.StageBud:
		return 3
	case models.StageSprout:
		return 2
	case models.StageWilted:
		return 1
	default:
		return 0
	}
}

func formatOutcomeLabel(o ScheduleOutcome) string {
	if o.IntervalDays <= 0 {
		return "10m"
	}
	if o.IntervalDays >= 30 && o.IntervalDays%30 == 0 {
		return fmt.Sprintf("%dmo", o.IntervalDays/30)
	}
	return fmt.Sprintf("%dd", o.IntervalDays)
}

func pickDirection(pref string, isNew bool, index int) string {
	switch pref {
	case models.DirectionEnToId:
		return models.DirectionEnToId
	case models.DirectionIdToEn:
		return models.DirectionIdToEn
	default:
		if isNew {
			return models.DirectionEnToId
		}
		if index%2 == 1 {
			return models.DirectionIdToEn
		}
		return models.DirectionEnToId
	}
}

func pickSuggestedMode(card models.Card, stage string, index int) string {
	if (stage == models.StageBud || stage == models.StageBloom) && card.ClozeSentence != nil && *card.ClozeSentence != "" && index%3 == 1 {
		return models.ModeCloze
	}
	return models.ModeFlip
}

func effectiveMnemonic(card models.Card, p *models.UserCardProgress) *string {
	if p != nil && p.PersonalMnemonic != nil && strings.TrimSpace(*p.PersonalMnemonic) != "" {
		return p.PersonalMnemonic
	}
	return card.MnemonicHint
}

func cleanOptionalText(s *string) *string {
	if s == nil {
		return nil
	}
	trimmed := strings.TrimSpace(*s)
	if trimmed == "" {
		return nil
	}
	return &trimmed
}

func minInt(a, b int) int {
	if a < b {
		return a
	}
	return b
}

func maxInt(a, b int) int {
	if a > b {
		return a
	}
	return b
}
