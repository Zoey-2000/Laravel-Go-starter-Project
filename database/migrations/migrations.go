package migrations

import "go.laravel.com/db"

var All = []db.Migration{
	{Name: "0001_01_01_000000_create_users_table", Run: createUsersTable},
	{Name: "0001_01_01_000001_create_cache_table", Run: createCacheTable},
	{Name: "0001_01_01_000002_create_jobs_table", Run: createJobsTable},
	{Name: "2026_12_04_004326_create_user_roles_table", Run: createUserRolesTable},
	{Name: "2026_12_04_005213_create_user_user_roles_table", Run: createUserUserRolesTable},
}
