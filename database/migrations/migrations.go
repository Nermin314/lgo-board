package migrations

import "go.laravel.com/db"

var All = []db.Migration{
	{Name: "0001_01_01_000000_create_users_table", Run: createUsersTable},
	{Name: "0001_01_01_000001_create_cache_table", Run: createCacheTable},
	{Name: "0001_01_01_000002_create_jobs_table", Run: createJobsTable},
	{Name: "2026_12_03_140000_create_boards_tables", Run: createBoardsTables},
	{Name: "2026_12_03_160000_create_activities_table", Run: createActivitiesTable},
	{Name: "2026_12_03_180000_create_api_tokens_table", Run: createAPITokensTable},
	{Name: "2026_12_03_200000_create_board_invites_table", Run: createBoardInvitesTable},
	{Name: "2026_12_03_210000_add_archived_at_to_boards_table", Run: addArchivedAtToBoardsTable},
	{Name: "2026_12_03_220000_create_board_exports_table", Run: createBoardExportsTable},
	{Name: "2026_12_03_230000_add_labels_to_cards_table", Run: addLabelsToCardsTable},
	{Name: "2026_12_03_231000_backfill_card_labels", Run: backfillCardLabels},
}
