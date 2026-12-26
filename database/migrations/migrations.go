package migrations

import "go.laravel.com/db"

var All = []db.Migration{
	{Name: "0001_01_01_000000_create_users_table", Run: createUsersTable},
	{Name: "0001_01_01_000001_create_sessions_table", Run: createSessionsTable},
	{Name: "0001_01_01_000002_create_cache_table", Run: createCacheTable},
	{Name: "0001_01_01_000003_create_jobs_table", Run: createJobsTable},
	{Name: "2026_12_23_000001_add_study_preferences_to_users_table", Run: addStudyPreferencesToUsersTable},
	{Name: "2026_12_23_000002_create_personal_access_tokens_table", Run: createPersonalAccessTokensTable},
	{Name: "2026_12_23_000003_create_decks_table", Run: createDecksTable},
	{Name: "2026_12_23_000004_create_cards_table", Run: createCardsTable},
	{Name: "2026_12_23_000005_create_user_card_progress_table", Run: createUserCardProgressTable},
	{Name: "2026_12_23_000006_create_review_logs_table", Run: createReviewLogsTable},
	{Name: "2026_12_23_000007_add_is_admin_to_users_table", Run: addIsAdminToUsersTable},
	{Name: "2026_12_23_000008_remove_decks_and_decouple_cards", Run: removeDecksAndDecoupleCards},
	{Name: "2026_12_25_000009_add_topic_to_cards_table", Run: addTopicToCardsTable},
	{Name: "2026_12_25_000010_add_timezone_to_users_table", Run: addTimezoneToUsersTable},
	{Name: "2026_12_25_000011_add_unique_lower_english_term_index_to_cards_table", Run: addUniqueLowerEnglishTermIndexToCardsTable},
	{Name: "2026_12_25_000012_add_quiz_points_to_users_table", Run: addQuizPointsToUsersTable},
}
