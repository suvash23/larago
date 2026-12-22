package migrations

import "go.laravel.com/db"

var All = []db.Migration{
	{Name: "0001_01_01_000000_create_users_table", Run: createUsersTable},
	{Name: "0001_01_01_000001_create_cache_table", Run: createCacheTable},
	{Name: "0001_01_01_000002_create_jobs_table", Run: createJobsTable},
	{Name: "0001_01_01_000003_create_tasks_table", Run: createTasksTable},
	{Name: "0001_01_01_000004_add_user_id_to_tasks_table", Run: addUserIDToTasksTable},
	{Name: "0001_01_01_000005_add_priority_and_due_date_to_tasks_table", Run: addPriorityAndDueDateToTasksTable},
	{Name: "0001_01_01_000006_add_api_token_hash_to_users_table", Run: addAPITokenHashToUsersTable},
	{Name: "2026_12_21_191514_create_task_activities_table", Run: createTaskActivitiesTable},
	{Name: "2026_12_22_172744_create_task_reminders_table", Run: createTaskRemindersTable},
	{Name: "2026_12_24_000001_create_lead_import_tables", Run: createLeadImportTables},
	{Name: "2026_12_24_000002_create_workspaces_and_members_tables", Run: createWorkspacesAndMembersTables},
}
