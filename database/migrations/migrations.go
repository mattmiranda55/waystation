package migrations

import "go.laravel.com/db"

var All = []db.Migration{
	{Name: "0001_01_01_000000_create_users_table", Run: createUsersTable},
	{Name: "0001_01_01_000001_create_cache_table", Run: createCacheTable},
	{Name: "0001_01_01_000002_create_jobs_table", Run: createJobsTable},
	{Name: "2026_12_06_000001_create_api_tokens_table", Run: createAPITokensTable},
	{Name: "2026_12_06_000002_create_custom_fields_table", Run: createCustomFieldsTable},
	{Name: "2026_12_06_000003_create_companies_table", Run: createCompaniesTable},
}
