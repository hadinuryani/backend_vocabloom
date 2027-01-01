package leaderboards

import (
	"strings"

	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/handlers/apitokens"
	"app/models"
)

type LeaderboardEntry struct {
	Rank          int    `json:"rank"`
	UserID        int64  `json:"user_id"`
	Name          string `json:"name"`
	QuizPoints    int    `json:"quiz_points"`
	CurrentStreak int    `json:"current_streak"`
	LongestStreak int    `json:"longest_streak"`
	IsMe          bool   `json:"is_me"`
}

func Index(r *web.Request) *web.Response {
	currentUser, err := apitokens.User(r)
	if err != nil {
		return web.Fail(err)
	}

	topUsers, err := model.Query[models.User]().
		WhereEq("is_admin", false).
		OrderByDesc("quiz_points").
		OrderByDesc("current_streak").
		OrderBy("id").
		Limit(50).
		Get(r)
	if err != nil {
		return web.Fail(err)
	}

	entries := make([]LeaderboardEntry, 0, len(topUsers))
	myRank := 0
	for idx, u := range topUsers {
		displayName := strings.TrimSpace(u.Name)
		if displayName == "" {
			displayName = "Learner"
		}
		isMe := currentUser != nil && u.ID == currentUser.ID
		rank := idx + 1
		if isMe {
			myRank = rank
		}
		entries = append(entries, LeaderboardEntry{
			Rank:          rank,
			UserID:        u.ID,
			Name:          displayName,
			QuizPoints:    u.QuizPoints,
			CurrentStreak: u.CurrentStreak,
			LongestStreak: u.LongestStreak,
			IsMe:          isMe,
		})
	}

	var currentUserPoints int
	if currentUser != nil {
		currentUserPoints = currentUser.QuizPoints
		if myRank == 0 && !currentUser.IsAdmin {
			ahead, countErr := model.Query[models.User]().
				WhereEq("is_admin", false).
				WhereRaw(
					"(quiz_points > ? OR (quiz_points = ? AND (current_streak > ? OR (current_streak = ? AND id < ?))))",
					currentUser.QuizPoints,
					currentUser.QuizPoints,
					currentUser.CurrentStreak,
					currentUser.CurrentStreak,
					currentUser.ID,
				).
				Count(r)
			if countErr != nil {
				return web.Fail(countErr)
			}
			myRank = int(ahead) + 1
		}
	}

	return web.JSON(map[string]any{
		"entries":        entries,
		"my_rank":        myRank,
		"my_quiz_points": currentUserPoints,
	})
}
