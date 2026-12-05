package migrations

import "go.laravel.com/db"

var All = []db.Migration{
	{Name: "0001_01_01_000000_create_users_table", Run: createUsersTable},
	{Name: "0001_01_01_000001_create_cache_table", Run: createCacheTable},
	{Name: "0001_01_01_000002_create_jobs_table", Run: createJobsTable},
	{Name: "2026_12_05_000001_create_items_table", Run: createItemsTable},
	{Name: "2026_12_05_000002_add_link_metadata", Run: addLinkMetadata},
	{Name: "2026_12_05_000003_add_reading_and_transfers", Run: addReadingAndTransfers},
	{Name: "2026_12_05_000004_add_library_revision", Run: addLibraryRevision},
	{Name: "2026_12_05_000005_add_item_labels", Run: addItemLabels},
	{Name: "2026_12_05_000006_add_user_avatar", Run: addUserAvatar, NoTransaction: true},
	{Name: "2026_12_05_000007_add_ai_organisation", Run: addAIOrganisation, NoTransaction: true},
	{Name: "2026_12_05_000008_add_item_public_ids", Run: addItemPublicIDs, NoTransaction: true},
}
