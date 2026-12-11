package migrations

import "go.laravel.com/db"

var All = []db.Migration{
	{Name: "0001_01_01_000000_create_users_table", Run: createUsersTable},
	{Name: "0001_01_01_000001_create_cache_table", Run: createCacheTable},
	{Name: "0001_01_01_000002_create_jobs_table", Run: createJobsTable},
	{Name: "2026_12_06_000001_create_api_tokens_table", Run: createAPITokensTable},
	{Name: "2026_12_06_000002_create_custom_fields_table", Run: createCustomFieldsTable},
	{Name: "2026_12_06_000003_create_companies_table", Run: createCompaniesTable},
	{Name: "2026_12_06_000004_create_contacts_table", Run: createContactsTable},
	{Name: "2026_12_06_000005_create_tags_tables", Run: createTagsTables},
	{Name: "2026_12_06_000006_create_lifecycle_changes_table", Run: createLifecycleChangesTable},
	{Name: "2026_12_06_000007_create_notes_table", Run: createNotesTable},
	{Name: "2026_12_06_000008_create_tasks_table", Run: createTasksTable},
	{Name: "2026_12_09_000001_create_settings_table", Run: createSettingsTable},
	{Name: "2026_12_09_000002_add_last_activity_to_contacts_table", Run: addLastActivityToContactsTable},
	{Name: "2026_12_09_000003_move_sign_in_and_add_free_mail_domains_to_settings_table", Run: moveSignInAndAddFreeMailDomainsToSettingsTable},
	{Name: "2026_12_09_000004_create_invites_table", Run: createInvitesTable},
	{Name: "2026_12_09_000005_add_sending_preferences_to_users_table", Run: addSendingPreferencesToUsersTable},
	{Name: "2026_12_09_000006_create_lists_tables", Run: createListsTables},
	{Name: "2026_12_09_000007_create_templates_table", Run: createTemplatesTable},
	{Name: "2026_12_09_000008_create_subscriptions_and_suppressions_tables", Run: createSubscriptionsAndSuppressionsTables},
	{Name: "2026_12_09_000009_create_sending_domains_table", Run: createSendingDomainsTable},
	{Name: "2026_12_09_000010_create_campaigns_tables", Run: createCampaignsTables},
	{Name: "2026_12_09_000011_add_campaign_to_suppressions_table", Run: addCampaignToSuppressionsTable},
	{Name: "2026_12_09_000012_create_webhooks_tables", Run: createWebhooksTables},
	{Name: "2026_12_09_000013_create_imports_tables", Run: createImportsTables},
	{Name: "2026_12_09_000014_create_import_records_table", Run: createImportRecordsTable},
	{Name: "2026_12_09_000015_add_normalized_names", Run: addNormalizedNames},
	{Name: "2026_12_09_000016_add_totals_to_campaigns_table", Run: addTotalsToCampaignsTable},
	{Name: "2026_12_11_000001_create_sequences_tables", Run: createSequencesTables},
}
