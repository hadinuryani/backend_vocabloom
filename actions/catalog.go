package actions

import (
	"context"
	"math/rand/v2"
	"strings"

	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/models"
)

type CardBucketStats struct {
	Total       int
	PosCounts   map[string]int
	TopicCounts map[string]int
}

type cardBucketRow struct {
	PartOfSpeech string  `db:"part_of_speech"`
	Topic        *string `db:"topic"`
	Total        int     `db:"total"`
}

// LoadCardBucketStats aggregates total cards per part_of_speech and per topic
// in a single SQL GROUP BY query instead of loading every card row into memory.
func LoadCardBucketStats(ctx context.Context) (*CardBucketStats, error) {
	var rows []cardBucketRow
	err := db.Table("cards").
		Select("part_of_speech", "topic").
		SelectRaw("count(*) as total").
		GroupBy("part_of_speech", "topic").
		GetInto(ctx, &rows)
	if err != nil {
		return nil, err
	}

	posCounts := NewPosCountMap()
	topicCounts := NewTopicCountMap()

	total := 0
	for _, row := range rows {
		total += row.Total
		posKey := models.NormalizePartOfSpeech(row.PartOfSpeech)
		if _, ok := posCounts[posKey]; ok {
			posCounts[posKey] += row.Total
		}
		if row.Topic != nil && *row.Topic != "" {
			topicKey := models.NormalizeTopic(*row.Topic)
			if _, ok := topicCounts[topicKey]; ok {
				topicCounts[topicKey] += row.Total
			}
		}
	}

	return &CardBucketStats{
		Total:       total,
		PosCounts:   posCounts,
		TopicCounts: topicCounts,
	}, nil
}

type QuizQuestion struct {
	Card          models.Card `json:"card"`
	Direction     string      `json:"direction"`
	Prompt        string      `json:"prompt"`
	CorrectAnswer string      `json:"correct_answer"`
	Options       []string    `json:"options"`
	CorrectIndex  int         `json:"correct_index"`
}

type QuizSessionResponse struct {
	Questions []QuizQuestion `json:"questions"`
	Total     int            `json:"total"`
}

type quizCandidate struct {
	ID                int64  `db:"id"`
	EnglishTerm       string `db:"english_term"`
	IndonesianMeaning string `db:"indonesian_meaning"`
	PartOfSpeech      string `db:"part_of_speech"`
}

// BuildQuizQuestions generates randomized multiple-choice questions on the server
// using bounded random queries rather than streaming the full card catalog.
func BuildQuizQuestions(ctx context.Context, user *models.User, partOfSpeech string, topic string, directionPref string, limit int) (*QuizSessionResponse, error) {
	if limit <= 0 {
		limit = 15
	}
	if limit > 30 {
		limit = 30
	}

	posFilter := models.NormalizePartOfSpeech(partOfSpeech)
	topicFilter := models.NormalizeTopic(topic)
	dirPref := resolveQuizDirection(user, directionPref)

	targetCards, err := loadQuizTargetCards(ctx, posFilter, topicFilter, limit)
	if err != nil {
		return nil, err
	}
	if len(targetCards) == 0 {
		return &QuizSessionResponse{
			Questions: []QuizQuestion{},
			Total:     0,
		}, nil
	}

	byPos, generalPool, err := loadQuizDistractorPools(ctx, posFilter)
	if err != nil {
		return nil, err
	}

	questions := make([]QuizQuestion, 0, len(targetCards))
	for i, card := range targetCards {
		questions = append(questions, buildQuizQuestion(card, dirPref, byPos, generalPool, i))
	}

	return &QuizSessionResponse{
		Questions: questions,
		Total:     len(questions),
	}, nil
}

func resolveQuizDirection(user *models.User, directionPref string) string {
	dirPref := strings.ToLower(strings.TrimSpace(directionPref))
	if dirPref == "" && user != nil {
		dirPref = user.StudyDirection
	}
	if dirPref == "" {
		return models.DirectionEnToId
	}
	return dirPref
}

func loadQuizTargetCards(ctx context.Context, posFilter string, topicFilter string, limit int) ([]models.Card, error) {
	targetQuery := model.Query[models.Card]()
	if posFilter != "" {
		targetQuery = targetQuery.WhereEq("part_of_speech", posFilter)
	}
	if topicFilter != "" {
		targetQuery = targetQuery.WhereEq("topic", topicFilter)
	}

	fetchLimit := limit
	if posFilter == models.PosIdiom && topicFilter == "" {
		fetchLimit = limit + 25
	}

	rawTargetCards, err := targetQuery.InRandomOrder().Limit(fetchLimit).Get(ctx)
	if err != nil {
		return nil, err
	}

	targetCards := make([]models.Card, 0, limit)
	for _, card := range rawTargetCards {
		if posFilter == models.PosIdiom && topicFilter == "" && card.Topic != nil && *card.Topic == "grammar_interjection" {
			continue
		}
		targetCards = append(targetCards, card)
		if len(targetCards) >= limit {
			break
		}
	}
	return targetCards, nil
}

func loadQuizDistractorPools(ctx context.Context, posFilter string) (map[string][]quizCandidate, []quizCandidate, error) {
	candQuery := db.Table("cards").
		Select("id", "english_term", "indonesian_meaning", "part_of_speech")
	if posFilter != "" {
		candQuery = candQuery.WhereEq("part_of_speech", posFilter)
	}

	var candidates []quizCandidate
	if err := candQuery.InRandomOrder().Limit(80).GetInto(ctx, &candidates); err != nil {
		return nil, nil, err
	}

	var generalPool []quizCandidate
	if posFilter != "" || len(candidates) < 4 {
		if err := db.Table("cards").
			Select("id", "english_term", "indonesian_meaning", "part_of_speech").
			InRandomOrder().
			Limit(40).
			GetInto(ctx, &generalPool); err != nil {
			return nil, nil, err
		}
	} else {
		generalPool = candidates
	}

	byPos := make(map[string][]quizCandidate, len(models.ValidPartsOfSpeech))
	for _, c := range candidates {
		key := models.NormalizePartOfSpeech(c.PartOfSpeech)
		byPos[key] = append(byPos[key], c)
	}

	return byPos, generalPool, nil
}

func buildQuizQuestion(
	card models.Card,
	dirPref string,
	byPos map[string][]quizCandidate,
	generalPool []quizCandidate,
	index int,
) QuizQuestion {
	dir := dirPref
	if dir == models.DirectionMixed {
		if index%2 == 0 {
			dir = models.DirectionEnToId
		} else {
			dir = models.DirectionIdToEn
		}
	}

	isEnToID := dir == models.DirectionEnToId
	prompt := card.EnglishTerm
	correct := card.IndonesianMeaning
	if !isEnToID {
		prompt = card.IndonesianMeaning
		correct = card.EnglishTerm
	}

	distractors := make([]string, 0, 3)
	seen := map[string]struct{}{
		strings.ToLower(strings.TrimSpace(correct)): {},
	}

	posKey := models.NormalizePartOfSpeech(card.PartOfSpeech)
	collectDistractors(&distractors, seen, byPos[posKey], card.ID, isEnToID, index)
	if len(distractors) < 3 {
		collectDistractors(&distractors, seen, generalPool, card.ID, isEnToID, index)
	}

	options := make([]string, 0, 1+len(distractors))
	options = append(options, correct)
	options = append(options, distractors...)
	rand.Shuffle(len(options), func(a, b int) {
		options[a], options[b] = options[b], options[a]
	})

	correctIdx := 0
	for idx, opt := range options {
		if opt == correct {
			correctIdx = idx
			break
		}
	}

	return QuizQuestion{
		Card:          card,
		Direction:     dir,
		Prompt:        prompt,
		CorrectAnswer: correct,
		Options:       options,
		CorrectIndex:  correctIdx,
	}
}

func collectDistractors(out *[]string, seen map[string]struct{}, pool []quizCandidate, excludeID int64, isEnToID bool, offset int) {
	if len(pool) == 0 || len(*out) >= 3 {
		return
	}
	n := len(pool)
	start := (offset * 7) % n
	for step := 0; step < n && len(*out) < 3; step++ {
		cand := pool[(start+step)%n]
		if cand.ID == excludeID {
			continue
		}
		text := cand.IndonesianMeaning
		if !isEnToID {
			text = cand.EnglishTerm
		}
		norm := strings.ToLower(strings.TrimSpace(text))
		if norm == "" {
			continue
		}
		if _, exists := seen[norm]; exists {
			continue
		}
		seen[norm] = struct{}{}
		*out = append(*out, text)
	}
}
