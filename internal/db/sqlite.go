package db

import (
	"database/sql"
	"log"

	_ "github.com/mattn/go-sqlite3"
)

func InitDB(filepath string) (*sql.DB, error) {
	db, err := sql.Open("sqlite3", filepath)
	if err != nil {
		return nil, err
	}

	if err = db.Ping(); err != nil {
		return nil, err
	}

	if err := createSchema(db); err != nil {
		return nil, err
	}

	log.Println("Database connection established and schema initialized")
	return db, nil
}

func createSchema(db *sql.DB) error {
	query := `
	CREATE TABLE IF NOT EXISTS users (
		id TEXT PRIMARY KEY,
		username TEXT UNIQUE NOT NULL,
		email TEXT UNIQUE NOT NULL,
		password_hash TEXT NOT NULL,
		created_at DATETIME NOT NULL,
		updated_at DATETIME NOT NULL
	);`

	_, err := db.Exec(query)
	if err != nil {
		return err
	}

	projectQuery := `
	CREATE TABLE IF NOT EXISTS projects (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		user_id TEXT NOT NULL,
		name TEXT NOT NULL,
		description TEXT,
		color TEXT NOT NULL DEFAULT '#6366f1',
		created_at DATETIME NOT NULL,
		updated_at DATETIME NOT NULL,
		FOREIGN KEY (user_id) REFERENCES users(id) ON DELETE CASCADE
	);`

	_, err = db.Exec(projectQuery)
	if err != nil {
		return err
	}

	taskQuery := `
	CREATE TABLE IF NOT EXISTS tasks (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		user_id TEXT NOT NULL,
		project_id INTEGER,
		title TEXT NOT NULL,
		description TEXT,
		created_at DATETIME NOT NULL,
		updated_at DATETIME NOT NULL,
		due_date DATETIME NOT NULL,
		estimate_minutes INTEGER,
		completed BOOLEAN NOT NULL DEFAULT 0,
		status TEXT NOT NULL,
		priority TEXT NOT NULL,
		FOREIGN KEY (user_id) REFERENCES users(id) ON DELETE CASCADE,
		FOREIGN KEY (project_id) REFERENCES projects(id) ON DELETE SET NULL
	);`

	_, err = db.Exec(taskQuery)
	if err != nil {
		return err
	}

	// Safely attempt migration for existing databases
	_, _ = db.Exec(`ALTER TABLE tasks ADD COLUMN project_id INTEGER REFERENCES projects(id) ON DELETE SET NULL;`)

	tagQuery := `
	CREATE TABLE IF NOT EXISTS tags (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		user_id TEXT NOT NULL,
		name TEXT NOT NULL,
		color TEXT NOT NULL DEFAULT '#10b981',
		created_at DATETIME NOT NULL,
		UNIQUE(user_id, name),
		FOREIGN KEY (user_id) REFERENCES users(id) ON DELETE CASCADE
	);`

	_, err = db.Exec(tagQuery)
	if err != nil {
		return err
	}

	taskTagQuery := `
	CREATE TABLE IF NOT EXISTS task_tags (
		task_id INTEGER NOT NULL,
		tag_id INTEGER NOT NULL,
		created_at DATETIME NOT NULL,
		PRIMARY KEY (task_id, tag_id),
		FOREIGN KEY (task_id) REFERENCES tasks(id) ON DELETE CASCADE,
		FOREIGN KEY (tag_id) REFERENCES tags(id) ON DELETE CASCADE
	);`

	_, err = db.Exec(taskTagQuery)
	if err != nil {
		return err
	}

	subtaskQuery := `
	CREATE TABLE IF NOT EXISTS subtasks (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		task_id INTEGER NOT NULL,
		title TEXT NOT NULL,
		completed BOOLEAN NOT NULL DEFAULT 0,
		position INTEGER NOT NULL DEFAULT 0,
		created_at DATETIME NOT NULL,
		updated_at DATETIME NOT NULL,
		FOREIGN KEY (task_id) REFERENCES tasks(id) ON DELETE CASCADE
	);`

	_, err = db.Exec(subtaskQuery)
	if err != nil {
		return err
	}

	commentQuery := `
	CREATE TABLE IF NOT EXISTS task_comments (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		task_id INTEGER NOT NULL,
		user_id TEXT NOT NULL,
		content TEXT NOT NULL,
		created_at DATETIME NOT NULL,
		updated_at DATETIME NOT NULL,
		FOREIGN KEY (task_id) REFERENCES tasks(id) ON DELETE CASCADE,
		FOREIGN KEY (user_id) REFERENCES users(id) ON DELETE CASCADE
	);`

	_, err = db.Exec(commentQuery)
	if err != nil {
		return err
	}

	timeEntriesQuery := `
	CREATE TABLE IF NOT EXISTS time_entries (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		task_id INTEGER NOT NULL,
		user_id TEXT NOT NULL,
		started_at DATETIME NOT NULL,
		ended_at DATETIME,
		duration_seconds INTEGER NOT NULL DEFAULT 0,
		note TEXT,
		created_at DATETIME NOT NULL,
		updated_at DATETIME NOT NULL,
		FOREIGN KEY (task_id) REFERENCES tasks(id) ON DELETE CASCADE,
		FOREIGN KEY (user_id) REFERENCES users(id) ON DELETE CASCADE
	);`

	_, err = db.Exec(timeEntriesQuery)
	if err != nil {
		return err
	}

	taskDependenciesQuery := `
	CREATE TABLE IF NOT EXISTS task_dependencies (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		task_id INTEGER NOT NULL,
		depends_on_task_id INTEGER NOT NULL,
		created_at DATETIME NOT NULL,
		UNIQUE(task_id, depends_on_task_id),
		FOREIGN KEY (task_id) REFERENCES tasks(id) ON DELETE CASCADE,
		FOREIGN KEY (depends_on_task_id) REFERENCES tasks(id) ON DELETE CASCADE
	);`

	_, err = db.Exec(taskDependenciesQuery)
	if err != nil {
		return err
	}

	activitiesQuery := `
	CREATE TABLE IF NOT EXISTS activities (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		user_id TEXT NOT NULL,
		task_id INTEGER,
		action TEXT NOT NULL,
		summary TEXT NOT NULL,
		details_json TEXT,
		created_at DATETIME NOT NULL,
		FOREIGN KEY (user_id) REFERENCES users(id) ON DELETE CASCADE,
		FOREIGN KEY (task_id) REFERENCES tasks(id) ON DELETE CASCADE
	);`

	_, err = db.Exec(activitiesQuery)
	if err != nil {
		return err
	}

	workspacesQuery := `
	CREATE TABLE IF NOT EXISTS workspaces (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		name TEXT NOT NULL,
		slug TEXT NOT NULL UNIQUE,
		owner_id TEXT NOT NULL,
		created_at DATETIME NOT NULL,
		updated_at DATETIME NOT NULL,
		FOREIGN KEY (owner_id) REFERENCES users(id) ON DELETE CASCADE
	);`

	_, err = db.Exec(workspacesQuery)
	if err != nil {
		return err
	}

	workspaceMembersQuery := `
	CREATE TABLE IF NOT EXISTS workspace_members (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		workspace_id INTEGER NOT NULL,
		user_id TEXT NOT NULL,
		role TEXT NOT NULL DEFAULT 'member',
		joined_at DATETIME NOT NULL,
		UNIQUE(workspace_id, user_id),
		FOREIGN KEY (workspace_id) REFERENCES workspaces(id) ON DELETE CASCADE,
		FOREIGN KEY (user_id) REFERENCES users(id) ON DELETE CASCADE
	);`

	_, err = db.Exec(workspaceMembersQuery)
	if err != nil {
		return err
	}

	workspaceInvitesQuery := `
	CREATE TABLE IF NOT EXISTS workspace_invites (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		workspace_id INTEGER NOT NULL,
		email TEXT NOT NULL,
		role TEXT NOT NULL DEFAULT 'member',
		invited_by TEXT NOT NULL,
		token TEXT NOT NULL UNIQUE,
		status TEXT NOT NULL DEFAULT 'pending',
		expires_at DATETIME NOT NULL,
		created_at DATETIME NOT NULL,
		FOREIGN KEY (workspace_id) REFERENCES workspaces(id) ON DELETE CASCADE,
		FOREIGN KEY (invited_by) REFERENCES users(id) ON DELETE CASCADE
	);`

	_, err = db.Exec(workspaceInvitesQuery)
	if err != nil {
		return err
	}

	notificationsQuery := `
	CREATE TABLE IF NOT EXISTS notifications (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		user_id TEXT NOT NULL,
		actor_id TEXT,
		type TEXT NOT NULL,
		title TEXT NOT NULL,
		message TEXT NOT NULL,
		entity_type TEXT,
		entity_id TEXT,
		is_read BOOLEAN NOT NULL DEFAULT 0,
		read_at DATETIME,
		created_at DATETIME NOT NULL,
		FOREIGN KEY (user_id) REFERENCES users(id) ON DELETE CASCADE,
		FOREIGN KEY (actor_id) REFERENCES users(id) ON DELETE SET NULL
	);`

	_, err = db.Exec(notificationsQuery)
	if err != nil {
		return err
	}

	notificationPreferencesQuery := `
	CREATE TABLE IF NOT EXISTS notification_preferences (
		user_id TEXT PRIMARY KEY,
		email_enabled BOOLEAN NOT NULL DEFAULT 1,
		in_app_enabled BOOLEAN NOT NULL DEFAULT 1,
		notify_task_assigned BOOLEAN NOT NULL DEFAULT 1,
		notify_task_due_soon BOOLEAN NOT NULL DEFAULT 1,
		notify_comment BOOLEAN NOT NULL DEFAULT 1,
		notify_invite BOOLEAN NOT NULL DEFAULT 1,
		updated_at DATETIME NOT NULL,
		FOREIGN KEY (user_id) REFERENCES users(id) ON DELETE CASCADE
	);`

	_, err = db.Exec(notificationPreferencesQuery)
	if err != nil {
		return err
	}

	webhookSubscriptionsQuery := `
	CREATE TABLE IF NOT EXISTS webhook_subscriptions (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		workspace_id INTEGER NOT NULL,
		user_id TEXT NOT NULL,
		target_url TEXT NOT NULL,
		secret_token TEXT NOT NULL,
		event_types TEXT NOT NULL,
		is_active BOOLEAN NOT NULL DEFAULT 1,
		description TEXT NOT NULL DEFAULT '',
		created_at DATETIME NOT NULL,
		updated_at DATETIME NOT NULL,
		FOREIGN KEY (workspace_id) REFERENCES workspaces(id) ON DELETE CASCADE,
		FOREIGN KEY (user_id) REFERENCES users(id) ON DELETE CASCADE
	);`

	_, err = db.Exec(webhookSubscriptionsQuery)
	if err != nil {
		return err
	}

	webhookDeliveriesQuery := `
	CREATE TABLE IF NOT EXISTS webhook_deliveries (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		subscription_id INTEGER NOT NULL,
		event_type TEXT NOT NULL,
		payload_json TEXT NOT NULL,
		status_code INTEGER NOT NULL DEFAULT 0,
		response_headers TEXT NOT NULL DEFAULT '',
		response_body TEXT NOT NULL DEFAULT '',
		duration_ms INTEGER NOT NULL DEFAULT 0,
		attempt_number INTEGER NOT NULL DEFAULT 1,
		status TEXT NOT NULL,
		error_message TEXT NOT NULL DEFAULT '',
		created_at DATETIME NOT NULL,
		FOREIGN KEY (subscription_id) REFERENCES webhook_subscriptions(id) ON DELETE CASCADE
	);`

	_, err = db.Exec(webhookDeliveriesQuery)
	if err != nil {
		return err
	}

	sprintsQuery := `
	CREATE TABLE IF NOT EXISTS sprints (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		workspace_id INTEGER NOT NULL,
		project_id INTEGER NOT NULL,
		name TEXT NOT NULL,
		goal TEXT NOT NULL DEFAULT '',
		status TEXT NOT NULL DEFAULT 'planned',
		start_date DATETIME,
		end_date DATETIME,
		total_points INTEGER NOT NULL DEFAULT 0,
		completed_points INTEGER NOT NULL DEFAULT 0,
		created_at DATETIME NOT NULL,
		updated_at DATETIME NOT NULL,
		FOREIGN KEY (workspace_id) REFERENCES workspaces(id) ON DELETE CASCADE,
		FOREIGN KEY (project_id) REFERENCES projects(id) ON DELETE CASCADE
	);`

	_, err = db.Exec(sprintsQuery)
	if err != nil {
		return err
	}

	sprintTasksQuery := `
	CREATE TABLE IF NOT EXISTS sprint_tasks (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		sprint_id INTEGER NOT NULL,
		task_id INTEGER NOT NULL,
		story_points INTEGER NOT NULL DEFAULT 0,
		added_at DATETIME NOT NULL,
		UNIQUE(sprint_id, task_id),
		FOREIGN KEY (sprint_id) REFERENCES sprints(id) ON DELETE CASCADE,
		FOREIGN KEY (task_id) REFERENCES tasks(id) ON DELETE CASCADE
	);`

	_, err = db.Exec(sprintTasksQuery)
	if err != nil {
		return err
	}

	customFieldsQuery := `
	CREATE TABLE IF NOT EXISTS custom_field_definitions (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		workspace_id INTEGER NOT NULL,
		project_id INTEGER,
		name TEXT NOT NULL,
		field_key TEXT NOT NULL,
		description TEXT NOT NULL DEFAULT '',
		type TEXT NOT NULL,
		required INTEGER NOT NULL DEFAULT 0,
		options TEXT NOT NULL DEFAULT '[]',
		default_value TEXT,
		created_at DATETIME NOT NULL,
		updated_at DATETIME NOT NULL,
		UNIQUE(workspace_id, field_key),
		FOREIGN KEY (workspace_id) REFERENCES workspaces(id) ON DELETE CASCADE,
		FOREIGN KEY (project_id) REFERENCES projects(id) ON DELETE CASCADE
	);`

	_, err = db.Exec(customFieldsQuery)
	if err != nil {
		return err
	}

	customValuesQuery := `
	CREATE TABLE IF NOT EXISTS custom_field_values (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		field_id INTEGER NOT NULL,
		task_id INTEGER NOT NULL,
		value_text TEXT,
		value_number REAL,
		value_boolean INTEGER,
		value_date DATETIME,
		created_at DATETIME NOT NULL,
		updated_at DATETIME NOT NULL,
		UNIQUE(field_id, task_id),
		FOREIGN KEY (field_id) REFERENCES custom_field_definitions(id) ON DELETE CASCADE,
		FOREIGN KEY (task_id) REFERENCES tasks(id) ON DELETE CASCADE
	);`

	_, err = db.Exec(customValuesQuery)
	if err != nil {
		return err
	}

	attachmentsQuery := `
	CREATE TABLE IF NOT EXISTS attachments (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		task_id INTEGER NOT NULL,
		user_id TEXT NOT NULL,
		workspace_id INTEGER NOT NULL,
		filename TEXT NOT NULL,
		original_name TEXT NOT NULL,
		file_size INTEGER NOT NULL,
		content_type TEXT NOT NULL,
		storage_path TEXT NOT NULL,
		checksum_sha256 TEXT NOT NULL,
		download_count INTEGER NOT NULL DEFAULT 0,
		is_archived INTEGER NOT NULL DEFAULT 0,
		created_at DATETIME NOT NULL,
		updated_at DATETIME NOT NULL,
		FOREIGN KEY (task_id) REFERENCES tasks(id) ON DELETE CASCADE,
		FOREIGN KEY (workspace_id) REFERENCES workspaces(id) ON DELETE CASCADE
	);`

	_, err = db.Exec(attachmentsQuery)
	if err != nil {
		return err
	}

	templatesQuery := `
	CREATE TABLE IF NOT EXISTS task_templates (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		workspace_id INTEGER NOT NULL,
		created_by_user_id TEXT NOT NULL,
		title TEXT NOT NULL,
		description TEXT NOT NULL DEFAULT '',
		category TEXT NOT NULL DEFAULT 'general',
		default_priority TEXT NOT NULL DEFAULT 'medium',
		estimated_minutes INTEGER NOT NULL DEFAULT 0,
		tags TEXT NOT NULL DEFAULT '[]',
		checklist_items TEXT NOT NULL DEFAULT '[]',
		subtasks TEXT NOT NULL DEFAULT '[]',
		usage_count INTEGER NOT NULL DEFAULT 0,
		is_archived INTEGER NOT NULL DEFAULT 0,
		created_at DATETIME NOT NULL,
		updated_at DATETIME NOT NULL,
		last_used_at DATETIME,
		FOREIGN KEY (workspace_id) REFERENCES workspaces(id) ON DELETE CASCADE
	);`

	_, err = db.Exec(templatesQuery)
	if err != nil {
		return err
	}

	savedViewsQuery := `
	CREATE TABLE IF NOT EXISTS saved_views (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		workspace_id INTEGER NOT NULL,
		user_id TEXT NOT NULL,
		name TEXT NOT NULL,
		description TEXT NOT NULL DEFAULT '',
		icon TEXT NOT NULL DEFAULT 'bookmark',
		color TEXT NOT NULL DEFAULT '#4F46E5',
		filter_criteria TEXT NOT NULL DEFAULT '{}',
		sort_by TEXT NOT NULL DEFAULT 'created_at',
		sort_order TEXT NOT NULL DEFAULT 'desc',
		group_by TEXT NOT NULL DEFAULT 'none',
		is_shared INTEGER NOT NULL DEFAULT 0,
		is_pinned INTEGER NOT NULL DEFAULT 0,
		position INTEGER NOT NULL DEFAULT 0,
		usage_count INTEGER NOT NULL DEFAULT 0,
		last_used_at DATETIME,
		created_at DATETIME NOT NULL,
		updated_at DATETIME NOT NULL,
		FOREIGN KEY (workspace_id) REFERENCES workspaces(id) ON DELETE CASCADE
	);`

	_, err = db.Exec(savedViewsQuery)
	if err != nil {
		return err
	}

	automationRulesQuery := `
	CREATE TABLE IF NOT EXISTS automation_rules (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		workspace_id INTEGER NOT NULL,
		created_by_user_id TEXT NOT NULL,
		name TEXT NOT NULL,
		description TEXT NOT NULL DEFAULT '',
		trigger_type TEXT NOT NULL,
		conditions_json TEXT NOT NULL DEFAULT '[]',
		actions_json TEXT NOT NULL DEFAULT '[]',
		is_active INTEGER NOT NULL DEFAULT 1,
		execution_count INTEGER NOT NULL DEFAULT 0,
		last_triggered_at DATETIME,
		created_at DATETIME NOT NULL,
		updated_at DATETIME NOT NULL,
		FOREIGN KEY (workspace_id) REFERENCES workspaces(id) ON DELETE CASCADE
	);`

	_, err = db.Exec(automationRulesQuery)
	if err != nil {
		return err
	}

	automationExecutionLogsQuery := `
	CREATE TABLE IF NOT EXISTS automation_execution_logs (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		rule_id INTEGER NOT NULL,
		workspace_id INTEGER NOT NULL,
		trigger_event TEXT NOT NULL,
		status TEXT NOT NULL,
		actions_executed TEXT NOT NULL DEFAULT '[]',
		error_message TEXT NOT NULL DEFAULT '',
		duration_ms INTEGER NOT NULL DEFAULT 0,
		executed_at DATETIME NOT NULL,
		FOREIGN KEY (rule_id) REFERENCES automation_rules(id) ON DELETE CASCADE,
		FOREIGN KEY (workspace_id) REFERENCES workspaces(id) ON DELETE CASCADE
	);`

	_, err = db.Exec(automationExecutionLogsQuery)
	if err != nil {
		return err
	}

	releasesQuery := `
	CREATE TABLE IF NOT EXISTS releases (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		workspace_id INTEGER NOT NULL,
		project_id INTEGER,
		name TEXT NOT NULL,
		version TEXT NOT NULL,
		description TEXT NOT NULL DEFAULT '',
		status TEXT NOT NULL DEFAULT 'planning',
		target_date DATETIME,
		released_at DATETIME,
		created_by_user_id TEXT NOT NULL,
		created_at DATETIME NOT NULL,
		updated_at DATETIME NOT NULL,
		FOREIGN KEY (workspace_id) REFERENCES workspaces(id) ON DELETE CASCADE,
		FOREIGN KEY (created_by_user_id) REFERENCES users(id) ON DELETE CASCADE
	);`

	_, err = db.Exec(releasesQuery)
	if err != nil {
		return err
	}

	releaseItemsQuery := `
	CREATE TABLE IF NOT EXISTS release_items (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		release_id INTEGER NOT NULL,
		task_id INTEGER NOT NULL,
		category TEXT NOT NULL DEFAULT 'feature',
		include_in_changelog INTEGER NOT NULL DEFAULT 1,
		custom_notes TEXT NOT NULL DEFAULT '',
		added_by_user_id TEXT NOT NULL,
		added_at DATETIME NOT NULL,
		UNIQUE(release_id, task_id),
		FOREIGN KEY (release_id) REFERENCES releases(id) ON DELETE CASCADE,
		FOREIGN KEY (task_id) REFERENCES tasks(id) ON DELETE CASCADE,
		FOREIGN KEY (added_by_user_id) REFERENCES users(id) ON DELETE CASCADE
	);`

	_, err = db.Exec(releaseItemsQuery)
	if err != nil {
		return err
	}

	intakeFormsQuery := `
	CREATE TABLE IF NOT EXISTS intake_forms (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		workspace_id INTEGER NOT NULL,
		project_id INTEGER,
		title TEXT NOT NULL,
		description TEXT NOT NULL DEFAULT '',
		slug TEXT UNIQUE NOT NULL,
		status TEXT NOT NULL DEFAULT 'draft',
		is_published INTEGER NOT NULL DEFAULT 0,
		allow_anonymous INTEGER NOT NULL DEFAULT 1,
		submit_button_text TEXT NOT NULL DEFAULT 'Submit',
		success_message TEXT NOT NULL DEFAULT 'Thank you! Your submission has been received.',
		redirect_url TEXT NOT NULL DEFAULT '',
		default_priority TEXT NOT NULL DEFAULT 'medium',
		default_tags TEXT NOT NULL DEFAULT '[]',
		default_assignee_id TEXT,
		submission_count INTEGER NOT NULL DEFAULT 0,
		created_by_user_id TEXT NOT NULL,
		created_at DATETIME NOT NULL,
		updated_at DATETIME NOT NULL,
		FOREIGN KEY (workspace_id) REFERENCES workspaces(id) ON DELETE CASCADE,
		FOREIGN KEY (project_id) REFERENCES projects(id) ON DELETE SET NULL,
		FOREIGN KEY (created_by_user_id) REFERENCES users(id) ON DELETE CASCADE,
		FOREIGN KEY (default_assignee_id) REFERENCES users(id) ON DELETE SET NULL
	);`

	_, err = db.Exec(intakeFormsQuery)
	if err != nil {
		return err
	}

	intakeFormFieldsQuery := `
	CREATE TABLE IF NOT EXISTS intake_form_fields (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		form_id INTEGER NOT NULL,
		field_key TEXT NOT NULL,
		field_type TEXT NOT NULL,
		target_field TEXT NOT NULL,
		label TEXT NOT NULL,
		placeholder TEXT NOT NULL DEFAULT '',
		help_text TEXT NOT NULL DEFAULT '',
		is_required INTEGER NOT NULL DEFAULT 0,
		position INTEGER NOT NULL DEFAULT 0,
		options TEXT NOT NULL DEFAULT '[]',
		default_value TEXT NOT NULL DEFAULT '',
		UNIQUE(form_id, field_key),
		FOREIGN KEY (form_id) REFERENCES intake_forms(id) ON DELETE CASCADE
	);`

	_, err = db.Exec(intakeFormFieldsQuery)
	if err != nil {
		return err
	}

	intakeFormSubmissionsQuery := `
	CREATE TABLE IF NOT EXISTS intake_form_submissions (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		form_id INTEGER NOT NULL,
		task_id INTEGER,
		submitter_email TEXT NOT NULL DEFAULT '',
		submitter_ip TEXT NOT NULL DEFAULT '',
		user_agent TEXT NOT NULL DEFAULT '',
		responses TEXT NOT NULL DEFAULT '{}',
		submitted_at DATETIME NOT NULL,
		FOREIGN KEY (form_id) REFERENCES intake_forms(id) ON DELETE CASCADE,
		FOREIGN KEY (task_id) REFERENCES tasks(id) ON DELETE SET NULL
	);`

	_, err = db.Exec(intakeFormSubmissionsQuery)
	if err != nil {
		return err
	}

	slaPoliciesQuery := `
	CREATE TABLE IF NOT EXISTS sla_policies (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		workspace_id INTEGER NOT NULL,
		name TEXT NOT NULL,
		description TEXT NOT NULL DEFAULT '',
		priority_tiers TEXT NOT NULL DEFAULT '[]',
		target_response_minutes INTEGER NOT NULL DEFAULT 60,
		target_resolution_minutes INTEGER NOT NULL DEFAULT 1440,
		business_hours_only INTEGER NOT NULL DEFAULT 0,
		is_default INTEGER NOT NULL DEFAULT 0,
		is_active INTEGER NOT NULL DEFAULT 1,
		created_by_user_id TEXT NOT NULL,
		created_at DATETIME NOT NULL,
		updated_at DATETIME NOT NULL,
		FOREIGN KEY (workspace_id) REFERENCES workspaces(id) ON DELETE CASCADE,
		FOREIGN KEY (created_by_user_id) REFERENCES users(id) ON DELETE CASCADE
	);`

	_, err = db.Exec(slaPoliciesQuery)
	if err != nil {
		return err
	}

	slaEscalationRulesQuery := `
	CREATE TABLE IF NOT EXISTS sla_escalation_rules (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		policy_id INTEGER NOT NULL,
		trigger_event TEXT NOT NULL,
		threshold_percentage INTEGER NOT NULL DEFAULT 0,
		action_type TEXT NOT NULL,
		target_user_id TEXT NOT NULL DEFAULT '',
		target_priority TEXT NOT NULL DEFAULT '',
		created_at DATETIME NOT NULL,
		FOREIGN KEY (policy_id) REFERENCES sla_policies(id) ON DELETE CASCADE
	);`

	_, err = db.Exec(slaEscalationRulesQuery)
	if err != nil {
		return err
	}

	taskSlaRecordsQuery := `
	CREATE TABLE IF NOT EXISTS task_sla_records (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		task_id INTEGER UNIQUE NOT NULL,
		policy_id INTEGER NOT NULL,
		workspace_id INTEGER NOT NULL,
		response_deadline DATETIME NOT NULL,
		resolution_deadline DATETIME NOT NULL,
		responded_at DATETIME,
		resolved_at DATETIME,
		response_status TEXT NOT NULL DEFAULT 'pending',
		resolution_status TEXT NOT NULL DEFAULT 'pending',
		is_paused INTEGER NOT NULL DEFAULT 0,
		paused_at DATETIME,
		total_paused_minutes INTEGER NOT NULL DEFAULT 0,
		created_at DATETIME NOT NULL,
		updated_at DATETIME NOT NULL,
		FOREIGN KEY (task_id) REFERENCES tasks(id) ON DELETE CASCADE,
		FOREIGN KEY (policy_id) REFERENCES sla_policies(id) ON DELETE CASCADE,
		FOREIGN KEY (workspace_id) REFERENCES workspaces(id) ON DELETE CASCADE
	);`

	_, err = db.Exec(taskSlaRecordsQuery)
	if err != nil {
		return err
	}

	slaBreachLogsQuery := `
	CREATE TABLE IF NOT EXISTS sla_breach_logs (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		task_id INTEGER NOT NULL,
		policy_id INTEGER NOT NULL,
		workspace_id INTEGER NOT NULL,
		breach_type TEXT NOT NULL,
		breached_at DATETIME NOT NULL,
		minutes_overdue INTEGER NOT NULL DEFAULT 0,
		escalation_triggered INTEGER NOT NULL DEFAULT 0,
		escalation_action TEXT NOT NULL DEFAULT '',
		details TEXT NOT NULL DEFAULT '',
		FOREIGN KEY (task_id) REFERENCES tasks(id) ON DELETE CASCADE,
		FOREIGN KEY (policy_id) REFERENCES sla_policies(id) ON DELETE CASCADE,
		FOREIGN KEY (workspace_id) REFERENCES workspaces(id) ON DELETE CASCADE
	);`

	_, err = db.Exec(slaBreachLogsQuery)
	if err != nil {
		return err
	}

	goalsQuery := `
	CREATE TABLE IF NOT EXISTS goals (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		workspace_id INTEGER NOT NULL,
		owner_user_id TEXT NOT NULL,
		parent_goal_id INTEGER,
		title TEXT NOT NULL,
		description TEXT NOT NULL DEFAULT '',
		timeframe TEXT NOT NULL DEFAULT '',
		start_date DATETIME,
		end_date DATETIME,
		status TEXT NOT NULL DEFAULT 'draft',
		progress_percentage REAL NOT NULL DEFAULT 0.0,
		created_at DATETIME NOT NULL,
		updated_at DATETIME NOT NULL,
		FOREIGN KEY (workspace_id) REFERENCES workspaces(id) ON DELETE CASCADE,
		FOREIGN KEY (owner_user_id) REFERENCES users(id) ON DELETE CASCADE,
		FOREIGN KEY (parent_goal_id) REFERENCES goals(id) ON DELETE SET NULL
	);`

	_, err = db.Exec(goalsQuery)
	if err != nil {
		return err
	}

	keyResultsQuery := `
	CREATE TABLE IF NOT EXISTS key_results (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		goal_id INTEGER NOT NULL,
		title TEXT NOT NULL,
		description TEXT NOT NULL DEFAULT '',
		metric_type TEXT NOT NULL DEFAULT 'numerical',
		unit TEXT NOT NULL DEFAULT '',
		start_value REAL NOT NULL DEFAULT 0.0,
		target_value REAL NOT NULL DEFAULT 100.0,
		current_value REAL NOT NULL DEFAULT 0.0,
		weight REAL NOT NULL DEFAULT 1.0,
		progress_percentage REAL NOT NULL DEFAULT 0.0,
		created_at DATETIME NOT NULL,
		updated_at DATETIME NOT NULL,
		FOREIGN KEY (goal_id) REFERENCES goals(id) ON DELETE CASCADE
	);`

	_, err = db.Exec(keyResultsQuery)
	if err != nil {
		return err
	}

	keyResultTasksQuery := `
	CREATE TABLE IF NOT EXISTS key_result_tasks (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		key_result_id INTEGER NOT NULL,
		task_id INTEGER NOT NULL,
		created_at DATETIME NOT NULL,
		UNIQUE(key_result_id, task_id),
		FOREIGN KEY (key_result_id) REFERENCES key_results(id) ON DELETE CASCADE,
		FOREIGN KEY (task_id) REFERENCES tasks(id) ON DELETE CASCADE
	);`

	_, err = db.Exec(keyResultTasksQuery)
	if err != nil {
		return err
	}

	goalCheckInsQuery := `
	CREATE TABLE IF NOT EXISTS goal_check_ins (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		goal_id INTEGER NOT NULL,
		user_id TEXT NOT NULL,
		confidence_rating TEXT NOT NULL DEFAULT 'medium',
		status TEXT NOT NULL DEFAULT 'on_track',
		progress_percentage REAL NOT NULL DEFAULT 0.0,
		note TEXT NOT NULL DEFAULT '',
		created_at DATETIME NOT NULL,
		FOREIGN KEY (goal_id) REFERENCES goals(id) ON DELETE CASCADE,
		FOREIGN KEY (user_id) REFERENCES users(id) ON DELETE CASCADE
	);`

	_, err = db.Exec(goalCheckInsQuery)
	if err != nil {
		return err
	}

	portfoliosQuery := `
	CREATE TABLE IF NOT EXISTS portfolios (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		workspace_id INTEGER NOT NULL,
		name TEXT NOT NULL,
		description TEXT NOT NULL DEFAULT '',
		color TEXT NOT NULL DEFAULT '#4f46e5',
		owner_user_id TEXT NOT NULL,
		status TEXT NOT NULL DEFAULT 'on_track',
		start_date DATETIME,
		target_date DATETIME,
		budget_currency TEXT NOT NULL DEFAULT 'USD',
		budget_amount REAL NOT NULL DEFAULT 0.0,
		actual_cost REAL NOT NULL DEFAULT 0.0,
		created_at DATETIME NOT NULL,
		updated_at DATETIME NOT NULL,
		FOREIGN KEY (workspace_id) REFERENCES workspaces(id) ON DELETE CASCADE,
		FOREIGN KEY (owner_user_id) REFERENCES users(id) ON DELETE CASCADE
	);`

	_, err = db.Exec(portfoliosQuery)
	if err != nil {
		return err
	}

	portfolioProjectsQuery := `
	CREATE TABLE IF NOT EXISTS portfolio_projects (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		portfolio_id INTEGER NOT NULL,
		project_id INTEGER NOT NULL,
		priority TEXT NOT NULL DEFAULT 'medium',
		status_override TEXT NOT NULL DEFAULT '',
		allocated_budget REAL NOT NULL DEFAULT 0.0,
		spent_amount REAL NOT NULL DEFAULT 0.0,
		order_index INTEGER NOT NULL DEFAULT 0,
		created_at DATETIME NOT NULL,
		UNIQUE(portfolio_id, project_id),
		FOREIGN KEY (portfolio_id) REFERENCES portfolios(id) ON DELETE CASCADE,
		FOREIGN KEY (project_id) REFERENCES projects(id) ON DELETE CASCADE
	);`

	_, err = db.Exec(portfolioProjectsQuery)
	if err != nil {
		return err
	}

	portfolioMilestonesQuery := `
	CREATE TABLE IF NOT EXISTS portfolio_milestones (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		portfolio_id INTEGER NOT NULL,
		title TEXT NOT NULL,
		description TEXT NOT NULL DEFAULT '',
		target_date DATETIME NOT NULL,
		status TEXT NOT NULL DEFAULT 'pending',
		completed_at DATETIME,
		created_at DATETIME NOT NULL,
		FOREIGN KEY (portfolio_id) REFERENCES portfolios(id) ON DELETE CASCADE
	);`

	_, err = db.Exec(portfolioMilestonesQuery)
	if err != nil {
		return err
	}

	portfolioUpdatesQuery := `
	CREATE TABLE IF NOT EXISTS portfolio_updates (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		portfolio_id INTEGER NOT NULL,
		author_user_id TEXT NOT NULL,
		health_status TEXT NOT NULL DEFAULT 'on_track',
		summary TEXT NOT NULL,
		accomplishments TEXT NOT NULL DEFAULT '',
		blockers TEXT NOT NULL DEFAULT '',
		next_steps TEXT NOT NULL DEFAULT '',
		created_at DATETIME NOT NULL,
		FOREIGN KEY (portfolio_id) REFERENCES portfolios(id) ON DELETE CASCADE,
		FOREIGN KEY (author_user_id) REFERENCES users(id) ON DELETE CASCADE
	);`

	_, err = db.Exec(portfolioUpdatesQuery)
	if err != nil {
		return err
	}

	resourceProfilesQuery := `
	CREATE TABLE IF NOT EXISTS resource_profiles (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		workspace_id INTEGER NOT NULL,
		user_id TEXT NOT NULL,
		job_title TEXT NOT NULL DEFAULT '',
		weekly_capacity_hours REAL NOT NULL DEFAULT 40.0,
		daily_capacity_hours REAL NOT NULL DEFAULT 8.0,
		skills TEXT NOT NULL DEFAULT '[]',
		hourly_rate REAL NOT NULL DEFAULT 0.0,
		currency TEXT NOT NULL DEFAULT 'USD',
		is_active INTEGER NOT NULL DEFAULT 1,
		created_at DATETIME NOT NULL,
		updated_at DATETIME NOT NULL,
		UNIQUE(workspace_id, user_id),
		FOREIGN KEY (workspace_id) REFERENCES workspaces(id) ON DELETE CASCADE,
		FOREIGN KEY (user_id) REFERENCES users(id) ON DELETE CASCADE
	);`

	_, err = db.Exec(resourceProfilesQuery)
	if err != nil {
		return err
	}

	resourceTimeOffsQuery := `
	CREATE TABLE IF NOT EXISTS resource_time_offs (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		workspace_id INTEGER NOT NULL,
		user_id TEXT NOT NULL,
		start_date DATETIME NOT NULL,
		end_date DATETIME NOT NULL,
		hours_per_day REAL NOT NULL DEFAULT 8.0,
		time_off_type TEXT NOT NULL DEFAULT 'vacation',
		description TEXT NOT NULL DEFAULT '',
		created_at DATETIME NOT NULL,
		updated_at DATETIME NOT NULL,
		FOREIGN KEY (workspace_id) REFERENCES workspaces(id) ON DELETE CASCADE,
		FOREIGN KEY (user_id) REFERENCES users(id) ON DELETE CASCADE
	);`

	_, err = db.Exec(resourceTimeOffsQuery)
	if err != nil {
		return err
	}

	projectResourceAllocationsQuery := `
	CREATE TABLE IF NOT EXISTS project_resource_allocations (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		workspace_id INTEGER NOT NULL,
		project_id INTEGER NOT NULL,
		user_id TEXT NOT NULL,
		allocated_hours_per_week REAL NOT NULL DEFAULT 0.0,
		start_date DATETIME NOT NULL,
		end_date DATETIME NOT NULL,
		status TEXT NOT NULL DEFAULT 'planned',
		notes TEXT NOT NULL DEFAULT '',
		created_at DATETIME NOT NULL,
		updated_at DATETIME NOT NULL,
		FOREIGN KEY (workspace_id) REFERENCES workspaces(id) ON DELETE CASCADE,
		FOREIGN KEY (project_id) REFERENCES projects(id) ON DELETE CASCADE,
		FOREIGN KEY (user_id) REFERENCES users(id) ON DELETE CASCADE
	);`

	_, err = db.Exec(projectResourceAllocationsQuery)
	if err != nil {
		return err
	}

	documentsQuery := `
	CREATE TABLE IF NOT EXISTS documents (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		workspace_id INTEGER NOT NULL,
		project_id INTEGER,
		parent_document_id INTEGER,
		author_id TEXT NOT NULL,
		title TEXT NOT NULL,
		slug TEXT NOT NULL,
		content TEXT NOT NULL DEFAULT '',
		doc_type TEXT NOT NULL DEFAULT 'general',
		status TEXT NOT NULL DEFAULT 'draft',
		is_pinned INTEGER NOT NULL DEFAULT 0,
		view_count INTEGER NOT NULL DEFAULT 0,
		version INTEGER NOT NULL DEFAULT 1,
		created_at DATETIME NOT NULL,
		updated_at DATETIME NOT NULL,
		FOREIGN KEY (workspace_id) REFERENCES workspaces(id) ON DELETE CASCADE,
		FOREIGN KEY (project_id) REFERENCES projects(id) ON DELETE SET NULL,
		FOREIGN KEY (parent_document_id) REFERENCES documents(id) ON DELETE SET NULL,
		FOREIGN KEY (author_id) REFERENCES users(id) ON DELETE CASCADE
	);`

	_, err = db.Exec(documentsQuery)
	if err != nil {
		return err
	}

	documentRevisionsQuery := `
	CREATE TABLE IF NOT EXISTS document_revisions (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		document_id INTEGER NOT NULL,
		version INTEGER NOT NULL,
		title TEXT NOT NULL,
		content TEXT NOT NULL,
		author_id TEXT NOT NULL,
		change_summary TEXT NOT NULL DEFAULT '',
		created_at DATETIME NOT NULL,
		UNIQUE(document_id, version),
		FOREIGN KEY (document_id) REFERENCES documents(id) ON DELETE CASCADE,
		FOREIGN KEY (author_id) REFERENCES users(id) ON DELETE CASCADE
	);`

	_, err = db.Exec(documentRevisionsQuery)
	if err != nil {
		return err
	}

	documentTaskLinksQuery := `
	CREATE TABLE IF NOT EXISTS document_task_links (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		document_id INTEGER NOT NULL,
		task_id INTEGER NOT NULL,
		relationship TEXT NOT NULL DEFAULT 'related',
		created_by TEXT NOT NULL,
		created_at DATETIME NOT NULL,
		UNIQUE(document_id, task_id),
		FOREIGN KEY (document_id) REFERENCES documents(id) ON DELETE CASCADE,
		FOREIGN KEY (task_id) REFERENCES tasks(id) ON DELETE CASCADE,
		FOREIGN KEY (created_by) REFERENCES users(id) ON DELETE CASCADE
	);`

	_, err = db.Exec(documentTaskLinksQuery)
	if err != nil {
		return err
	}

	documentCommentsQuery := `
	CREATE TABLE IF NOT EXISTS document_comments (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		document_id INTEGER NOT NULL,
		author_id TEXT NOT NULL,
		content TEXT NOT NULL,
		is_resolved INTEGER NOT NULL DEFAULT 0,
		resolved_by TEXT,
		resolved_at DATETIME,
		created_at DATETIME NOT NULL,
		updated_at DATETIME NOT NULL,
		FOREIGN KEY (document_id) REFERENCES documents(id) ON DELETE CASCADE,
		FOREIGN KEY (author_id) REFERENCES users(id) ON DELETE CASCADE,
		FOREIGN KEY (resolved_by) REFERENCES users(id) ON DELETE SET NULL
	);`

	_, err = db.Exec(documentCommentsQuery)
	if err != nil {
		return err
	}

	incidentsQuery := `
	CREATE TABLE IF NOT EXISTS incidents (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		workspace_id INTEGER NOT NULL,
		project_id INTEGER,
		incident_number INTEGER NOT NULL,
		title TEXT NOT NULL,
		summary TEXT NOT NULL DEFAULT '',
		severity TEXT NOT NULL DEFAULT 'sev2',
		status TEXT NOT NULL DEFAULT 'reported',
		commander_id TEXT,
		scribe_id TEXT,
		reported_by_id TEXT NOT NULL,
		postmortem_status TEXT NOT NULL DEFAULT 'not_required',
		postmortem_doc_id INTEGER,
		root_cause TEXT NOT NULL DEFAULT '',
		impacted_services TEXT NOT NULL DEFAULT '[]',
		started_at DATETIME NOT NULL,
		acknowledged_at DATETIME,
		mitigated_at DATETIME,
		resolved_at DATETIME,
		closed_at DATETIME,
		created_at DATETIME NOT NULL,
		updated_at DATETIME NOT NULL,
		FOREIGN KEY (workspace_id) REFERENCES workspaces(id) ON DELETE CASCADE,
		FOREIGN KEY (project_id) REFERENCES projects(id) ON DELETE SET NULL,
		FOREIGN KEY (commander_id) REFERENCES users(id) ON DELETE SET NULL,
		FOREIGN KEY (scribe_id) REFERENCES users(id) ON DELETE SET NULL,
		FOREIGN KEY (reported_by_id) REFERENCES users(id) ON DELETE CASCADE,
		FOREIGN KEY (postmortem_doc_id) REFERENCES documents(id) ON DELETE SET NULL
	);`

	_, err = db.Exec(incidentsQuery)
	if err != nil {
		return err
	}

	incidentTimelinesQuery := `
	CREATE TABLE IF NOT EXISTS incident_timelines (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		incident_id INTEGER NOT NULL,
		author_id TEXT NOT NULL,
		event_type TEXT NOT NULL,
		message TEXT NOT NULL,
		metadata TEXT NOT NULL DEFAULT '',
		created_at DATETIME NOT NULL,
		FOREIGN KEY (incident_id) REFERENCES incidents(id) ON DELETE CASCADE,
		FOREIGN KEY (author_id) REFERENCES users(id) ON DELETE CASCADE
	);`

	_, err = db.Exec(incidentTimelinesQuery)
	if err != nil {
		return err
	}

	incidentTaskLinksQuery := `
	CREATE TABLE IF NOT EXISTS incident_task_links (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		incident_id INTEGER NOT NULL,
		task_id INTEGER NOT NULL,
		task_type TEXT NOT NULL DEFAULT 'mitigation',
		created_by TEXT NOT NULL,
		created_at DATETIME NOT NULL,
		UNIQUE(incident_id, task_id),
		FOREIGN KEY (incident_id) REFERENCES incidents(id) ON DELETE CASCADE,
		FOREIGN KEY (task_id) REFERENCES tasks(id) ON DELETE CASCADE,
		FOREIGN KEY (created_by) REFERENCES users(id) ON DELETE CASCADE
	);`

	_, err = db.Exec(incidentTaskLinksQuery)
	if err != nil {
		return err
	}

	risksQuery := `
	CREATE TABLE IF NOT EXISTS risks (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		workspace_id INTEGER NOT NULL,
		project_id INTEGER,
		risk_number INTEGER NOT NULL,
		risk_code TEXT NOT NULL,
		title TEXT NOT NULL,
		description TEXT NOT NULL DEFAULT '',
		category TEXT NOT NULL DEFAULT 'operational',
		probability INTEGER NOT NULL DEFAULT 1,
		impact INTEGER NOT NULL DEFAULT 1,
		score INTEGER NOT NULL DEFAULT 1,
		severity TEXT NOT NULL DEFAULT 'low',
		status TEXT NOT NULL DEFAULT 'identified',
		strategy TEXT NOT NULL DEFAULT 'mitigate',
		mitigation_plan TEXT NOT NULL DEFAULT '',
		contingency_plan TEXT NOT NULL DEFAULT '',
		owner_id TEXT,
		target_resolution_date DATETIME,
		closed_at DATETIME,
		created_at DATETIME NOT NULL,
		updated_at DATETIME NOT NULL,
		UNIQUE(workspace_id, risk_number),
		FOREIGN KEY (workspace_id) REFERENCES workspaces(id) ON DELETE CASCADE,
		FOREIGN KEY (project_id) REFERENCES projects(id) ON DELETE SET NULL,
		FOREIGN KEY (owner_id) REFERENCES users(id) ON DELETE SET NULL
	);`

	_, err = db.Exec(risksQuery)
	if err != nil {
		return err
	}

	riskTaskLinksQuery := `
	CREATE TABLE IF NOT EXISTS risk_task_links (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		risk_id INTEGER NOT NULL,
		task_id INTEGER NOT NULL,
		action_type TEXT NOT NULL DEFAULT 'mitigation',
		notes TEXT NOT NULL DEFAULT '',
		created_at DATETIME NOT NULL,
		UNIQUE(risk_id, task_id),
		FOREIGN KEY (risk_id) REFERENCES risks(id) ON DELETE CASCADE,
		FOREIGN KEY (task_id) REFERENCES tasks(id) ON DELETE CASCADE
	);`

	_, err = db.Exec(riskTaskLinksQuery)
	if err != nil {
		return err
	}

	riskReviewsQuery := `
	CREATE TABLE IF NOT EXISTS risk_reviews (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		risk_id INTEGER NOT NULL,
		reviewer_id TEXT NOT NULL,
		previous_probability INTEGER NOT NULL,
		previous_impact INTEGER NOT NULL,
		previous_score INTEGER NOT NULL,
		new_probability INTEGER NOT NULL,
		new_impact INTEGER NOT NULL,
		new_score INTEGER NOT NULL,
		previous_status TEXT NOT NULL,
		new_status TEXT NOT NULL,
		comments TEXT NOT NULL DEFAULT '',
		created_at DATETIME NOT NULL,
		FOREIGN KEY (risk_id) REFERENCES risks(id) ON DELETE CASCADE,
		FOREIGN KEY (reviewer_id) REFERENCES users(id) ON DELETE CASCADE
	);`

	_, err = db.Exec(riskReviewsQuery)
	if err != nil {
		return err
	}

	timesheetsQuery := `
	CREATE TABLE IF NOT EXISTS timesheets (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		workspace_id INTEGER NOT NULL,
		user_id TEXT NOT NULL,
		period_start_date TEXT NOT NULL,
		period_end_date TEXT NOT NULL,
		status TEXT NOT NULL DEFAULT 'draft',
		total_minutes INTEGER NOT NULL DEFAULT 0,
		billable_minutes INTEGER NOT NULL DEFAULT 0,
		submitted_at DATETIME,
		reviewed_at DATETIME,
		reviewer_id TEXT,
		rejection_reason TEXT NOT NULL DEFAULT '',
		notes TEXT NOT NULL DEFAULT '',
		created_at DATETIME NOT NULL,
		updated_at DATETIME NOT NULL,
		UNIQUE(workspace_id, user_id, period_start_date),
		FOREIGN KEY (workspace_id) REFERENCES workspaces(id) ON DELETE CASCADE,
		FOREIGN KEY (user_id) REFERENCES users(id) ON DELETE CASCADE,
		FOREIGN KEY (reviewer_id) REFERENCES users(id) ON DELETE SET NULL
	);`

	_, err = db.Exec(timesheetsQuery)
	if err != nil {
		return err
	}

	timesheetLinesQuery := `
	CREATE TABLE IF NOT EXISTS timesheet_lines (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		timesheet_id INTEGER NOT NULL,
		task_id INTEGER,
		project_id INTEGER,
		work_date TEXT NOT NULL,
		duration_minutes INTEGER NOT NULL DEFAULT 0,
		is_billable BOOLEAN NOT NULL DEFAULT 1,
		description TEXT NOT NULL DEFAULT '',
		created_at DATETIME NOT NULL,
		updated_at DATETIME NOT NULL,
		FOREIGN KEY (timesheet_id) REFERENCES timesheets(id) ON DELETE CASCADE,
		FOREIGN KEY (task_id) REFERENCES tasks(id) ON DELETE SET NULL,
		FOREIGN KEY (project_id) REFERENCES projects(id) ON DELETE SET NULL
	);`

	_, err = db.Exec(timesheetLinesQuery)
	if err != nil {
		return err
	}

	timesheetApprovalsQuery := `
	CREATE TABLE IF NOT EXISTS timesheet_approvals (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		timesheet_id INTEGER NOT NULL,
		actor_id TEXT NOT NULL,
		action TEXT NOT NULL,
		previous_status TEXT NOT NULL,
		new_status TEXT NOT NULL,
		comments TEXT NOT NULL DEFAULT '',
		created_at DATETIME NOT NULL,
		FOREIGN KEY (timesheet_id) REFERENCES timesheets(id) ON DELETE CASCADE,
		FOREIGN KEY (actor_id) REFERENCES users(id) ON DELETE CASCADE
	);`

	_, err = db.Exec(timesheetApprovalsQuery)
	if err != nil {
		return err
	}

	clientsQuery := `
	CREATE TABLE IF NOT EXISTS clients (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		workspace_id INTEGER NOT NULL,
		name TEXT NOT NULL,
		email TEXT NOT NULL DEFAULT '',
		company_name TEXT NOT NULL DEFAULT '',
		phone TEXT NOT NULL DEFAULT '',
		address TEXT NOT NULL DEFAULT '',
		tax_id TEXT NOT NULL DEFAULT '',
		currency TEXT NOT NULL DEFAULT 'USD',
		notes TEXT NOT NULL DEFAULT '',
		created_at DATETIME NOT NULL,
		updated_at DATETIME NOT NULL,
		FOREIGN KEY (workspace_id) REFERENCES workspaces(id) ON DELETE CASCADE
	);`

	_, err = db.Exec(clientsQuery)
	if err != nil {
		return err
	}

	invoicesQuery := `
	CREATE TABLE IF NOT EXISTS invoices (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		workspace_id INTEGER NOT NULL,
		client_id INTEGER NOT NULL,
		project_id INTEGER,
		timesheet_id INTEGER,
		invoice_number TEXT NOT NULL,
		status TEXT NOT NULL DEFAULT 'draft',
		issue_date TEXT NOT NULL,
		due_date TEXT NOT NULL,
		currency TEXT NOT NULL DEFAULT 'USD',
		subtotal REAL NOT NULL DEFAULT 0.0,
		tax_rate REAL NOT NULL DEFAULT 0.0,
		tax_amount REAL NOT NULL DEFAULT 0.0,
		discount_amount REAL NOT NULL DEFAULT 0.0,
		total_amount REAL NOT NULL DEFAULT 0.0,
		amount_paid REAL NOT NULL DEFAULT 0.0,
		balance_due REAL NOT NULL DEFAULT 0.0,
		paid_at DATETIME,
		notes TEXT NOT NULL DEFAULT '',
		payment_terms TEXT NOT NULL DEFAULT 'Net 30',
		created_at DATETIME NOT NULL,
		updated_at DATETIME NOT NULL,
		UNIQUE(workspace_id, invoice_number),
		FOREIGN KEY (workspace_id) REFERENCES workspaces(id) ON DELETE CASCADE,
		FOREIGN KEY (client_id) REFERENCES clients(id) ON DELETE CASCADE,
		FOREIGN KEY (project_id) REFERENCES projects(id) ON DELETE SET NULL,
		FOREIGN KEY (timesheet_id) REFERENCES timesheets(id) ON DELETE SET NULL
	);`

	_, err = db.Exec(invoicesQuery)
	if err != nil {
		return err
	}

	invoiceItemsQuery := `
	CREATE TABLE IF NOT EXISTS invoice_items (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		invoice_id INTEGER NOT NULL,
		timesheet_line_id INTEGER,
		description TEXT NOT NULL,
		item_type TEXT NOT NULL DEFAULT 'service',
		quantity REAL NOT NULL DEFAULT 1.0,
		unit_price REAL NOT NULL DEFAULT 0.0,
		amount REAL NOT NULL DEFAULT 0.0,
		created_at DATETIME NOT NULL,
		updated_at DATETIME NOT NULL,
		FOREIGN KEY (invoice_id) REFERENCES invoices(id) ON DELETE CASCADE,
		FOREIGN KEY (timesheet_line_id) REFERENCES timesheet_lines(id) ON DELETE SET NULL
	);`

	_, err = db.Exec(invoiceItemsQuery)
	if err != nil {
		return err
	}

	invoicePaymentsQuery := `
	CREATE TABLE IF NOT EXISTS invoice_payments (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		invoice_id INTEGER NOT NULL,
		amount REAL NOT NULL,
		payment_date TEXT NOT NULL,
		payment_method TEXT NOT NULL DEFAULT 'bank_transfer',
		transaction_reference TEXT NOT NULL DEFAULT '',
		notes TEXT NOT NULL DEFAULT '',
		recorded_by_user_id TEXT NOT NULL,
		created_at DATETIME NOT NULL,
		FOREIGN KEY (invoice_id) REFERENCES invoices(id) ON DELETE CASCADE,
		FOREIGN KEY (recorded_by_user_id) REFERENCES users(id) ON DELETE CASCADE
	);`

	_, err = db.Exec(invoicePaymentsQuery)
	if err != nil {
		return err
	}

	auditLogsQuery := `
	CREATE TABLE IF NOT EXISTS audit_logs (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		workspace_id INTEGER NOT NULL,
		actor_id TEXT NOT NULL,
		actor_name TEXT NOT NULL DEFAULT '',
		actor_email TEXT NOT NULL DEFAULT '',
		action TEXT NOT NULL,
		category TEXT NOT NULL DEFAULT 'system',
		severity TEXT NOT NULL DEFAULT 'info',
		entity_type TEXT NOT NULL DEFAULT '',
		entity_id TEXT NOT NULL DEFAULT '',
		entity_name TEXT NOT NULL DEFAULT '',
		description TEXT NOT NULL,
		before_state TEXT NOT NULL DEFAULT '',
		after_state TEXT NOT NULL DEFAULT '',
		metadata TEXT NOT NULL DEFAULT '',
		ip_address TEXT NOT NULL DEFAULT '',
		user_agent TEXT NOT NULL DEFAULT '',
		checksum TEXT NOT NULL,
		created_at DATETIME NOT NULL,
		FOREIGN KEY (workspace_id) REFERENCES workspaces(id) ON DELETE CASCADE,
		FOREIGN KEY (actor_id) REFERENCES users(id) ON DELETE CASCADE
	);`

	_, err = db.Exec(auditLogsQuery)
	if err != nil {
		return err
	}

	auditRetentionPoliciesQuery := `
	CREATE TABLE IF NOT EXISTS audit_retention_policies (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		workspace_id INTEGER NOT NULL UNIQUE,
		retention_days INTEGER NOT NULL DEFAULT 365,
		frameworks TEXT NOT NULL DEFAULT 'soc2,gdpr',
		auto_purge_enabled INTEGER NOT NULL DEFAULT 0,
		last_purge_at DATETIME,
		created_at DATETIME NOT NULL,
		updated_at DATETIME NOT NULL,
		FOREIGN KEY (workspace_id) REFERENCES workspaces(id) ON DELETE CASCADE
	);`

	_, err = db.Exec(auditRetentionPoliciesQuery)
	if err != nil {
		return err
	}

	auditAlertsQuery := `
	CREATE TABLE IF NOT EXISTS audit_alerts (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		workspace_id INTEGER NOT NULL,
		title TEXT NOT NULL,
		description TEXT NOT NULL,
		severity TEXT NOT NULL DEFAULT 'warning',
		status TEXT NOT NULL DEFAULT 'open',
		trigger_event_id INTEGER,
		resolution_notes TEXT NOT NULL DEFAULT '',
		resolved_by_user_id TEXT,
		resolved_at DATETIME,
		created_at DATETIME NOT NULL,
		updated_at DATETIME NOT NULL,
		FOREIGN KEY (workspace_id) REFERENCES workspaces(id) ON DELETE CASCADE,
		FOREIGN KEY (trigger_event_id) REFERENCES audit_logs(id) ON DELETE SET NULL,
		FOREIGN KEY (resolved_by_user_id) REFERENCES users(id) ON DELETE SET NULL
	);`

	_, err = db.Exec(auditAlertsQuery)
	if err != nil {
		return err
	}

	auditExportsQuery := `
	CREATE TABLE IF NOT EXISTS audit_exports (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		workspace_id INTEGER NOT NULL,
		format TEXT NOT NULL DEFAULT 'json',
		filter_summary TEXT NOT NULL DEFAULT '',
		record_count INTEGER NOT NULL DEFAULT 0,
		checksum TEXT NOT NULL,
		created_by_user_id TEXT NOT NULL,
		created_at DATETIME NOT NULL,
		FOREIGN KEY (workspace_id) REFERENCES workspaces(id) ON DELETE CASCADE,
		FOREIGN KEY (created_by_user_id) REFERENCES users(id) ON DELETE CASCADE
	);`

	_, err = db.Exec(auditExportsQuery)
	if err != nil {
		return err
	}

	changeRequestsQuery := `
	CREATE TABLE IF NOT EXISTS change_requests (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		workspace_id INTEGER NOT NULL,
		project_id INTEGER,
		change_number TEXT NOT NULL,
		title TEXT NOT NULL,
		description TEXT NOT NULL DEFAULT '',
		change_type TEXT NOT NULL DEFAULT 'normal',
		risk_level TEXT NOT NULL DEFAULT 'low',
		impact_level TEXT NOT NULL DEFAULT 'low',
		status TEXT NOT NULL DEFAULT 'draft',
		reason_for_change TEXT NOT NULL DEFAULT '',
		implementation_plan TEXT NOT NULL DEFAULT '',
		rollback_plan TEXT NOT NULL DEFAULT '',
		test_plan TEXT NOT NULL DEFAULT '',
		requested_by_user_id TEXT NOT NULL,
		assigned_to_user_id TEXT,
		planned_start_at DATETIME,
		planned_end_at DATETIME,
		actual_start_at DATETIME,
		actual_end_at DATETIME,
		created_at DATETIME NOT NULL,
		updated_at DATETIME NOT NULL,
		UNIQUE(workspace_id, change_number),
		FOREIGN KEY (workspace_id) REFERENCES workspaces(id) ON DELETE CASCADE,
		FOREIGN KEY (project_id) REFERENCES projects(id) ON DELETE SET NULL,
		FOREIGN KEY (requested_by_user_id) REFERENCES users(id) ON DELETE CASCADE,
		FOREIGN KEY (assigned_to_user_id) REFERENCES users(id) ON DELETE SET NULL
	);`

	_, err = db.Exec(changeRequestsQuery)
	if err != nil {
		return err
	}

	changeApprovalsQuery := `
	CREATE TABLE IF NOT EXISTS change_approvals (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		change_id INTEGER NOT NULL,
		reviewer_id TEXT NOT NULL,
		decision TEXT NOT NULL DEFAULT 'pending',
		comments TEXT NOT NULL DEFAULT '',
		decided_at DATETIME,
		created_at DATETIME NOT NULL,
		UNIQUE(change_id, reviewer_id),
		FOREIGN KEY (change_id) REFERENCES change_requests(id) ON DELETE CASCADE,
		FOREIGN KEY (reviewer_id) REFERENCES users(id) ON DELETE CASCADE
	);`

	_, err = db.Exec(changeApprovalsQuery)
	if err != nil {
		return err
	}

	changeTaskLinksQuery := `
	CREATE TABLE IF NOT EXISTS change_task_links (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		change_id INTEGER NOT NULL,
		task_id INTEGER NOT NULL,
		phase TEXT NOT NULL DEFAULT 'implementation',
		created_at DATETIME NOT NULL,
		UNIQUE(change_id, task_id),
		FOREIGN KEY (change_id) REFERENCES change_requests(id) ON DELETE CASCADE,
		FOREIGN KEY (task_id) REFERENCES tasks(id) ON DELETE CASCADE
	);`

	_, err = db.Exec(changeTaskLinksQuery)
	if err != nil {
		return err
	}

	changePIRsQuery := `
	CREATE TABLE IF NOT EXISTS change_pirs (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		change_id INTEGER NOT NULL UNIQUE,
		outcome TEXT NOT NULL DEFAULT 'successful',
		review_notes TEXT NOT NULL DEFAULT '',
		lessons_learned TEXT NOT NULL DEFAULT '',
		reviewed_by_user_id TEXT NOT NULL,
		reviewed_at DATETIME NOT NULL,
		created_at DATETIME NOT NULL,
		FOREIGN KEY (change_id) REFERENCES change_requests(id) ON DELETE CASCADE,
		FOREIGN KEY (reviewed_by_user_id) REFERENCES users(id) ON DELETE CASCADE
	);`

	_, err = db.Exec(changePIRsQuery)
	if err != nil {
		return err
	}

	configurationItemsQuery := `
	CREATE TABLE IF NOT EXISTS configuration_items (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		workspace_id INTEGER NOT NULL,
		project_id INTEGER,
		ci_code TEXT NOT NULL,
		name TEXT NOT NULL,
		ci_type TEXT NOT NULL DEFAULT 'service',
		status TEXT NOT NULL DEFAULT 'active',
		criticality TEXT NOT NULL DEFAULT 'tier_2_business_critical',
		environment TEXT NOT NULL DEFAULT 'production',
		owner_user_id TEXT NOT NULL,
		ip_address TEXT NOT NULL DEFAULT '',
		hostname TEXT NOT NULL DEFAULT '',
		version TEXT NOT NULL DEFAULT '',
		cost_per_month REAL NOT NULL DEFAULT 0.0,
		attributes TEXT NOT NULL DEFAULT '{}',
		created_at DATETIME NOT NULL,
		updated_at DATETIME NOT NULL,
		FOREIGN KEY (workspace_id) REFERENCES workspaces(id) ON DELETE CASCADE,
		FOREIGN KEY (project_id) REFERENCES projects(id) ON DELETE SET NULL,
		FOREIGN KEY (owner_user_id) REFERENCES users(id) ON DELETE CASCADE,
		UNIQUE(workspace_id, ci_code)
	);`

	_, err = db.Exec(configurationItemsQuery)
	if err != nil {
		return err
	}

	ciRelationshipsQuery := `
	CREATE TABLE IF NOT EXISTS ci_relationships (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		source_ci_id INTEGER NOT NULL,
		target_ci_id INTEGER NOT NULL,
		relation_type TEXT NOT NULL DEFAULT 'depends_on',
		description TEXT NOT NULL DEFAULT '',
		created_at DATETIME NOT NULL,
		FOREIGN KEY (source_ci_id) REFERENCES configuration_items(id) ON DELETE CASCADE,
		FOREIGN KEY (target_ci_id) REFERENCES configuration_items(id) ON DELETE CASCADE,
		UNIQUE(source_ci_id, target_ci_id, relation_type)
	);`

	_, err = db.Exec(ciRelationshipsQuery)
	if err != nil {
		return err
	}

	ciEntityLinksQuery := `
	CREATE TABLE IF NOT EXISTS ci_entity_links (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		ci_id INTEGER NOT NULL,
		entity_type TEXT NOT NULL,
		entity_id INTEGER NOT NULL,
		impact_level TEXT NOT NULL DEFAULT 'direct',
		notes TEXT NOT NULL DEFAULT '',
		created_at DATETIME NOT NULL,
		FOREIGN KEY (ci_id) REFERENCES configuration_items(id) ON DELETE CASCADE,
		UNIQUE(ci_id, entity_type, entity_id)
	);`

	_, err = db.Exec(ciEntityLinksQuery)
	if err != nil {
		return err
	}

	ciMaintenanceSchedulesQuery := `
	CREATE TABLE IF NOT EXISTS ci_maintenance_schedules (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		ci_id INTEGER NOT NULL,
		title TEXT NOT NULL,
		description TEXT NOT NULL DEFAULT '',
		window_start_at DATETIME NOT NULL,
		window_end_at DATETIME NOT NULL,
		expected_downtime_minutes INTEGER NOT NULL DEFAULT 0,
		status TEXT NOT NULL DEFAULT 'scheduled',
		created_by_user_id TEXT NOT NULL,
		created_at DATETIME NOT NULL,
		updated_at DATETIME NOT NULL,
		FOREIGN KEY (ci_id) REFERENCES configuration_items(id) ON DELETE CASCADE,
		FOREIGN KEY (created_by_user_id) REFERENCES users(id) ON DELETE CASCADE
	);`

	_, err = db.Exec(ciMaintenanceSchedulesQuery)
	if err != nil {
		return err
	}

	problemsQuery := `
	CREATE TABLE IF NOT EXISTS problems (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		workspace_id INTEGER NOT NULL,
		project_id INTEGER,
		problem_code TEXT NOT NULL,
		title TEXT NOT NULL,
		description TEXT NOT NULL DEFAULT '',
		status TEXT NOT NULL DEFAULT 'logged',
		category TEXT NOT NULL DEFAULT 'software',
		priority TEXT NOT NULL DEFAULT 'medium',
		urgency TEXT NOT NULL DEFAULT 'medium',
		impact TEXT NOT NULL DEFAULT 'medium',
		assigned_to TEXT,
		assigned_team TEXT NOT NULL DEFAULT '',
		root_cause_category TEXT NOT NULL DEFAULT '',
		root_cause_summary TEXT NOT NULL DEFAULT '',
		workaround TEXT NOT NULL DEFAULT '',
		permanent_solution TEXT NOT NULL DEFAULT '',
		is_known_error INTEGER NOT NULL DEFAULT 0,
		known_error_published_at DATETIME,
		rca_method TEXT NOT NULL DEFAULT '',
		created_by_id TEXT NOT NULL,
		started_at DATETIME,
		resolved_at DATETIME,
		closed_at DATETIME,
		created_at DATETIME NOT NULL,
		updated_at DATETIME NOT NULL,
		UNIQUE(workspace_id, problem_code),
		FOREIGN KEY (workspace_id) REFERENCES workspaces(id) ON DELETE CASCADE,
		FOREIGN KEY (project_id) REFERENCES projects(id) ON DELETE SET NULL,
		FOREIGN KEY (assigned_to) REFERENCES users(id) ON DELETE SET NULL,
		FOREIGN KEY (created_by_id) REFERENCES users(id) ON DELETE CASCADE
	);`

	_, err = db.Exec(problemsQuery)
	if err != nil {
		return err
	}

	problemIncidentLinksQuery := `
	CREATE TABLE IF NOT EXISTS problem_incident_links (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		problem_id INTEGER NOT NULL,
		incident_id INTEGER NOT NULL,
		notes TEXT NOT NULL DEFAULT '',
		linked_at DATETIME NOT NULL,
		UNIQUE(problem_id, incident_id),
		FOREIGN KEY (problem_id) REFERENCES problems(id) ON DELETE CASCADE,
		FOREIGN KEY (incident_id) REFERENCES incidents(id) ON DELETE CASCADE
	);`

	_, err = db.Exec(problemIncidentLinksQuery)
	if err != nil {
		return err
	}

	problemCILinksQuery := `
	CREATE TABLE IF NOT EXISTS problem_ci_links (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		problem_id INTEGER NOT NULL,
		ci_id INTEGER NOT NULL,
		relationship TEXT NOT NULL DEFAULT 'root_cause_asset',
		notes TEXT NOT NULL DEFAULT '',
		linked_at DATETIME NOT NULL,
		UNIQUE(problem_id, ci_id, relationship),
		FOREIGN KEY (problem_id) REFERENCES problems(id) ON DELETE CASCADE,
		FOREIGN KEY (ci_id) REFERENCES configuration_items(id) ON DELETE CASCADE
	);`

	_, err = db.Exec(problemCILinksQuery)
	if err != nil {
		return err
	}

	problemChangeLinksQuery := `
	CREATE TABLE IF NOT EXISTS problem_change_links (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		problem_id INTEGER NOT NULL,
		change_id INTEGER NOT NULL,
		relationship TEXT NOT NULL DEFAULT 'permanent_fix',
		notes TEXT NOT NULL DEFAULT '',
		linked_at DATETIME NOT NULL,
		UNIQUE(problem_id, change_id, relationship),
		FOREIGN KEY (problem_id) REFERENCES problems(id) ON DELETE CASCADE,
		FOREIGN KEY (change_id) REFERENCES change_requests(id) ON DELETE CASCADE
	);`

	_, err = db.Exec(problemChangeLinksQuery)
	if err != nil {
		return err
	}

	problemTaskLinksQuery := `
	CREATE TABLE IF NOT EXISTS problem_task_links (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		problem_id INTEGER NOT NULL,
		task_id INTEGER NOT NULL,
		relationship TEXT NOT NULL DEFAULT 'investigation',
		notes TEXT NOT NULL DEFAULT '',
		linked_at DATETIME NOT NULL,
		UNIQUE(problem_id, task_id, relationship),
		FOREIGN KEY (problem_id) REFERENCES problems(id) ON DELETE CASCADE,
		FOREIGN KEY (task_id) REFERENCES tasks(id) ON DELETE CASCADE
	);`

	_, err = db.Exec(problemTaskLinksQuery)
	if err != nil {
		return err
	}

	problemRCAStepsQuery := `
	CREATE TABLE IF NOT EXISTS problem_rca_steps (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		problem_id INTEGER NOT NULL,
		step_number INTEGER NOT NULL,
		question TEXT NOT NULL,
		answer TEXT NOT NULL,
		evidence TEXT NOT NULL DEFAULT '',
		created_by_id TEXT NOT NULL,
		created_at DATETIME NOT NULL,
		updated_at DATETIME NOT NULL,
		UNIQUE(problem_id, step_number),
		FOREIGN KEY (problem_id) REFERENCES problems(id) ON DELETE CASCADE,
		FOREIGN KEY (created_by_id) REFERENCES users(id) ON DELETE CASCADE
	);`

	_, err = db.Exec(problemRCAStepsQuery)
	if err != nil {
		return err
	}

	oncallSchedulesQuery := `
	CREATE TABLE IF NOT EXISTS oncall_schedules (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		workspace_id INTEGER NOT NULL,
		project_id INTEGER,
		name TEXT NOT NULL,
		description TEXT NOT NULL DEFAULT '',
		timezone TEXT NOT NULL DEFAULT 'UTC',
		rotation_type TEXT NOT NULL DEFAULT 'weekly',
		rotation_interval_days INTEGER NOT NULL DEFAULT 7,
		shift_start_time TEXT NOT NULL DEFAULT '09:00',
		shift_duration_hours INTEGER NOT NULL DEFAULT 24,
		handover_day_of_week INTEGER NOT NULL DEFAULT 1,
		start_date DATETIME NOT NULL,
		end_date DATETIME,
		is_active INTEGER NOT NULL DEFAULT 1,
		created_by_id TEXT NOT NULL,
		created_at DATETIME NOT NULL,
		updated_at DATETIME NOT NULL,
		FOREIGN KEY (workspace_id) REFERENCES workspaces(id) ON DELETE CASCADE,
		FOREIGN KEY (project_id) REFERENCES projects(id) ON DELETE SET NULL,
		FOREIGN KEY (created_by_id) REFERENCES users(id) ON DELETE CASCADE
	);`

	_, err = db.Exec(oncallSchedulesQuery)
	if err != nil {
		return err
	}

	oncallParticipantsQuery := `
	CREATE TABLE IF NOT EXISTS oncall_participants (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		schedule_id INTEGER NOT NULL,
		user_id TEXT NOT NULL,
		position_order INTEGER NOT NULL DEFAULT 1,
		created_at DATETIME NOT NULL,
		UNIQUE(schedule_id, user_id),
		FOREIGN KEY (schedule_id) REFERENCES oncall_schedules(id) ON DELETE CASCADE,
		FOREIGN KEY (user_id) REFERENCES users(id) ON DELETE CASCADE
	);`

	_, err = db.Exec(oncallParticipantsQuery)
	if err != nil {
		return err
	}

	oncallShiftsQuery := `
	CREATE TABLE IF NOT EXISTS oncall_shifts (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		schedule_id INTEGER NOT NULL,
		user_id TEXT NOT NULL,
		start_time DATETIME NOT NULL,
		end_time DATETIME NOT NULL,
		created_at DATETIME NOT NULL,
		UNIQUE(schedule_id, user_id, start_time),
		FOREIGN KEY (schedule_id) REFERENCES oncall_schedules(id) ON DELETE CASCADE,
		FOREIGN KEY (user_id) REFERENCES users(id) ON DELETE CASCADE
	);`

	_, err = db.Exec(oncallShiftsQuery)
	if err != nil {
		return err
	}

	escalationPoliciesQuery := `
	CREATE TABLE IF NOT EXISTS escalation_policies (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		workspace_id INTEGER NOT NULL,
		project_id INTEGER,
		name TEXT NOT NULL,
		description TEXT NOT NULL DEFAULT '',
		repeat_count INTEGER NOT NULL DEFAULT 0,
		is_default INTEGER NOT NULL DEFAULT 0,
		created_at DATETIME NOT NULL,
		updated_at DATETIME NOT NULL,
		FOREIGN KEY (workspace_id) REFERENCES workspaces(id) ON DELETE CASCADE,
		FOREIGN KEY (project_id) REFERENCES projects(id) ON DELETE SET NULL
	);`

	_, err = db.Exec(escalationPoliciesQuery)
	if err != nil {
		return err
	}

	escalationStepsQuery := `
	CREATE TABLE IF NOT EXISTS escalation_steps (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		policy_id INTEGER NOT NULL,
		step_order INTEGER NOT NULL,
		target_type TEXT NOT NULL,
		target_id TEXT NOT NULL,
		delay_minutes INTEGER NOT NULL DEFAULT 5,
		created_at DATETIME NOT NULL,
		UNIQUE(policy_id, step_order),
		FOREIGN KEY (policy_id) REFERENCES escalation_policies(id) ON DELETE CASCADE
	);`

	_, err = db.Exec(escalationStepsQuery)
	if err != nil {
		return err
	}

	oncallOverridesQuery := `
	CREATE TABLE IF NOT EXISTS oncall_overrides (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		schedule_id INTEGER NOT NULL,
		original_user_id TEXT,
		override_user_id TEXT NOT NULL,
		start_time DATETIME NOT NULL,
		end_time DATETIME NOT NULL,
		reason TEXT NOT NULL DEFAULT '',
		created_by_id TEXT NOT NULL,
		created_at DATETIME NOT NULL,
		FOREIGN KEY (schedule_id) REFERENCES oncall_schedules(id) ON DELETE CASCADE,
		FOREIGN KEY (original_user_id) REFERENCES users(id) ON DELETE SET NULL,
		FOREIGN KEY (override_user_id) REFERENCES users(id) ON DELETE CASCADE,
		FOREIGN KEY (created_by_id) REFERENCES users(id) ON DELETE CASCADE
	);`

	_, err = db.Exec(oncallOverridesQuery)
	if err != nil {
		return err
	}

	oncallPagesQuery := `
	CREATE TABLE IF NOT EXISTS oncall_pages (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		workspace_id INTEGER NOT NULL,
		policy_id INTEGER NOT NULL,
		incident_id INTEGER,
		title TEXT NOT NULL,
		summary TEXT NOT NULL DEFAULT '',
		status TEXT NOT NULL DEFAULT 'triggered',
		current_step_order INTEGER NOT NULL DEFAULT 1,
		paged_user_id TEXT,
		acknowledged_by TEXT,
		acknowledged_at DATETIME,
		resolved_at DATETIME,
		trigger_source TEXT NOT NULL DEFAULT 'manual',
		created_by_id TEXT NOT NULL,
		created_at DATETIME NOT NULL,
		updated_at DATETIME NOT NULL,
		FOREIGN KEY (workspace_id) REFERENCES workspaces(id) ON DELETE CASCADE,
		FOREIGN KEY (policy_id) REFERENCES escalation_policies(id) ON DELETE CASCADE,
		FOREIGN KEY (incident_id) REFERENCES incidents(id) ON DELETE SET NULL,
		FOREIGN KEY (paged_user_id) REFERENCES users(id) ON DELETE SET NULL,
		FOREIGN KEY (acknowledged_by) REFERENCES users(id) ON DELETE SET NULL,
		FOREIGN KEY (created_by_id) REFERENCES users(id) ON DELETE CASCADE
	);`

	_, err = db.Exec(oncallPagesQuery)
	if err != nil {
		return err
	}

	statusPagesQuery := `
	CREATE TABLE IF NOT EXISTS status_pages (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		workspace_id INTEGER NOT NULL,
		project_id INTEGER,
		name TEXT NOT NULL,
		slug TEXT NOT NULL UNIQUE,
		description TEXT NOT NULL DEFAULT '',
		headline TEXT NOT NULL DEFAULT '',
		visibility TEXT NOT NULL DEFAULT 'public',
		custom_domain TEXT NOT NULL DEFAULT '',
		theme TEXT NOT NULL DEFAULT 'system',
		current_status TEXT NOT NULL DEFAULT 'operational',
		is_active INTEGER NOT NULL DEFAULT 1,
		created_by_id TEXT NOT NULL,
		created_at DATETIME NOT NULL,
		updated_at DATETIME NOT NULL,
		FOREIGN KEY (workspace_id) REFERENCES workspaces(id) ON DELETE CASCADE,
		FOREIGN KEY (project_id) REFERENCES projects(id) ON DELETE SET NULL,
		FOREIGN KEY (created_by_id) REFERENCES users(id) ON DELETE CASCADE
	);`

	_, err = db.Exec(statusPagesQuery)
	if err != nil {
		return err
	}

	statusComponentGroupsQuery := `
	CREATE TABLE IF NOT EXISTS status_component_groups (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		page_id INTEGER NOT NULL,
		name TEXT NOT NULL,
		description TEXT NOT NULL DEFAULT '',
		display_order INTEGER NOT NULL DEFAULT 0,
		collapsed INTEGER NOT NULL DEFAULT 0,
		created_at DATETIME NOT NULL,
		updated_at DATETIME NOT NULL,
		FOREIGN KEY (page_id) REFERENCES status_pages(id) ON DELETE CASCADE
	);`

	_, err = db.Exec(statusComponentGroupsQuery)
	if err != nil {
		return err
	}

	statusComponentsQuery := `
	CREATE TABLE IF NOT EXISTS status_components (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		page_id INTEGER NOT NULL,
		group_id INTEGER,
		ci_id INTEGER,
		name TEXT NOT NULL,
		description TEXT NOT NULL DEFAULT '',
		status TEXT NOT NULL DEFAULT 'operational',
		display_order INTEGER NOT NULL DEFAULT 0,
		is_monitored INTEGER NOT NULL DEFAULT 1,
		created_at DATETIME NOT NULL,
		updated_at DATETIME NOT NULL,
		FOREIGN KEY (page_id) REFERENCES status_pages(id) ON DELETE CASCADE,
		FOREIGN KEY (group_id) REFERENCES status_component_groups(id) ON DELETE SET NULL,
		FOREIGN KEY (ci_id) REFERENCES configuration_items(id) ON DELETE SET NULL
	);`

	_, err = db.Exec(statusComponentsQuery)
	if err != nil {
		return err
	}

	statusIncidentsQuery := `
	CREATE TABLE IF NOT EXISTS status_incidents (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		page_id INTEGER NOT NULL,
		incident_id INTEGER,
		title TEXT NOT NULL,
		status TEXT NOT NULL DEFAULT 'investigating',
		impact TEXT NOT NULL DEFAULT 'minor',
		started_at DATETIME NOT NULL,
		resolved_at DATETIME,
		affected_components_json TEXT NOT NULL DEFAULT '[]',
		created_by_id TEXT NOT NULL,
		created_at DATETIME NOT NULL,
		updated_at DATETIME NOT NULL,
		FOREIGN KEY (page_id) REFERENCES status_pages(id) ON DELETE CASCADE,
		FOREIGN KEY (incident_id) REFERENCES incidents(id) ON DELETE SET NULL,
		FOREIGN KEY (created_by_id) REFERENCES users(id) ON DELETE CASCADE
	);`

	_, err = db.Exec(statusIncidentsQuery)
	if err != nil {
		return err
	}

	statusIncidentUpdatesQuery := `
	CREATE TABLE IF NOT EXISTS status_incident_updates (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		status_incident_id INTEGER NOT NULL,
		status TEXT NOT NULL,
		message TEXT NOT NULL,
		posted_by_id TEXT NOT NULL,
		created_at DATETIME NOT NULL,
		FOREIGN KEY (status_incident_id) REFERENCES status_incidents(id) ON DELETE CASCADE,
		FOREIGN KEY (posted_by_id) REFERENCES users(id) ON DELETE CASCADE
	);`

	_, err = db.Exec(statusIncidentUpdatesQuery)
	if err != nil {
		return err
	}

	statusMaintenanceWindowsQuery := `
	CREATE TABLE IF NOT EXISTS status_maintenance_windows (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		page_id INTEGER NOT NULL,
		title TEXT NOT NULL,
		description TEXT NOT NULL DEFAULT '',
		status TEXT NOT NULL DEFAULT 'scheduled',
		scheduled_start_at DATETIME NOT NULL,
		scheduled_end_at DATETIME NOT NULL,
		actual_start_at DATETIME,
		actual_end_at DATETIME,
		affected_components_json TEXT NOT NULL DEFAULT '[]',
		created_by_id TEXT NOT NULL,
		created_at DATETIME NOT NULL,
		updated_at DATETIME NOT NULL,
		FOREIGN KEY (page_id) REFERENCES status_pages(id) ON DELETE CASCADE,
		FOREIGN KEY (created_by_id) REFERENCES users(id) ON DELETE CASCADE
	);`

	_, err = db.Exec(statusMaintenanceWindowsQuery)
	if err != nil {
		return err
	}

	statusSubscribersQuery := `
	CREATE TABLE IF NOT EXISTS status_subscribers (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		page_id INTEGER NOT NULL,
		subscriber_type TEXT NOT NULL DEFAULT 'email',
		target_endpoint TEXT NOT NULL,
		verification_token TEXT NOT NULL DEFAULT '',
		is_verified INTEGER NOT NULL DEFAULT 1,
		subscribed_components_json TEXT NOT NULL DEFAULT '[]',
		created_at DATETIME NOT NULL,
		updated_at DATETIME NOT NULL,
		UNIQUE(page_id, target_endpoint),
		FOREIGN KEY (page_id) REFERENCES status_pages(id) ON DELETE CASCADE
	);`

	_, err = db.Exec(statusSubscribersQuery)
	if err != nil {
		return err
	}

	serviceCatalogCategoriesQuery := `
	CREATE TABLE IF NOT EXISTS service_catalog_categories (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		workspace_id INTEGER NOT NULL,
		name TEXT NOT NULL,
		slug TEXT NOT NULL,
		description TEXT NOT NULL DEFAULT '',
		icon TEXT NOT NULL DEFAULT '',
		display_order INTEGER NOT NULL DEFAULT 0,
		is_active INTEGER NOT NULL DEFAULT 1,
		created_at DATETIME NOT NULL,
		updated_at DATETIME NOT NULL,
		UNIQUE(workspace_id, slug),
		FOREIGN KEY (workspace_id) REFERENCES workspaces(id) ON DELETE CASCADE
	);`

	_, err = db.Exec(serviceCatalogCategoriesQuery)
	if err != nil {
		return err
	}

	serviceCatalogItemsQuery := `
	CREATE TABLE IF NOT EXISTS service_catalog_items (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		workspace_id INTEGER NOT NULL,
		category_id INTEGER NOT NULL,
		name TEXT NOT NULL,
		slug TEXT NOT NULL,
		description TEXT NOT NULL DEFAULT '',
		short_description TEXT NOT NULL DEFAULT '',
		icon TEXT NOT NULL DEFAULT '',
		estimated_fulfillment_hours REAL NOT NULL DEFAULT 0.0,
		cost_estimate_cents INTEGER NOT NULL DEFAULT 0,
		currency TEXT NOT NULL DEFAULT 'USD',
		requires_approval INTEGER NOT NULL DEFAULT 0,
		approval_role TEXT NOT NULL DEFAULT '',
		auto_create_task INTEGER NOT NULL DEFAULT 0,
		target_project_id INTEGER,
		ci_id INTEGER,
		is_active INTEGER NOT NULL DEFAULT 1,
		form_schema_json TEXT NOT NULL DEFAULT '{"fields":[]}',
		created_by_id TEXT NOT NULL,
		created_at DATETIME NOT NULL,
		updated_at DATETIME NOT NULL,
		UNIQUE(workspace_id, slug),
		FOREIGN KEY (workspace_id) REFERENCES workspaces(id) ON DELETE CASCADE,
		FOREIGN KEY (category_id) REFERENCES service_catalog_categories(id) ON DELETE CASCADE,
		FOREIGN KEY (target_project_id) REFERENCES projects(id) ON DELETE SET NULL,
		FOREIGN KEY (ci_id) REFERENCES configuration_items(id) ON DELETE SET NULL
	);`

	_, err = db.Exec(serviceCatalogItemsQuery)
	if err != nil {
		return err
	}

	serviceRequestsQuery := `
	CREATE TABLE IF NOT EXISTS service_requests (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		workspace_id INTEGER NOT NULL,
		catalog_item_id INTEGER NOT NULL,
		request_number TEXT NOT NULL,
		title TEXT NOT NULL,
		description TEXT NOT NULL DEFAULT '',
		status TEXT NOT NULL DEFAULT 'submitted',
		priority TEXT NOT NULL DEFAULT 'medium',
		requester_id TEXT NOT NULL,
		assigned_to_id TEXT,
		form_data_json TEXT NOT NULL DEFAULT '{}',
		due_at DATETIME,
		submitted_at DATETIME NOT NULL,
		approved_at DATETIME,
		fulfilled_at DATETIME,
		cancelled_at DATETIME,
		cancellation_reason TEXT NOT NULL DEFAULT '',
		rejection_reason TEXT NOT NULL DEFAULT '',
		task_id INTEGER,
		created_at DATETIME NOT NULL,
		updated_at DATETIME NOT NULL,
		UNIQUE(workspace_id, request_number),
		FOREIGN KEY (workspace_id) REFERENCES workspaces(id) ON DELETE CASCADE,
		FOREIGN KEY (catalog_item_id) REFERENCES service_catalog_items(id) ON DELETE CASCADE,
		FOREIGN KEY (requester_id) REFERENCES users(id) ON DELETE CASCADE,
		FOREIGN KEY (assigned_to_id) REFERENCES users(id) ON DELETE SET NULL,
		FOREIGN KEY (task_id) REFERENCES tasks(id) ON DELETE SET NULL
	);`

	_, err = db.Exec(serviceRequestsQuery)
	if err != nil {
		return err
	}

	serviceRequestApprovalsQuery := `
	CREATE TABLE IF NOT EXISTS service_request_approvals (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		request_id INTEGER NOT NULL,
		step_order INTEGER NOT NULL DEFAULT 1,
		approver_id TEXT NOT NULL,
		status TEXT NOT NULL DEFAULT 'pending',
		comments TEXT NOT NULL DEFAULT '',
		decided_at DATETIME,
		created_at DATETIME NOT NULL,
		updated_at DATETIME NOT NULL,
		FOREIGN KEY (request_id) REFERENCES service_requests(id) ON DELETE CASCADE,
		FOREIGN KEY (approver_id) REFERENCES users(id) ON DELETE CASCADE
	);`

	_, err = db.Exec(serviceRequestApprovalsQuery)
	if err != nil {
		return err
	}

	serviceRequestCommentsQuery := `
	CREATE TABLE IF NOT EXISTS service_request_comments (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		request_id INTEGER NOT NULL,
		user_id TEXT NOT NULL,
		is_internal INTEGER NOT NULL DEFAULT 0,
		comment TEXT NOT NULL,
		created_at DATETIME NOT NULL,
		updated_at DATETIME NOT NULL,
		FOREIGN KEY (request_id) REFERENCES service_requests(id) ON DELETE CASCADE,
		FOREIGN KEY (user_id) REFERENCES users(id) ON DELETE CASCADE
	);`

	_, err = db.Exec(serviceRequestCommentsQuery)
	if err != nil {
		return err
	}

	itAssetsQuery := `
	CREATE TABLE IF NOT EXISTS it_assets (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		workspace_id INTEGER NOT NULL,
		asset_tag TEXT NOT NULL,
		name TEXT NOT NULL,
		category TEXT NOT NULL,
		status TEXT NOT NULL DEFAULT 'in_stock',
		make TEXT NOT NULL DEFAULT '',
		model TEXT NOT NULL DEFAULT '',
		serial_number TEXT NOT NULL DEFAULT '',
		purchase_date DATETIME,
		purchase_cost REAL NOT NULL DEFAULT 0.0,
		currency TEXT NOT NULL DEFAULT 'USD',
		warranty_expiry DATETIME,
		residual_value REAL NOT NULL DEFAULT 0.0,
		useful_life_months INTEGER NOT NULL DEFAULT 36,
		depreciation_method TEXT NOT NULL DEFAULT 'straight_line',
		location TEXT NOT NULL DEFAULT '',
		assigned_to_user_id TEXT,
		assigned_to_dept TEXT NOT NULL DEFAULT '',
		assigned_at DATETIME,
		ci_id INTEGER,
		notes TEXT NOT NULL DEFAULT '',
		created_at DATETIME NOT NULL,
		updated_at DATETIME NOT NULL,
		FOREIGN KEY (workspace_id) REFERENCES workspaces(id) ON DELETE CASCADE,
		FOREIGN KEY (assigned_to_user_id) REFERENCES users(id) ON DELETE SET NULL,
		FOREIGN KEY (ci_id) REFERENCES configuration_items(id) ON DELETE SET NULL
	);`

	_, err = db.Exec(itAssetsQuery)
	if err != nil {
		return err
	}

	itAssetMaintenanceQuery := `
	CREATE TABLE IF NOT EXISTS it_asset_maintenance_records (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		asset_id INTEGER NOT NULL,
		maintenance_type TEXT NOT NULL,
		status TEXT NOT NULL DEFAULT 'scheduled',
		cost REAL NOT NULL DEFAULT 0.0,
		performed_by TEXT NOT NULL DEFAULT '',
		description TEXT NOT NULL,
		scheduled_date DATETIME,
		completed_date DATETIME,
		created_at DATETIME NOT NULL,
		updated_at DATETIME NOT NULL,
		FOREIGN KEY (asset_id) REFERENCES it_assets(id) ON DELETE CASCADE
	);`

	_, err = db.Exec(itAssetMaintenanceQuery)
	if err != nil {
		return err
	}

	softwareLicensesQuery := `
	CREATE TABLE IF NOT EXISTS software_licenses (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		workspace_id INTEGER NOT NULL,
		software_name TEXT NOT NULL,
		version TEXT NOT NULL DEFAULT '',
		publisher TEXT NOT NULL DEFAULT '',
		license_key TEXT NOT NULL DEFAULT '',
		license_type TEXT NOT NULL DEFAULT 'seat_based',
		total_seats INTEGER NOT NULL DEFAULT 1,
		allocated_seats INTEGER NOT NULL DEFAULT 0,
		purchase_cost REAL NOT NULL DEFAULT 0.0,
		currency TEXT NOT NULL DEFAULT 'USD',
		expiration_date DATETIME,
		vendor TEXT NOT NULL DEFAULT '',
		notes TEXT NOT NULL DEFAULT '',
		created_at DATETIME NOT NULL,
		updated_at DATETIME NOT NULL,
		FOREIGN KEY (workspace_id) REFERENCES workspaces(id) ON DELETE CASCADE
	);`

	_, err = db.Exec(softwareLicensesQuery)
	if err != nil {
		return err
	}

	licenseAllocationsQuery := `
	CREATE TABLE IF NOT EXISTS license_allocations (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		license_id INTEGER NOT NULL,
		asset_id INTEGER,
		user_id TEXT,
		allocated_by TEXT NOT NULL,
		allocated_at DATETIME NOT NULL,
		notes TEXT NOT NULL DEFAULT '',
		FOREIGN KEY (license_id) REFERENCES software_licenses(id) ON DELETE CASCADE,
		FOREIGN KEY (asset_id) REFERENCES it_assets(id) ON DELETE CASCADE,
		FOREIGN KEY (user_id) REFERENCES users(id) ON DELETE CASCADE
	);`

	_, err = db.Exec(licenseAllocationsQuery)
	if err != nil {
		return err
	}

	itAssetAuditsQuery := `
	CREATE TABLE IF NOT EXISTS it_asset_audits (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		workspace_id INTEGER NOT NULL,
		asset_id INTEGER NOT NULL,
		scanned_by TEXT NOT NULL,
		scanned_at DATETIME NOT NULL,
		audit_status TEXT NOT NULL DEFAULT 'verified',
		location TEXT NOT NULL DEFAULT '',
		notes TEXT NOT NULL DEFAULT '',
		FOREIGN KEY (workspace_id) REFERENCES workspaces(id) ON DELETE CASCADE,
		FOREIGN KEY (asset_id) REFERENCES it_assets(id) ON DELETE CASCADE,
		FOREIGN KEY (scanned_by) REFERENCES users(id) ON DELETE CASCADE
	);`

	_, err = db.Exec(itAssetAuditsQuery)
	if err != nil {
		return err
	}

	vendorsQuery := `
	CREATE TABLE IF NOT EXISTS vendors (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		workspace_id INTEGER NOT NULL,
		name TEXT NOT NULL,
		slug TEXT NOT NULL,
		category TEXT NOT NULL DEFAULT 'software',
		tier TEXT NOT NULL DEFAULT 'tactical',
		status TEXT NOT NULL DEFAULT 'active',
		risk_level TEXT NOT NULL DEFAULT 'medium',
		website TEXT NOT NULL DEFAULT '',
		contact_person TEXT NOT NULL DEFAULT '',
		contact_email TEXT NOT NULL DEFAULT '',
		contact_phone TEXT NOT NULL DEFAULT '',
		support_portal_url TEXT NOT NULL DEFAULT '',
		security_certifications TEXT NOT NULL DEFAULT '',
		notes TEXT NOT NULL DEFAULT '',
		created_at DATETIME NOT NULL,
		updated_at DATETIME NOT NULL,
		FOREIGN KEY (workspace_id) REFERENCES workspaces(id) ON DELETE CASCADE
	);`

	_, err = db.Exec(vendorsQuery)
	if err != nil {
		return err
	}

	vendorContractsQuery := `
	CREATE TABLE IF NOT EXISTS vendor_contracts (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		workspace_id INTEGER NOT NULL,
		vendor_id INTEGER NOT NULL,
		contract_number TEXT NOT NULL,
		title TEXT NOT NULL,
		contract_type TEXT NOT NULL DEFAULT 'msa',
		status TEXT NOT NULL DEFAULT 'active',
		total_value REAL NOT NULL DEFAULT 0.0,
		annual_recurring_cost REAL NOT NULL DEFAULT 0.0,
		currency TEXT NOT NULL DEFAULT 'USD',
		start_date DATETIME NOT NULL,
		end_date DATETIME NOT NULL,
		auto_renew INTEGER NOT NULL DEFAULT 0,
		renewal_notice_days INTEGER NOT NULL DEFAULT 30,
		owner_user_id TEXT NOT NULL,
		payment_terms TEXT NOT NULL DEFAULT '',
		document_url TEXT NOT NULL DEFAULT '',
		notes TEXT NOT NULL DEFAULT '',
		created_at DATETIME NOT NULL,
		updated_at DATETIME NOT NULL,
		FOREIGN KEY (workspace_id) REFERENCES workspaces(id) ON DELETE CASCADE,
		FOREIGN KEY (vendor_id) REFERENCES vendors(id) ON DELETE CASCADE,
		FOREIGN KEY (owner_user_id) REFERENCES users(id) ON DELETE CASCADE
	);`

	_, err = db.Exec(vendorContractsQuery)
	if err != nil {
		return err
	}

	vendorEvaluationsQuery := `
	CREATE TABLE IF NOT EXISTS vendor_evaluations (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		vendor_id INTEGER NOT NULL,
		evaluator_id TEXT NOT NULL,
		evaluation_period TEXT NOT NULL,
		quality_score REAL NOT NULL DEFAULT 5.0,
		responsiveness_score REAL NOT NULL DEFAULT 5.0,
		sla_score REAL NOT NULL DEFAULT 5.0,
		pricing_score REAL NOT NULL DEFAULT 5.0,
		overall_score REAL NOT NULL DEFAULT 5.0,
		feedback TEXT NOT NULL DEFAULT '',
		created_at DATETIME NOT NULL,
		FOREIGN KEY (vendor_id) REFERENCES vendors(id) ON DELETE CASCADE,
		FOREIGN KEY (evaluator_id) REFERENCES users(id) ON DELETE CASCADE
	);`

	_, err = db.Exec(vendorEvaluationsQuery)
	if err != nil {
		return err
	}

	contractMilestonesQuery := `
	CREATE TABLE IF NOT EXISTS contract_milestones (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		contract_id INTEGER NOT NULL,
		title TEXT NOT NULL,
		description TEXT NOT NULL DEFAULT '',
		due_date DATETIME NOT NULL,
		completed_at DATETIME,
		amount REAL NOT NULL DEFAULT 0.0,
		status TEXT NOT NULL DEFAULT 'pending',
		created_at DATETIME NOT NULL,
		updated_at DATETIME NOT NULL,
		FOREIGN KEY (contract_id) REFERENCES vendor_contracts(id) ON DELETE CASCADE
	);`

	_, err = db.Exec(contractMilestonesQuery)
	if err != nil {
		return err
	}

	vendorCILinksQuery := `
	CREATE TABLE IF NOT EXISTS vendor_ci_links (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		vendor_id INTEGER NOT NULL,
		ci_id INTEGER NOT NULL,
		relationship TEXT NOT NULL DEFAULT 'provides',
		created_at DATETIME NOT NULL,
		FOREIGN KEY (vendor_id) REFERENCES vendors(id) ON DELETE CASCADE,
		FOREIGN KEY (ci_id) REFERENCES configuration_items(id) ON DELETE CASCADE,
		UNIQUE(vendor_id, ci_id)
	);`

	_, err = db.Exec(vendorCILinksQuery)
	if err != nil {
		return err
	}

	vulnerabilitiesQuery := `
	CREATE TABLE IF NOT EXISTS vulnerabilities (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		workspace_id INTEGER NOT NULL,
		cve_id TEXT NOT NULL,
		title TEXT NOT NULL,
		description TEXT NOT NULL DEFAULT '',
		severity TEXT NOT NULL DEFAULT 'medium',
		cvss_score REAL NOT NULL DEFAULT 0.0,
		cvss_vector TEXT NOT NULL DEFAULT '',
		affected_package TEXT NOT NULL DEFAULT '',
		affected_versions TEXT NOT NULL DEFAULT '',
		patched_versions TEXT NOT NULL DEFAULT '',
		status TEXT NOT NULL DEFAULT 'active',
		source TEXT NOT NULL DEFAULT '',
		reference_urls TEXT NOT NULL DEFAULT '',
		created_at DATETIME NOT NULL,
		updated_at DATETIME NOT NULL,
		FOREIGN KEY (workspace_id) REFERENCES workspaces(id) ON DELETE CASCADE,
		UNIQUE(workspace_id, cve_id)
	);`

	_, err = db.Exec(vulnerabilitiesQuery)
	if err != nil {
		return err
	}

	vulnerabilityFindingsQuery := `
	CREATE TABLE IF NOT EXISTS vulnerability_findings (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		workspace_id INTEGER NOT NULL,
		vulnerability_id INTEGER NOT NULL,
		ci_id INTEGER,
		asset_id INTEGER,
		status TEXT NOT NULL DEFAULT 'detected',
		detection_source TEXT NOT NULL DEFAULT 'sast',
		detection_location TEXT NOT NULL DEFAULT '',
		assigned_user_id TEXT NOT NULL DEFAULT '',
		remediation_deadline DATETIME NOT NULL,
		remediated_at DATETIME,
		remediation_notes TEXT NOT NULL DEFAULT '',
		created_at DATETIME NOT NULL,
		updated_at DATETIME NOT NULL,
		FOREIGN KEY (workspace_id) REFERENCES workspaces(id) ON DELETE CASCADE,
		FOREIGN KEY (vulnerability_id) REFERENCES vulnerabilities(id) ON DELETE CASCADE,
		FOREIGN KEY (ci_id) REFERENCES configuration_items(id) ON DELETE SET NULL,
		FOREIGN KEY (asset_id) REFERENCES it_assets(id) ON DELETE SET NULL
	);`

	_, err = db.Exec(vulnerabilityFindingsQuery)
	if err != nil {
		return err
	}

	patchesQuery := `
	CREATE TABLE IF NOT EXISTS patches (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		workspace_id INTEGER NOT NULL,
		patch_identifier TEXT NOT NULL,
		title TEXT NOT NULL,
		description TEXT NOT NULL DEFAULT '',
		vendor TEXT NOT NULL DEFAULT '',
		affected_software TEXT NOT NULL DEFAULT '',
		version TEXT NOT NULL DEFAULT '',
		status TEXT NOT NULL DEFAULT 'available',
		severity TEXT NOT NULL DEFAULT 'medium',
		reboot_required INTEGER NOT NULL DEFAULT 0,
		release_date DATETIME NOT NULL,
		download_url TEXT NOT NULL DEFAULT '',
		created_at DATETIME NOT NULL,
		updated_at DATETIME NOT NULL,
		FOREIGN KEY (workspace_id) REFERENCES workspaces(id) ON DELETE CASCADE
	);`

	_, err = db.Exec(patchesQuery)
	if err != nil {
		return err
	}

	patchCampaignsQuery := `
	CREATE TABLE IF NOT EXISTS patch_campaigns (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		workspace_id INTEGER NOT NULL,
		patch_id INTEGER NOT NULL,
		name TEXT NOT NULL,
		description TEXT NOT NULL DEFAULT '',
		target_environment TEXT NOT NULL DEFAULT 'production',
		status TEXT NOT NULL DEFAULT 'planned',
		scheduled_start DATETIME NOT NULL,
		scheduled_end DATETIME NOT NULL,
		owner_user_id TEXT NOT NULL DEFAULT '',
		total_targets INTEGER NOT NULL DEFAULT 0,
		successful_targets INTEGER NOT NULL DEFAULT 0,
		failed_targets INTEGER NOT NULL DEFAULT 0,
		created_at DATETIME NOT NULL,
		updated_at DATETIME NOT NULL,
		FOREIGN KEY (workspace_id) REFERENCES workspaces(id) ON DELETE CASCADE,
		FOREIGN KEY (patch_id) REFERENCES patches(id) ON DELETE CASCADE
	);

	CREATE TABLE IF NOT EXISTS patch_campaign_targets (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		campaign_id INTEGER NOT NULL,
		ci_id INTEGER,
		asset_id INTEGER,
		status TEXT NOT NULL DEFAULT 'pending',
		installed_at DATETIME,
		error_message TEXT NOT NULL DEFAULT '',
		created_at DATETIME NOT NULL,
		updated_at DATETIME NOT NULL,
		FOREIGN KEY (campaign_id) REFERENCES patch_campaigns(id) ON DELETE CASCADE,
		FOREIGN KEY (ci_id) REFERENCES configuration_items(id) ON DELETE CASCADE,
		FOREIGN KEY (asset_id) REFERENCES it_assets(id) ON DELETE CASCADE
	);`

	_, err = db.Exec(patchCampaignsQuery)
	if err != nil {
		return err
	}

	vulnerabilityExceptionsQuery := `
	CREATE TABLE IF NOT EXISTS vulnerability_exceptions (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		workspace_id INTEGER NOT NULL,
		finding_id INTEGER NOT NULL,
		justification_type TEXT NOT NULL,
		justification_details TEXT NOT NULL,
		compensating_controls TEXT NOT NULL DEFAULT '',
		status TEXT NOT NULL DEFAULT 'pending',
		requested_by_user_id TEXT NOT NULL,
		approved_by_user_id TEXT NOT NULL DEFAULT '',
		expires_at DATETIME NOT NULL,
		review_notes TEXT NOT NULL DEFAULT '',
		created_at DATETIME NOT NULL,
		updated_at DATETIME NOT NULL,
		FOREIGN KEY (workspace_id) REFERENCES workspaces(id) ON DELETE CASCADE,
		FOREIGN KEY (finding_id) REFERENCES vulnerability_findings(id) ON DELETE CASCADE
	);`

	_, err = db.Exec(vulnerabilityExceptionsQuery)
	if err != nil {
		return err
	}

	drPlansQuery := `
	CREATE TABLE IF NOT EXISTS dr_plans (
		id TEXT PRIMARY KEY,
		workspace_id TEXT NOT NULL,
		plan_code TEXT NOT NULL,
		name TEXT NOT NULL,
		scope TEXT NOT NULL DEFAULT '',
		recovery_tier TEXT NOT NULL,
		status TEXT NOT NULL DEFAULT 'draft',
		primary_coordinator_id TEXT NOT NULL DEFAULT '',
		backup_coordinator_id TEXT NOT NULL DEFAULT '',
		invocation_criteria TEXT NOT NULL DEFAULT '',
		document_url TEXT NOT NULL DEFAULT '',
		version INTEGER NOT NULL DEFAULT 1,
		created_at DATETIME NOT NULL,
		updated_at DATETIME NOT NULL,
		UNIQUE(workspace_id, plan_code)
	);`

	_, err = db.Exec(drPlansQuery)
	if err != nil {
		return err
	}

	recoveryObjectivesQuery := `
	CREATE TABLE IF NOT EXISTS recovery_objectives (
		id TEXT PRIMARY KEY,
		workspace_id TEXT NOT NULL,
		plan_id TEXT NOT NULL,
		ci_id TEXT NOT NULL DEFAULT '',
		service_name TEXT NOT NULL,
		rto_value_minutes INTEGER NOT NULL DEFAULT 0,
		rpo_value_minutes INTEGER NOT NULL DEFAULT 0,
		target_availability REAL NOT NULL DEFAULT 99.9,
		data_loss_tolerance TEXT NOT NULL DEFAULT 'minimal_loss',
		notes TEXT NOT NULL DEFAULT '',
		created_at DATETIME NOT NULL,
		updated_at DATETIME NOT NULL,
		FOREIGN KEY (plan_id) REFERENCES dr_plans(id) ON DELETE CASCADE
	);`

	_, err = db.Exec(recoveryObjectivesQuery)
	if err != nil {
		return err
	}

	biaQuery := `
	CREATE TABLE IF NOT EXISTS business_impact_analyses (
		id TEXT PRIMARY KEY,
		workspace_id TEXT NOT NULL,
		plan_id TEXT NOT NULL,
		ci_id TEXT NOT NULL DEFAULT '',
		service_name TEXT NOT NULL,
		mtd_minutes INTEGER NOT NULL,
		financial_loss_rate_per_hour REAL NOT NULL DEFAULT 0.0,
		operational_impact TEXT NOT NULL,
		regulatory_impact TEXT NOT NULL,
		critical_recovery_window TEXT NOT NULL,
		assessment_date DATETIME NOT NULL,
		assessed_by TEXT NOT NULL DEFAULT '',
		created_at DATETIME NOT NULL,
		updated_at DATETIME NOT NULL,
		FOREIGN KEY (plan_id) REFERENCES dr_plans(id) ON DELETE CASCADE
	);`

	_, err = db.Exec(biaQuery)
	if err != nil {
		return err
	}

	runbooksQuery := `
	CREATE TABLE IF NOT EXISTS dr_runbooks (
		id TEXT PRIMARY KEY,
		workspace_id TEXT NOT NULL,
		plan_id TEXT NOT NULL,
		runbook_code TEXT NOT NULL,
		title TEXT NOT NULL,
		description TEXT NOT NULL DEFAULT '',
		execution_mode TEXT NOT NULL DEFAULT 'hybrid',
		estimated_duration_minutes INTEGER NOT NULL DEFAULT 0,
		created_at DATETIME NOT NULL,
		updated_at DATETIME NOT NULL,
		FOREIGN KEY (plan_id) REFERENCES dr_plans(id) ON DELETE CASCADE,
		UNIQUE(workspace_id, runbook_code)
	);

	CREATE TABLE IF NOT EXISTS dr_runbook_steps (
		id TEXT PRIMARY KEY,
		runbook_id TEXT NOT NULL,
		step_order INTEGER NOT NULL,
		name TEXT NOT NULL,
		action_type TEXT NOT NULL,
		execution_role TEXT NOT NULL,
		command_or_script TEXT NOT NULL DEFAULT '',
		estimated_duration_minutes INTEGER NOT NULL DEFAULT 0,
		is_critical INTEGER NOT NULL DEFAULT 0,
		fallback_procedure TEXT NOT NULL DEFAULT '',
		created_at DATETIME NOT NULL,
		updated_at DATETIME NOT NULL,
		FOREIGN KEY (runbook_id) REFERENCES dr_runbooks(id) ON DELETE CASCADE,
		UNIQUE(runbook_id, step_order)
	);`

	_, err = db.Exec(runbooksQuery)
	if err != nil {
		return err
	}

	drillsQuery := `
	CREATE TABLE IF NOT EXISTS continuity_drills (
		id TEXT PRIMARY KEY,
		workspace_id TEXT NOT NULL,
		plan_id TEXT NOT NULL,
		drill_code TEXT NOT NULL,
		drill_type TEXT NOT NULL,
		scenario TEXT NOT NULL,
		scheduled_date DATETIME NOT NULL,
		status TEXT NOT NULL DEFAULT 'scheduled',
		actual_recovery_duration_minutes INTEGER NOT NULL DEFAULT 0,
		success INTEGER NOT NULL DEFAULT 0,
		conducted_by TEXT NOT NULL DEFAULT '',
		post_mortem_summary TEXT NOT NULL DEFAULT '',
		created_at DATETIME NOT NULL,
		updated_at DATETIME NOT NULL,
		FOREIGN KEY (plan_id) REFERENCES dr_plans(id) ON DELETE CASCADE,
		UNIQUE(workspace_id, drill_code)
	);`

	_, err = db.Exec(drillsQuery)
	if err != nil {
		return err
	}

	drillFindingsQuery := `
	CREATE TABLE IF NOT EXISTS continuity_drill_findings (
		id TEXT PRIMARY KEY,
		workspace_id TEXT NOT NULL,
		drill_id TEXT NOT NULL,
		severity TEXT NOT NULL,
		category TEXT NOT NULL,
		description TEXT NOT NULL,
		remediation_action TEXT NOT NULL DEFAULT '',
		assigned_to TEXT NOT NULL DEFAULT '',
		status TEXT NOT NULL DEFAULT 'open',
		resolved_at DATETIME,
		created_at DATETIME NOT NULL,
		updated_at DATETIME NOT NULL,
		FOREIGN KEY (drill_id) REFERENCES continuity_drills(id) ON DELETE CASCADE
	);`

	_, err = db.Exec(drillFindingsQuery)
	if err != nil {
		return err
	}

	costCentersQuery := `
	CREATE TABLE IF NOT EXISTS cost_centers (
		id TEXT PRIMARY KEY,
		workspace_id TEXT NOT NULL,
		code TEXT NOT NULL,
		name TEXT NOT NULL,
		department TEXT NOT NULL,
		manager_id TEXT NOT NULL DEFAULT '',
		status TEXT NOT NULL DEFAULT 'active',
		description TEXT NOT NULL DEFAULT '',
		created_at DATETIME NOT NULL,
		updated_at DATETIME NOT NULL,
		UNIQUE(workspace_id, code)
	);`

	_, err = db.Exec(costCentersQuery)
	if err != nil {
		return err
	}

	budgetsQuery := `
	CREATE TABLE IF NOT EXISTS it_budgets (
		id TEXT PRIMARY KEY,
		workspace_id TEXT NOT NULL,
		cost_center_id TEXT NOT NULL,
		name TEXT NOT NULL,
		fiscal_year INTEGER NOT NULL,
		period_type TEXT NOT NULL DEFAULT 'annual',
		allocated_amount REAL NOT NULL,
		spent_amount REAL NOT NULL DEFAULT 0.0,
		currency TEXT NOT NULL DEFAULT 'USD',
		alert_threshold_percent REAL NOT NULL DEFAULT 80.0,
		status TEXT NOT NULL DEFAULT 'draft',
		created_at DATETIME NOT NULL,
		updated_at DATETIME NOT NULL,
		FOREIGN KEY (cost_center_id) REFERENCES cost_centers(id) ON DELETE CASCADE
	);`

	_, err = db.Exec(budgetsQuery)
	if err != nil {
		return err
	}

	expensesQuery := `
	CREATE TABLE IF NOT EXISTS it_expenses (
		id TEXT PRIMARY KEY,
		workspace_id TEXT NOT NULL,
		budget_id TEXT NOT NULL,
		cost_center_id TEXT NOT NULL,
		vendor_id TEXT NOT NULL DEFAULT '',
		ci_id TEXT NOT NULL DEFAULT '',
		invoice_number TEXT NOT NULL DEFAULT '',
		description TEXT NOT NULL,
		cost_pool TEXT NOT NULL,
		expense_type TEXT NOT NULL DEFAULT 'opex',
		amount REAL NOT NULL,
		currency TEXT NOT NULL DEFAULT 'USD',
		expense_date DATETIME NOT NULL,
		payment_status TEXT NOT NULL DEFAULT 'pending',
		created_at DATETIME NOT NULL,
		updated_at DATETIME NOT NULL,
		FOREIGN KEY (budget_id) REFERENCES it_budgets(id) ON DELETE CASCADE,
		FOREIGN KEY (cost_center_id) REFERENCES cost_centers(id) ON DELETE CASCADE
	);`

	_, err = db.Exec(expensesQuery)
	if err != nil {
		return err
	}

	chargebackRulesQuery := `
	CREATE TABLE IF NOT EXISTS chargeback_rules (
		id TEXT PRIMARY KEY,
		workspace_id TEXT NOT NULL,
		cost_center_id TEXT NOT NULL,
		ci_id TEXT NOT NULL DEFAULT '',
		rule_name TEXT NOT NULL,
		target_business_unit TEXT NOT NULL,
		allocation_method TEXT NOT NULL DEFAULT 'fixed_percent',
		allocation_percentage REAL NOT NULL DEFAULT 0.0,
		rate_per_unit REAL NOT NULL DEFAULT 0.0,
		unit_of_measure TEXT NOT NULL DEFAULT '',
		is_active INTEGER NOT NULL DEFAULT 1,
		created_at DATETIME NOT NULL,
		updated_at DATETIME NOT NULL,
		FOREIGN KEY (cost_center_id) REFERENCES cost_centers(id) ON DELETE CASCADE
	);`

	_, err = db.Exec(chargebackRulesQuery)
	if err != nil {
		return err
	}

	chargebackStatementsQuery := `
	CREATE TABLE IF NOT EXISTS chargeback_statements (
		id TEXT PRIMARY KEY,
		workspace_id TEXT NOT NULL,
		target_business_unit TEXT NOT NULL,
		statement_period TEXT NOT NULL,
		total_charge REAL NOT NULL,
		currency TEXT NOT NULL DEFAULT 'USD',
		status TEXT NOT NULL DEFAULT 'draft',
		notes TEXT NOT NULL DEFAULT '',
		generated_at DATETIME NOT NULL,
		settled_at DATETIME,
		created_at DATETIME NOT NULL,
		updated_at DATETIME NOT NULL
	);`

	_, err = db.Exec(chargebackStatementsQuery)
	if err != nil {
		return err
	}

	capacityPoolsQuery := `
	CREATE TABLE IF NOT EXISTS capacity_pools (
		id TEXT PRIMARY KEY,
		workspace_id TEXT NOT NULL,
		name TEXT NOT NULL,
		resource_type TEXT NOT NULL,
		ci_id TEXT NOT NULL DEFAULT '',
		total_capacity REAL NOT NULL,
		allocated_capacity REAL NOT NULL DEFAULT 0.0,
		utilized_capacity REAL NOT NULL DEFAULT 0.0,
		unit_of_measure TEXT NOT NULL DEFAULT '',
		warning_threshold_percent REAL NOT NULL DEFAULT 75.0,
		critical_threshold_percent REAL NOT NULL DEFAULT 90.0,
		status TEXT NOT NULL DEFAULT 'optimal',
		description TEXT NOT NULL DEFAULT '',
		created_at DATETIME NOT NULL,
		updated_at DATETIME NOT NULL,
		UNIQUE(workspace_id, name)
	);`

	_, err = db.Exec(capacityPoolsQuery)
	if err != nil {
		return err
	}

	capacityMetricsQuery := `
	CREATE TABLE IF NOT EXISTS capacity_metrics (
		id TEXT PRIMARY KEY,
		workspace_id TEXT NOT NULL,
		pool_id TEXT NOT NULL,
		metric_name TEXT NOT NULL,
		sampled_at DATETIME NOT NULL,
		average_value REAL NOT NULL,
		peak_value REAL NOT NULL,
		p95_value REAL NOT NULL DEFAULT 0.0,
		p99_value REAL NOT NULL DEFAULT 0.0,
		is_anomaly INTEGER NOT NULL DEFAULT 0,
		anomaly_score REAL NOT NULL DEFAULT 0.0,
		created_at DATETIME NOT NULL,
		FOREIGN KEY (pool_id) REFERENCES capacity_pools(id) ON DELETE CASCADE
	);`

	_, err = db.Exec(capacityMetricsQuery)
	if err != nil {
		return err
	}

	capacityForecastsQuery := `
	CREATE TABLE IF NOT EXISTS capacity_forecasts (
		id TEXT PRIMARY KEY,
		workspace_id TEXT NOT NULL,
		pool_id TEXT NOT NULL,
		forecast_horizon_days INTEGER NOT NULL,
		current_utilization_percent REAL NOT NULL,
		projected_utilization_percent REAL NOT NULL,
		growth_rate_monthly_percent REAL NOT NULL,
		days_to_exhaustion INTEGER NOT NULL DEFAULT -1,
		confidence_score REAL NOT NULL DEFAULT 0.0,
		recommended_action TEXT NOT NULL DEFAULT 'scale_up',
		recommendation_notes TEXT NOT NULL DEFAULT '',
		created_at DATETIME NOT NULL,
		updated_at DATETIME NOT NULL,
		FOREIGN KEY (pool_id) REFERENCES capacity_pools(id) ON DELETE CASCADE
	);`

	_, err = db.Exec(capacityForecastsQuery)
	if err != nil {
		return err
	}

	capacityPlansQuery := `
	CREATE TABLE IF NOT EXISTS capacity_plans (
		id TEXT PRIMARY KEY,
		workspace_id TEXT NOT NULL,
		pool_id TEXT NOT NULL,
		title TEXT NOT NULL,
		planning_horizon TEXT NOT NULL DEFAULT 'short_term_30d',
		current_capacity REAL NOT NULL,
		required_capacity REAL NOT NULL,
		estimated_cost REAL NOT NULL DEFAULT 0.0,
		currency TEXT NOT NULL DEFAULT 'USD',
		justification TEXT NOT NULL DEFAULT '',
		status TEXT NOT NULL DEFAULT 'draft',
		target_date DATETIME,
		approved_by TEXT NOT NULL DEFAULT '',
		created_at DATETIME NOT NULL,
		updated_at DATETIME NOT NULL,
		FOREIGN KEY (pool_id) REFERENCES capacity_pools(id) ON DELETE CASCADE
	);`

	_, err = db.Exec(capacityPlansQuery)
	if err != nil {
		return err
	}

	capacityBottlenecksQuery := `
	CREATE TABLE IF NOT EXISTS capacity_bottlenecks (
		id TEXT PRIMARY KEY,
		workspace_id TEXT NOT NULL,
		pool_id TEXT NOT NULL,
		affected_ci_id TEXT NOT NULL DEFAULT '',
		title TEXT NOT NULL,
		description TEXT NOT NULL,
		severity TEXT NOT NULL DEFAULT 'medium',
		saturation_percent REAL NOT NULL,
		status TEXT NOT NULL DEFAULT 'open',
		mitigation_plan TEXT NOT NULL DEFAULT '',
		detected_at DATETIME NOT NULL,
		resolved_at DATETIME,
		created_at DATETIME NOT NULL,
		updated_at DATETIME NOT NULL,
		FOREIGN KEY (pool_id) REFERENCES capacity_pools(id) ON DELETE CASCADE
	);`

	_, err = db.Exec(capacityBottlenecksQuery)
	if err != nil {
		return err
	}

	availabilityTargetsQuery := `
	CREATE TABLE IF NOT EXISTS availability_targets (
		id TEXT PRIMARY KEY,
		workspace_id TEXT NOT NULL,
		name TEXT NOT NULL,
		target_percentage REAL NOT NULL,
		measurement_window TEXT NOT NULL,
		service_hours TEXT NOT NULL,
		committed_mtbf_hours REAL NOT NULL DEFAULT 0.0,
		target_mttr_minutes REAL NOT NULL DEFAULT 0.0,
		ci_id TEXT,
		status TEXT NOT NULL,
		description TEXT,
		created_at DATETIME NOT NULL,
		updated_at DATETIME NOT NULL
	);`

	_, err = db.Exec(availabilityTargetsQuery)
	if err != nil {
		return err
	}

	availabilityOutagesQuery := `
	CREATE TABLE IF NOT EXISTS availability_outages (
		id TEXT PRIMARY KEY,
		workspace_id TEXT NOT NULL,
		target_id TEXT,
		ci_id TEXT,
		title TEXT NOT NULL,
		outage_type TEXT NOT NULL,
		severity TEXT NOT NULL,
		started_at DATETIME NOT NULL,
		ended_at DATETIME,
		duration_minutes REAL NOT NULL DEFAULT 0.0,
		root_cause TEXT,
		is_sla_exempt INTEGER NOT NULL DEFAULT 0,
		exemption_reason TEXT,
		reported_by TEXT,
		created_at DATETIME NOT NULL,
		updated_at DATETIME NOT NULL,
		FOREIGN KEY (target_id) REFERENCES availability_targets(id) ON DELETE SET NULL
	);`

	_, err = db.Exec(availabilityOutagesQuery)
	if err != nil {
		return err
	}

	availabilityMeasurementsQuery := `
	CREATE TABLE IF NOT EXISTS availability_measurements (
		id TEXT PRIMARY KEY,
		workspace_id TEXT NOT NULL,
		target_id TEXT NOT NULL,
		period TEXT NOT NULL,
		total_operational_minutes REAL NOT NULL,
		total_downtime_minutes REAL NOT NULL,
		exempt_downtime_minutes REAL NOT NULL,
		actual_uptime_percentage REAL NOT NULL,
		mtbf_hours REAL NOT NULL DEFAULT 0.0,
		mttr_minutes REAL NOT NULL DEFAULT 0.0,
		outage_count INTEGER NOT NULL DEFAULT 0,
		is_sla_breached INTEGER NOT NULL DEFAULT 0,
		calculated_at DATETIME NOT NULL,
		created_at DATETIME NOT NULL,
		updated_at DATETIME NOT NULL,
		FOREIGN KEY (target_id) REFERENCES availability_targets(id) ON DELETE CASCADE
	);`

	_, err = db.Exec(availabilityMeasurementsQuery)
	if err != nil {
		return err
	}

	availabilitySPOFsQuery := `
	CREATE TABLE IF NOT EXISTS availability_spofs (
		id TEXT PRIMARY KEY,
		workspace_id TEXT NOT NULL,
		component_name TEXT NOT NULL,
		ci_id TEXT,
		risk_level TEXT NOT NULL,
		redundancy_mechanism TEXT NOT NULL,
		mitigation_plan TEXT,
		status TEXT NOT NULL,
		review_date DATETIME NOT NULL,
		owner_id TEXT,
		created_at DATETIME NOT NULL,
		updated_at DATETIME NOT NULL
	);`

	_, err = db.Exec(availabilitySPOFsQuery)
	if err != nil {
		return err
	}

	availabilityTestsQuery := `
	CREATE TABLE IF NOT EXISTS availability_tests (
		id TEXT PRIMARY KEY,
		workspace_id TEXT NOT NULL,
		target_id TEXT,
		name TEXT NOT NULL,
		test_type TEXT NOT NULL,
		frequency TEXT NOT NULL,
		last_tested_at DATETIME,
		next_test_due DATETIME NOT NULL,
		outcome TEXT NOT NULL,
		findings TEXT,
		conducted_by TEXT,
		created_at DATETIME NOT NULL,
		updated_at DATETIME NOT NULL,
		FOREIGN KEY (target_id) REFERENCES availability_targets(id) ON DELETE SET NULL
	);`

	_, err = db.Exec(availabilityTestsQuery)
	if err != nil {
		return err
	}

	csiInitiativesQuery := `
	CREATE TABLE IF NOT EXISTS csi_initiatives (
		id TEXT PRIMARY KEY,
		workspace_id TEXT NOT NULL,
		initiative_code TEXT NOT NULL,
		title TEXT NOT NULL,
		description TEXT,
		strategic_alignment TEXT NOT NULL,
		priority TEXT NOT NULL,
		status TEXT NOT NULL,
		source TEXT NOT NULL,
		source_reference_id TEXT,
		ci_id TEXT,
		owner_id TEXT,
		target_completion_date DATETIME NOT NULL,
		completed_at DATETIME,
		created_at DATETIME NOT NULL,
		updated_at DATETIME NOT NULL
	);`

	_, err = db.Exec(csiInitiativesQuery)
	if err != nil {
		return err
	}

	csiBenchmarksQuery := `
	CREATE TABLE IF NOT EXISTS csi_benchmarks (
		id TEXT PRIMARY KEY,
		workspace_id TEXT NOT NULL,
		initiative_id TEXT NOT NULL,
		metric_name TEXT NOT NULL,
		unit_of_measure TEXT NOT NULL,
		baseline_value REAL NOT NULL,
		current_value REAL NOT NULL,
		target_value REAL NOT NULL,
		verified_at DATETIME,
		notes TEXT,
		created_at DATETIME NOT NULL,
		updated_at DATETIME NOT NULL,
		FOREIGN KEY (initiative_id) REFERENCES csi_initiatives(id) ON DELETE CASCADE
	);`

	_, err = db.Exec(csiBenchmarksQuery)
	if err != nil {
		return err
	}

	csiBenefitsQuery := `
	CREATE TABLE IF NOT EXISTS csi_benefits (
		id TEXT PRIMARY KEY,
		workspace_id TEXT NOT NULL,
		initiative_id TEXT NOT NULL,
		projected_financial_savings REAL NOT NULL DEFAULT 0.0,
		realized_financial_savings REAL NOT NULL DEFAULT 0.0,
		effort_hours_invested REAL NOT NULL DEFAULT 0.0,
		hours_saved_per_month REAL NOT NULL DEFAULT 0.0,
		risk_reduction_percentage REAL NOT NULL DEFAULT 0.0,
		status TEXT NOT NULL,
		realized_at DATETIME,
		created_at DATETIME NOT NULL,
		updated_at DATETIME NOT NULL,
		FOREIGN KEY (initiative_id) REFERENCES csi_initiatives(id) ON DELETE CASCADE
	);`

	_, err = db.Exec(csiBenefitsQuery)
	if err != nil {
		return err
	}

	csiActionsQuery := `
	CREATE TABLE IF NOT EXISTS csi_actions (
		id TEXT PRIMARY KEY,
		workspace_id TEXT NOT NULL,
		initiative_id TEXT NOT NULL,
		step_number INTEGER NOT NULL,
		description TEXT NOT NULL,
		assignee_id TEXT,
		due_date DATETIME NOT NULL,
		status TEXT NOT NULL,
		verification_evidence TEXT,
		completed_at DATETIME,
		created_at DATETIME NOT NULL,
		updated_at DATETIME NOT NULL,
		FOREIGN KEY (initiative_id) REFERENCES csi_initiatives(id) ON DELETE CASCADE
	);`

	_, err = db.Exec(csiActionsQuery)
	if err != nil {
		return err
	}

	csiReviewsQuery := `
	CREATE TABLE IF NOT EXISTS csi_reviews (
		id TEXT PRIMARY KEY,
		workspace_id TEXT NOT NULL,
		initiative_id TEXT NOT NULL,
		review_date DATETIME NOT NULL,
		reviewer_id TEXT NOT NULL,
		outcome TEXT NOT NULL,
		findings TEXT NOT NULL,
		lessons_learned TEXT,
		next_review_date DATETIME,
		created_at DATETIME NOT NULL,
		updated_at DATETIME NOT NULL,
		FOREIGN KEY (initiative_id) REFERENCES csi_initiatives(id) ON DELETE CASCADE
	);`

	_, err = db.Exec(csiReviewsQuery)
	if err != nil {
		return err
	}

	deploymentPipelinesQuery := `
	CREATE TABLE IF NOT EXISTS deployment_pipelines (
		id TEXT PRIMARY KEY,
		workspace_id TEXT NOT NULL,
		pipeline_code TEXT NOT NULL,
		name TEXT NOT NULL,
		description TEXT,
		target_environment TEXT NOT NULL,
		deployment_strategy TEXT NOT NULL,
		auto_rollback_enabled BOOLEAN NOT NULL DEFAULT 1,
		linked_ci_id TEXT,
		status TEXT NOT NULL,
		created_by_user_id TEXT,
		created_at DATETIME NOT NULL,
		updated_at DATETIME NOT NULL
	);`

	_, err = db.Exec(deploymentPipelinesQuery)
	if err != nil {
		return err
	}

	deploymentRunsQuery := `
	CREATE TABLE IF NOT EXISTS deployment_runs (
		id TEXT PRIMARY KEY,
		workspace_id TEXT NOT NULL,
		pipeline_id TEXT NOT NULL,
		run_number INTEGER NOT NULL,
		release_version TEXT NOT NULL,
		environment TEXT NOT NULL,
		trigger_type TEXT NOT NULL,
		status TEXT NOT NULL,
		started_at DATETIME NOT NULL,
		finished_at DATETIME,
		duration_seconds REAL NOT NULL DEFAULT 0.0,
		deployed_by_user_id TEXT,
		rollback_reason TEXT,
		commit_hash TEXT,
		changelog TEXT,
		created_at DATETIME NOT NULL,
		updated_at DATETIME NOT NULL,
		FOREIGN KEY (pipeline_id) REFERENCES deployment_pipelines(id) ON DELETE CASCADE
	);`

	_, err = db.Exec(deploymentRunsQuery)
	if err != nil {
		return err
	}

	deploymentGatesQuery := `
	CREATE TABLE IF NOT EXISTS deployment_gates (
		id TEXT PRIMARY KEY,
		workspace_id TEXT NOT NULL,
		run_id TEXT NOT NULL,
		gate_type TEXT NOT NULL,
		gate_name TEXT NOT NULL,
		status TEXT NOT NULL,
		evaluator_id TEXT,
		evaluated_at DATETIME,
		waiver_reason TEXT,
		evidence_details TEXT,
		created_at DATETIME NOT NULL,
		updated_at DATETIME NOT NULL,
		FOREIGN KEY (run_id) REFERENCES deployment_runs(id) ON DELETE CASCADE
	);`

	_, err = db.Exec(deploymentGatesQuery)
	if err != nil {
		return err
	}

	deploymentStepsQuery := `
	CREATE TABLE IF NOT EXISTS deployment_steps (
		id TEXT PRIMARY KEY,
		workspace_id TEXT NOT NULL,
		run_id TEXT NOT NULL,
		step_order INTEGER NOT NULL,
		step_name TEXT NOT NULL,
		traffic_percentage REAL NOT NULL DEFAULT 0.0,
		soak_time_minutes INTEGER NOT NULL DEFAULT 0,
		error_rate_threshold REAL NOT NULL DEFAULT 0.0,
		actual_error_rate REAL NOT NULL DEFAULT 0.0,
		status TEXT NOT NULL,
		started_at DATETIME,
		completed_at DATETIME,
		created_at DATETIME NOT NULL,
		updated_at DATETIME NOT NULL,
		FOREIGN KEY (run_id) REFERENCES deployment_runs(id) ON DELETE CASCADE
	);`

	_, err = db.Exec(deploymentStepsQuery)
	if err != nil {
		return err
	}

	deploymentRollbacksQuery := `
	CREATE TABLE IF NOT EXISTS deployment_rollbacks (
		id TEXT PRIMARY KEY,
		workspace_id TEXT NOT NULL,
		pipeline_id TEXT NOT NULL,
		run_id TEXT,
		trigger_condition TEXT NOT NULL,
		threshold_value REAL NOT NULL DEFAULT 0.0,
		target_rollback_version TEXT NOT NULL,
		execution_status TEXT NOT NULL,
		triggered_at DATETIME,
		completed_at DATETIME,
		rollback_logs TEXT,
		created_at DATETIME NOT NULL,
		updated_at DATETIME NOT NULL,
		FOREIGN KEY (pipeline_id) REFERENCES deployment_pipelines(id) ON DELETE CASCADE
	);`

	_, err = db.Exec(deploymentRollbacksQuery)
	if err != nil {
		return err
	}

	knowledgeArticlesQuery := `
	CREATE TABLE IF NOT EXISTS knowledge_articles (
		id TEXT PRIMARY KEY,
		workspace_id TEXT NOT NULL,
		article_code TEXT NOT NULL,
		title TEXT NOT NULL,
		summary TEXT,
		content TEXT NOT NULL,
		category TEXT NOT NULL,
		status TEXT NOT NULL,
		visibility TEXT NOT NULL DEFAULT 'internal',
		version INTEGER NOT NULL DEFAULT 1,
		author_id TEXT,
		ci_id TEXT,
		problem_id TEXT,
		incident_id TEXT,
		tags TEXT,
		view_count INTEGER NOT NULL DEFAULT 0,
		helpful_count INTEGER NOT NULL DEFAULT 0,
		not_helpful_count INTEGER NOT NULL DEFAULT 0,
		review_due_date DATETIME,
		published_at DATETIME,
		created_at DATETIME NOT NULL,
		updated_at DATETIME NOT NULL
	);`

	_, err = db.Exec(knowledgeArticlesQuery)
	if err != nil {
		return err
	}

	knowledgeRevisionsQuery := `
	CREATE TABLE IF NOT EXISTS knowledge_revisions (
		id TEXT PRIMARY KEY,
		workspace_id TEXT NOT NULL,
		article_id TEXT NOT NULL,
		version INTEGER NOT NULL,
		title TEXT NOT NULL,
		content TEXT NOT NULL,
		summary TEXT,
		change_summary TEXT,
		author_id TEXT,
		created_at DATETIME NOT NULL,
		FOREIGN KEY (article_id) REFERENCES knowledge_articles(id) ON DELETE CASCADE
	);`

	_, err = db.Exec(knowledgeRevisionsQuery)
	if err != nil {
		return err
	}

	knowledgeFeedbackQuery := `
	CREATE TABLE IF NOT EXISTS knowledge_feedback (
		id TEXT PRIMARY KEY,
		workspace_id TEXT NOT NULL,
		article_id TEXT NOT NULL,
		user_id TEXT NOT NULL,
		is_helpful BOOLEAN NOT NULL,
		rating INTEGER NOT NULL DEFAULT 5,
		comment TEXT,
		created_at DATETIME NOT NULL,
		FOREIGN KEY (article_id) REFERENCES knowledge_articles(id) ON DELETE CASCADE
	);`

	_, err = db.Exec(knowledgeFeedbackQuery)
	if err != nil {
		return err
	}

	knowledgeReviewsQuery := `
	CREATE TABLE IF NOT EXISTS knowledge_reviews (
		id TEXT PRIMARY KEY,
		workspace_id TEXT NOT NULL,
		article_id TEXT NOT NULL,
		reviewer_id TEXT NOT NULL,
		status TEXT NOT NULL,
		findings TEXT,
		next_review_due DATETIME,
		reviewed_at DATETIME,
		created_at DATETIME NOT NULL,
		updated_at DATETIME NOT NULL,
		FOREIGN KEY (article_id) REFERENCES knowledge_articles(id) ON DELETE CASCADE
	);`

	_, err = db.Exec(knowledgeReviewsQuery)
	if err != nil {
		return err
	}

	knowledgeDeflectionsQuery := `
	CREATE TABLE IF NOT EXISTS knowledge_deflections (
		id TEXT PRIMARY KEY,
		workspace_id TEXT NOT NULL,
		query TEXT NOT NULL,
		article_id TEXT,
		user_id TEXT,
		deflected BOOLEAN NOT NULL DEFAULT 0,
		context TEXT,
		created_at DATETIME NOT NULL
	);`

	_, err = db.Exec(knowledgeDeflectionsQuery)
	if err != nil {
		return err
	}

	eventRecordsQuery := `
	CREATE TABLE IF NOT EXISTS event_records (
		id TEXT PRIMARY KEY,
		workspace_id TEXT NOT NULL,
		source TEXT NOT NULL,
		event_type TEXT NOT NULL,
		severity TEXT NOT NULL,
		ci_id TEXT,
		resource TEXT NOT NULL,
		message TEXT NOT NULL,
		fingerprint TEXT NOT NULL,
		deduplication_key TEXT NOT NULL,
		raw_payload TEXT,
		timestamp DATETIME NOT NULL,
		created_at DATETIME NOT NULL
	);`

	_, err = db.Exec(eventRecordsQuery)
	if err != nil {
		return err
	}

	correlatedAlertsQuery := `
	CREATE TABLE IF NOT EXISTS correlated_alerts (
		id TEXT PRIMARY KEY,
		workspace_id TEXT NOT NULL,
		alert_code TEXT NOT NULL,
		title TEXT NOT NULL,
		description TEXT,
		status TEXT NOT NULL,
		severity TEXT NOT NULL,
		priority TEXT NOT NULL,
		ci_id TEXT,
		resource TEXT NOT NULL,
		fingerprint TEXT NOT NULL,
		event_count INTEGER NOT NULL DEFAULT 1,
		first_seen_at DATETIME NOT NULL,
		last_seen_at DATETIME NOT NULL,
		acknowledged_by TEXT,
		acknowledged_at DATETIME,
		resolved_at DATETIME,
		incident_id TEXT,
		rule_id TEXT,
		created_at DATETIME NOT NULL,
		updated_at DATETIME NOT NULL
	);`

	_, err = db.Exec(correlatedAlertsQuery)
	if err != nil {
		return err
	}

	correlationRulesQuery := `
	CREATE TABLE IF NOT EXISTS correlation_rules (
		id TEXT PRIMARY KEY,
		workspace_id TEXT NOT NULL,
		name TEXT NOT NULL,
		description TEXT,
		source_pattern TEXT NOT NULL,
		severity_pattern TEXT NOT NULL,
		time_window_seconds INTEGER NOT NULL DEFAULT 300,
		threshold_count INTEGER NOT NULL DEFAULT 1,
		grouping_fields TEXT NOT NULL,
		action_type TEXT NOT NULL DEFAULT 'create_alert',
		is_active BOOLEAN NOT NULL DEFAULT 1,
		created_at DATETIME NOT NULL,
		updated_at DATETIME NOT NULL
	);`

	_, err = db.Exec(correlationRulesQuery)
	if err != nil {
		return err
	}

	eventSuppressionsQuery := `
	CREATE TABLE IF NOT EXISTS event_suppressions (
		id TEXT PRIMARY KEY,
		workspace_id TEXT NOT NULL,
		name TEXT NOT NULL,
		reason TEXT NOT NULL,
		ci_id TEXT,
		resource_pattern TEXT,
		start_time DATETIME NOT NULL,
		end_time DATETIME NOT NULL,
		is_active BOOLEAN NOT NULL DEFAULT 1,
		created_at DATETIME NOT NULL,
		updated_at DATETIME NOT NULL
	);`

	_, err = db.Exec(eventSuppressionsQuery)
	if err != nil {
		return err
	}

	eventActionsQuery := `
	CREATE TABLE IF NOT EXISTS event_actions (
		id TEXT PRIMARY KEY,
		workspace_id TEXT NOT NULL,
		alert_id TEXT NOT NULL,
		action_type TEXT NOT NULL,
		status TEXT NOT NULL,
		output_logs TEXT,
		executed_at DATETIME,
		created_at DATETIME NOT NULL,
		FOREIGN KEY (alert_id) REFERENCES correlated_alerts(id) ON DELETE CASCADE
	);`

	_, err = db.Exec(eventActionsQuery)
	if err != nil {
		return err
	}

	validationTestPlansQuery := `
	CREATE TABLE IF NOT EXISTS validation_test_plans (
		id TEXT PRIMARY KEY,
		workspace_id TEXT NOT NULL,
		plan_code TEXT NOT NULL,
		title TEXT NOT NULL,
		description TEXT,
		release_id TEXT,
		change_id TEXT,
		ci_id TEXT,
		test_type TEXT NOT NULL,
		environment TEXT NOT NULL,
		status TEXT NOT NULL DEFAULT 'draft',
		target_pass_rate REAL NOT NULL DEFAULT 95.0,
		created_by TEXT,
		created_at DATETIME NOT NULL,
		updated_at DATETIME NOT NULL
	);`

	_, err = db.Exec(validationTestPlansQuery)
	if err != nil {
		return err
	}

	validationTestCasesQuery := `
	CREATE TABLE IF NOT EXISTS validation_test_cases (
		id TEXT PRIMARY KEY,
		workspace_id TEXT NOT NULL,
		plan_id TEXT NOT NULL,
		case_code TEXT NOT NULL,
		title TEXT NOT NULL,
		description TEXT,
		preconditions TEXT,
		test_steps TEXT NOT NULL,
		expected_result TEXT NOT NULL,
		severity TEXT NOT NULL DEFAULT 'medium',
		category TEXT NOT NULL DEFAULT 'integration',
		status TEXT NOT NULL DEFAULT 'ready',
		created_at DATETIME NOT NULL,
		updated_at DATETIME NOT NULL,
		FOREIGN KEY (plan_id) REFERENCES validation_test_plans(id) ON DELETE CASCADE
	);`

	_, err = db.Exec(validationTestCasesQuery)
	if err != nil {
		return err
	}

	validationTestRunsQuery := `
	CREATE TABLE IF NOT EXISTS validation_test_runs (
		id TEXT PRIMARY KEY,
		workspace_id TEXT NOT NULL,
		plan_id TEXT NOT NULL,
		case_id TEXT NOT NULL,
		run_code TEXT NOT NULL,
		executed_by TEXT NOT NULL,
		status TEXT NOT NULL,
		actual_result TEXT,
		execution_time_ms INTEGER NOT NULL DEFAULT 0,
		error_message TEXT,
		stack_trace TEXT,
		evidence_url TEXT,
		defect_id TEXT,
		executed_at DATETIME NOT NULL,
		created_at DATETIME NOT NULL,
		FOREIGN KEY (plan_id) REFERENCES validation_test_plans(id) ON DELETE CASCADE,
		FOREIGN KEY (case_id) REFERENCES validation_test_cases(id) ON DELETE CASCADE
	);`

	_, err = db.Exec(validationTestRunsQuery)
	if err != nil {
		return err
	}

	qualityGatesQuery := `
	CREATE TABLE IF NOT EXISTS quality_gates (
		id TEXT PRIMARY KEY,
		workspace_id TEXT NOT NULL,
		name TEXT NOT NULL,
		release_id TEXT,
		change_id TEXT,
		min_pass_rate REAL NOT NULL DEFAULT 95.0,
		require_security_signoff BOOLEAN NOT NULL DEFAULT 0,
		require_performance_signoff BOOLEAN NOT NULL DEFAULT 0,
		status TEXT NOT NULL DEFAULT 'pending',
		waived_by TEXT,
		waived_reason TEXT,
		decided_at DATETIME,
		created_at DATETIME NOT NULL,
		updated_at DATETIME NOT NULL
	);`

	_, err = db.Exec(qualityGatesQuery)
	if err != nil {
		return err
	}

	validationDefectsQuery := `
	CREATE TABLE IF NOT EXISTS validation_defects (
		id TEXT PRIMARY KEY,
		workspace_id TEXT NOT NULL,
		run_id TEXT NOT NULL,
		incident_id TEXT,
		problem_id TEXT,
		severity TEXT NOT NULL,
		title TEXT NOT NULL,
		status TEXT NOT NULL DEFAULT 'open',
		logged_at DATETIME NOT NULL,
		FOREIGN KEY (run_id) REFERENCES validation_test_runs(id) ON DELETE CASCADE
	);`

	_, err = db.Exec(validationDefectsQuery)
	if err != nil {
		return err
	}

	serviceDeskQueuesQuery := `
	CREATE TABLE IF NOT EXISTS service_desk_queues (
		id TEXT PRIMARY KEY,
		workspace_id TEXT NOT NULL,
		queue_code TEXT NOT NULL,
		name TEXT NOT NULL,
		description TEXT,
		tier TEXT NOT NULL DEFAULT 'tier_1',
		default_sla_minutes INTEGER NOT NULL DEFAULT 60,
		is_active BOOLEAN NOT NULL DEFAULT 1,
		created_at DATETIME NOT NULL,
		updated_at DATETIME NOT NULL
	);`

	_, err = db.Exec(serviceDeskQueuesQuery)
	if err != nil {
		return err
	}

	serviceDeskTicketsQuery := `
	CREATE TABLE IF NOT EXISTS service_desk_tickets (
		id TEXT PRIMARY KEY,
		workspace_id TEXT NOT NULL,
		ticket_number TEXT NOT NULL,
		queue_id TEXT,
		requester_id TEXT NOT NULL,
		assignee_id TEXT,
		channel TEXT NOT NULL DEFAULT 'portal',
		ticket_type TEXT NOT NULL DEFAULT 'incident_report',
		priority TEXT NOT NULL DEFAULT 'p3',
		status TEXT NOT NULL DEFAULT 'new',
		subject TEXT NOT NULL,
		description TEXT,
		first_contact_resolved BOOLEAN NOT NULL DEFAULT 0,
		first_response_at DATETIME,
		resolved_at DATETIME,
		linked_incident_id TEXT,
		linked_kb_article_id TEXT,
		created_at DATETIME NOT NULL,
		updated_at DATETIME NOT NULL
	);`

	_, err = db.Exec(serviceDeskTicketsQuery)
	if err != nil {
		return err
	}

	serviceDeskInteractionsQuery := `
	CREATE TABLE IF NOT EXISTS service_desk_interactions (
		id TEXT PRIMARY KEY,
		workspace_id TEXT NOT NULL,
		ticket_id TEXT NOT NULL,
		author_id TEXT NOT NULL,
		channel TEXT NOT NULL DEFAULT 'portal',
		direction TEXT NOT NULL DEFAULT 'inbound',
		body TEXT NOT NULL,
		created_at DATETIME NOT NULL,
		FOREIGN KEY (ticket_id) REFERENCES service_desk_tickets(id) ON DELETE CASCADE
	);`

	_, err = db.Exec(serviceDeskInteractionsQuery)
	if err != nil {
		return err
	}

	serviceDeskSurveysQuery := `
	CREATE TABLE IF NOT EXISTS service_desk_surveys (
		id TEXT PRIMARY KEY,
		workspace_id TEXT NOT NULL,
		ticket_id TEXT NOT NULL,
		respondent_id TEXT NOT NULL,
		csat_score INTEGER NOT NULL,
		nps_score INTEGER NOT NULL,
		comment TEXT,
		submitted_at DATETIME NOT NULL,
		FOREIGN KEY (ticket_id) REFERENCES service_desk_tickets(id) ON DELETE CASCADE
	);`

	_, err = db.Exec(serviceDeskSurveysQuery)
	if err != nil {
		return err
	}

	complianceFrameworksQuery := `
	CREATE TABLE IF NOT EXISTS compliance_frameworks (
		id TEXT PRIMARY KEY,
		workspace_id TEXT NOT NULL,
		framework_code TEXT NOT NULL,
		name TEXT NOT NULL,
		standard_type TEXT NOT NULL DEFAULT 'custom',
		version TEXT NOT NULL DEFAULT '1.0',
		description TEXT,
		owner_id TEXT,
		status TEXT NOT NULL DEFAULT 'active',
		created_at DATETIME NOT NULL,
		updated_at DATETIME NOT NULL
	);`

	_, err = db.Exec(complianceFrameworksQuery)
	if err != nil {
		return err
	}

	complianceControlsQuery := `
	CREATE TABLE IF NOT EXISTS compliance_controls (
		id TEXT PRIMARY KEY,
		workspace_id TEXT NOT NULL,
		framework_id TEXT NOT NULL,
		control_code TEXT NOT NULL,
		title TEXT NOT NULL,
		description TEXT,
		domain TEXT NOT NULL DEFAULT 'access_control',
		implementation_status TEXT NOT NULL DEFAULT 'not_implemented',
		automation_level TEXT NOT NULL DEFAULT 'manual',
		owner_id TEXT,
		ci_id TEXT,
		last_tested_at DATETIME,
		created_at DATETIME NOT NULL,
		updated_at DATETIME NOT NULL,
		FOREIGN KEY (framework_id) REFERENCES compliance_frameworks(id) ON DELETE CASCADE
	);`

	_, err = db.Exec(complianceControlsQuery)
	if err != nil {
		return err
	}

	complianceEvidenceQuery := `
	CREATE TABLE IF NOT EXISTS compliance_evidence (
		id TEXT PRIMARY KEY,
		workspace_id TEXT NOT NULL,
		control_id TEXT NOT NULL,
		title TEXT NOT NULL,
		evidence_type TEXT NOT NULL DEFAULT 'policy_doc',
		artifact_url TEXT NOT NULL,
		collected_by TEXT NOT NULL,
		valid_from DATETIME NOT NULL,
		valid_until DATETIME,
		review_status TEXT NOT NULL DEFAULT 'pending',
		reviewed_by TEXT,
		reviewed_at DATETIME,
		created_at DATETIME NOT NULL,
		FOREIGN KEY (control_id) REFERENCES compliance_controls(id) ON DELETE CASCADE
	);`

	_, err = db.Exec(complianceEvidenceQuery)
	if err != nil {
		return err
	}

	complianceAssessmentsQuery := `
	CREATE TABLE IF NOT EXISTS compliance_assessments (
		id TEXT PRIMARY KEY,
		workspace_id TEXT NOT NULL,
		framework_id TEXT NOT NULL,
		assessment_code TEXT NOT NULL,
		title TEXT NOT NULL,
		auditor_name TEXT NOT NULL,
		audit_type TEXT NOT NULL DEFAULT 'internal',
		status TEXT NOT NULL DEFAULT 'planned',
		start_date DATETIME NOT NULL,
		end_date DATETIME,
		overall_score REAL NOT NULL DEFAULT 0.0,
		summary TEXT,
		created_at DATETIME NOT NULL,
		updated_at DATETIME NOT NULL,
		FOREIGN KEY (framework_id) REFERENCES compliance_frameworks(id) ON DELETE CASCADE
	);`

	_, err = db.Exec(complianceAssessmentsQuery)
	if err != nil {
		return err
	}

	complianceFindingsQuery := `
	CREATE TABLE IF NOT EXISTS compliance_findings (
		id TEXT PRIMARY KEY,
		workspace_id TEXT NOT NULL,
		assessment_id TEXT NOT NULL,
		control_id TEXT NOT NULL,
		finding_code TEXT NOT NULL,
		title TEXT NOT NULL,
		description TEXT,
		severity TEXT NOT NULL DEFAULT 'medium',
		status TEXT NOT NULL DEFAULT 'open',
		remediation_plan TEXT,
		owner_id TEXT,
		due_date DATETIME,
		remediated_at DATETIME,
		created_at DATETIME NOT NULL,
		updated_at DATETIME NOT NULL,
		FOREIGN KEY (assessment_id) REFERENCES compliance_assessments(id) ON DELETE CASCADE,
		FOREIGN KEY (control_id) REFERENCES compliance_controls(id) ON DELETE CASCADE
	);`

	_, err = db.Exec(complianceFindingsQuery)
	if err != nil {
		return err
	}

	workforceSkillsQuery := `
	CREATE TABLE IF NOT EXISTS workforce_skills (
		id TEXT PRIMARY KEY,
		workspace_id TEXT NOT NULL,
		skill_code TEXT NOT NULL,
		name TEXT NOT NULL,
		category TEXT NOT NULL DEFAULT 'software_engineering',
		description TEXT,
		is_critical BOOLEAN NOT NULL DEFAULT 0,
		created_at DATETIME NOT NULL,
		updated_at DATETIME NOT NULL
	);`

	_, err = db.Exec(workforceSkillsQuery)
	if err != nil {
		return err
	}

	workforceProfilesQuery := `
	CREATE TABLE IF NOT EXISTS workforce_skill_profiles (
		id TEXT PRIMARY KEY,
		workspace_id TEXT NOT NULL,
		user_id TEXT NOT NULL,
		skill_id TEXT NOT NULL,
		proficiency_level TEXT NOT NULL DEFAULT 'novice',
		years_experience REAL NOT NULL DEFAULT 0.0,
		verified_by TEXT,
		verified_at DATETIME,
		last_assessed_at DATETIME NOT NULL,
		created_at DATETIME NOT NULL,
		updated_at DATETIME NOT NULL,
		FOREIGN KEY (skill_id) REFERENCES workforce_skills(id) ON DELETE CASCADE
	);`

	_, err = db.Exec(workforceProfilesQuery)
	if err != nil {
		return err
	}

	workforceCertificationsQuery := `
	CREATE TABLE IF NOT EXISTS workforce_certifications (
		id TEXT PRIMARY KEY,
		workspace_id TEXT NOT NULL,
		user_id TEXT NOT NULL,
		cert_code TEXT NOT NULL,
		name TEXT NOT NULL,
		issuer TEXT NOT NULL,
		credential_id TEXT,
		issued_at DATETIME NOT NULL,
		expires_at DATETIME,
		status TEXT NOT NULL DEFAULT 'active',
		created_at DATETIME NOT NULL,
		updated_at DATETIME NOT NULL
	);`

	_, err = db.Exec(workforceCertificationsQuery)
	if err != nil {
		return err
	}

	workforceRoleCompetenciesQuery := `
	CREATE TABLE IF NOT EXISTS workforce_role_competencies (
		id TEXT PRIMARY KEY,
		workspace_id TEXT NOT NULL,
		role_name TEXT NOT NULL,
		skill_id TEXT NOT NULL,
		required_level TEXT NOT NULL DEFAULT 'intermediate',
		min_headcount INTEGER NOT NULL DEFAULT 1,
		priority TEXT NOT NULL DEFAULT 'medium',
		created_at DATETIME NOT NULL,
		updated_at DATETIME NOT NULL,
		FOREIGN KEY (skill_id) REFERENCES workforce_skills(id) ON DELETE CASCADE
	);`

	_, err = db.Exec(workforceRoleCompetenciesQuery)
	if err != nil {
		return err
	}

	workforceTrainingsQuery := `
	CREATE TABLE IF NOT EXISTS workforce_trainings (
		id TEXT PRIMARY KEY,
		workspace_id TEXT NOT NULL,
		user_id TEXT NOT NULL,
		skill_id TEXT NOT NULL,
		course_title TEXT NOT NULL,
		provider TEXT,
		status TEXT NOT NULL DEFAULT 'assigned',
		progress_pct INTEGER NOT NULL DEFAULT 0,
		due_date DATETIME,
		completed_at DATETIME,
		created_at DATETIME NOT NULL,
		updated_at DATETIME NOT NULL,
		FOREIGN KEY (skill_id) REFERENCES workforce_skills(id) ON DELETE CASCADE
	);`

	_, err = db.Exec(workforceTrainingsQuery)
	if err != nil {
		return err
	}

	brmAccountsQuery := `
	CREATE TABLE IF NOT EXISTS brm_accounts (
		id TEXT PRIMARY KEY,
		workspace_id TEXT NOT NULL,
		account_code TEXT NOT NULL,
		name TEXT NOT NULL,
		account_type TEXT NOT NULL DEFAULT 'internal_bu',
		tier TEXT NOT NULL DEFAULT 'standard',
		executive_sponsor TEXT,
		brm_owner_id TEXT,
		health_status TEXT NOT NULL DEFAULT 'healthy',
		annual_value REAL NOT NULL DEFAULT 0.0,
		created_at DATETIME NOT NULL,
		updated_at DATETIME NOT NULL
	);`

	_, err = db.Exec(brmAccountsQuery)
	if err != nil {
		return err
	}

	brmStakeholdersQuery := `
	CREATE TABLE IF NOT EXISTS brm_stakeholders (
		id TEXT PRIMARY KEY,
		workspace_id TEXT NOT NULL,
		account_id TEXT NOT NULL,
		full_name TEXT NOT NULL,
		email TEXT NOT NULL,
		role_title TEXT,
		influence_level TEXT NOT NULL DEFAULT 'influencer',
		sentiment TEXT NOT NULL DEFAULT 'neutral',
		last_engaged_at DATETIME,
		created_at DATETIME NOT NULL,
		updated_at DATETIME NOT NULL,
		FOREIGN KEY (account_id) REFERENCES brm_accounts(id) ON DELETE CASCADE
	);`

	_, err = db.Exec(brmStakeholdersQuery)
	if err != nil {
		return err
	}

	brmEngagementsQuery := `
	CREATE TABLE IF NOT EXISTS brm_engagements (
		id TEXT PRIMARY KEY,
		workspace_id TEXT NOT NULL,
		account_id TEXT NOT NULL,
		engagement_type TEXT NOT NULL DEFAULT 'qbr',
		title TEXT NOT NULL,
		summary TEXT,
		conducted_by TEXT NOT NULL,
		conducted_at DATETIME NOT NULL,
		satisfaction_rating INTEGER NOT NULL DEFAULT 5,
		action_items TEXT,
		created_at DATETIME NOT NULL,
		FOREIGN KEY (account_id) REFERENCES brm_accounts(id) ON DELETE CASCADE
	);`

	_, err = db.Exec(brmEngagementsQuery)
	if err != nil {
		return err
	}

	brmCommitmentsQuery := `
	CREATE TABLE IF NOT EXISTS brm_commitments (
		id TEXT PRIMARY KEY,
		workspace_id TEXT NOT NULL,
		account_id TEXT NOT NULL,
		engagement_id TEXT,
		title TEXT NOT NULL,
		description TEXT,
		owner_id TEXT,
		priority TEXT NOT NULL DEFAULT 'medium',
		status TEXT NOT NULL DEFAULT 'open',
		due_date DATETIME,
		fulfilled_at DATETIME,
		created_at DATETIME NOT NULL,
		updated_at DATETIME NOT NULL,
		FOREIGN KEY (account_id) REFERENCES brm_accounts(id) ON DELETE CASCADE
	);`

	_, err = db.Exec(brmCommitmentsQuery)
	if err != nil {
		return err
	}

	// ITIL 4 Architecture Management tables
	archBlueprintsQuery := `
	CREATE TABLE IF NOT EXISTS arch_blueprints (
		id TEXT PRIMARY KEY,
		workspace_id TEXT NOT NULL,
		code TEXT NOT NULL,
		name TEXT NOT NULL,
		domain TEXT NOT NULL DEFAULT 'application',
		version TEXT NOT NULL DEFAULT '1.0.0',
		description TEXT,
		owner_id TEXT,
		status TEXT NOT NULL DEFAULT 'draft',
		next_review_at DATETIME,
		created_at DATETIME NOT NULL,
		updated_at DATETIME NOT NULL,
		UNIQUE(workspace_id, code)
	);`

	_, err = db.Exec(archBlueprintsQuery)
	if err != nil {
		return err
	}

	archDecisionsQuery := `
	CREATE TABLE IF NOT EXISTS arch_decisions (
		id TEXT PRIMARY KEY,
		workspace_id TEXT NOT NULL,
		blueprint_id TEXT,
		adr_code TEXT NOT NULL,
		title TEXT NOT NULL,
		context TEXT NOT NULL,
		decision TEXT NOT NULL,
		consequences TEXT,
		status TEXT NOT NULL DEFAULT 'proposed',
		impact_level TEXT NOT NULL DEFAULT 'medium',
		author_id TEXT,
		approver_id TEXT,
		approved_at DATETIME,
		created_at DATETIME NOT NULL,
		updated_at DATETIME NOT NULL,
		UNIQUE(workspace_id, adr_code)
	);`

	_, err = db.Exec(archDecisionsQuery)
	if err != nil {
		return err
	}

	archStandardsQuery := `
	CREATE TABLE IF NOT EXISTS arch_standards (
		id TEXT PRIMARY KEY,
		workspace_id TEXT NOT NULL,
		name TEXT NOT NULL,
		quadrant TEXT NOT NULL DEFAULT 'tools',
		ring TEXT NOT NULL DEFAULT 'assess',
		version TEXT,
		rationale TEXT,
		owner_id TEXT,
		sunset_at DATETIME,
		created_at DATETIME NOT NULL,
		updated_at DATETIME NOT NULL,
		UNIQUE(workspace_id, name)
	);`

	_, err = db.Exec(archStandardsQuery)
	if err != nil {
		return err
	}

	archReviewsQuery := `
	CREATE TABLE IF NOT EXISTS arch_reviews (
		id TEXT PRIMARY KEY,
		workspace_id TEXT NOT NULL,
		blueprint_id TEXT,
		review_type TEXT NOT NULL DEFAULT 'design_review',
		title TEXT NOT NULL,
		reviewer_id TEXT,
		outcome TEXT NOT NULL DEFAULT 'pending',
		risk_score INTEGER NOT NULL DEFAULT 0,
		conditions TEXT,
		reviewed_at DATETIME,
		created_at DATETIME NOT NULL,
		updated_at DATETIME NOT NULL
	);`

	_, err = db.Exec(archReviewsQuery)
	if err != nil {
		return err
	}

	// ITIL 4 Measurement & Reporting tables
	measurementMetricsQuery := `
	CREATE TABLE IF NOT EXISTS measurement_metrics (
		id TEXT PRIMARY KEY,
		workspace_id TEXT NOT NULL,
		code TEXT NOT NULL,
		name TEXT NOT NULL,
		description TEXT,
		metric_type TEXT NOT NULL DEFAULT 'kpi',
		category TEXT NOT NULL DEFAULT 'service_delivery',
		unit TEXT NOT NULL DEFAULT 'percent',
		direction TEXT NOT NULL DEFAULT 'higher_is_better',
		target_value REAL NOT NULL DEFAULT 0,
		warning_threshold REAL NOT NULL DEFAULT 0,
		critical_threshold REAL NOT NULL DEFAULT 0,
		cadence TEXT NOT NULL DEFAULT 'monthly',
		owner_id TEXT,
		is_active BOOLEAN NOT NULL DEFAULT 1,
		created_at DATETIME NOT NULL,
		updated_at DATETIME NOT NULL,
		UNIQUE(workspace_id, code)
	);`

	_, err = db.Exec(measurementMetricsQuery)
	if err != nil {
		return err
	}

	measurementDataPointsQuery := `
	CREATE TABLE IF NOT EXISTS measurement_datapoints (
		id TEXT PRIMARY KEY,
		workspace_id TEXT NOT NULL,
		metric_id TEXT NOT NULL,
		value REAL NOT NULL,
		status TEXT NOT NULL DEFAULT 'on_target',
		source TEXT,
		notes TEXT,
		recorded_by TEXT,
		recorded_at DATETIME NOT NULL,
		created_at DATETIME NOT NULL,
		FOREIGN KEY (metric_id) REFERENCES measurement_metrics(id) ON DELETE CASCADE
	);`

	_, err = db.Exec(measurementDataPointsQuery)
	if err != nil {
		return err
	}

	measurementDashboardsQuery := `
	CREATE TABLE IF NOT EXISTS measurement_dashboards (
		id TEXT PRIMARY KEY,
		workspace_id TEXT NOT NULL,
		name TEXT NOT NULL,
		description TEXT,
		dashboard_type TEXT NOT NULL DEFAULT 'executive',
		visibility TEXT NOT NULL DEFAULT 'workspace',
		layout_json TEXT,
		owner_id TEXT,
		is_default BOOLEAN NOT NULL DEFAULT 0,
		created_at DATETIME NOT NULL,
		updated_at DATETIME NOT NULL
	);`

	_, err = db.Exec(measurementDashboardsQuery)
	if err != nil {
		return err
	}

	measurementReportsQuery := `
	CREATE TABLE IF NOT EXISTS measurement_reports (
		id TEXT PRIMARY KEY,
		workspace_id TEXT NOT NULL,
		dashboard_id TEXT,
		name TEXT NOT NULL,
		format TEXT NOT NULL DEFAULT 'pdf',
		schedule TEXT NOT NULL DEFAULT 'weekly',
		recipients TEXT NOT NULL,
		owner_id TEXT,
		is_active BOOLEAN NOT NULL DEFAULT 1,
		last_status TEXT NOT NULL DEFAULT 'pending',
		last_generated_at DATETIME,
		created_at DATETIME NOT NULL,
		updated_at DATETIME NOT NULL
	);`

	_, err = db.Exec(measurementReportsQuery)
	if err != nil {
		return err
	}

	// ITIL 4 Strategy Management tables
	strategyPillarsQuery := `
	CREATE TABLE IF NOT EXISTS strategy_pillars (
		id TEXT PRIMARY KEY,
		workspace_id TEXT NOT NULL,
		code TEXT NOT NULL,
		name TEXT NOT NULL,
		description TEXT,
		category TEXT NOT NULL DEFAULT 'growth',
		horizon TEXT NOT NULL DEFAULT '3_year',
		executive_sponsor TEXT,
		owner_id TEXT,
		budget_allocated REAL NOT NULL DEFAULT 0,
		status TEXT NOT NULL DEFAULT 'draft',
		created_at DATETIME NOT NULL,
		updated_at DATETIME NOT NULL,
		UNIQUE(workspace_id, code)
	);`

	_, err = db.Exec(strategyPillarsQuery)
	if err != nil {
		return err
	}

	strategyObjectivesQuery := `
	CREATE TABLE IF NOT EXISTS strategy_objectives (
		id TEXT PRIMARY KEY,
		workspace_id TEXT NOT NULL,
		pillar_id TEXT NOT NULL,
		code TEXT NOT NULL,
		title TEXT NOT NULL,
		description TEXT,
		owner_id TEXT,
		timeframe TEXT,
		priority TEXT NOT NULL DEFAULT 'medium',
		progress_pct REAL NOT NULL DEFAULT 0,
		status TEXT NOT NULL DEFAULT 'not_started',
		target_date DATETIME,
		completed_at DATETIME,
		created_at DATETIME NOT NULL,
		updated_at DATETIME NOT NULL,
		UNIQUE(workspace_id, code),
		FOREIGN KEY (pillar_id) REFERENCES strategy_pillars(id) ON DELETE CASCADE
	);`

	_, err = db.Exec(strategyObjectivesQuery)
	if err != nil {
		return err
	}

	strategyInitiativesQuery := `
	CREATE TABLE IF NOT EXISTS strategy_initiatives (
		id TEXT PRIMARY KEY,
		workspace_id TEXT NOT NULL,
		objective_id TEXT NOT NULL,
		name TEXT NOT NULL,
		description TEXT,
		lead_id TEXT,
		investment_amount REAL NOT NULL DEFAULT 0,
		expected_roi_pct REAL NOT NULL DEFAULT 0,
		status TEXT NOT NULL DEFAULT 'proposed',
		start_date DATETIME,
		target_date DATETIME,
		created_at DATETIME NOT NULL,
		updated_at DATETIME NOT NULL,
		FOREIGN KEY (objective_id) REFERENCES strategy_objectives(id) ON DELETE CASCADE
	);`

	_, err = db.Exec(strategyInitiativesQuery)
	if err != nil {
		return err
	}

	// ITIL 4 Organizational Change Management (OCM) tables
	ocmTablesQuery := `
	CREATE TABLE IF NOT EXISTS ocm_programs (
		id TEXT PRIMARY KEY,
		workspace_id TEXT NOT NULL,
		code TEXT NOT NULL,
		name TEXT NOT NULL,
		description TEXT,
		program_type TEXT NOT NULL DEFAULT 'process_transformation',
		sponsor TEXT,
		change_lead_id TEXT,
		impacted_headcount INTEGER NOT NULL DEFAULT 0,
		readiness_score REAL NOT NULL DEFAULT 0,
		status TEXT NOT NULL DEFAULT 'planning',
		created_at DATETIME NOT NULL,
		updated_at DATETIME NOT NULL,
		UNIQUE(workspace_id, code)
	);
	CREATE TABLE IF NOT EXISTS ocm_assessments (
		id TEXT PRIMARY KEY,
		workspace_id TEXT NOT NULL,
		program_id TEXT NOT NULL,
		audience_group TEXT NOT NULL,
		awareness INTEGER NOT NULL,
		desire INTEGER NOT NULL,
		knowledge INTEGER NOT NULL,
		ability INTEGER NOT NULL,
		reinforcement INTEGER NOT NULL,
		overall_score REAL NOT NULL,
		notes TEXT,
		assessed_by TEXT,
		assessed_at DATETIME NOT NULL,
		created_at DATETIME NOT NULL,
		FOREIGN KEY (program_id) REFERENCES ocm_programs(id) ON DELETE CASCADE
	);
	CREATE TABLE IF NOT EXISTS ocm_communications (
		id TEXT PRIMARY KEY,
		workspace_id TEXT NOT NULL,
		program_id TEXT NOT NULL,
		channel TEXT NOT NULL DEFAULT 'email_digest',
		title TEXT NOT NULL,
		audience_group TEXT NOT NULL,
		message TEXT,
		owner_id TEXT,
		status TEXT NOT NULL DEFAULT 'draft',
		scheduled_at DATETIME,
		sent_at DATETIME,
		created_at DATETIME NOT NULL,
		updated_at DATETIME NOT NULL,
		FOREIGN KEY (program_id) REFERENCES ocm_programs(id) ON DELETE CASCADE
	);`

	_, err = db.Exec(ocmTablesQuery)
	if err != nil {
		return err
	}

	// ITIL 4 Service Design & Transition Packages tables
	designPackagesQuery := `
	CREATE TABLE IF NOT EXISTS design_packages (
		id TEXT PRIMARY KEY,
		workspace_id TEXT NOT NULL,
		code TEXT NOT NULL,
		name TEXT NOT NULL,
		description TEXT,
		package_type TEXT NOT NULL DEFAULT 'new_service',
		service_tier TEXT NOT NULL DEFAULT 'tier_2_important',
		owner_id TEXT,
		status TEXT NOT NULL DEFAULT 'draft',
		target_go_live DATETIME,
		created_at DATETIME NOT NULL,
		updated_at DATETIME NOT NULL,
		UNIQUE(workspace_id, code)
	);`

	_, err = db.Exec(designPackagesQuery)
	if err != nil {
		return err
	}

	designRequirementsQuery := `
	CREATE TABLE IF NOT EXISTS design_requirements (
		id TEXT PRIMARY KEY,
		workspace_id TEXT NOT NULL,
		package_id TEXT NOT NULL,
		category TEXT NOT NULL DEFAULT 'availability',
		title TEXT NOT NULL,
		acceptance_criteria TEXT NOT NULL,
		priority TEXT NOT NULL DEFAULT 'must_have',
		status TEXT NOT NULL DEFAULT 'draft',
		verified_by TEXT,
		verified_at DATETIME,
		created_at DATETIME NOT NULL,
		updated_at DATETIME NOT NULL,
		FOREIGN KEY (package_id) REFERENCES design_packages(id) ON DELETE CASCADE
	);`

	_, err = db.Exec(designRequirementsQuery)
	if err != nil {
		return err
	}

	designReadinessQuery := `
	CREATE TABLE IF NOT EXISTS design_readiness_checks (
		id TEXT PRIMARY KEY,
		workspace_id TEXT NOT NULL,
		package_id TEXT NOT NULL,
		check_area TEXT NOT NULL DEFAULT 'monitoring_alerting',
		title TEXT NOT NULL,
		owner_id TEXT,
		status TEXT NOT NULL DEFAULT 'pending',
		evidence_url TEXT,
		notes TEXT,
		checked_at DATETIME,
		created_at DATETIME NOT NULL,
		updated_at DATETIME NOT NULL,
		FOREIGN KEY (package_id) REFERENCES design_packages(id) ON DELETE CASCADE
	);`

	_, err = db.Exec(designReadinessQuery)
	if err != nil {
		return err
	}

	// ITIL 4 Infrastructure & Platform Management tables
	infraTablesQuery := `
	CREATE TABLE IF NOT EXISTS infra_clusters (
		id TEXT PRIMARY KEY,
		workspace_id TEXT NOT NULL,
		code TEXT NOT NULL,
		name TEXT NOT NULL,
		cluster_type TEXT NOT NULL DEFAULT 'kubernetes',
		provider TEXT NOT NULL DEFAULT 'aws',
		environment TEXT NOT NULL DEFAULT 'production',
		region TEXT NOT NULL DEFAULT 'us-east-1',
		node_count INTEGER NOT NULL DEFAULT 1,
		utilization_pct REAL NOT NULL DEFAULT 0,
		health_status TEXT NOT NULL DEFAULT 'healthy',
		owner_id TEXT,
		created_at DATETIME NOT NULL,
		updated_at DATETIME NOT NULL,
		UNIQUE(workspace_id, code)
	);
	CREATE TABLE IF NOT EXISTS infra_maintenance_windows (
		id TEXT PRIMARY KEY,
		workspace_id TEXT NOT NULL,
		cluster_id TEXT NOT NULL,
		maint_type TEXT NOT NULL DEFAULT 'patching',
		title TEXT NOT NULL,
		description TEXT,
		owner_id TEXT,
		status TEXT NOT NULL DEFAULT 'scheduled',
		start_time DATETIME NOT NULL,
		end_time DATETIME NOT NULL,
		completed_at DATETIME,
		created_at DATETIME NOT NULL,
		updated_at DATETIME NOT NULL,
		FOREIGN KEY (cluster_id) REFERENCES infra_clusters(id) ON DELETE CASCADE
	);`

	_, err = db.Exec(infraTablesQuery)
	if err != nil {
		return err
	}

	// ITIL 4 Software Development & Lifecycle Governance (SDLC) table
	sdlcTableQuery := `
	CREATE TABLE IF NOT EXISTS sdlc_artifacts (
		id TEXT PRIMARY KEY,
		workspace_id TEXT NOT NULL,
		code TEXT NOT NULL,
		name TEXT NOT NULL,
		artifact_type TEXT NOT NULL DEFAULT 'microservice',
		language TEXT NOT NULL DEFAULT 'go',
		repo_url TEXT,
		cicd_maturity TEXT NOT NULL DEFAULT 'ci_only',
		test_coverage_pct REAL NOT NULL DEFAULT 0,
		tech_debt_score INTEGER NOT NULL DEFAULT 0,
		lead_time_hours REAL NOT NULL DEFAULT 0,
		owner_id TEXT,
		status TEXT NOT NULL DEFAULT 'active',
		created_at DATETIME NOT NULL,
		updated_at DATETIME NOT NULL,
		UNIQUE(workspace_id, code)
	);`

	_, err = db.Exec(sdlcTableQuery)
	if err != nil {
		return err
	}

	// ITIL 4 Business Analysis & Value Stream Mapping table
	valueStreamTableQuery := `
	CREATE TABLE IF NOT EXISTS value_stream_stages (
		id TEXT PRIMARY KEY,
		workspace_id TEXT NOT NULL,
		stream_name TEXT NOT NULL,
		code TEXT NOT NULL,
		name TEXT NOT NULL,
		stage_type TEXT NOT NULL DEFAULT 'build',
		sequence_order INTEGER NOT NULL DEFAULT 1,
		process_hours REAL NOT NULL DEFAULT 0,
		wait_hours REAL NOT NULL DEFAULT 0,
		percent_ca REAL NOT NULL DEFAULT 100,
		is_bottleneck BOOLEAN NOT NULL DEFAULT 0,
		owner_id TEXT,
		status TEXT NOT NULL DEFAULT 'active',
		created_at DATETIME NOT NULL,
		updated_at DATETIME NOT NULL,
		UNIQUE(workspace_id, code)
	);`

	_, err = db.Exec(valueStreamTableQuery)
	if err != nil {
		return err
	}

	// ITIL 4 Configuration & Environment Drift Detection tables
	driftTablesQuery := `
	CREATE TABLE IF NOT EXISTS drift_baselines (
		id TEXT PRIMARY KEY,
		workspace_id TEXT NOT NULL,
		code TEXT NOT NULL,
		name TEXT NOT NULL,
		baseline_type TEXT NOT NULL DEFAULT 'terraform_state',
		environment TEXT NOT NULL DEFAULT 'production',
		version TEXT NOT NULL DEFAULT '1.0.0',
		checksum TEXT,
		owner_id TEXT,
		status TEXT NOT NULL DEFAULT 'active',
		last_checked_at DATETIME,
		created_at DATETIME NOT NULL,
		updated_at DATETIME NOT NULL,
		UNIQUE(workspace_id, code)
	);
	CREATE TABLE IF NOT EXISTS drift_findings (
		id TEXT PRIMARY KEY,
		workspace_id TEXT NOT NULL,
		baseline_id TEXT NOT NULL,
		resource_id TEXT NOT NULL,
		drift_type TEXT NOT NULL DEFAULT 'modified',
		severity TEXT NOT NULL DEFAULT 'medium',
		summary TEXT NOT NULL,
		expected_val TEXT,
		actual_val TEXT,
		status TEXT NOT NULL DEFAULT 'open',
		detected_at DATETIME NOT NULL,
		remediated_at DATETIME,
		remediated_by TEXT,
		created_at DATETIME NOT NULL,
		updated_at DATETIME NOT NULL,
		FOREIGN KEY (baseline_id) REFERENCES drift_baselines(id) ON DELETE CASCADE
	);`

	_, err = db.Exec(driftTablesQuery)
	if err != nil {
		return err
	}

	// Enterprise Data Governance, Privacy & AI Compliance tables
	datagovAssetsQuery := `
	CREATE TABLE IF NOT EXISTS datagov_assets (
		id TEXT PRIMARY KEY,
		workspace_id TEXT NOT NULL,
		code TEXT NOT NULL,
		name TEXT NOT NULL,
		description TEXT,
		asset_type TEXT NOT NULL DEFAULT 'database_table',
		classification TEXT NOT NULL DEFAULT 'internal',
		steward_id TEXT,
		retention_days INTEGER NOT NULL DEFAULT 365,
		encryption_enabled BOOLEAN NOT NULL DEFAULT 1,
		status TEXT NOT NULL DEFAULT 'active',
		created_at DATETIME NOT NULL,
		updated_at DATETIME NOT NULL,
		UNIQUE(workspace_id, code)
	);`

	_, err = db.Exec(datagovAssetsQuery)
	if err != nil {
		return err
	}

	datagovPoliciesQuery := `
	CREATE TABLE IF NOT EXISTS datagov_policies (
		id TEXT PRIMARY KEY,
		workspace_id TEXT NOT NULL,
		code TEXT NOT NULL,
		name TEXT NOT NULL,
		description TEXT,
		policy_type TEXT NOT NULL DEFAULT 'retention',
		regulation TEXT NOT NULL DEFAULT 'gdpr',
		retention_days INTEGER NOT NULL DEFAULT 365,
		enforcement_mode TEXT NOT NULL DEFAULT 'audit_log',
		owner_id TEXT,
		status TEXT NOT NULL DEFAULT 'active',
		created_at DATETIME NOT NULL,
		updated_at DATETIME NOT NULL,
		UNIQUE(workspace_id, code)
	);`

	_, err = db.Exec(datagovPoliciesQuery)
	if err != nil {
		return err
	}

	datagovDSARsQuery := `
	CREATE TABLE IF NOT EXISTS datagov_dsars (
		id TEXT PRIMARY KEY,
		workspace_id TEXT NOT NULL,
		request_type TEXT NOT NULL DEFAULT 'access',
		requester_email TEXT NOT NULL,
		regulation TEXT NOT NULL DEFAULT 'gdpr',
		status TEXT NOT NULL DEFAULT 'received',
		assigned_to TEXT,
		notes TEXT,
		due_date DATETIME NOT NULL,
		completed_at DATETIME,
		created_at DATETIME NOT NULL,
		updated_at DATETIME NOT NULL
	);`

	_, err = db.Exec(datagovDSARsQuery)
	if err != nil {
		return err
	}

	datagovAIModelsQuery := `
	CREATE TABLE IF NOT EXISTS datagov_ai_models (
		id TEXT PRIMARY KEY,
		workspace_id TEXT NOT NULL,
		code TEXT NOT NULL,
		name TEXT NOT NULL,
		model_type TEXT NOT NULL DEFAULT 'predictive_ml',
		version TEXT NOT NULL DEFAULT '1.0.0',
		risk_tier TEXT NOT NULL DEFAULT 'limited',
		training_asset_id TEXT,
		bias_audit_status TEXT NOT NULL DEFAULT 'not_audited',
		owner_id TEXT,
		status TEXT NOT NULL DEFAULT 'development',
		last_audited_at DATETIME,
		created_at DATETIME NOT NULL,
		updated_at DATETIME NOT NULL,
		UNIQUE(workspace_id, code)
	);`

	_, err = db.Exec(datagovAIModelsQuery)
	if err != nil {
		return err
	}

	datagovIncidentsQuery := `
	CREATE TABLE IF NOT EXISTS datagov_incidents (
		id TEXT PRIMARY KEY,
		workspace_id TEXT NOT NULL,
		asset_id TEXT NOT NULL,
		incident_type TEXT NOT NULL DEFAULT 'schema_break',
		severity TEXT NOT NULL DEFAULT 'medium',
		title TEXT NOT NULL,
		description TEXT,
		status TEXT NOT NULL DEFAULT 'open',
		reported_by TEXT,
		resolved_by TEXT,
		resolved_at DATETIME,
		created_at DATETIME NOT NULL,
		updated_at DATETIME NOT NULL,
		FOREIGN KEY (asset_id) REFERENCES datagov_assets(id) ON DELETE CASCADE
	);`

	_, err = db.Exec(datagovIncidentsQuery)
	if err != nil {
		return err
	}

	featureFlagsQuery := `
	CREATE TABLE IF NOT EXISTS feature_flags (
		id TEXT PRIMARY KEY,
		workspace_id TEXT NOT NULL,
		flag_key TEXT NOT NULL,
		name TEXT NOT NULL,
		description TEXT,
		flag_type TEXT NOT NULL DEFAULT 'boolean',
		default_value TEXT NOT NULL DEFAULT 'false',
		enabled INTEGER NOT NULL DEFAULT 0,
		environment TEXT NOT NULL DEFAULT 'prod',
		rollout_percentage REAL NOT NULL DEFAULT 0,
		owner TEXT,
		tags TEXT,
		status TEXT NOT NULL DEFAULT 'active',
		created_at DATETIME NOT NULL,
		updated_at DATETIME NOT NULL,
		UNIQUE(workspace_id, flag_key, environment)
	);`

	_, err = db.Exec(featureFlagsQuery)
	if err != nil {
		return err
	}

	featureFlagRulesQuery := `
	CREATE TABLE IF NOT EXISTS feature_flag_rules (
		id TEXT PRIMARY KEY,
		workspace_id TEXT NOT NULL,
		flag_id TEXT NOT NULL,
		priority INTEGER NOT NULL DEFAULT 1,
		attribute TEXT NOT NULL,
		operator TEXT NOT NULL DEFAULT 'eq',
		target_values TEXT NOT NULL,
		serve_value TEXT NOT NULL,
		rollout_percentage REAL NOT NULL DEFAULT 100,
		enabled INTEGER NOT NULL DEFAULT 1,
		created_at DATETIME NOT NULL,
		updated_at DATETIME NOT NULL,
		FOREIGN KEY (flag_id) REFERENCES feature_flags(id) ON DELETE CASCADE
	);`

	_, err = db.Exec(featureFlagRulesQuery)
	if err != nil {
		return err
	}

	featureFlagEvaluationsQuery := `
	CREATE TABLE IF NOT EXISTS feature_flag_evaluations (
		id TEXT PRIMARY KEY,
		workspace_id TEXT NOT NULL,
		flag_id TEXT NOT NULL,
		subject_key TEXT NOT NULL,
		environment TEXT NOT NULL DEFAULT 'prod',
		served_value TEXT NOT NULL,
		matched_rule_id TEXT,
		reason TEXT NOT NULL DEFAULT 'default',
		evaluated_at DATETIME NOT NULL,
		FOREIGN KEY (flag_id) REFERENCES feature_flags(id) ON DELETE CASCADE
	);`

	_, err = db.Exec(featureFlagEvaluationsQuery)
	if err != nil {
		return err
	}

	featureFlagExperimentsQuery := `
	CREATE TABLE IF NOT EXISTS feature_flag_experiments (
		id TEXT PRIMARY KEY,
		workspace_id TEXT NOT NULL,
		flag_id TEXT NOT NULL,
		name TEXT NOT NULL,
		hypothesis TEXT,
		control_variant TEXT NOT NULL DEFAULT 'control',
		treatment_variant TEXT NOT NULL DEFAULT 'treatment',
		metric_name TEXT NOT NULL,
		sample_size INTEGER NOT NULL DEFAULT 0,
		status TEXT NOT NULL DEFAULT 'draft',
		winning_variant TEXT,
		confidence_level REAL NOT NULL DEFAULT 0,
		started_at DATETIME,
		concluded_at DATETIME,
		created_at DATETIME NOT NULL,
		updated_at DATETIME NOT NULL,
		FOREIGN KEY (flag_id) REFERENCES feature_flags(id) ON DELETE CASCADE
	);`

	_, err = db.Exec(featureFlagExperimentsQuery)
	if err != nil {
		return err
	}

	apigwRoutesQuery := `
	CREATE TABLE IF NOT EXISTS apigw_routes (
		id TEXT PRIMARY KEY,
		workspace_id TEXT NOT NULL,
		path_pattern TEXT NOT NULL,
		upstream_url TEXT NOT NULL,
		methods TEXT NOT NULL DEFAULT 'GET,POST',
		auth_mode TEXT NOT NULL DEFAULT 'api_key',
		rate_limit_rpm INTEGER NOT NULL DEFAULT 600,
		timeout_ms INTEGER NOT NULL DEFAULT 5000,
		circuit_breaker_enabled INTEGER NOT NULL DEFAULT 1,
		status TEXT NOT NULL DEFAULT 'active',
		owner TEXT,
		created_at DATETIME NOT NULL,
		updated_at DATETIME NOT NULL,
		UNIQUE(workspace_id, path_pattern)
	);`

	_, err = db.Exec(apigwRoutesQuery)
	if err != nil {
		return err
	}

	apigwAPIKeysQuery := `
	CREATE TABLE IF NOT EXISTS apigw_api_keys (
		id TEXT PRIMARY KEY,
		workspace_id TEXT NOT NULL,
		name TEXT NOT NULL,
		key_prefix TEXT NOT NULL,
		key_hash TEXT NOT NULL UNIQUE,
		owner TEXT,
		scopes TEXT,
		rate_limit_rpm INTEGER NOT NULL DEFAULT 600,
		status TEXT NOT NULL DEFAULT 'active',
		expires_at DATETIME,
		last_used_at DATETIME,
		created_at DATETIME NOT NULL,
		updated_at DATETIME NOT NULL
	);`

	_, err = db.Exec(apigwAPIKeysQuery)
	if err != nil {
		return err
	}

	apigwTrafficEventsQuery := `
	CREATE TABLE IF NOT EXISTS apigw_traffic_events (
		id TEXT PRIMARY KEY,
		workspace_id TEXT NOT NULL,
		route_id TEXT NOT NULL,
		api_key_id TEXT,
		status_code INTEGER NOT NULL,
		latency_ms REAL NOT NULL DEFAULT 0,
		throttled INTEGER NOT NULL DEFAULT 0,
		client_ip TEXT,
		recorded_at DATETIME NOT NULL,
		FOREIGN KEY (route_id) REFERENCES apigw_routes(id) ON DELETE CASCADE
	);`

	_, err = db.Exec(apigwTrafficEventsQuery)
	if err != nil {
		return err
	}

	vaultSecretsQuery := `
	CREATE TABLE IF NOT EXISTS vault_secrets (
		id TEXT PRIMARY KEY,
		workspace_id TEXT NOT NULL,
		path TEXT NOT NULL,
		name TEXT NOT NULL,
		description TEXT,
		secret_type TEXT NOT NULL DEFAULT 'generic',
		environment TEXT NOT NULL DEFAULT 'prod',
		current_version INTEGER NOT NULL DEFAULT 1,
		checksum_sha256 TEXT NOT NULL,
		rotation_interval_days INTEGER NOT NULL DEFAULT 90,
		last_rotated_at DATETIME,
		next_rotation_at DATETIME,
		status TEXT NOT NULL DEFAULT 'active',
		owner TEXT,
		created_at DATETIME NOT NULL,
		updated_at DATETIME NOT NULL,
		UNIQUE(workspace_id, path, environment)
	);`

	_, err = db.Exec(vaultSecretsQuery)
	if err != nil {
		return err
	}

	vaultSecretVersionsQuery := `
	CREATE TABLE IF NOT EXISTS vault_secret_versions (
		id TEXT PRIMARY KEY,
		workspace_id TEXT NOT NULL,
		secret_id TEXT NOT NULL,
		version_number INTEGER NOT NULL,
		checksum_sha256 TEXT NOT NULL,
		rotated_by TEXT,
		change_note TEXT,
		created_at DATETIME NOT NULL,
		FOREIGN KEY (secret_id) REFERENCES vault_secrets(id) ON DELETE CASCADE
	);`

	_, err = db.Exec(vaultSecretVersionsQuery)
	if err != nil {
		return err
	}

	vaultCertificatesQuery := `
	CREATE TABLE IF NOT EXISTS vault_certificates (
		id TEXT PRIMARY KEY,
		workspace_id TEXT NOT NULL,
		domain TEXT NOT NULL,
		issuer TEXT NOT NULL,
		fingerprint TEXT NOT NULL,
		key_algo TEXT NOT NULL DEFAULT 'RSA-2048',
		auto_renew INTEGER NOT NULL DEFAULT 1,
		not_before DATETIME NOT NULL,
		not_after DATETIME NOT NULL,
		status TEXT NOT NULL DEFAULT 'active',
		owner TEXT,
		created_at DATETIME NOT NULL,
		updated_at DATETIME NOT NULL
	);`

	_, err = db.Exec(vaultCertificatesQuery)
	if err != nil {
		return err
	}

	vaultAccessLogsQuery := `
	CREATE TABLE IF NOT EXISTS vault_access_logs (
		id TEXT PRIMARY KEY,
		workspace_id TEXT NOT NULL,
		resource_id TEXT NOT NULL,
		action TEXT NOT NULL,
		actor TEXT NOT NULL,
		detail TEXT,
		occurred_at DATETIME NOT NULL
	);`

	_, err = db.Exec(vaultAccessLogsQuery)
	if err != nil {
		return err
	}

	chaosExperimentsQuery := `
	CREATE TABLE IF NOT EXISTS chaos_experiments (
		id TEXT PRIMARY KEY,
		workspace_id TEXT NOT NULL,
		name TEXT NOT NULL,
		target_service TEXT NOT NULL,
		environment TEXT NOT NULL DEFAULT 'staging',
		fault_type TEXT NOT NULL DEFAULT 'latency_injection',
		blast_radius_pct REAL NOT NULL DEFAULT 10,
		steady_state_hypothesis TEXT,
		abort_condition TEXT,
		duration_seconds INTEGER NOT NULL DEFAULT 300,
		status TEXT NOT NULL DEFAULT 'draft',
		resilience_score REAL NOT NULL DEFAULT 0,
		findings TEXT,
		owner TEXT,
		started_at DATETIME,
		completed_at DATETIME,
		created_at DATETIME NOT NULL,
		updated_at DATETIME NOT NULL
	);`

	_, err = db.Exec(chaosExperimentsQuery)
	if err != nil {
		return err
	}

	chaosGameDaysQuery := `
	CREATE TABLE IF NOT EXISTS chaos_gamedays (
		id TEXT PRIMARY KEY,
		workspace_id TEXT NOT NULL,
		title TEXT NOT NULL,
		scenario TEXT NOT NULL,
		lead TEXT,
		scheduled_for DATETIME NOT NULL,
		status TEXT NOT NULL DEFAULT 'planned',
		mttr_minutes REAL NOT NULL DEFAULT 0,
		findings_summary TEXT,
		completed_at DATETIME,
		created_at DATETIME NOT NULL,
		updated_at DATETIME NOT NULL
	);`

	_, err = db.Exec(chaosGameDaysQuery)
	if err != nil {
		return err
	}

	obsSLOsQuery := `
	CREATE TABLE IF NOT EXISTS obs_slos (
		id TEXT PRIMARY KEY,
		workspace_id TEXT NOT NULL,
		code TEXT NOT NULL,
		name TEXT NOT NULL,
		service_name TEXT NOT NULL,
		sli_type TEXT NOT NULL DEFAULT 'availability',
		target_pct REAL NOT NULL DEFAULT 99.9,
		window_days INTEGER NOT NULL DEFAULT 30,
		error_budget_total_minutes REAL NOT NULL DEFAULT 43.2,
		error_budget_remaining_pct REAL NOT NULL DEFAULT 100,
		burn_rate REAL NOT NULL DEFAULT 0,
		status TEXT NOT NULL DEFAULT 'healthy',
		owner TEXT,
		created_at DATETIME NOT NULL,
		updated_at DATETIME NOT NULL
	);`

	_, err = db.Exec(obsSLOsQuery)
	if err != nil {
		return err
	}

	obsPipelinesQuery := `
	CREATE TABLE IF NOT EXISTS obs_pipelines (
		id TEXT PRIMARY KEY,
		workspace_id TEXT NOT NULL,
		code TEXT NOT NULL,
		name TEXT NOT NULL,
		signal_type TEXT NOT NULL DEFAULT 'metrics',
		source TEXT NOT NULL,
		destination TEXT NOT NULL,
		sampling_rate_pct REAL NOT NULL DEFAULT 100,
		retention_days INTEGER NOT NULL DEFAULT 30,
		ingest_gb_per_day REAL NOT NULL DEFAULT 0,
		status TEXT NOT NULL DEFAULT 'active',
		owner TEXT,
		created_at DATETIME NOT NULL,
		updated_at DATETIME NOT NULL
	);`

	_, err = db.Exec(obsPipelinesQuery)
	if err != nil {
		return err
	}

	obsAlertRulesQuery := `
	CREATE TABLE IF NOT EXISTS obs_alert_rules (
		id TEXT PRIMARY KEY,
		workspace_id TEXT NOT NULL,
		slo_id TEXT,
		name TEXT NOT NULL,
		severity TEXT NOT NULL DEFAULT 'warning',
		condition_expr TEXT NOT NULL,
		for_duration_seconds INTEGER NOT NULL DEFAULT 300,
		burn_rate_threshold REAL NOT NULL DEFAULT 2.0,
		routing_channel TEXT,
		enabled INTEGER NOT NULL DEFAULT 1,
		firing_count INTEGER NOT NULL DEFAULT 0,
		last_fired_at DATETIME,
		created_at DATETIME NOT NULL,
		updated_at DATETIME NOT NULL
	);`

	_, err = db.Exec(obsAlertRulesQuery)
	if err != nil {
		return err
	}

	obsSyntheticProbesQuery := `
	CREATE TABLE IF NOT EXISTS obs_synthetic_probes (
		id TEXT PRIMARY KEY,
		workspace_id TEXT NOT NULL,
		name TEXT NOT NULL,
		probe_type TEXT NOT NULL DEFAULT 'http',
		target_url TEXT NOT NULL,
		regions TEXT NOT NULL DEFAULT 'us-east-1,eu-west-1',
		interval_seconds INTEGER NOT NULL DEFAULT 60,
		timeout_ms INTEGER NOT NULL DEFAULT 5000,
		uptime_pct REAL NOT NULL DEFAULT 100,
		last_latency_ms REAL NOT NULL DEFAULT 0,
		status TEXT NOT NULL DEFAULT 'passing',
		last_checked_at DATETIME,
		created_at DATETIME NOT NULL,
		updated_at DATETIME NOT NULL
	);`

	_, err = db.Exec(obsSyntheticProbesQuery)
	if err != nil {
		return err
	}

	obsTraceAnomaliesQuery := `
	CREATE TABLE IF NOT EXISTS obs_trace_anomalies (
		id TEXT PRIMARY KEY,
		workspace_id TEXT NOT NULL,
		service_name TEXT NOT NULL,
		operation_name TEXT NOT NULL,
		anomaly_type TEXT NOT NULL DEFAULT 'latency_spike',
		p99_ms REAL NOT NULL DEFAULT 0,
		baseline_p99_ms REAL NOT NULL DEFAULT 0,
		trace_id TEXT,
		status TEXT NOT NULL DEFAULT 'open',
		resolution TEXT,
		detected_at DATETIME NOT NULL,
		resolved_at DATETIME,
		updated_at DATETIME NOT NULL
	);`

	_, err = db.Exec(obsTraceAnomaliesQuery)
	if err != nil {
		return err
	}

	idpComponentsQuery := `
	CREATE TABLE IF NOT EXISTS idp_components (
		id TEXT PRIMARY KEY,
		workspace_id TEXT NOT NULL,
		code TEXT NOT NULL,
		name TEXT NOT NULL,
		description TEXT,
		component_type TEXT NOT NULL DEFAULT 'microservice',
		lifecycle TEXT NOT NULL DEFAULT 'production',
		tier TEXT NOT NULL DEFAULT 'tier_2',
		owner_team TEXT NOT NULL,
		repo_url TEXT,
		language TEXT,
		maturity_score REAL NOT NULL DEFAULT 0,
		created_at DATETIME NOT NULL,
		updated_at DATETIME NOT NULL
	);`

	_, err = db.Exec(idpComponentsQuery)
	if err != nil {
		return err
	}

	idpTemplatesQuery := `
	CREATE TABLE IF NOT EXISTS idp_templates (
		id TEXT PRIMARY KEY,
		workspace_id TEXT NOT NULL,
		code TEXT NOT NULL,
		name TEXT NOT NULL,
		category TEXT NOT NULL DEFAULT 'backend_service',
		tech_stack TEXT NOT NULL,
		version TEXT NOT NULL DEFAULT '1.0.0',
		usage_count INTEGER NOT NULL DEFAULT 0,
		status TEXT NOT NULL DEFAULT 'published',
		maintainer_team TEXT,
		created_at DATETIME NOT NULL,
		updated_at DATETIME NOT NULL
	);`

	_, err = db.Exec(idpTemplatesQuery)
	if err != nil {
		return err
	}

	idpScaffoldRunsQuery := `
	CREATE TABLE IF NOT EXISTS idp_scaffold_runs (
		id TEXT PRIMARY KEY,
		workspace_id TEXT NOT NULL,
		template_id TEXT NOT NULL,
		component_name TEXT NOT NULL,
		requested_by TEXT,
		target_repo TEXT,
		status TEXT NOT NULL DEFAULT 'queued',
		duration_seconds INTEGER NOT NULL DEFAULT 0,
		completed_at DATETIME,
		created_at DATETIME NOT NULL,
		updated_at DATETIME NOT NULL,
		FOREIGN KEY (template_id) REFERENCES idp_templates(id) ON DELETE CASCADE
	);`

	_, err = db.Exec(idpScaffoldRunsQuery)
	if err != nil {
		return err
	}

	idpTechDocsQuery := `
	CREATE TABLE IF NOT EXISTS idp_techdocs (
		id TEXT PRIMARY KEY,
		workspace_id TEXT NOT NULL,
		component_id TEXT NOT NULL,
		title TEXT NOT NULL,
		repo_path TEXT NOT NULL DEFAULT 'docs/',
		coverage_pct REAL NOT NULL DEFAULT 0,
		status TEXT NOT NULL DEFAULT 'fresh',
		last_published_at DATETIME,
		created_at DATETIME NOT NULL,
		updated_at DATETIME NOT NULL,
		FOREIGN KEY (component_id) REFERENCES idp_components(id) ON DELETE CASCADE
	);`

	_, err = db.Exec(idpTechDocsQuery)
	if err != nil {
		return err
	}

	idpScorecardsQuery := `
	CREATE TABLE IF NOT EXISTS idp_scorecards (
		id TEXT PRIMARY KEY,
		workspace_id TEXT NOT NULL,
		component_id TEXT NOT NULL,
		category TEXT NOT NULL DEFAULT 'reliability',
		check_name TEXT NOT NULL,
		score REAL NOT NULL DEFAULT 0,
		status TEXT NOT NULL DEFAULT 'pass',
		details TEXT,
		evaluated_at DATETIME NOT NULL,
		FOREIGN KEY (component_id) REFERENCES idp_components(id) ON DELETE CASCADE
	);`

	_, err = db.Exec(idpScorecardsQuery)
	if err != nil {
		return err
	}

	scArtifactsQuery := `
	CREATE TABLE IF NOT EXISTS sc_artifacts (
		id TEXT PRIMARY KEY,
		workspace_id TEXT NOT NULL,
		code TEXT NOT NULL,
		name TEXT NOT NULL,
		version TEXT NOT NULL,
		artifact_type TEXT NOT NULL DEFAULT 'container_image',
		digest_sha256 TEXT NOT NULL,
		registry_url TEXT,
		signed INTEGER NOT NULL DEFAULT 0,
		slsa_level INTEGER NOT NULL DEFAULT 0,
		status TEXT NOT NULL DEFAULT 'verified',
		owner TEXT,
		created_at DATETIME NOT NULL,
		updated_at DATETIME NOT NULL
	);`

	_, err = db.Exec(scArtifactsQuery)
	if err != nil {
		return err
	}

	scSBOMsQuery := `
	CREATE TABLE IF NOT EXISTS sc_sboms (
		id TEXT PRIMARY KEY,
		workspace_id TEXT NOT NULL,
		artifact_id TEXT NOT NULL,
		format TEXT NOT NULL DEFAULT 'cyclonedx',
		spec_version TEXT NOT NULL DEFAULT '1.5',
		package_count INTEGER NOT NULL DEFAULT 0,
		license_risk_count INTEGER NOT NULL DEFAULT 0,
		generated_by TEXT,
		generated_at DATETIME NOT NULL,
		FOREIGN KEY (artifact_id) REFERENCES sc_artifacts(id) ON DELETE CASCADE
	);`

	_, err = db.Exec(scSBOMsQuery)
	if err != nil {
		return err
	}

	scAttestationsQuery := `
	CREATE TABLE IF NOT EXISTS sc_attestations (
		id TEXT PRIMARY KEY,
		workspace_id TEXT NOT NULL,
		artifact_id TEXT NOT NULL,
		builder_id TEXT NOT NULL,
		source_repo TEXT,
		source_commit TEXT,
		predicate_type TEXT NOT NULL DEFAULT 'slsa_v1',
		verified INTEGER NOT NULL DEFAULT 0,
		verified_at DATETIME,
		created_at DATETIME NOT NULL,
		FOREIGN KEY (artifact_id) REFERENCES sc_artifacts(id) ON DELETE CASCADE
	);`

	_, err = db.Exec(scAttestationsQuery)
	if err != nil {
		return err
	}

	scPoliciesQuery := `
	CREATE TABLE IF NOT EXISTS sc_policies (
		id TEXT PRIMARY KEY,
		workspace_id TEXT NOT NULL,
		name TEXT NOT NULL,
		policy_type TEXT NOT NULL DEFAULT 'require_signature',
		rule_expr TEXT NOT NULL,
		enforcement TEXT NOT NULL DEFAULT 'warn',
		enabled INTEGER NOT NULL DEFAULT 1,
		created_at DATETIME NOT NULL,
		updated_at DATETIME NOT NULL
	);`

	_, err = db.Exec(scPoliciesQuery)
	if err != nil {
		return err
	}

	scViolationsQuery := `
	CREATE TABLE IF NOT EXISTS sc_violations (
		id TEXT PRIMARY KEY,
		workspace_id TEXT NOT NULL,
		artifact_id TEXT NOT NULL,
		policy_id TEXT,
		severity TEXT NOT NULL DEFAULT 'high',
		package_name TEXT,
		description TEXT NOT NULL,
		status TEXT NOT NULL DEFAULT 'open',
		resolution TEXT,
		detected_at DATETIME NOT NULL,
		resolved_at DATETIME,
		updated_at DATETIME NOT NULL,
		FOREIGN KEY (artifact_id) REFERENCES sc_artifacts(id) ON DELETE CASCADE
	);`

	_, err = db.Exec(scViolationsQuery)
	if err != nil {
		return err
	}

	drFailoverPlansQuery := `
	CREATE TABLE IF NOT EXISTS dr_failover_plans (
		id TEXT PRIMARY KEY,
		workspace_id TEXT NOT NULL,
		code TEXT NOT NULL,
		name TEXT NOT NULL,
		service_name TEXT NOT NULL,
		tier TEXT NOT NULL DEFAULT 'business_critical',
		primary_region TEXT NOT NULL,
		failover_region TEXT NOT NULL,
		rpo_minutes INTEGER NOT NULL DEFAULT 15,
		rto_minutes INTEGER NOT NULL DEFAULT 60,
		replication_mode TEXT NOT NULL DEFAULT 'asynchronous',
		status TEXT NOT NULL DEFAULT 'ready',
		last_tested_at DATETIME,
		owner TEXT,
		created_at DATETIME NOT NULL,
		updated_at DATETIME NOT NULL
	);`

	_, err = db.Exec(drFailoverPlansQuery)
	if err != nil {
		return err
	}

	drBackupsQuery := `
	CREATE TABLE IF NOT EXISTS dr_backups (
		id TEXT PRIMARY KEY,
		workspace_id TEXT NOT NULL,
		plan_id TEXT NOT NULL,
		storage_vault TEXT NOT NULL,
		backup_type TEXT NOT NULL DEFAULT 'full',
		size_gb REAL NOT NULL DEFAULT 0,
		encrypted INTEGER NOT NULL DEFAULT 1,
		immutable INTEGER NOT NULL DEFAULT 0,
		checksum_sha256 TEXT NOT NULL,
		status TEXT NOT NULL DEFAULT 'completed',
		verified_at DATETIME,
		created_at DATETIME NOT NULL,
		FOREIGN KEY (plan_id) REFERENCES dr_failover_plans(id) ON DELETE CASCADE
	);`

	_, err = db.Exec(drBackupsQuery)
	if err != nil {
		return err
	}

	drDrillsQuery := `
	CREATE TABLE IF NOT EXISTS dr_drills (
		id TEXT PRIMARY KEY,
		workspace_id TEXT NOT NULL,
		plan_id TEXT NOT NULL,
		drill_type TEXT NOT NULL DEFAULT 'partial_failover',
		achieved_rpo_minutes INTEGER NOT NULL DEFAULT 0,
		achieved_rto_minutes INTEGER NOT NULL DEFAULT 0,
		rpo_met INTEGER NOT NULL DEFAULT 0,
		rto_met INTEGER NOT NULL DEFAULT 0,
		status TEXT NOT NULL DEFAULT 'running',
		findings TEXT,
		started_at DATETIME NOT NULL,
		completed_at DATETIME,
		created_at DATETIME NOT NULL,
		FOREIGN KEY (plan_id) REFERENCES dr_failover_plans(id) ON DELETE CASCADE
	);`

	_, err = db.Exec(drDrillsQuery)
	if err != nil {
		return err
	}

	drReplicationAlertsQuery := `
	CREATE TABLE IF NOT EXISTS dr_replication_alerts (
		id TEXT PRIMARY KEY,
		workspace_id TEXT NOT NULL,
		plan_id TEXT NOT NULL,
		lag_seconds INTEGER NOT NULL DEFAULT 0,
		threshold_seconds INTEGER NOT NULL DEFAULT 60,
		severity TEXT NOT NULL DEFAULT 'warning',
		status TEXT NOT NULL DEFAULT 'open',
		resolution TEXT,
		detected_at DATETIME NOT NULL,
		resolved_at DATETIME,
		FOREIGN KEY (plan_id) REFERENCES dr_failover_plans(id) ON DELETE CASCADE
	);`

	_, err = db.Exec(drReplicationAlertsQuery)
	if err != nil {
		return err
	}

	billingPlansQuery := `
	CREATE TABLE IF NOT EXISTS billing_plans (
		id TEXT PRIMARY KEY,
		workspace_id TEXT NOT NULL,
		code TEXT NOT NULL,
		name TEXT NOT NULL,
		tier TEXT NOT NULL DEFAULT 'starter',
		monthly_price_cents INTEGER NOT NULL DEFAULT 0,
		annual_price_cents INTEGER NOT NULL DEFAULT 0,
		currency TEXT NOT NULL DEFAULT 'USD',
		included_seats INTEGER NOT NULL DEFAULT 5,
		api_quota_monthly INTEGER NOT NULL DEFAULT 100000,
		status TEXT NOT NULL DEFAULT 'active',
		created_at DATETIME NOT NULL,
		updated_at DATETIME NOT NULL
	);`

	_, err = db.Exec(billingPlansQuery)
	if err != nil {
		return err
	}

	billingSubscriptionsQuery := `
	CREATE TABLE IF NOT EXISTS billing_subscriptions (
		id TEXT PRIMARY KEY,
		workspace_id TEXT NOT NULL,
		plan_id TEXT NOT NULL,
		tenant_id TEXT NOT NULL,
		billing_cycle TEXT NOT NULL DEFAULT 'monthly',
		seats_allocated INTEGER NOT NULL DEFAULT 1,
		status TEXT NOT NULL DEFAULT 'active',
		current_period_start DATETIME NOT NULL,
		current_period_end DATETIME NOT NULL,
		canceled_at DATETIME,
		created_at DATETIME NOT NULL,
		updated_at DATETIME NOT NULL,
		FOREIGN KEY (plan_id) REFERENCES billing_plans(id) ON DELETE RESTRICT
	);`

	_, err = db.Exec(billingSubscriptionsQuery)
	if err != nil {
		return err
	}

	billingUsageEventsQuery := `
	CREATE TABLE IF NOT EXISTS billing_usage_events (
		id TEXT PRIMARY KEY,
		workspace_id TEXT NOT NULL,
		subscription_id TEXT NOT NULL,
		tenant_id TEXT NOT NULL,
		metric_key TEXT NOT NULL,
		quantity REAL NOT NULL DEFAULT 0,
		unit_price_cents REAL NOT NULL DEFAULT 0,
		idempotency_key TEXT NOT NULL UNIQUE,
		recorded_at DATETIME NOT NULL,
		FOREIGN KEY (subscription_id) REFERENCES billing_subscriptions(id) ON DELETE CASCADE
	);`

	_, err = db.Exec(billingUsageEventsQuery)
	if err != nil {
		return err
	}

	billingEntitlementsQuery := `
	CREATE TABLE IF NOT EXISTS billing_entitlements (
		id TEXT PRIMARY KEY,
		workspace_id TEXT NOT NULL,
		subscription_id TEXT NOT NULL,
		feature_key TEXT NOT NULL,
		limit_value INTEGER NOT NULL DEFAULT 0,
		used_value INTEGER NOT NULL DEFAULT 0,
		enabled INTEGER NOT NULL DEFAULT 1,
		created_at DATETIME NOT NULL,
		updated_at DATETIME NOT NULL,
		UNIQUE(subscription_id, feature_key),
		FOREIGN KEY (subscription_id) REFERENCES billing_subscriptions(id) ON DELETE CASCADE
	);`

	_, err = db.Exec(billingEntitlementsQuery)
	if err != nil {
		return err
	}

	billingAdjustmentsQuery := `
	CREATE TABLE IF NOT EXISTS billing_adjustments (
		id TEXT PRIMARY KEY,
		workspace_id TEXT NOT NULL,
		subscription_id TEXT NOT NULL,
		adjustment_type TEXT NOT NULL DEFAULT 'promo_credit',
		amount_cents INTEGER NOT NULL DEFAULT 0,
		reason TEXT NOT NULL,
		applied_by TEXT,
		applied_at DATETIME NOT NULL,
		FOREIGN KEY (subscription_id) REFERENCES billing_subscriptions(id) ON DELETE CASCADE
	);`

	_, err = db.Exec(billingAdjustmentsQuery)
	if err != nil {
		return err
	}

	postmortemsQuery := `
	CREATE TABLE IF NOT EXISTS postmortems (
		id TEXT PRIMARY KEY,
		workspace_id TEXT NOT NULL,
		code TEXT NOT NULL,
		incident_ref TEXT,
		title TEXT NOT NULL,
		severity TEXT NOT NULL DEFAULT 'sev2',
		impact_summary TEXT,
		root_cause TEXT NOT NULL,
		contributing_factors TEXT,
		detection_minutes REAL NOT NULL DEFAULT 0,
		mitigation_minutes REAL NOT NULL DEFAULT 0,
		customer_impact_minutes REAL NOT NULL DEFAULT 0,
		status TEXT NOT NULL DEFAULT 'draft',
		author TEXT,
		published_at DATETIME,
		created_at DATETIME NOT NULL,
		updated_at DATETIME NOT NULL
	);`

	_, err = db.Exec(postmortemsQuery)
	if err != nil {
		return err
	}

	postmortemActionsQuery := `
	CREATE TABLE IF NOT EXISTS postmortem_action_items (
		id TEXT PRIMARY KEY,
		workspace_id TEXT NOT NULL,
		postmortem_id TEXT NOT NULL,
		title TEXT NOT NULL,
		category TEXT NOT NULL DEFAULT 'prevention',
		priority TEXT NOT NULL DEFAULT 'p1',
		owner TEXT,
		status TEXT NOT NULL DEFAULT 'open',
		due_date DATETIME,
		completed_at DATETIME,
		created_at DATETIME NOT NULL,
		updated_at DATETIME NOT NULL,
		FOREIGN KEY (postmortem_id) REFERENCES postmortems(id) ON DELETE CASCADE
	);`

	_, err = db.Exec(postmortemActionsQuery)
	if err != nil {
		return err
	}

	opsRunbooksQuery := `
	CREATE TABLE IF NOT EXISTS ops_runbooks (
		id TEXT PRIMARY KEY,
		workspace_id TEXT NOT NULL,
		code TEXT NOT NULL,
		title TEXT NOT NULL,
		category TEXT NOT NULL DEFAULT 'incident_response',
		service_name TEXT NOT NULL,
		automation_level TEXT NOT NULL DEFAULT 'semi_automated',
		estimated_minutes INTEGER NOT NULL DEFAULT 15,
		steps_markdown TEXT,
		status TEXT NOT NULL DEFAULT 'active',
		owner TEXT,
		execution_count INTEGER NOT NULL DEFAULT 0,
		created_at DATETIME NOT NULL,
		updated_at DATETIME NOT NULL
	);`

	_, err = db.Exec(opsRunbooksQuery)
	if err != nil {
		return err
	}

	opsRunbookExecutionsQuery := `
	CREATE TABLE IF NOT EXISTS ops_runbook_executions (
		id TEXT PRIMARY KEY,
		workspace_id TEXT NOT NULL,
		runbook_id TEXT NOT NULL,
		triggered_by TEXT,
		trigger_source TEXT NOT NULL DEFAULT 'manual',
		environment TEXT NOT NULL DEFAULT 'prod',
		status TEXT NOT NULL DEFAULT 'running',
		duration_seconds INTEGER NOT NULL DEFAULT 0,
		output_summary TEXT,
		started_at DATETIME NOT NULL,
		completed_at DATETIME,
		FOREIGN KEY (runbook_id) REFERENCES ops_runbooks(id) ON DELETE CASCADE
	);`

	_, err = db.Exec(opsRunbookExecutionsQuery)
	if err != nil {
		return err
	}

	opsRunbookStepsQuery := `
	CREATE TABLE IF NOT EXISTS ops_runbook_steps (
		id TEXT PRIMARY KEY,
		workspace_id TEXT NOT NULL,
		runbook_id TEXT NOT NULL,
		step_order INTEGER NOT NULL DEFAULT 1,
		title TEXT NOT NULL,
		step_type TEXT NOT NULL DEFAULT 'shell',
		command_or_url TEXT,
		timeout_seconds INTEGER NOT NULL DEFAULT 120,
		continue_on_error INTEGER NOT NULL DEFAULT 0,
		created_at DATETIME NOT NULL,
		FOREIGN KEY (runbook_id) REFERENCES ops_runbooks(id) ON DELETE CASCADE
	);`

	_, err = db.Exec(opsRunbookStepsQuery)
	if err != nil {
		return err
	}

	opsRunbookSchedulesQuery := `
	CREATE TABLE IF NOT EXISTS ops_runbook_schedules (
		id TEXT PRIMARY KEY,
		workspace_id TEXT NOT NULL,
		runbook_id TEXT NOT NULL,
		cron_expr TEXT NOT NULL,
		environment TEXT NOT NULL DEFAULT 'prod',
		enabled INTEGER NOT NULL DEFAULT 1,
		last_run_at DATETIME,
		next_run_at DATETIME,
		created_by TEXT,
		created_at DATETIME NOT NULL,
		updated_at DATETIME NOT NULL,
		FOREIGN KEY (runbook_id) REFERENCES ops_runbooks(id) ON DELETE CASCADE
	);`

	_, err = db.Exec(opsRunbookSchedulesQuery)
	if err != nil {
		return err
	}

	opsRunbookApprovalsQuery := `
	CREATE TABLE IF NOT EXISTS ops_runbook_approvals (
		id TEXT PRIMARY KEY,
		workspace_id TEXT NOT NULL,
		execution_id TEXT NOT NULL,
		requested_by TEXT,
		approver TEXT,
		status TEXT NOT NULL DEFAULT 'pending',
		comment TEXT,
		decided_at DATETIME,
		created_at DATETIME NOT NULL,
		FOREIGN KEY (execution_id) REFERENCES ops_runbook_executions(id) ON DELETE CASCADE
	);`

	_, err = db.Exec(opsRunbookApprovalsQuery)
	if err != nil {
		return err
	}

	dataPipelinesQuery := `
	CREATE TABLE IF NOT EXISTS data_pipelines (
		id TEXT PRIMARY KEY,
		workspace_id TEXT NOT NULL,
		code TEXT NOT NULL,
		name TEXT NOT NULL,
		engine TEXT NOT NULL,
		source_system TEXT NOT NULL,
		target_system TEXT NOT NULL,
		schedule_cron TEXT,
		owner TEXT,
		sla_commit_mins INTEGER NOT NULL DEFAULT 60,
		status TEXT NOT NULL DEFAULT 'active',
		run_count INTEGER NOT NULL DEFAULT 0,
		created_at DATETIME NOT NULL,
		updated_at DATETIME NOT NULL
	);`

	_, err = db.Exec(dataPipelinesQuery)
	if err != nil {
		return err
	}

	dataPipelineRunsQuery := `
	CREATE TABLE IF NOT EXISTS data_pipeline_runs (
		id TEXT PRIMARY KEY,
		workspace_id TEXT NOT NULL,
		pipeline_id TEXT NOT NULL,
		triggered_by TEXT,
		trigger_type TEXT NOT NULL DEFAULT 'scheduled',
		status TEXT NOT NULL DEFAULT 'running',
		rows_processed INTEGER NOT NULL DEFAULT 0,
		bytes_processed INTEGER NOT NULL DEFAULT 0,
		duration_seconds INTEGER NOT NULL DEFAULT 0,
		error_message TEXT,
		started_at DATETIME NOT NULL,
		completed_at DATETIME,
		FOREIGN KEY (pipeline_id) REFERENCES data_pipelines(id) ON DELETE CASCADE
	);`

	_, err = db.Exec(dataPipelineRunsQuery)
	if err != nil {
		return err
	}

	dataPipelineQualityQuery := `
	CREATE TABLE IF NOT EXISTS data_pipeline_quality_checks (
		id TEXT PRIMARY KEY,
		workspace_id TEXT NOT NULL,
		pipeline_id TEXT NOT NULL,
		run_id TEXT,
		check_name TEXT NOT NULL,
		dimension TEXT NOT NULL DEFAULT 'completeness',
		status TEXT NOT NULL DEFAULT 'passed',
		failed_rows INTEGER NOT NULL DEFAULT 0,
		details TEXT,
		evaluated_at DATETIME NOT NULL,
		FOREIGN KEY (pipeline_id) REFERENCES data_pipelines(id) ON DELETE CASCADE
	);`

	_, err = db.Exec(dataPipelineQualityQuery)
	if err != nil {
		return err
	}

	dataPipelineContractsQuery := `
	CREATE TABLE IF NOT EXISTS data_pipeline_schema_contracts (
		id TEXT PRIMARY KEY,
		workspace_id TEXT NOT NULL,
		pipeline_id TEXT NOT NULL,
		dataset_name TEXT NOT NULL,
		version TEXT NOT NULL,
		format TEXT NOT NULL DEFAULT 'avro',
		compatibility TEXT NOT NULL DEFAULT 'backward',
		breaking_detected BOOLEAN NOT NULL DEFAULT 0,
		owner TEXT,
		created_at DATETIME NOT NULL,
		updated_at DATETIME NOT NULL,
		FOREIGN KEY (pipeline_id) REFERENCES data_pipelines(id) ON DELETE CASCADE
	);`

	_, err = db.Exec(dataPipelineContractsQuery)
	if err != nil {
		return err
	}

	mlopsModelsQuery := `
	CREATE TABLE IF NOT EXISTS mlops_models (
		id TEXT PRIMARY KEY,
		workspace_id TEXT NOT NULL,
		code TEXT NOT NULL,
		name TEXT NOT NULL,
		framework TEXT NOT NULL,
		task_type TEXT NOT NULL,
		owner TEXT,
		description TEXT,
		latest_version TEXT,
		version_count INTEGER NOT NULL DEFAULT 0,
		created_at DATETIME NOT NULL,
		updated_at DATETIME NOT NULL
	);`

	_, err = db.Exec(mlopsModelsQuery)
	if err != nil {
		return err
	}

	mlopsVersionsQuery := `
	CREATE TABLE IF NOT EXISTS mlops_model_versions (
		id TEXT PRIMARY KEY,
		workspace_id TEXT NOT NULL,
		model_id TEXT NOT NULL,
		version TEXT NOT NULL,
		stage TEXT NOT NULL DEFAULT 'development',
		artifact_uri TEXT NOT NULL,
		param_count_m REAL NOT NULL DEFAULT 0,
		created_by TEXT,
		created_at DATETIME NOT NULL,
		FOREIGN KEY (model_id) REFERENCES mlops_models(id) ON DELETE CASCADE
	);`

	_, err = db.Exec(mlopsVersionsQuery)
	if err != nil {
		return err
	}

	mlopsEndpointsQuery := `
	CREATE TABLE IF NOT EXISTS mlops_inference_endpoints (
		id TEXT PRIMARY KEY,
		workspace_id TEXT NOT NULL,
		model_id TEXT NOT NULL,
		version TEXT NOT NULL,
		name TEXT NOT NULL,
		environment TEXT NOT NULL DEFAULT 'prod',
		accelerator TEXT NOT NULL DEFAULT 'gpu-t4',
		replicas INTEGER NOT NULL DEFAULT 1,
		p95_latency_ms REAL NOT NULL DEFAULT 0,
		status TEXT NOT NULL DEFAULT 'healthy',
		created_at DATETIME NOT NULL,
		updated_at DATETIME NOT NULL,
		FOREIGN KEY (model_id) REFERENCES mlops_models(id) ON DELETE CASCADE
	);`

	_, err = db.Exec(mlopsEndpointsQuery)
	if err != nil {
		return err
	}

	mlopsBenchmarksQuery := `
	CREATE TABLE IF NOT EXISTS mlops_eval_benchmarks (
		id TEXT PRIMARY KEY,
		workspace_id TEXT NOT NULL,
		model_id TEXT NOT NULL,
		version TEXT NOT NULL,
		suite_name TEXT NOT NULL,
		metric_name TEXT NOT NULL,
		score REAL NOT NULL DEFAULT 0,
		threshold REAL NOT NULL DEFAULT 0,
		passed BOOLEAN NOT NULL DEFAULT 0,
		evaluated_at DATETIME NOT NULL,
		FOREIGN KEY (model_id) REFERENCES mlops_models(id) ON DELETE CASCADE
	);`

	_, err = db.Exec(mlopsBenchmarksQuery)
	if err != nil {
		return err
	}

	iamRolesQuery := `
	CREATE TABLE IF NOT EXISTS iam_roles (
		id TEXT PRIMARY KEY,
		workspace_id TEXT NOT NULL,
		code TEXT NOT NULL,
		name TEXT NOT NULL,
		description TEXT,
		risk_tier TEXT NOT NULL DEFAULT 'medium',
		requires_mfa BOOLEAN NOT NULL DEFAULT 1,
		max_session_hr INTEGER NOT NULL DEFAULT 8,
		owner TEXT,
		grant_count INTEGER NOT NULL DEFAULT 0,
		created_at DATETIME NOT NULL,
		updated_at DATETIME NOT NULL
	);`

	_, err = db.Exec(iamRolesQuery)
	if err != nil {
		return err
	}

	iamPoliciesQuery := `
	CREATE TABLE IF NOT EXISTS iam_policies (
		id TEXT PRIMARY KEY,
		workspace_id TEXT NOT NULL,
		role_id TEXT NOT NULL,
		name TEXT NOT NULL,
		effect TEXT NOT NULL DEFAULT 'allow',
		resource TEXT NOT NULL,
		action TEXT NOT NULL,
		condition TEXT,
		created_at DATETIME NOT NULL,
		FOREIGN KEY (role_id) REFERENCES iam_roles(id) ON DELETE CASCADE
	);`

	_, err = db.Exec(iamPoliciesQuery)
	if err != nil {
		return err
	}

	iamAccessGrantsQuery := `
	CREATE TABLE IF NOT EXISTS iam_access_grants (
		id TEXT PRIMARY KEY,
		workspace_id TEXT NOT NULL,
		role_id TEXT NOT NULL,
		principal TEXT NOT NULL,
		granted_by TEXT,
		reason TEXT,
		status TEXT NOT NULL DEFAULT 'active',
		expires_at DATETIME,
		granted_at DATETIME NOT NULL,
		revoked_at DATETIME,
		FOREIGN KEY (role_id) REFERENCES iam_roles(id) ON DELETE CASCADE
	);`

	_, err = db.Exec(iamAccessGrantsQuery)
	if err != nil {
		return err
	}

	iamAccessReviewsQuery := `
	CREATE TABLE IF NOT EXISTS iam_access_reviews (
		id TEXT PRIMARY KEY,
		workspace_id TEXT NOT NULL,
		grant_id TEXT NOT NULL,
		reviewer TEXT NOT NULL,
		status TEXT NOT NULL DEFAULT 'pending',
		notes TEXT,
		reviewed_at DATETIME,
		created_at DATETIME NOT NULL,
		FOREIGN KEY (grant_id) REFERENCES iam_access_grants(id) ON DELETE CASCADE
	);`

	_, err = db.Exec(iamAccessReviewsQuery)
	if err != nil {
		return err
	}

	iamPrivilegedSessionsQuery := `
	CREATE TABLE IF NOT EXISTS iam_privileged_sessions (
		id TEXT PRIMARY KEY,
		workspace_id TEXT NOT NULL,
		role_id TEXT NOT NULL,
		principal TEXT NOT NULL,
		justification TEXT NOT NULL,
		ticket_ref TEXT,
		mfa_verified BOOLEAN NOT NULL DEFAULT 0,
		status TEXT NOT NULL DEFAULT 'active',
		started_at DATETIME NOT NULL,
		expires_at DATETIME NOT NULL,
		ended_at DATETIME,
		FOREIGN KEY (role_id) REFERENCES iam_roles(id) ON DELETE CASCADE
	);`

	_, err = db.Exec(iamPrivilegedSessionsQuery)
	if err != nil {
		return err
	}

	meshNodesQuery := `
	CREATE TABLE IF NOT EXISTS mesh_nodes (
		id TEXT PRIMARY KEY,
		workspace_id TEXT NOT NULL,
		code TEXT NOT NULL,
		service_name TEXT NOT NULL,
		namespace TEXT NOT NULL DEFAULT 'default',
		region TEXT NOT NULL DEFAULT 'us-east-1',
		protocol TEXT NOT NULL DEFAULT 'http',
		mtls_mode TEXT NOT NULL DEFAULT 'strict',
		sidecar_version TEXT NOT NULL DEFAULT '1.22.0',
		healthy BOOLEAN NOT NULL DEFAULT 1,
		owner TEXT,
		created_at DATETIME NOT NULL,
		updated_at DATETIME NOT NULL
	);`

	_, err = db.Exec(meshNodesQuery)
	if err != nil {
		return err
	}

	meshTrafficRulesQuery := `
	CREATE TABLE IF NOT EXISTS mesh_traffic_rules (
		id TEXT PRIMARY KEY,
		workspace_id TEXT NOT NULL,
		node_id TEXT NOT NULL,
		name TEXT NOT NULL,
		match_prefix TEXT NOT NULL DEFAULT '/',
		target_subset TEXT NOT NULL,
		weight_pct INTEGER NOT NULL DEFAULT 100,
		timeout_ms INTEGER NOT NULL DEFAULT 5000,
		retry_attempts INTEGER NOT NULL DEFAULT 3,
		enabled BOOLEAN NOT NULL DEFAULT 1,
		created_at DATETIME NOT NULL,
		FOREIGN KEY (node_id) REFERENCES mesh_nodes(id) ON DELETE CASCADE
	);`

	_, err = db.Exec(meshTrafficRulesQuery)
	if err != nil {
		return err
	}

	meshMTLSCertsQuery := `
	CREATE TABLE IF NOT EXISTS mesh_mtls_certs (
		id TEXT PRIMARY KEY,
		workspace_id TEXT NOT NULL,
		node_id TEXT NOT NULL,
		spiffe_id TEXT NOT NULL,
		serial_number TEXT NOT NULL,
		issuer TEXT NOT NULL,
		status TEXT NOT NULL DEFAULT 'active',
		issued_at DATETIME NOT NULL,
		expires_at DATETIME NOT NULL,
		rotated_at DATETIME,
		FOREIGN KEY (node_id) REFERENCES mesh_nodes(id) ON DELETE CASCADE
	);`

	_, err = db.Exec(meshMTLSCertsQuery)
	if err != nil {
		return err
	}

	meshCircuitBreakersQuery := `
	CREATE TABLE IF NOT EXISTS mesh_circuit_breakers (
		id TEXT PRIMARY KEY,
		workspace_id TEXT NOT NULL,
		node_id TEXT NOT NULL,
		max_connections INTEGER NOT NULL DEFAULT 100,
		max_pending_requests INTEGER NOT NULL DEFAULT 50,
		consecutive_5xx_limit INTEGER NOT NULL DEFAULT 5,
		state TEXT NOT NULL DEFAULT 'closed',
		trip_count INTEGER NOT NULL DEFAULT 0,
		last_tripped_at DATETIME,
		created_at DATETIME NOT NULL,
		updated_at DATETIME NOT NULL,
		FOREIGN KEY (node_id) REFERENCES mesh_nodes(id) ON DELETE CASCADE
	);`

	_, err = db.Exec(meshCircuitBreakersQuery)
	if err != nil {
		return err
	}

	meshCanaryRolloutsQuery := `
	CREATE TABLE IF NOT EXISTS mesh_canary_rollouts (
		id TEXT PRIMARY KEY,
		workspace_id TEXT NOT NULL,
		node_id TEXT NOT NULL,
		baseline_version TEXT NOT NULL,
		canary_version TEXT NOT NULL,
		canary_weight_pct INTEGER NOT NULL DEFAULT 10,
		error_rate_pct REAL NOT NULL DEFAULT 0,
		status TEXT NOT NULL DEFAULT 'progressing',
		started_at DATETIME NOT NULL,
		completed_at DATETIME,
		FOREIGN KEY (node_id) REFERENCES mesh_nodes(id) ON DELETE CASCADE
	);`

	_, err = db.Exec(meshCanaryRolloutsQuery)
	if err != nil {
		return err
	}

	edgeDistributionsQuery := `
	CREATE TABLE IF NOT EXISTS edge_distributions (
		id TEXT PRIMARY KEY,
		workspace_id TEXT NOT NULL,
		code TEXT NOT NULL,
		domain TEXT NOT NULL,
		origin_url TEXT NOT NULL,
		min_tls TEXT NOT NULL DEFAULT 'TLSv1.3',
		http3_enabled BOOLEAN NOT NULL DEFAULT 1,
		cache_hit_ratio REAL NOT NULL DEFAULT 0,
		status TEXT NOT NULL DEFAULT 'deployed',
		owner TEXT,
		created_at DATETIME NOT NULL,
		updated_at DATETIME NOT NULL
	);`

	_, err = db.Exec(edgeDistributionsQuery)
	if err != nil {
		return err
	}

	edgeCacheRulesQuery := `
	CREATE TABLE IF NOT EXISTS edge_cache_rules (
		id TEXT PRIMARY KEY,
		workspace_id TEXT NOT NULL,
		distribution_id TEXT NOT NULL,
		path_pattern TEXT NOT NULL,
		ttl_seconds INTEGER NOT NULL DEFAULT 3600,
		stale_while_revalidate_sec INTEGER NOT NULL DEFAULT 60,
		brotli_enabled BOOLEAN NOT NULL DEFAULT 1,
		bypass_on_cookie BOOLEAN NOT NULL DEFAULT 0,
		created_at DATETIME NOT NULL,
		FOREIGN KEY (distribution_id) REFERENCES edge_distributions(id) ON DELETE CASCADE
	);`

	_, err = db.Exec(edgeCacheRulesQuery)
	if err != nil {
		return err
	}

	edgeWAFPoliciesQuery := `
	CREATE TABLE IF NOT EXISTS edge_waf_policies (
		id TEXT PRIMARY KEY,
		workspace_id TEXT NOT NULL,
		distribution_id TEXT NOT NULL,
		name TEXT NOT NULL,
		rule_expr TEXT NOT NULL,
		action TEXT NOT NULL DEFAULT 'block',
		priority INTEGER NOT NULL DEFAULT 100,
		enabled BOOLEAN NOT NULL DEFAULT 1,
		blocked_count INTEGER NOT NULL DEFAULT 0,
		created_at DATETIME NOT NULL,
		FOREIGN KEY (distribution_id) REFERENCES edge_distributions(id) ON DELETE CASCADE
	);`

	_, err = db.Exec(edgeWAFPoliciesQuery)
	if err != nil {
		return err
	}

	edgeGeoRulesQuery := `
	CREATE TABLE IF NOT EXISTS edge_geo_rules (
		id TEXT PRIMARY KEY,
		workspace_id TEXT NOT NULL,
		distribution_id TEXT NOT NULL,
		country_codes TEXT NOT NULL,
		target_origin TEXT,
		mode TEXT NOT NULL DEFAULT 'route',
		created_at DATETIME NOT NULL,
		FOREIGN KEY (distribution_id) REFERENCES edge_distributions(id) ON DELETE CASCADE
	);`

	_, err = db.Exec(edgeGeoRulesQuery)
	if err != nil {
		return err
	}

	edgePurgeJobsQuery := `
	CREATE TABLE IF NOT EXISTS edge_purge_jobs (
		id TEXT PRIMARY KEY,
		workspace_id TEXT NOT NULL,
		distribution_id TEXT NOT NULL,
		purge_paths TEXT NOT NULL,
		requested_by TEXT,
		status TEXT NOT NULL DEFAULT 'pending',
		pops_invalidated INTEGER NOT NULL DEFAULT 0,
		created_at DATETIME NOT NULL,
		completed_at DATETIME,
		FOREIGN KEY (distribution_id) REFERENCES edge_distributions(id) ON DELETE CASCADE
	);`

	_, err = db.Exec(edgePurgeJobsQuery)
	if err != nil {
		return err
	}

	streamTopicsQuery := `
	CREATE TABLE IF NOT EXISTS stream_topics (
		id TEXT PRIMARY KEY,
		workspace_id TEXT NOT NULL,
		code TEXT NOT NULL,
		name TEXT NOT NULL,
		broker TEXT NOT NULL DEFAULT 'kafka',
		partitions INTEGER NOT NULL DEFAULT 6,
		replication_factor INTEGER NOT NULL DEFAULT 3,
		retention_hours INTEGER NOT NULL DEFAULT 168,
		cleanup_policy TEXT NOT NULL DEFAULT 'delete',
		messages_published INTEGER NOT NULL DEFAULT 0,
		owner TEXT,
		created_at DATETIME NOT NULL,
		updated_at DATETIME NOT NULL
	);`

	_, err = db.Exec(streamTopicsQuery)
	if err != nil {
		return err
	}

	streamConsumerGroupsQuery := `
	CREATE TABLE IF NOT EXISTS stream_consumer_groups (
		id TEXT PRIMARY KEY,
		workspace_id TEXT NOT NULL,
		topic_id TEXT NOT NULL,
		group_name TEXT NOT NULL,
		active_members INTEGER NOT NULL DEFAULT 1,
		committed_offset INTEGER NOT NULL DEFAULT 0,
		current_lag INTEGER NOT NULL DEFAULT 0,
		status TEXT NOT NULL DEFAULT 'stable',
		created_at DATETIME NOT NULL,
		updated_at DATETIME NOT NULL,
		FOREIGN KEY (topic_id) REFERENCES stream_topics(id) ON DELETE CASCADE
	);`

	_, err = db.Exec(streamConsumerGroupsQuery)
	if err != nil {
		return err
	}

	streamDLQQuery := `
	CREATE TABLE IF NOT EXISTS stream_dlq_messages (
		id TEXT PRIMARY KEY,
		workspace_id TEXT NOT NULL,
		topic_id TEXT NOT NULL,
		consumer_group TEXT NOT NULL,
		partition_key TEXT,
		error_reason TEXT NOT NULL,
		retry_count INTEGER NOT NULL DEFAULT 0,
		status TEXT NOT NULL DEFAULT 'pending',
		created_at DATETIME NOT NULL,
		replayed_at DATETIME,
		FOREIGN KEY (topic_id) REFERENCES stream_topics(id) ON DELETE CASCADE
	);`

	_, err = db.Exec(streamDLQQuery)
	if err != nil {
		return err
	}

	searchIndicesQuery := `
	CREATE TABLE IF NOT EXISTS search_indices (
		id TEXT PRIMARY KEY,
		workspace_id TEXT NOT NULL,
		code TEXT NOT NULL,
		name TEXT NOT NULL,
		engine TEXT NOT NULL DEFAULT 'opensearch',
		primary_shards INTEGER NOT NULL DEFAULT 5,
		replicas INTEGER NOT NULL DEFAULT 1,
		doc_count INTEGER NOT NULL DEFAULT 0,
		size_mb REAL NOT NULL DEFAULT 0,
		status TEXT NOT NULL DEFAULT 'green',
		owner TEXT,
		created_at DATETIME NOT NULL,
		updated_at DATETIME NOT NULL
	);`

	_, err = db.Exec(searchIndicesQuery)
	if err != nil {
		return err
	}

	searchAliasesQuery := `
	CREATE TABLE IF NOT EXISTS search_aliases (
		id TEXT PRIMARY KEY,
		workspace_id TEXT NOT NULL,
		index_id TEXT NOT NULL,
		alias_name TEXT NOT NULL,
		is_write_index BOOLEAN NOT NULL DEFAULT 0,
		filter_json TEXT,
		created_at DATETIME NOT NULL,
		updated_at DATETIME NOT NULL,
		FOREIGN KEY (index_id) REFERENCES search_indices(id) ON DELETE CASCADE
	);`

	_, err = db.Exec(searchAliasesQuery)
	if err != nil {
		return err
	}

	searchSynonymsQuery := `
	CREATE TABLE IF NOT EXISTS search_synonyms (
		id TEXT PRIMARY KEY,
		workspace_id TEXT NOT NULL,
		index_id TEXT NOT NULL,
		source_term TEXT NOT NULL,
		synonyms TEXT NOT NULL,
		rule_type TEXT NOT NULL DEFAULT 'equivalent',
		enabled BOOLEAN NOT NULL DEFAULT 1,
		created_at DATETIME NOT NULL,
		FOREIGN KEY (index_id) REFERENCES search_indices(id) ON DELETE CASCADE
	);`

	_, err = db.Exec(searchSynonymsQuery)
	if err != nil {
		return err
	}

	searchReindexJobsQuery := `
	CREATE TABLE IF NOT EXISTS search_reindex_jobs (
		id TEXT PRIMARY KEY,
		workspace_id TEXT NOT NULL,
		source_index_id TEXT NOT NULL,
		target_index_id TEXT NOT NULL,
		docs_migrated INTEGER NOT NULL DEFAULT 0,
		duration_seconds INTEGER NOT NULL DEFAULT 0,
		status TEXT NOT NULL DEFAULT 'running',
		error_message TEXT,
		requested_by TEXT,
		started_at DATETIME NOT NULL,
		completed_at DATETIME,
		FOREIGN KEY (source_index_id) REFERENCES search_indices(id) ON DELETE CASCADE
	);`

	_, err = db.Exec(searchReindexJobsQuery)
	if err != nil {
		return err
	}

	searchQueryProfilesQuery := `
	CREATE TABLE IF NOT EXISTS search_query_profiles (
		id TEXT PRIMARY KEY,
		workspace_id TEXT NOT NULL,
		index_id TEXT NOT NULL,
		query_pattern TEXT NOT NULL,
		avg_latency_ms REAL NOT NULL DEFAULT 0,
		p95_latency_ms REAL NOT NULL DEFAULT 0,
		zero_result_rate REAL NOT NULL DEFAULT 0,
		click_through_rate REAL NOT NULL DEFAULT 0,
		sample_count INTEGER NOT NULL DEFAULT 0,
		recorded_at DATETIME NOT NULL,
		FOREIGN KEY (index_id) REFERENCES search_indices(id) ON DELETE CASCADE
	);`

	_, err = db.Exec(searchQueryProfilesQuery)
	if err != nil {
		return err
	}

	boardsQuery := `
	CREATE TABLE IF NOT EXISTS boards (
		id TEXT PRIMARY KEY,
		workspace_id TEXT NOT NULL,
		project_id TEXT,
		code TEXT NOT NULL,
		name TEXT NOT NULL,
		description TEXT,
		type TEXT NOT NULL DEFAULT 'kanban',
		archived INTEGER NOT NULL DEFAULT 0,
		owner TEXT,
		created_at DATETIME NOT NULL,
		updated_at DATETIME NOT NULL
	);
`

	_, err = db.Exec(boardsQuery)
	if err != nil {
		return err
	}

	boardColumnsQuery := `
	CREATE TABLE IF NOT EXISTS board_columns (
		id TEXT PRIMARY KEY,
		workspace_id TEXT NOT NULL,
		board_id TEXT NOT NULL,
		name TEXT NOT NULL,
		category TEXT NOT NULL DEFAULT 'todo',
		position INTEGER NOT NULL DEFAULT 0,
		wip_limit INTEGER NOT NULL DEFAULT 0,
		policy TEXT,
		created_at DATETIME NOT NULL,
		updated_at DATETIME NOT NULL,
		FOREIGN KEY (board_id) REFERENCES boards(id) ON DELETE CASCADE
	);
`

	_, err = db.Exec(boardColumnsQuery)
	if err != nil {
		return err
	}

	boardSwimlanesQuery := `
	CREATE TABLE IF NOT EXISTS board_swimlanes (
		id TEXT PRIMARY KEY,
		workspace_id TEXT NOT NULL,
		board_id TEXT NOT NULL,
		name TEXT NOT NULL,
		position INTEGER NOT NULL DEFAULT 0,
		color TEXT,
		created_at DATETIME NOT NULL,
		FOREIGN KEY (board_id) REFERENCES boards(id) ON DELETE CASCADE
	);
`

	_, err = db.Exec(boardSwimlanesQuery)
	if err != nil {
		return err
	}

	boardCardsQuery := `
	CREATE TABLE IF NOT EXISTS board_cards (
		id TEXT PRIMARY KEY,
		workspace_id TEXT NOT NULL,
		board_id TEXT NOT NULL,
		column_id TEXT NOT NULL,
		swimlane_id TEXT,
		task_id TEXT,
		title TEXT NOT NULL,
		assignee TEXT,
		priority TEXT NOT NULL DEFAULT 'medium',
		story_points INTEGER NOT NULL DEFAULT 0,
		position INTEGER NOT NULL DEFAULT 0,
		blocked INTEGER NOT NULL DEFAULT 0,
		blocked_reason TEXT,
		entered_column_at DATETIME NOT NULL,
		started_at DATETIME,
		completed_at DATETIME,
		created_at DATETIME NOT NULL,
		updated_at DATETIME NOT NULL,
		FOREIGN KEY (board_id) REFERENCES boards(id) ON DELETE CASCADE,
		FOREIGN KEY (column_id) REFERENCES board_columns(id)
	);
`

	_, err = db.Exec(boardCardsQuery)
	if err != nil {
		return err
	}

	boardCardTransitionsQuery := `
	CREATE TABLE IF NOT EXISTS board_card_transitions (
		id TEXT PRIMARY KEY,
		workspace_id TEXT NOT NULL,
		board_id TEXT NOT NULL,
		card_id TEXT NOT NULL,
		from_column_id TEXT,
		to_column_id TEXT NOT NULL,
		moved_by TEXT,
		wip_override INTEGER NOT NULL DEFAULT 0,
		dwell_seconds INTEGER NOT NULL DEFAULT 0,
		transitioned_at DATETIME NOT NULL,
		FOREIGN KEY (card_id) REFERENCES board_cards(id) ON DELETE CASCADE
	);
`

	_, err = db.Exec(boardCardTransitionsQuery)
	if err != nil {
		return err
	}

	taskRemindersQuery := `
	CREATE TABLE IF NOT EXISTS task_reminders (
		id TEXT PRIMARY KEY,
		workspace_id TEXT NOT NULL,
		task_id TEXT NOT NULL,
		recipient TEXT NOT NULL,
		note TEXT,
		channel TEXT NOT NULL DEFAULT 'in_app',
		recurrence TEXT NOT NULL DEFAULT 'none',
		notify_watchers INTEGER NOT NULL DEFAULT 0,
		remind_at DATETIME NOT NULL,
		due_unix INTEGER NOT NULL,
		status TEXT NOT NULL DEFAULT 'pending',
		snooze_count INTEGER NOT NULL DEFAULT 0,
		sent_count INTEGER NOT NULL DEFAULT 0,
		last_sent_at DATETIME,
		created_by TEXT,
		created_at DATETIME NOT NULL,
		updated_at DATETIME NOT NULL
	);
`

	_, err = db.Exec(taskRemindersQuery)
	if err != nil {
		return err
	}

	taskWatchersQuery := `
	CREATE TABLE IF NOT EXISTS task_watchers (
		id TEXT PRIMARY KEY,
		workspace_id TEXT NOT NULL,
		task_id TEXT NOT NULL,
		user_id TEXT NOT NULL,
		reason TEXT,
		created_at DATETIME NOT NULL,
		UNIQUE (task_id, user_id)
	);
`

	_, err = db.Exec(taskWatchersQuery)
	if err != nil {
		return err
	}

	estimationSessionsQuery := `
	CREATE TABLE IF NOT EXISTS estimation_sessions (
		id TEXT PRIMARY KEY,
		workspace_id TEXT NOT NULL,
		name TEXT NOT NULL,
		description TEXT,
		scale TEXT NOT NULL,
		facilitator TEXT NOT NULL,
		status TEXT NOT NULL DEFAULT 'open',
		created_at DATETIME NOT NULL,
		updated_at DATETIME NOT NULL,
		closed_at DATETIME
	);
`

	_, err = db.Exec(estimationSessionsQuery)
	if err != nil {
		return err
	}

	estimationRoundsQuery := `
	CREATE TABLE IF NOT EXISTS estimation_rounds (
		id TEXT PRIMARY KEY,
		session_id TEXT NOT NULL,
		workspace_id TEXT NOT NULL,
		task_id TEXT NOT NULL,
		round_number INTEGER NOT NULL,
		status TEXT NOT NULL DEFAULT 'voting',
		final_estimate TEXT,
		final_points REAL,
		consensus BOOLEAN NOT NULL DEFAULT 0,
		started_at DATETIME NOT NULL,
		revealed_at DATETIME,
		decided_at DATETIME,
		UNIQUE (session_id, task_id, round_number)
	);
`

	_, err = db.Exec(estimationRoundsQuery)
	if err != nil {
		return err
	}

	estimationVotesQuery := `
	CREATE TABLE IF NOT EXISTS estimation_votes (
		id TEXT PRIMARY KEY,
		round_id TEXT NOT NULL,
		voter TEXT NOT NULL,
		value TEXT NOT NULL,
		points REAL,
		created_at DATETIME NOT NULL,
		updated_at DATETIME NOT NULL,
		UNIQUE (round_id, voter)
	);
`

	_, err = db.Exec(estimationVotesQuery)
	if err != nil {
		return err
	}

	habitsQuery := `
	CREATE TABLE IF NOT EXISTS habits (
		id TEXT PRIMARY KEY,
		workspace_id TEXT NOT NULL,
		owner TEXT NOT NULL,
		name TEXT NOT NULL,
		description TEXT,
		cadence TEXT NOT NULL DEFAULT 'daily',
		target_per_period INTEGER NOT NULL DEFAULT 1,
		color TEXT,
		archived BOOLEAN NOT NULL DEFAULT 0,
		created_at DATETIME NOT NULL,
		updated_at DATETIME NOT NULL
	);
`

	_, err = db.Exec(habitsQuery)
	if err != nil {
		return err
	}

	habitCheckInsQuery := `
	CREATE TABLE IF NOT EXISTS habit_check_ins (
		id TEXT PRIMARY KEY,
		habit_id TEXT NOT NULL,
		day TEXT NOT NULL,
		count INTEGER NOT NULL DEFAULT 1,
		note TEXT,
		created_at DATETIME NOT NULL,
		updated_at DATETIME NOT NULL,
		UNIQUE (habit_id, day)
	);
`

	_, err = db.Exec(habitCheckInsQuery)
	if err != nil {
		return err
	}

	focusSettingsQuery := `
	CREATE TABLE IF NOT EXISTS focus_settings (
		workspace_id TEXT NOT NULL,
		user TEXT NOT NULL,
		focus_minutes INTEGER NOT NULL,
		short_break_minutes INTEGER NOT NULL,
		long_break_minutes INTEGER NOT NULL,
		long_break_every INTEGER NOT NULL,
		daily_goal_minutes INTEGER NOT NULL,
		updated_at DATETIME NOT NULL,
		PRIMARY KEY (workspace_id, user)
	);
`

	_, err = db.Exec(focusSettingsQuery)
	if err != nil {
		return err
	}

	focusSessionsQuery := `
	CREATE TABLE IF NOT EXISTS focus_sessions (
		id TEXT PRIMARY KEY,
		workspace_id TEXT NOT NULL,
		user TEXT NOT NULL,
		task_id TEXT,
		label TEXT,
		kind TEXT NOT NULL,
		planned_minutes INTEGER NOT NULL,
		status TEXT NOT NULL,
		started_at DATETIME NOT NULL,
		paused_at DATETIME,
		paused_seconds INTEGER NOT NULL DEFAULT 0,
		ended_at DATETIME,
		actual_seconds INTEGER NOT NULL DEFAULT 0,
		interruptions INTEGER NOT NULL DEFAULT 0,
		note TEXT
	);
`

	_, err = db.Exec(focusSessionsQuery)
	if err != nil {
		return err
	}

	focusInterruptionsQuery := `
	CREATE TABLE IF NOT EXISTS focus_interruptions (
		id TEXT PRIMARY KEY,
		session_id TEXT NOT NULL,
		source TEXT NOT NULL,
		reason TEXT,
		at DATETIME NOT NULL
	);
`

	_, err = db.Exec(focusInterruptionsQuery)
	if err != nil {
		return err
	}

	retrosQuery := `
	CREATE TABLE IF NOT EXISTS retros (
		id TEXT PRIMARY KEY,
		workspace_id TEXT NOT NULL,
		name TEXT NOT NULL,
		sprint_id TEXT,
		facilitator TEXT NOT NULL,
		format TEXT NOT NULL,
		phase TEXT NOT NULL DEFAULT 'collect',
		votes_per_user INTEGER NOT NULL DEFAULT 3,
		anonymous BOOLEAN NOT NULL DEFAULT 0,
		created_at DATETIME NOT NULL,
		updated_at DATETIME NOT NULL,
		closed_at DATETIME
	);
`

	_, err = db.Exec(retrosQuery)
	if err != nil {
		return err
	}

	retroCardsQuery := `
	CREATE TABLE IF NOT EXISTS retro_cards (
		id TEXT PRIMARY KEY,
		retro_id TEXT NOT NULL,
		column_name TEXT NOT NULL,
		text TEXT NOT NULL,
		author TEXT NOT NULL,
		group_id TEXT,
		created_at DATETIME NOT NULL,
		updated_at DATETIME NOT NULL
	);
`

	_, err = db.Exec(retroCardsQuery)
	if err != nil {
		return err
	}

	retroVotesQuery := `
	CREATE TABLE IF NOT EXISTS retro_votes (
		id TEXT PRIMARY KEY,
		retro_id TEXT NOT NULL,
		card_id TEXT NOT NULL,
		voter TEXT NOT NULL,
		created_at DATETIME NOT NULL
	);
`

	_, err = db.Exec(retroVotesQuery)
	if err != nil {
		return err
	}

	retroActionItemsQuery := `
	CREATE TABLE IF NOT EXISTS retro_action_items (
		id TEXT PRIMARY KEY,
		retro_id TEXT NOT NULL,
		workspace_id TEXT NOT NULL,
		card_id TEXT,
		title TEXT NOT NULL,
		owner TEXT,
		due_date TEXT,
		status TEXT NOT NULL DEFAULT 'open',
		created_at DATETIME NOT NULL,
		updated_at DATETIME NOT NULL,
		completed_at DATETIME
	);
`

	_, err = db.Exec(retroActionItemsQuery)
	if err != nil {
		return err
	}

	handoffsQuery := `
	CREATE TABLE IF NOT EXISTS handoffs (
		id TEXT PRIMARY KEY,
		workspace_id TEXT NOT NULL,
		task_id TEXT NOT NULL,
		from_user TEXT NOT NULL,
		to_user TEXT NOT NULL,
		reason TEXT NOT NULL,
		context_note TEXT,
		status TEXT NOT NULL DEFAULT 'draft',
		expires_in_hours INTEGER NOT NULL,
		sent_at DATETIME,
		expires_at DATETIME,
		responded_at DATETIME,
		response_note TEXT,
		sent_unix INTEGER NOT NULL DEFAULT 0,
		expires_unix INTEGER NOT NULL DEFAULT 0,
		responded_unix INTEGER NOT NULL DEFAULT 0,
		created_at DATETIME NOT NULL,
		updated_at DATETIME NOT NULL
	);
`

	_, err = db.Exec(handoffsQuery)
	if err != nil {
		return err
	}

	handoffItemsQuery := `
	CREATE TABLE IF NOT EXISTS handoff_checklist_items (
		id TEXT PRIMARY KEY,
		handoff_id TEXT NOT NULL,
		text TEXT NOT NULL,
		required BOOLEAN NOT NULL DEFAULT 1,
		done BOOLEAN NOT NULL DEFAULT 0,
		done_at DATETIME,
		position INTEGER NOT NULL,
		created_at DATETIME NOT NULL
	);
`

	_, err = db.Exec(handoffItemsQuery)
	if err != nil {
		return err
	}

	indexQuery := `




	CREATE INDEX IF NOT EXISTS idx_time_entries_user_time ON time_entries(user_id, started_at);
	CREATE INDEX IF NOT EXISTS idx_time_entries_task_id ON time_entries(task_id);
	CREATE INDEX IF NOT EXISTS idx_task_dependencies_task_id ON task_dependencies(task_id);
	CREATE INDEX IF NOT EXISTS idx_task_dependencies_depends_on ON task_dependencies(depends_on_task_id);
	CREATE INDEX IF NOT EXISTS idx_activities_user_created ON activities(user_id, created_at DESC);
	CREATE INDEX IF NOT EXISTS idx_activities_task_created ON activities(task_id, created_at DESC);
	CREATE INDEX IF NOT EXISTS idx_activities_action ON activities(action);
	CREATE INDEX IF NOT EXISTS idx_workspaces_owner_id ON workspaces(owner_id);
	CREATE INDEX IF NOT EXISTS idx_workspace_members_user ON workspace_members(user_id);
	CREATE INDEX IF NOT EXISTS idx_workspace_members_ws ON workspace_members(workspace_id, role);
	CREATE INDEX IF NOT EXISTS idx_workspace_invites_token ON workspace_invites(token);
	CREATE INDEX IF NOT EXISTS idx_workspace_invites_ws ON workspace_invites(workspace_id, status);
	CREATE INDEX IF NOT EXISTS idx_notifications_user_read ON notifications(user_id, is_read);
	CREATE INDEX IF NOT EXISTS idx_notifications_user_created ON notifications(user_id, created_at DESC);
	CREATE INDEX IF NOT EXISTS idx_webhook_subs_workspace ON webhook_subscriptions(workspace_id, is_active);
	CREATE INDEX IF NOT EXISTS idx_webhook_subs_user ON webhook_subscriptions(user_id);
	CREATE INDEX IF NOT EXISTS idx_webhook_deliveries_sub ON webhook_deliveries(subscription_id, created_at DESC);
	CREATE INDEX IF NOT EXISTS idx_webhook_deliveries_status ON webhook_deliveries(status);
	CREATE INDEX IF NOT EXISTS idx_sprints_ws_proj ON sprints(workspace_id, project_id);
	CREATE INDEX IF NOT EXISTS idx_sprints_status ON sprints(project_id, status);
	CREATE INDEX IF NOT EXISTS idx_sprint_tasks_sprint ON sprint_tasks(sprint_id);
	CREATE INDEX IF NOT EXISTS idx_sprint_tasks_task ON sprint_tasks(task_id);
	CREATE INDEX IF NOT EXISTS idx_custom_fields_ws ON custom_field_definitions(workspace_id, project_id);
	CREATE INDEX IF NOT EXISTS idx_custom_fields_key ON custom_field_definitions(workspace_id, field_key);
	CREATE INDEX IF NOT EXISTS idx_custom_values_field ON custom_field_values(field_id);
	CREATE INDEX IF NOT EXISTS idx_custom_values_task ON custom_field_values(task_id);
	CREATE INDEX IF NOT EXISTS idx_custom_values_text ON custom_field_values(field_id, value_text);
	CREATE INDEX IF NOT EXISTS idx_custom_values_num ON custom_field_values(field_id, value_number);
	CREATE INDEX IF NOT EXISTS idx_attachments_task ON attachments(task_id);
	CREATE INDEX IF NOT EXISTS idx_attachments_ws ON attachments(workspace_id);
	CREATE INDEX IF NOT EXISTS idx_attachments_checksum ON attachments(workspace_id, checksum_sha256);
	CREATE INDEX IF NOT EXISTS idx_attachments_user ON attachments(user_id);
	CREATE INDEX IF NOT EXISTS idx_task_templates_ws ON task_templates(workspace_id);
	CREATE INDEX IF NOT EXISTS idx_task_templates_category ON task_templates(workspace_id, category);
	CREATE INDEX IF NOT EXISTS idx_task_templates_usage ON task_templates(workspace_id, usage_count DESC);
	CREATE INDEX IF NOT EXISTS idx_saved_views_ws ON saved_views(workspace_id);
	CREATE INDEX IF NOT EXISTS idx_saved_views_user ON saved_views(user_id);
	CREATE INDEX IF NOT EXISTS idx_saved_views_pinned ON saved_views(workspace_id, is_pinned);
	CREATE INDEX IF NOT EXISTS idx_saved_views_usage ON saved_views(workspace_id, usage_count DESC);
	CREATE INDEX IF NOT EXISTS idx_automation_rules_ws ON automation_rules(workspace_id, is_active);
	CREATE INDEX IF NOT EXISTS idx_automation_rules_trigger ON automation_rules(workspace_id, trigger_type);
	CREATE INDEX IF NOT EXISTS idx_automation_logs_rule ON automation_execution_logs(rule_id, executed_at DESC);
	CREATE INDEX IF NOT EXISTS idx_automation_logs_ws ON automation_execution_logs(workspace_id, status);
	CREATE INDEX IF NOT EXISTS idx_releases_ws_status ON releases(workspace_id, status);
	CREATE INDEX IF NOT EXISTS idx_releases_proj ON releases(workspace_id, project_id);
	CREATE INDEX IF NOT EXISTS idx_releases_version ON releases(workspace_id, version);
	CREATE INDEX IF NOT EXISTS idx_release_items_release ON release_items(release_id);
	CREATE INDEX IF NOT EXISTS idx_release_items_task ON release_items(task_id);
	CREATE INDEX IF NOT EXISTS idx_release_items_cat ON release_items(release_id, category);
	CREATE INDEX IF NOT EXISTS idx_intake_forms_ws ON intake_forms(workspace_id);
	CREATE INDEX IF NOT EXISTS idx_intake_forms_slug ON intake_forms(slug);
	CREATE INDEX IF NOT EXISTS idx_intake_forms_status ON intake_forms(workspace_id, status);
	CREATE INDEX IF NOT EXISTS idx_intake_form_fields_form ON intake_form_fields(form_id, position);
	CREATE INDEX IF NOT EXISTS idx_intake_form_submissions_form ON intake_form_submissions(form_id, submitted_at DESC);
	CREATE INDEX IF NOT EXISTS idx_intake_form_submissions_task ON intake_form_submissions(task_id);
	CREATE INDEX IF NOT EXISTS idx_sla_policies_ws ON sla_policies(workspace_id, is_active);
	CREATE INDEX IF NOT EXISTS idx_sla_escalation_rules_policy ON sla_escalation_rules(policy_id, trigger_event);
	CREATE INDEX IF NOT EXISTS idx_task_sla_records_task ON task_sla_records(task_id);
	CREATE INDEX IF NOT EXISTS idx_task_sla_records_ws_status ON task_sla_records(workspace_id, resolution_status);
	CREATE INDEX IF NOT EXISTS idx_task_sla_records_deadlines ON task_sla_records(response_deadline, resolution_deadline);
	CREATE INDEX IF NOT EXISTS idx_sla_breach_logs_ws ON sla_breach_logs(workspace_id, breached_at DESC);
	CREATE INDEX IF NOT EXISTS idx_sla_breach_logs_task ON sla_breach_logs(task_id, breach_type);
	CREATE INDEX IF NOT EXISTS idx_goals_ws ON goals(workspace_id, status);
	CREATE INDEX IF NOT EXISTS idx_goals_owner ON goals(owner_user_id);
	CREATE INDEX IF NOT EXISTS idx_goals_parent ON goals(parent_goal_id);
	CREATE INDEX IF NOT EXISTS idx_key_results_goal ON key_results(goal_id);
	CREATE INDEX IF NOT EXISTS idx_key_result_tasks_kr ON key_result_tasks(key_result_id);
	CREATE INDEX IF NOT EXISTS idx_key_result_tasks_task ON key_result_tasks(task_id);
	CREATE INDEX IF NOT EXISTS idx_goal_check_ins_goal ON goal_check_ins(goal_id, created_at DESC);
	CREATE INDEX IF NOT EXISTS idx_portfolios_ws ON portfolios(workspace_id, status);
	CREATE INDEX IF NOT EXISTS idx_portfolios_owner ON portfolios(owner_user_id);
	CREATE INDEX IF NOT EXISTS idx_portfolio_projects_pf ON portfolio_projects(portfolio_id);
	CREATE INDEX IF NOT EXISTS idx_portfolio_projects_proj ON portfolio_projects(project_id);
	CREATE INDEX IF NOT EXISTS idx_portfolio_milestones_pf ON portfolio_milestones(portfolio_id, target_date);
	CREATE INDEX IF NOT EXISTS idx_portfolio_updates_pf ON portfolio_updates(portfolio_id, created_at DESC);
	CREATE INDEX IF NOT EXISTS idx_resource_profiles_ws ON resource_profiles(workspace_id, is_active);
	CREATE INDEX IF NOT EXISTS idx_resource_profiles_user ON resource_profiles(user_id);
	CREATE INDEX IF NOT EXISTS idx_resource_time_offs_ws ON resource_time_offs(workspace_id, user_id);
	CREATE INDEX IF NOT EXISTS idx_resource_time_offs_dates ON resource_time_offs(start_date, end_date);
	CREATE INDEX IF NOT EXISTS idx_resource_allocations_ws ON project_resource_allocations(workspace_id, project_id);
	CREATE INDEX IF NOT EXISTS idx_resource_allocations_user ON project_resource_allocations(user_id, status);
	CREATE INDEX IF NOT EXISTS idx_resource_allocations_dates ON project_resource_allocations(start_date, end_date);
	CREATE INDEX IF NOT EXISTS idx_documents_ws ON documents(workspace_id, status);
	CREATE INDEX IF NOT EXISTS idx_documents_proj ON documents(workspace_id, project_id);
	CREATE INDEX IF NOT EXISTS idx_documents_parent ON documents(parent_document_id);
	CREATE INDEX IF NOT EXISTS idx_documents_slug ON documents(workspace_id, slug);
	CREATE INDEX IF NOT EXISTS idx_documents_author ON documents(author_id);
	CREATE INDEX IF NOT EXISTS idx_documents_pinned ON documents(workspace_id, is_pinned);
	CREATE INDEX IF NOT EXISTS idx_doc_revisions_doc ON document_revisions(document_id, version DESC);
	CREATE INDEX IF NOT EXISTS idx_doc_task_links_doc ON document_task_links(document_id);
	CREATE INDEX IF NOT EXISTS idx_doc_task_links_task ON document_task_links(task_id);
	CREATE INDEX IF NOT EXISTS idx_doc_comments_doc ON document_comments(document_id, created_at);
	CREATE INDEX IF NOT EXISTS idx_incidents_ws_status ON incidents(workspace_id, status);
	CREATE INDEX IF NOT EXISTS idx_incidents_ws_sev ON incidents(workspace_id, severity);
	CREATE INDEX IF NOT EXISTS idx_incidents_proj ON incidents(workspace_id, project_id);
	CREATE INDEX IF NOT EXISTS idx_incidents_num ON incidents(workspace_id, incident_number);
	CREATE INDEX IF NOT EXISTS idx_incidents_commander ON incidents(commander_id);
	CREATE INDEX IF NOT EXISTS idx_incidents_started ON incidents(workspace_id, started_at DESC);
	CREATE INDEX IF NOT EXISTS idx_incident_timelines_inc ON incident_timelines(incident_id, created_at ASC);
	CREATE INDEX IF NOT EXISTS idx_incident_task_links_inc ON incident_task_links(incident_id);
	CREATE INDEX IF NOT EXISTS idx_incident_task_links_task ON incident_task_links(task_id);
	CREATE INDEX IF NOT EXISTS idx_risks_ws_status ON risks(workspace_id, status);
	CREATE INDEX IF NOT EXISTS idx_risks_ws_sev ON risks(workspace_id, severity);
	CREATE INDEX IF NOT EXISTS idx_risks_ws_cat ON risks(workspace_id, category);
	CREATE INDEX IF NOT EXISTS idx_risks_ws_num ON risks(workspace_id, risk_number);
	CREATE INDEX IF NOT EXISTS idx_risks_proj ON risks(project_id);
	CREATE INDEX IF NOT EXISTS idx_risks_owner ON risks(owner_id);
	CREATE INDEX IF NOT EXISTS idx_risk_task_links_risk ON risk_task_links(risk_id);
	CREATE INDEX IF NOT EXISTS idx_risk_task_links_task ON risk_task_links(task_id);
	CREATE INDEX IF NOT EXISTS idx_risk_reviews_risk ON risk_reviews(risk_id, created_at DESC);
	CREATE INDEX IF NOT EXISTS idx_timesheets_ws_status ON timesheets(workspace_id, status);
	CREATE INDEX IF NOT EXISTS idx_timesheets_user_dates ON timesheets(user_id, period_start_date, period_end_date);
	CREATE INDEX IF NOT EXISTS idx_timesheets_reviewer ON timesheets(reviewer_id);
	CREATE INDEX IF NOT EXISTS idx_timesheet_lines_sheet ON timesheet_lines(timesheet_id);
	CREATE INDEX IF NOT EXISTS idx_timesheet_lines_task ON timesheet_lines(task_id);
	CREATE INDEX IF NOT EXISTS idx_timesheet_lines_proj ON timesheet_lines(project_id);
	CREATE INDEX IF NOT EXISTS idx_timesheet_lines_date ON timesheet_lines(work_date);
	CREATE INDEX IF NOT EXISTS idx_timesheet_approvals_sheet ON timesheet_approvals(timesheet_id, created_at DESC);
	CREATE INDEX IF NOT EXISTS idx_timesheet_approvals_actor ON timesheet_approvals(actor_id);
	CREATE INDEX IF NOT EXISTS idx_clients_ws_name ON clients(workspace_id, name);
	CREATE INDEX IF NOT EXISTS idx_clients_ws_email ON clients(workspace_id, email);
	CREATE INDEX IF NOT EXISTS idx_invoices_ws_status ON invoices(workspace_id, status);
	CREATE INDEX IF NOT EXISTS idx_invoices_ws_client ON invoices(workspace_id, client_id);
	CREATE INDEX IF NOT EXISTS idx_invoices_ws_dates ON invoices(workspace_id, issue_date, due_date);
	CREATE INDEX IF NOT EXISTS idx_invoices_number ON invoices(workspace_id, invoice_number);
	CREATE INDEX IF NOT EXISTS idx_invoices_project ON invoices(project_id);
	CREATE INDEX IF NOT EXISTS idx_invoices_timesheet ON invoices(timesheet_id);
	CREATE INDEX IF NOT EXISTS idx_invoice_items_inv ON invoice_items(invoice_id);
	CREATE INDEX IF NOT EXISTS idx_invoice_items_tsline ON invoice_items(timesheet_line_id);
	CREATE INDEX IF NOT EXISTS idx_invoice_payments_inv ON invoice_payments(invoice_id, payment_date DESC);
	CREATE INDEX IF NOT EXISTS idx_audit_logs_ws_created ON audit_logs(workspace_id, created_at DESC);
	CREATE INDEX IF NOT EXISTS idx_audit_logs_actor ON audit_logs(actor_id);
	CREATE INDEX IF NOT EXISTS idx_audit_logs_action ON audit_logs(workspace_id, action);
	CREATE INDEX IF NOT EXISTS idx_audit_logs_category ON audit_logs(workspace_id, category);
	CREATE INDEX IF NOT EXISTS idx_audit_logs_severity ON audit_logs(workspace_id, severity);
	CREATE INDEX IF NOT EXISTS idx_audit_logs_entity ON audit_logs(workspace_id, entity_type, entity_id);
	CREATE INDEX IF NOT EXISTS idx_audit_alerts_ws_status ON audit_alerts(workspace_id, status);
	CREATE INDEX IF NOT EXISTS idx_audit_alerts_sev ON audit_alerts(workspace_id, severity);
	CREATE INDEX IF NOT EXISTS idx_audit_alerts_trigger ON audit_alerts(trigger_event_id);
	CREATE INDEX IF NOT EXISTS idx_audit_exports_ws ON audit_exports(workspace_id, created_at DESC);
	CREATE INDEX IF NOT EXISTS idx_audit_exports_user ON audit_exports(created_by_user_id);
	CREATE INDEX IF NOT EXISTS idx_changes_ws_status ON change_requests(workspace_id, status);
	CREATE INDEX IF NOT EXISTS idx_changes_ws_type ON change_requests(workspace_id, change_type);
	CREATE INDEX IF NOT EXISTS idx_changes_ws_risk ON change_requests(workspace_id, risk_level);
	CREATE INDEX IF NOT EXISTS idx_changes_ws_num ON change_requests(workspace_id, change_number);
	CREATE INDEX IF NOT EXISTS idx_changes_proj ON change_requests(project_id);
	CREATE INDEX IF NOT EXISTS idx_changes_requester ON change_requests(requested_by_user_id);
	CREATE INDEX IF NOT EXISTS idx_changes_assignee ON change_requests(assigned_to_user_id);
	CREATE INDEX IF NOT EXISTS idx_change_approvals_change ON change_approvals(change_id, decision);
	CREATE INDEX IF NOT EXISTS idx_change_approvals_reviewer ON change_approvals(reviewer_id);
	CREATE INDEX IF NOT EXISTS idx_change_task_links_change ON change_task_links(change_id);
	CREATE INDEX IF NOT EXISTS idx_change_task_links_task ON change_task_links(task_id);
	CREATE INDEX IF NOT EXISTS idx_change_pirs_change ON change_pirs(change_id);
	CREATE INDEX IF NOT EXISTS idx_ci_ws_status ON configuration_items(workspace_id, status);
	CREATE INDEX IF NOT EXISTS idx_ci_ws_type ON configuration_items(workspace_id, ci_type);
	CREATE INDEX IF NOT EXISTS idx_ci_ws_criticality ON configuration_items(workspace_id, criticality);
	CREATE INDEX IF NOT EXISTS idx_ci_ws_env ON configuration_items(workspace_id, environment);
	CREATE INDEX IF NOT EXISTS idx_ci_ws_code ON configuration_items(workspace_id, ci_code);
	CREATE INDEX IF NOT EXISTS idx_ci_proj ON configuration_items(project_id);
	CREATE INDEX IF NOT EXISTS idx_ci_owner ON configuration_items(owner_user_id);
	CREATE INDEX IF NOT EXISTS idx_ci_rel_source ON ci_relationships(source_ci_id, relation_type);
	CREATE INDEX IF NOT EXISTS idx_ci_rel_target ON ci_relationships(target_ci_id, relation_type);
	CREATE INDEX IF NOT EXISTS idx_ci_links_ci ON ci_entity_links(ci_id, entity_type);
	CREATE INDEX IF NOT EXISTS idx_ci_links_entity ON ci_entity_links(entity_type, entity_id);
	CREATE INDEX IF NOT EXISTS idx_ci_maint_ci ON ci_maintenance_schedules(ci_id, status);
	CREATE INDEX IF NOT EXISTS idx_ci_maint_dates ON ci_maintenance_schedules(window_start_at, window_end_at);
	CREATE INDEX IF NOT EXISTS idx_problems_ws_status ON problems(workspace_id, status);
	CREATE INDEX IF NOT EXISTS idx_problems_ws_cat ON problems(workspace_id, category);
	CREATE INDEX IF NOT EXISTS idx_problems_ws_pri ON problems(workspace_id, priority);
	CREATE INDEX IF NOT EXISTS idx_problems_ws_code ON problems(workspace_id, problem_code);
	CREATE INDEX IF NOT EXISTS idx_problems_ws_kedb ON problems(workspace_id, is_known_error);
	CREATE INDEX IF NOT EXISTS idx_problems_proj ON problems(project_id);
	CREATE INDEX IF NOT EXISTS idx_problems_assignee ON problems(assigned_to);
	CREATE INDEX IF NOT EXISTS idx_problems_creator ON problems(created_by_id);
	CREATE INDEX IF NOT EXISTS idx_problem_inc_prb ON problem_incident_links(problem_id);
	CREATE INDEX IF NOT EXISTS idx_problem_inc_inc ON problem_incident_links(incident_id);
	CREATE INDEX IF NOT EXISTS idx_problem_ci_prb ON problem_ci_links(problem_id);
	CREATE INDEX IF NOT EXISTS idx_problem_ci_ci ON problem_ci_links(ci_id);
	CREATE INDEX IF NOT EXISTS idx_problem_chg_prb ON problem_change_links(problem_id);
	CREATE INDEX IF NOT EXISTS idx_problem_chg_chg ON problem_change_links(change_id);
	CREATE INDEX IF NOT EXISTS idx_problem_tsk_prb ON problem_task_links(problem_id);
	CREATE INDEX IF NOT EXISTS idx_problem_tsk_tsk ON problem_task_links(task_id);
	CREATE INDEX IF NOT EXISTS idx_problem_rca_prb ON problem_rca_steps(problem_id, step_number);
	CREATE INDEX IF NOT EXISTS idx_oncall_sched_ws_active ON oncall_schedules(workspace_id, is_active);
	CREATE INDEX IF NOT EXISTS idx_oncall_sched_proj ON oncall_schedules(project_id);
	CREATE INDEX IF NOT EXISTS idx_oncall_part_sched ON oncall_participants(schedule_id, position_order);
	CREATE INDEX IF NOT EXISTS idx_oncall_part_user ON oncall_participants(user_id);
	CREATE INDEX IF NOT EXISTS idx_oncall_shifts_sched_dates ON oncall_shifts(schedule_id, start_time, end_time);
	CREATE INDEX IF NOT EXISTS idx_oncall_shifts_user ON oncall_shifts(user_id);
	CREATE INDEX IF NOT EXISTS idx_escalation_pol_ws ON escalation_policies(workspace_id, is_default);
	CREATE INDEX IF NOT EXISTS idx_escalation_steps_policy ON escalation_steps(policy_id, step_order);
	CREATE INDEX IF NOT EXISTS idx_oncall_overrides_sched_dates ON oncall_overrides(schedule_id, start_time, end_time);
	CREATE INDEX IF NOT EXISTS idx_oncall_overrides_user ON oncall_overrides(override_user_id);
	CREATE INDEX IF NOT EXISTS idx_oncall_pages_ws_status ON oncall_pages(workspace_id, status);
	CREATE INDEX IF NOT EXISTS idx_oncall_pages_policy ON oncall_pages(policy_id);
	CREATE INDEX IF NOT EXISTS idx_oncall_pages_inc ON oncall_pages(incident_id);
	CREATE INDEX IF NOT EXISTS idx_oncall_pages_paged ON oncall_pages(paged_user_id);
	CREATE INDEX IF NOT EXISTS idx_status_pages_ws_slug ON status_pages(workspace_id, slug);
	CREATE INDEX IF NOT EXISTS idx_status_pages_public ON status_pages(visibility, is_active);
	CREATE INDEX IF NOT EXISTS idx_status_comp_groups_page ON status_component_groups(page_id, display_order);
	CREATE INDEX IF NOT EXISTS idx_status_comp_page ON status_components(page_id, display_order);
	CREATE INDEX IF NOT EXISTS idx_status_comp_group ON status_components(group_id);
	CREATE INDEX IF NOT EXISTS idx_status_comp_ci ON status_components(ci_id);
	CREATE INDEX IF NOT EXISTS idx_status_inc_page_status ON status_incidents(page_id, status);
	CREATE INDEX IF NOT EXISTS idx_status_inc_inc ON status_incidents(incident_id);
	CREATE INDEX IF NOT EXISTS idx_status_inc_updates_inc ON status_incident_updates(status_incident_id, created_at);
	CREATE INDEX IF NOT EXISTS idx_status_maint_page_status ON status_maintenance_windows(page_id, status);
	CREATE INDEX IF NOT EXISTS idx_status_subs_page ON status_subscribers(page_id, is_verified);
	CREATE INDEX IF NOT EXISTS idx_svc_cat_ws_slug ON service_catalog_categories(workspace_id, slug);
	CREATE INDEX IF NOT EXISTS idx_svc_cat_ws_order ON service_catalog_categories(workspace_id, display_order);
	CREATE INDEX IF NOT EXISTS idx_svc_item_ws_slug ON service_catalog_items(workspace_id, slug);
	CREATE INDEX IF NOT EXISTS idx_svc_item_cat ON service_catalog_items(category_id, is_active);
	CREATE INDEX IF NOT EXISTS idx_svc_item_ci ON service_catalog_items(ci_id);
	CREATE INDEX IF NOT EXISTS idx_svc_req_ws_status ON service_requests(workspace_id, status);
	CREATE INDEX IF NOT EXISTS idx_svc_req_ws_num ON service_requests(workspace_id, request_number);
	CREATE INDEX IF NOT EXISTS idx_svc_req_item ON service_requests(catalog_item_id);
	CREATE INDEX IF NOT EXISTS idx_svc_req_requester ON service_requests(requester_id);
	CREATE INDEX IF NOT EXISTS idx_svc_req_assigned ON service_requests(assigned_to_id);
	CREATE INDEX IF NOT EXISTS idx_svc_req_task ON service_requests(task_id);
	CREATE INDEX IF NOT EXISTS idx_svc_appr_req_step ON service_request_approvals(request_id, step_order);
	CREATE INDEX IF NOT EXISTS idx_svc_appr_approver ON service_request_approvals(approver_id, status);
	CREATE INDEX IF NOT EXISTS idx_svc_comm_req ON service_request_comments(request_id, created_at);
	CREATE INDEX IF NOT EXISTS idx_it_assets_ws_tag ON it_assets(workspace_id, asset_tag);
	CREATE INDEX IF NOT EXISTS idx_it_assets_ws_status ON it_assets(workspace_id, status);
	CREATE INDEX IF NOT EXISTS idx_it_assets_ws_category ON it_assets(workspace_id, category);
	CREATE INDEX IF NOT EXISTS idx_it_assets_assigned_user ON it_assets(assigned_to_user_id);
	CREATE INDEX IF NOT EXISTS idx_it_assets_ci ON it_assets(ci_id);
	CREATE INDEX IF NOT EXISTS idx_it_asset_maint_asset ON it_asset_maintenance_records(asset_id, status);
	CREATE INDEX IF NOT EXISTS idx_it_asset_maint_dates ON it_asset_maintenance_records(scheduled_date, completed_date);
	CREATE INDEX IF NOT EXISTS idx_soft_licenses_ws_name ON software_licenses(workspace_id, software_name);
	CREATE INDEX IF NOT EXISTS idx_soft_licenses_publisher ON software_licenses(publisher);
	CREATE INDEX IF NOT EXISTS idx_license_alloc_lic ON license_allocations(license_id);
	CREATE INDEX IF NOT EXISTS idx_license_alloc_asset ON license_allocations(asset_id);
	CREATE INDEX IF NOT EXISTS idx_license_alloc_user ON license_allocations(user_id);
	CREATE INDEX IF NOT EXISTS idx_it_asset_audits_ws ON it_asset_audits(workspace_id, scanned_at);
	CREATE INDEX IF NOT EXISTS idx_it_asset_audits_asset ON it_asset_audits(asset_id, audit_status);
	CREATE INDEX IF NOT EXISTS idx_vendors_ws_slug ON vendors(workspace_id, slug);
	CREATE INDEX IF NOT EXISTS idx_vendors_ws_status ON vendors(workspace_id, status);
	CREATE INDEX IF NOT EXISTS idx_vendors_ws_tier ON vendors(workspace_id, tier);
	CREATE INDEX IF NOT EXISTS idx_vendor_contracts_ws_num ON vendor_contracts(workspace_id, contract_number);
	CREATE INDEX IF NOT EXISTS idx_vendor_contracts_vendor ON vendor_contracts(vendor_id, status);
	CREATE INDEX IF NOT EXISTS idx_vendor_contracts_dates ON vendor_contracts(start_date, end_date);
	CREATE INDEX IF NOT EXISTS idx_vendor_eval_vendor_period ON vendor_evaluations(vendor_id, evaluation_period);
	CREATE INDEX IF NOT EXISTS idx_contract_milestones_contract ON contract_milestones(contract_id, status);
	CREATE INDEX IF NOT EXISTS idx_vendor_ci_links_vendor ON vendor_ci_links(vendor_id);
	CREATE INDEX IF NOT EXISTS idx_vendor_ci_links_ci ON vendor_ci_links(ci_id);
	CREATE INDEX IF NOT EXISTS idx_vuln_ws_cve ON vulnerabilities(workspace_id, cve_id);
	CREATE INDEX IF NOT EXISTS idx_vuln_ws_severity ON vulnerabilities(workspace_id, severity);
	CREATE INDEX IF NOT EXISTS idx_vuln_ws_status ON vulnerabilities(workspace_id, status);
	CREATE INDEX IF NOT EXISTS idx_vuln_findings_ws_status ON vulnerability_findings(workspace_id, status);
	CREATE INDEX IF NOT EXISTS idx_vuln_findings_vuln ON vulnerability_findings(vulnerability_id);
	CREATE INDEX IF NOT EXISTS idx_vuln_findings_ci ON vulnerability_findings(ci_id);
	CREATE INDEX IF NOT EXISTS idx_vuln_findings_asset ON vulnerability_findings(asset_id);
	CREATE INDEX IF NOT EXISTS idx_vuln_findings_deadline ON vulnerability_findings(remediation_deadline);
	CREATE INDEX IF NOT EXISTS idx_patches_ws_ident ON patches(workspace_id, patch_identifier);
	CREATE INDEX IF NOT EXISTS idx_patches_ws_status ON patches(workspace_id, status);
	CREATE INDEX IF NOT EXISTS idx_patch_campaigns_ws_status ON patch_campaigns(workspace_id, status);
	CREATE INDEX IF NOT EXISTS idx_patch_campaigns_patch ON patch_campaigns(patch_id);
	CREATE INDEX IF NOT EXISTS idx_patch_targets_campaign ON patch_campaign_targets(campaign_id, status);
	CREATE INDEX IF NOT EXISTS idx_vuln_exceptions_ws_status ON vulnerability_exceptions(workspace_id, status);
	CREATE INDEX IF NOT EXISTS idx_vuln_exceptions_finding ON vulnerability_exceptions(finding_id);
	CREATE INDEX IF NOT EXISTS idx_vuln_exceptions_expiry ON vulnerability_exceptions(expires_at);
	CREATE INDEX IF NOT EXISTS idx_dr_plans_ws_code ON dr_plans(workspace_id, plan_code);
	CREATE INDEX IF NOT EXISTS idx_dr_plans_ws_tier ON dr_plans(workspace_id, recovery_tier);
	CREATE INDEX IF NOT EXISTS idx_dr_plans_ws_status ON dr_plans(workspace_id, status);
	CREATE INDEX IF NOT EXISTS idx_dr_objectives_plan ON recovery_objectives(plan_id);
	CREATE INDEX IF NOT EXISTS idx_dr_objectives_ws_svc ON recovery_objectives(workspace_id, service_name);
	CREATE INDEX IF NOT EXISTS idx_dr_bia_plan ON business_impact_analyses(plan_id);
	CREATE INDEX IF NOT EXISTS idx_dr_bia_ws_svc ON business_impact_analyses(workspace_id, service_name);
	CREATE INDEX IF NOT EXISTS idx_dr_runbooks_ws_plan ON dr_runbooks(workspace_id, plan_id);
	CREATE INDEX IF NOT EXISTS idx_dr_runbooks_ws_code ON dr_runbooks(workspace_id, runbook_code);
	CREATE INDEX IF NOT EXISTS idx_dr_runbook_steps_rb ON dr_runbook_steps(runbook_id, step_order);
	CREATE INDEX IF NOT EXISTS idx_dr_drills_ws_plan ON continuity_drills(workspace_id, plan_id);
	CREATE INDEX IF NOT EXISTS idx_dr_drills_ws_status ON continuity_drills(workspace_id, status);
	CREATE INDEX IF NOT EXISTS idx_dr_drill_findings_drill ON continuity_drill_findings(drill_id);
	CREATE INDEX IF NOT EXISTS idx_dr_drill_findings_ws_status ON continuity_drill_findings(workspace_id, status);
	CREATE INDEX IF NOT EXISTS idx_cost_centers_ws_code ON cost_centers(workspace_id, code);
	CREATE INDEX IF NOT EXISTS idx_cost_centers_ws_dept ON cost_centers(workspace_id, department);
	CREATE INDEX IF NOT EXISTS idx_cost_centers_ws_status ON cost_centers(workspace_id, status);
	CREATE INDEX IF NOT EXISTS idx_it_budgets_ws_year ON it_budgets(workspace_id, fiscal_year);
	CREATE INDEX IF NOT EXISTS idx_it_budgets_cost_center ON it_budgets(cost_center_id, status);
	CREATE INDEX IF NOT EXISTS idx_it_expenses_ws_date ON it_expenses(workspace_id, expense_date);
	CREATE INDEX IF NOT EXISTS idx_it_expenses_budget ON it_expenses(budget_id);
	CREATE INDEX IF NOT EXISTS idx_it_expenses_cost_center ON it_expenses(cost_center_id);
	CREATE INDEX IF NOT EXISTS idx_it_expenses_cost_pool ON it_expenses(cost_pool);
	CREATE INDEX IF NOT EXISTS idx_it_expenses_ci ON it_expenses(ci_id);
	CREATE INDEX IF NOT EXISTS idx_it_expenses_vendor ON it_expenses(vendor_id);
	CREATE INDEX IF NOT EXISTS idx_chargeback_rules_ws_target ON chargeback_rules(workspace_id, target_business_unit);
	CREATE INDEX IF NOT EXISTS idx_chargeback_rules_cost_center ON chargeback_rules(cost_center_id);
	CREATE INDEX IF NOT EXISTS idx_chargeback_stmt_ws_target ON chargeback_statements(workspace_id, target_business_unit);
	CREATE INDEX IF NOT EXISTS idx_chargeback_stmt_period ON chargeback_statements(statement_period, status);
	CREATE INDEX IF NOT EXISTS idx_capacity_pools_ws_res ON capacity_pools(workspace_id, resource_type);
	CREATE INDEX IF NOT EXISTS idx_capacity_pools_ws_status ON capacity_pools(workspace_id, status);
	CREATE INDEX IF NOT EXISTS idx_capacity_pools_ci ON capacity_pools(ci_id);
	CREATE INDEX IF NOT EXISTS idx_capacity_metrics_pool_sampled ON capacity_metrics(pool_id, sampled_at DESC);
	CREATE INDEX IF NOT EXISTS idx_capacity_metrics_ws_metric ON capacity_metrics(workspace_id, metric_name);
	CREATE INDEX IF NOT EXISTS idx_capacity_forecasts_pool ON capacity_forecasts(pool_id);
	CREATE INDEX IF NOT EXISTS idx_capacity_plans_ws_status ON capacity_plans(workspace_id, status);
	CREATE INDEX IF NOT EXISTS idx_capacity_plans_pool ON capacity_plans(pool_id);
	CREATE INDEX IF NOT EXISTS idx_capacity_bottlenecks_ws_status ON capacity_bottlenecks(workspace_id, status);
	CREATE INDEX IF NOT EXISTS idx_capacity_bottlenecks_pool ON capacity_bottlenecks(pool_id);
	CREATE INDEX IF NOT EXISTS idx_avail_targets_ws_status ON availability_targets(workspace_id, status);
	CREATE INDEX IF NOT EXISTS idx_avail_targets_ci ON availability_targets(ci_id);
	CREATE INDEX IF NOT EXISTS idx_avail_outages_ws_type ON availability_outages(workspace_id, outage_type);
	CREATE INDEX IF NOT EXISTS idx_avail_outages_target ON availability_outages(target_id);
	CREATE INDEX IF NOT EXISTS idx_avail_outages_ci ON availability_outages(ci_id);
	CREATE INDEX IF NOT EXISTS idx_avail_outages_dates ON availability_outages(started_at, ended_at);
	CREATE INDEX IF NOT EXISTS idx_avail_measurements_target_period ON availability_measurements(target_id, period);
	CREATE INDEX IF NOT EXISTS idx_avail_measurements_ws_period ON availability_measurements(workspace_id, period);
	CREATE INDEX IF NOT EXISTS idx_avail_spofs_ws_risk ON availability_spofs(workspace_id, risk_level);
	CREATE INDEX IF NOT EXISTS idx_avail_spofs_ws_status ON availability_spofs(workspace_id, status);
	CREATE INDEX IF NOT EXISTS idx_avail_spofs_ci ON availability_spofs(ci_id);
	CREATE INDEX IF NOT EXISTS idx_avail_tests_ws_outcome ON availability_tests(workspace_id, outcome);
	CREATE INDEX IF NOT EXISTS idx_avail_tests_target ON availability_tests(target_id);
	CREATE INDEX IF NOT EXISTS idx_avail_tests_next_due ON availability_tests(next_test_due);
	CREATE INDEX IF NOT EXISTS idx_csi_initiatives_ws_status ON csi_initiatives(workspace_id, status);
	CREATE INDEX IF NOT EXISTS idx_csi_initiatives_ws_code ON csi_initiatives(workspace_id, initiative_code);
	CREATE INDEX IF NOT EXISTS idx_csi_initiatives_align ON csi_initiatives(strategic_alignment);
	CREATE INDEX IF NOT EXISTS idx_csi_initiatives_ci ON csi_initiatives(ci_id);
	CREATE INDEX IF NOT EXISTS idx_csi_benchmarks_initiative ON csi_benchmarks(initiative_id);
	CREATE INDEX IF NOT EXISTS idx_csi_benefits_initiative ON csi_benefits(initiative_id, status);
	CREATE INDEX IF NOT EXISTS idx_csi_actions_initiative_step ON csi_actions(initiative_id, step_number);
	CREATE INDEX IF NOT EXISTS idx_csi_actions_ws_status ON csi_actions(workspace_id, status);
	CREATE INDEX IF NOT EXISTS idx_csi_reviews_initiative_date ON csi_reviews(initiative_id, review_date DESC);
	CREATE INDEX IF NOT EXISTS idx_csi_reviews_ws ON csi_reviews(workspace_id);
	CREATE INDEX IF NOT EXISTS idx_deploy_pipelines_ws_status ON deployment_pipelines(workspace_id, status);
	CREATE INDEX IF NOT EXISTS idx_deploy_pipelines_ws_code ON deployment_pipelines(workspace_id, pipeline_code);
	CREATE INDEX IF NOT EXISTS idx_deploy_pipelines_target_env ON deployment_pipelines(target_environment);
	CREATE INDEX IF NOT EXISTS idx_deploy_runs_ws_status ON deployment_runs(workspace_id, status);
	CREATE INDEX IF NOT EXISTS idx_deploy_runs_pipeline ON deployment_runs(pipeline_id, run_number DESC);
	CREATE INDEX IF NOT EXISTS idx_deploy_runs_version ON deployment_runs(release_version);
	CREATE INDEX IF NOT EXISTS idx_deploy_runs_started ON deployment_runs(started_at DESC);
	CREATE INDEX IF NOT EXISTS idx_deploy_gates_run ON deployment_gates(run_id);
	CREATE INDEX IF NOT EXISTS idx_deploy_gates_ws_status ON deployment_gates(workspace_id, status);
	CREATE INDEX IF NOT EXISTS idx_deploy_steps_run_order ON deployment_steps(run_id, step_order);
	CREATE INDEX IF NOT EXISTS idx_deploy_steps_ws_status ON deployment_steps(workspace_id, status);
	CREATE INDEX IF NOT EXISTS idx_deploy_rollbacks_pipeline ON deployment_rollbacks(pipeline_id);
	CREATE INDEX IF NOT EXISTS idx_deploy_rollbacks_run ON deployment_rollbacks(run_id);
	CREATE INDEX IF NOT EXISTS idx_deploy_rollbacks_ws_status ON deployment_rollbacks(workspace_id, execution_status);
	CREATE INDEX IF NOT EXISTS idx_kb_articles_ws_status ON knowledge_articles(workspace_id, status);
	CREATE INDEX IF NOT EXISTS idx_kb_articles_ws_code ON knowledge_articles(workspace_id, article_code);
	CREATE INDEX IF NOT EXISTS idx_kb_articles_category ON knowledge_articles(category);
	CREATE INDEX IF NOT EXISTS idx_kb_articles_ci ON knowledge_articles(ci_id);
	CREATE INDEX IF NOT EXISTS idx_kb_articles_problem ON knowledge_articles(problem_id);
	CREATE INDEX IF NOT EXISTS idx_kb_articles_incident ON knowledge_articles(incident_id);
	CREATE INDEX IF NOT EXISTS idx_kb_articles_review ON knowledge_articles(review_due_date);
	CREATE INDEX IF NOT EXISTS idx_kb_revisions_article ON knowledge_revisions(article_id, version DESC);
	CREATE INDEX IF NOT EXISTS idx_kb_feedback_article ON knowledge_feedback(article_id);
	CREATE INDEX IF NOT EXISTS idx_kb_feedback_user ON knowledge_feedback(user_id);
	CREATE INDEX IF NOT EXISTS idx_kb_reviews_article ON knowledge_reviews(article_id);
	CREATE INDEX IF NOT EXISTS idx_kb_reviews_due ON knowledge_reviews(next_review_due);
	CREATE INDEX IF NOT EXISTS idx_kb_reviews_ws_status ON knowledge_reviews(workspace_id, status);
	CREATE INDEX IF NOT EXISTS idx_kb_deflections_ws ON knowledge_deflections(workspace_id);
	CREATE INDEX IF NOT EXISTS idx_kb_deflections_article ON knowledge_deflections(article_id);
	CREATE INDEX IF NOT EXISTS idx_event_records_ws_time ON event_records(workspace_id, timestamp DESC);
	CREATE INDEX IF NOT EXISTS idx_event_records_source ON event_records(source);
	CREATE INDEX IF NOT EXISTS idx_event_records_severity ON event_records(severity);
	CREATE INDEX IF NOT EXISTS idx_event_records_ci ON event_records(ci_id);
	CREATE INDEX IF NOT EXISTS idx_event_records_dedup ON event_records(deduplication_key);
	CREATE INDEX IF NOT EXISTS idx_corr_alerts_ws_status ON correlated_alerts(workspace_id, status);
	CREATE INDEX IF NOT EXISTS idx_corr_alerts_ws_code ON correlated_alerts(workspace_id, alert_code);
	CREATE INDEX IF NOT EXISTS idx_corr_alerts_ci ON correlated_alerts(ci_id);
	CREATE INDEX IF NOT EXISTS idx_corr_alerts_fingerprint ON correlated_alerts(fingerprint);
	CREATE INDEX IF NOT EXISTS idx_corr_alerts_incident ON correlated_alerts(incident_id);
	CREATE INDEX IF NOT EXISTS idx_corr_rules_ws_active ON correlation_rules(workspace_id, is_active);
	CREATE INDEX IF NOT EXISTS idx_event_suppress_ws_active ON event_suppressions(workspace_id, is_active);
	CREATE INDEX IF NOT EXISTS idx_event_suppress_ci ON event_suppressions(ci_id);
	CREATE INDEX IF NOT EXISTS idx_event_suppress_window ON event_suppressions(start_time, end_time);
	CREATE INDEX IF NOT EXISTS idx_event_actions_alert ON event_actions(alert_id);
	CREATE INDEX IF NOT EXISTS idx_event_actions_ws_status ON event_actions(workspace_id, status);
	CREATE INDEX IF NOT EXISTS idx_val_plans_ws_status ON validation_test_plans(workspace_id, status);
	CREATE INDEX IF NOT EXISTS idx_val_plans_code ON validation_test_plans(workspace_id, plan_code);
	CREATE INDEX IF NOT EXISTS idx_val_plans_rel_change ON validation_test_plans(release_id, change_id);
	CREATE INDEX IF NOT EXISTS idx_val_cases_plan ON validation_test_cases(plan_id);
	CREATE INDEX IF NOT EXISTS idx_val_cases_code ON validation_test_cases(workspace_id, case_code);
	CREATE INDEX IF NOT EXISTS idx_val_runs_plan_case ON validation_test_runs(plan_id, case_id);
	CREATE INDEX IF NOT EXISTS idx_val_runs_ws_status ON validation_test_runs(workspace_id, status);
	CREATE INDEX IF NOT EXISTS idx_val_gates_ws_rel ON quality_gates(workspace_id, release_id);
	CREATE INDEX IF NOT EXISTS idx_val_defects_run ON validation_defects(run_id);
	CREATE INDEX IF NOT EXISTS idx_sd_queues_ws_code ON service_desk_queues(workspace_id, queue_code);
	CREATE INDEX IF NOT EXISTS idx_sd_queues_ws_tier ON service_desk_queues(workspace_id, tier);
	CREATE INDEX IF NOT EXISTS idx_sd_tickets_ws_num ON service_desk_tickets(workspace_id, ticket_number);
	CREATE INDEX IF NOT EXISTS idx_sd_tickets_ws_status ON service_desk_tickets(workspace_id, status);
	CREATE INDEX IF NOT EXISTS idx_sd_tickets_queue ON service_desk_tickets(queue_id);
	CREATE INDEX IF NOT EXISTS idx_sd_tickets_assignee ON service_desk_tickets(assignee_id);
	CREATE INDEX IF NOT EXISTS idx_sd_interactions_ticket ON service_desk_interactions(ticket_id);
	CREATE INDEX IF NOT EXISTS idx_sd_surveys_ticket ON service_desk_surveys(ticket_id);
	CREATE INDEX IF NOT EXISTS idx_sd_surveys_ws_score ON service_desk_surveys(workspace_id, csat_score);
	CREATE INDEX IF NOT EXISTS idx_grc_frameworks_ws_code ON compliance_frameworks(workspace_id, framework_code);
	CREATE INDEX IF NOT EXISTS idx_grc_frameworks_ws_status ON compliance_frameworks(workspace_id, status);
	CREATE INDEX IF NOT EXISTS idx_grc_controls_fw ON compliance_controls(framework_id);
	CREATE INDEX IF NOT EXISTS idx_grc_controls_ws_code ON compliance_controls(workspace_id, control_code);
	CREATE INDEX IF NOT EXISTS idx_grc_controls_ws_domain ON compliance_controls(workspace_id, domain);
	CREATE INDEX IF NOT EXISTS idx_grc_evidence_ctrl ON compliance_evidence(control_id);
	CREATE INDEX IF NOT EXISTS idx_grc_evidence_ws_status ON compliance_evidence(workspace_id, review_status);
	CREATE INDEX IF NOT EXISTS idx_grc_assessments_fw ON compliance_assessments(framework_id);
	CREATE INDEX IF NOT EXISTS idx_grc_assessments_ws_status ON compliance_assessments(workspace_id, status);
	CREATE INDEX IF NOT EXISTS idx_grc_findings_assess ON compliance_findings(assessment_id);
	CREATE INDEX IF NOT EXISTS idx_grc_findings_ctrl ON compliance_findings(control_id);
	CREATE INDEX IF NOT EXISTS idx_grc_findings_ws_status ON compliance_findings(workspace_id, status);
	CREATE INDEX IF NOT EXISTS idx_wf_skills_ws_code ON workforce_skills(workspace_id, skill_code);
	CREATE INDEX IF NOT EXISTS idx_wf_skills_ws_cat ON workforce_skills(workspace_id, category);
	CREATE INDEX IF NOT EXISTS idx_wf_profiles_ws_user ON workforce_skill_profiles(workspace_id, user_id);
	CREATE INDEX IF NOT EXISTS idx_wf_profiles_skill ON workforce_skill_profiles(skill_id);
	CREATE INDEX IF NOT EXISTS idx_wf_certs_ws_user ON workforce_certifications(workspace_id, user_id);
	CREATE INDEX IF NOT EXISTS idx_wf_certs_ws_status ON workforce_certifications(workspace_id, status);
	CREATE INDEX IF NOT EXISTS idx_wf_roles_ws_name ON workforce_role_competencies(workspace_id, role_name);
	CREATE INDEX IF NOT EXISTS idx_wf_roles_skill ON workforce_role_competencies(skill_id);
	CREATE INDEX IF NOT EXISTS idx_wf_trainings_ws_user ON workforce_trainings(workspace_id, user_id);
	CREATE INDEX IF NOT EXISTS idx_wf_trainings_ws_status ON workforce_trainings(workspace_id, status);
	CREATE INDEX IF NOT EXISTS idx_brm_accounts_ws_code ON brm_accounts(workspace_id, account_code);
	CREATE INDEX IF NOT EXISTS idx_brm_accounts_ws_health ON brm_accounts(workspace_id, health_status);
	CREATE INDEX IF NOT EXISTS idx_brm_stakeholders_acc ON brm_stakeholders(account_id);
	CREATE INDEX IF NOT EXISTS idx_brm_stakeholders_ws_sent ON brm_stakeholders(workspace_id, sentiment);
	CREATE INDEX IF NOT EXISTS idx_brm_engagements_acc ON brm_engagements(account_id);
	CREATE INDEX IF NOT EXISTS idx_brm_engagements_ws_type ON brm_engagements(workspace_id, engagement_type);
	CREATE INDEX IF NOT EXISTS idx_brm_commitments_acc ON brm_commitments(account_id);
	CREATE INDEX IF NOT EXISTS idx_brm_commitments_ws_status ON brm_commitments(workspace_id, status);
	CREATE INDEX IF NOT EXISTS idx_arch_blueprints_ws_code ON arch_blueprints(workspace_id, code);
	CREATE INDEX IF NOT EXISTS idx_arch_blueprints_ws_domain ON arch_blueprints(workspace_id, domain);
	CREATE INDEX IF NOT EXISTS idx_arch_decisions_ws_code ON arch_decisions(workspace_id, adr_code);
	CREATE INDEX IF NOT EXISTS idx_arch_decisions_bp ON arch_decisions(blueprint_id);
	CREATE INDEX IF NOT EXISTS idx_arch_standards_ws_ring ON arch_standards(workspace_id, ring);
	CREATE INDEX IF NOT EXISTS idx_arch_standards_ws_quad ON arch_standards(workspace_id, quadrant);
	CREATE INDEX IF NOT EXISTS idx_arch_reviews_bp ON arch_reviews(blueprint_id);
	CREATE INDEX IF NOT EXISTS idx_arch_reviews_ws_outcome ON arch_reviews(workspace_id, outcome);
	CREATE INDEX IF NOT EXISTS idx_meas_metrics_ws_code ON measurement_metrics(workspace_id, code);
	CREATE INDEX IF NOT EXISTS idx_meas_metrics_ws_cat ON measurement_metrics(workspace_id, category);
	CREATE INDEX IF NOT EXISTS idx_meas_dp_metric ON measurement_datapoints(metric_id);
	CREATE INDEX IF NOT EXISTS idx_meas_dp_ws_status ON measurement_datapoints(workspace_id, status);
	CREATE INDEX IF NOT EXISTS idx_meas_dash_ws_type ON measurement_dashboards(workspace_id, dashboard_type);
	CREATE INDEX IF NOT EXISTS idx_meas_reports_ws_sched ON measurement_reports(workspace_id, schedule);
	CREATE INDEX IF NOT EXISTS idx_meas_reports_dash ON measurement_reports(dashboard_id);
	CREATE INDEX IF NOT EXISTS idx_strat_pillars_ws_code ON strategy_pillars(workspace_id, code);
	CREATE INDEX IF NOT EXISTS idx_strat_pillars_ws_cat ON strategy_pillars(workspace_id, category);
	CREATE INDEX IF NOT EXISTS idx_strat_obj_pillar ON strategy_objectives(pillar_id);
	CREATE INDEX IF NOT EXISTS idx_strat_obj_ws_status ON strategy_objectives(workspace_id, status);
	CREATE INDEX IF NOT EXISTS idx_strat_init_obj ON strategy_initiatives(objective_id);
	CREATE INDEX IF NOT EXISTS idx_strat_init_ws_status ON strategy_initiatives(workspace_id, status);
	CREATE INDEX IF NOT EXISTS idx_ocm_prog_ws_code ON ocm_programs(workspace_id, code);
	CREATE INDEX IF NOT EXISTS idx_ocm_prog_ws_status ON ocm_programs(workspace_id, status);
	CREATE INDEX IF NOT EXISTS idx_ocm_assess_prog ON ocm_assessments(program_id);
	CREATE INDEX IF NOT EXISTS idx_ocm_comm_prog ON ocm_communications(program_id);
	CREATE INDEX IF NOT EXISTS idx_ocm_comm_ws_status ON ocm_communications(workspace_id, status);
	CREATE INDEX IF NOT EXISTS idx_design_pkg_ws_code ON design_packages(workspace_id, code);
	CREATE INDEX IF NOT EXISTS idx_design_pkg_ws_tier ON design_packages(workspace_id, service_tier);
	CREATE INDEX IF NOT EXISTS idx_design_req_pkg ON design_requirements(package_id);
	CREATE INDEX IF NOT EXISTS idx_design_req_ws_status ON design_requirements(workspace_id, status);
	CREATE INDEX IF NOT EXISTS idx_design_orr_pkg ON design_readiness_checks(package_id);
	CREATE INDEX IF NOT EXISTS idx_design_orr_ws_status ON design_readiness_checks(workspace_id, status);
	CREATE INDEX IF NOT EXISTS idx_infra_clusters_ws_code ON infra_clusters(workspace_id, code);
	CREATE INDEX IF NOT EXISTS idx_infra_clusters_ws_health ON infra_clusters(workspace_id, health_status);
	CREATE INDEX IF NOT EXISTS idx_infra_maint_cluster ON infra_maintenance_windows(cluster_id);
	CREATE INDEX IF NOT EXISTS idx_infra_maint_ws_status ON infra_maintenance_windows(workspace_id, status);
	CREATE INDEX IF NOT EXISTS idx_sdlc_art_ws_code ON sdlc_artifacts(workspace_id, code);
	CREATE INDEX IF NOT EXISTS idx_sdlc_art_ws_status ON sdlc_artifacts(workspace_id, status);
	CREATE INDEX IF NOT EXISTS idx_vs_stages_ws_stream ON value_stream_stages(workspace_id, stream_name);
	CREATE INDEX IF NOT EXISTS idx_vs_stages_ws_code ON value_stream_stages(workspace_id, code);
	CREATE INDEX IF NOT EXISTS idx_drift_base_ws_code ON drift_baselines(workspace_id, code);
	CREATE INDEX IF NOT EXISTS idx_drift_find_base ON drift_findings(baseline_id);
	CREATE INDEX IF NOT EXISTS idx_drift_find_ws_status ON drift_findings(workspace_id, status);
	CREATE INDEX IF NOT EXISTS idx_dg_assets_ws_code ON datagov_assets(workspace_id, code);
	CREATE INDEX IF NOT EXISTS idx_dg_assets_ws_class ON datagov_assets(workspace_id, classification);
	CREATE INDEX IF NOT EXISTS idx_dg_policies_ws_code ON datagov_policies(workspace_id, code);
	CREATE INDEX IF NOT EXISTS idx_dg_dsars_ws_status ON datagov_dsars(workspace_id, status);
	CREATE INDEX IF NOT EXISTS idx_dg_models_ws_code ON datagov_ai_models(workspace_id, code);
	CREATE INDEX IF NOT EXISTS idx_dg_models_ws_risk ON datagov_ai_models(workspace_id, risk_tier);
	CREATE INDEX IF NOT EXISTS idx_dg_inc_asset ON datagov_incidents(asset_id);
	CREATE INDEX IF NOT EXISTS idx_dg_inc_ws_status ON datagov_incidents(workspace_id, status);
	CREATE INDEX IF NOT EXISTS idx_ff_flags_ws_key ON feature_flags(workspace_id, flag_key);
	CREATE INDEX IF NOT EXISTS idx_ff_flags_ws_env ON feature_flags(workspace_id, environment);
	CREATE INDEX IF NOT EXISTS idx_ff_rules_flag_prio ON feature_flag_rules(flag_id, priority);
	CREATE INDEX IF NOT EXISTS idx_ff_evals_flag_time ON feature_flag_evaluations(flag_id, evaluated_at DESC);
	CREATE INDEX IF NOT EXISTS idx_ff_evals_ws_subj ON feature_flag_evaluations(workspace_id, subject_key);
	CREATE INDEX IF NOT EXISTS idx_ff_exp_flag_status ON feature_flag_experiments(flag_id, status);
	CREATE INDEX IF NOT EXISTS idx_ff_exp_ws_status ON feature_flag_experiments(workspace_id, status);
	CREATE INDEX IF NOT EXISTS idx_apigw_routes_ws_status ON apigw_routes(workspace_id, status);
	CREATE INDEX IF NOT EXISTS idx_apigw_keys_ws_status ON apigw_api_keys(workspace_id, status);
	CREATE INDEX IF NOT EXISTS idx_apigw_keys_hash ON apigw_api_keys(key_hash);
	CREATE INDEX IF NOT EXISTS idx_apigw_traffic_route_time ON apigw_traffic_events(route_id, recorded_at DESC);
	CREATE INDEX IF NOT EXISTS idx_apigw_traffic_ws_time ON apigw_traffic_events(workspace_id, recorded_at DESC);
	CREATE INDEX IF NOT EXISTS idx_vault_sec_ws_env ON vault_secrets(workspace_id, environment);
	CREATE INDEX IF NOT EXISTS idx_vault_sec_ws_status ON vault_secrets(workspace_id, status);
	CREATE INDEX IF NOT EXISTS idx_vault_ver_secret ON vault_secret_versions(secret_id, version_number DESC);
	CREATE INDEX IF NOT EXISTS idx_vault_cert_ws_status ON vault_certificates(workspace_id, status);
	CREATE INDEX IF NOT EXISTS idx_vault_cert_not_after ON vault_certificates(not_after);
	CREATE INDEX IF NOT EXISTS idx_vault_logs_ws_time ON vault_access_logs(workspace_id, occurred_at DESC);
	CREATE INDEX IF NOT EXISTS idx_vault_logs_res ON vault_access_logs(resource_id);
	CREATE INDEX IF NOT EXISTS idx_chaos_exp_ws_status ON chaos_experiments(workspace_id, status);
	CREATE INDEX IF NOT EXISTS idx_chaos_exp_svc ON chaos_experiments(target_service);
	CREATE INDEX IF NOT EXISTS idx_chaos_gd_ws_status ON chaos_gamedays(workspace_id, status);
	CREATE INDEX IF NOT EXISTS idx_obs_slos_ws_status ON obs_slos(workspace_id, status);
	CREATE INDEX IF NOT EXISTS idx_obs_slos_ws_svc ON obs_slos(workspace_id, service_name);
	CREATE INDEX IF NOT EXISTS idx_obs_pipe_ws_sig ON obs_pipelines(workspace_id, signal_type);
	CREATE INDEX IF NOT EXISTS idx_obs_alerts_ws_slo ON obs_alert_rules(workspace_id, slo_id);
	CREATE INDEX IF NOT EXISTS idx_obs_probes_ws_status ON obs_synthetic_probes(workspace_id, status);
	CREATE INDEX IF NOT EXISTS idx_obs_anom_ws_status ON obs_trace_anomalies(workspace_id, status);
	CREATE INDEX IF NOT EXISTS idx_obs_anom_ws_svc ON obs_trace_anomalies(workspace_id, service_name);
	CREATE INDEX IF NOT EXISTS idx_idp_comp_ws_type ON idp_components(workspace_id, component_type);
	CREATE INDEX IF NOT EXISTS idx_idp_comp_ws_life ON idp_components(workspace_id, lifecycle);
	CREATE INDEX IF NOT EXISTS idx_idp_tpl_ws_status ON idp_templates(workspace_id, status);
	CREATE INDEX IF NOT EXISTS idx_idp_run_tpl ON idp_scaffold_runs(template_id);
	CREATE INDEX IF NOT EXISTS idx_idp_run_ws_status ON idp_scaffold_runs(workspace_id, status);
	CREATE INDEX IF NOT EXISTS idx_idp_docs_comp ON idp_techdocs(component_id);
	CREATE INDEX IF NOT EXISTS idx_idp_sc_comp ON idp_scorecards(component_id);
	CREATE INDEX IF NOT EXISTS idx_idp_sc_ws_status ON idp_scorecards(workspace_id, status);
	CREATE INDEX IF NOT EXISTS idx_sc_art_ws_status ON sc_artifacts(workspace_id, status);
	CREATE INDEX IF NOT EXISTS idx_sc_art_ws_type ON sc_artifacts(workspace_id, artifact_type);
	CREATE INDEX IF NOT EXISTS idx_sc_sbom_art ON sc_sboms(artifact_id);
	CREATE INDEX IF NOT EXISTS idx_sc_att_art ON sc_attestations(artifact_id);
	CREATE INDEX IF NOT EXISTS idx_sc_pol_ws_en ON sc_policies(workspace_id, enabled);
	CREATE INDEX IF NOT EXISTS idx_sc_viol_art ON sc_violations(artifact_id);
	CREATE INDEX IF NOT EXISTS idx_sc_viol_ws_status ON sc_violations(workspace_id, status);
	CREATE INDEX IF NOT EXISTS idx_dr_plans_ws_status ON dr_failover_plans(workspace_id, status);
	CREATE INDEX IF NOT EXISTS idx_dr_backups_plan ON dr_backups(plan_id);
	CREATE INDEX IF NOT EXISTS idx_dr_backups_ws_status ON dr_backups(workspace_id, status);
	CREATE INDEX IF NOT EXISTS idx_dr_drills_plan ON dr_drills(plan_id);
	CREATE INDEX IF NOT EXISTS idx_dr_drills_ws_status ON dr_drills(workspace_id, status);
	CREATE INDEX IF NOT EXISTS idx_dr_alerts_ws_status ON dr_replication_alerts(workspace_id, status);
	CREATE INDEX IF NOT EXISTS idx_bill_plans_ws_tier ON billing_plans(workspace_id, tier);
	CREATE INDEX IF NOT EXISTS idx_bill_subs_ws_status ON billing_subscriptions(workspace_id, status);
	CREATE INDEX IF NOT EXISTS idx_bill_subs_tenant ON billing_subscriptions(tenant_id);
	CREATE INDEX IF NOT EXISTS idx_bill_usage_sub ON billing_usage_events(subscription_id, recorded_at DESC);
	CREATE INDEX IF NOT EXISTS idx_bill_ent_sub ON billing_entitlements(subscription_id);
	CREATE INDEX IF NOT EXISTS idx_bill_adj_sub ON billing_adjustments(subscription_id);
	CREATE INDEX IF NOT EXISTS idx_pm_ws_status ON postmortems(workspace_id, status);
	CREATE INDEX IF NOT EXISTS idx_pm_ws_sev ON postmortems(workspace_id, severity);
	CREATE INDEX IF NOT EXISTS idx_pm_act_pm ON postmortem_action_items(postmortem_id);
	CREATE INDEX IF NOT EXISTS idx_pm_act_ws_status ON postmortem_action_items(workspace_id, status);
	CREATE INDEX IF NOT EXISTS idx_ops_rb_ws_cat ON ops_runbooks(workspace_id, category);
	CREATE INDEX IF NOT EXISTS idx_ops_rb_ws_svc ON ops_runbooks(workspace_id, service_name);
	CREATE INDEX IF NOT EXISTS idx_ops_rb_exec_rb ON ops_runbook_executions(runbook_id, started_at DESC);
	CREATE INDEX IF NOT EXISTS idx_ops_rb_exec_ws_status ON ops_runbook_executions(workspace_id, status);
	CREATE INDEX IF NOT EXISTS idx_ops_rb_steps_rb ON ops_runbook_steps(runbook_id, step_order ASC);
	CREATE INDEX IF NOT EXISTS idx_ops_rb_sched_rb ON ops_runbook_schedules(runbook_id);
	CREATE INDEX IF NOT EXISTS idx_ops_rb_app_exec ON ops_runbook_approvals(execution_id);
	CREATE INDEX IF NOT EXISTS idx_ops_rb_app_ws_status ON ops_runbook_approvals(workspace_id, status);
	CREATE INDEX IF NOT EXISTS idx_dp_ws_engine ON data_pipelines(workspace_id, engine);
	CREATE INDEX IF NOT EXISTS idx_dp_ws_status ON data_pipelines(workspace_id, status);
	CREATE INDEX IF NOT EXISTS idx_dp_runs_pipe ON data_pipeline_runs(pipeline_id, started_at DESC);
	CREATE INDEX IF NOT EXISTS idx_dp_runs_ws_status ON data_pipeline_runs(workspace_id, status);
	CREATE INDEX IF NOT EXISTS idx_dp_qc_pipe ON data_pipeline_quality_checks(pipeline_id, evaluated_at DESC);
	CREATE INDEX IF NOT EXISTS idx_dp_qc_ws_status ON data_pipeline_quality_checks(workspace_id, status);
	CREATE INDEX IF NOT EXISTS idx_dp_sc_pipe ON data_pipeline_schema_contracts(pipeline_id);
	CREATE INDEX IF NOT EXISTS idx_dp_sc_ws ON data_pipeline_schema_contracts(workspace_id);
	CREATE INDEX IF NOT EXISTS idx_mlops_models_ws_fw ON mlops_models(workspace_id, framework);
	CREATE INDEX IF NOT EXISTS idx_mlops_ver_model ON mlops_model_versions(model_id, created_at DESC);
	CREATE INDEX IF NOT EXISTS idx_mlops_ep_ws_status ON mlops_inference_endpoints(workspace_id, status);
	CREATE INDEX IF NOT EXISTS idx_mlops_ep_model ON mlops_inference_endpoints(model_id);
	CREATE INDEX IF NOT EXISTS idx_mlops_bench_model ON mlops_eval_benchmarks(model_id, evaluated_at DESC);
	CREATE INDEX IF NOT EXISTS idx_mlops_bench_ws_passed ON mlops_eval_benchmarks(workspace_id, passed);
	CREATE INDEX IF NOT EXISTS idx_iam_roles_ws_risk ON iam_roles(workspace_id, risk_tier);
	CREATE INDEX IF NOT EXISTS idx_iam_policies_role ON iam_policies(role_id);
	CREATE INDEX IF NOT EXISTS idx_iam_grants_ws_status ON iam_access_grants(workspace_id, status);
	CREATE INDEX IF NOT EXISTS idx_iam_grants_principal ON iam_access_grants(principal);
	CREATE INDEX IF NOT EXISTS idx_iam_reviews_ws_status ON iam_access_reviews(workspace_id, status);
	CREATE INDEX IF NOT EXISTS idx_iam_sessions_ws_status ON iam_privileged_sessions(workspace_id, status);
	CREATE INDEX IF NOT EXISTS idx_mesh_nodes_ws_region ON mesh_nodes(workspace_id, region);
	CREATE INDEX IF NOT EXISTS idx_mesh_rules_node ON mesh_traffic_rules(node_id);
	CREATE INDEX IF NOT EXISTS idx_mesh_certs_ws_status ON mesh_mtls_certs(workspace_id, status);
	CREATE INDEX IF NOT EXISTS idx_mesh_cb_node ON mesh_circuit_breakers(node_id);
	CREATE INDEX IF NOT EXISTS idx_mesh_cb_ws_state ON mesh_circuit_breakers(workspace_id, state);
	CREATE INDEX IF NOT EXISTS idx_mesh_canary_ws_status ON mesh_canary_rollouts(workspace_id, status);
	CREATE INDEX IF NOT EXISTS idx_edge_dist_ws_status ON edge_distributions(workspace_id, status);
	CREATE INDEX IF NOT EXISTS idx_edge_cache_dist ON edge_cache_rules(distribution_id);
	CREATE INDEX IF NOT EXISTS idx_edge_waf_dist ON edge_waf_policies(distribution_id, priority ASC);
	CREATE INDEX IF NOT EXISTS idx_edge_geo_dist ON edge_geo_rules(distribution_id);
	CREATE INDEX IF NOT EXISTS idx_edge_purge_ws_status ON edge_purge_jobs(workspace_id, status);
	CREATE INDEX IF NOT EXISTS idx_stream_topics_ws_broker ON stream_topics(workspace_id, broker);
	CREATE INDEX IF NOT EXISTS idx_stream_cg_topic ON stream_consumer_groups(topic_id);
	CREATE INDEX IF NOT EXISTS idx_stream_cg_ws_status ON stream_consumer_groups(workspace_id, status);
	CREATE INDEX IF NOT EXISTS idx_stream_dlq_ws_status ON stream_dlq_messages(workspace_id, status);
	CREATE INDEX IF NOT EXISTS idx_stream_dlq_topic ON stream_dlq_messages(topic_id, created_at DESC);
	CREATE INDEX IF NOT EXISTS idx_search_idx_ws_status ON search_indices(workspace_id, status);
	CREATE INDEX IF NOT EXISTS idx_search_alias_name ON search_aliases(workspace_id, alias_name);
	CREATE INDEX IF NOT EXISTS idx_search_syn_idx ON search_synonyms(index_id);
	CREATE INDEX IF NOT EXISTS idx_search_reindex_ws_status ON search_reindex_jobs(workspace_id, status);
	CREATE INDEX IF NOT EXISTS idx_search_prof_idx ON search_query_profiles(index_id, recorded_at DESC);
	CREATE INDEX IF NOT EXISTS idx_boards_ws_project ON boards(workspace_id, project_id);
	CREATE INDEX IF NOT EXISTS idx_board_columns_board_pos ON board_columns(board_id, position);
	CREATE INDEX IF NOT EXISTS idx_board_swimlanes_board_pos ON board_swimlanes(board_id, position);
	CREATE INDEX IF NOT EXISTS idx_board_cards_column_pos ON board_cards(column_id, position);
	CREATE INDEX IF NOT EXISTS idx_board_cards_board_completed ON board_cards(board_id, completed_at);
	CREATE INDEX IF NOT EXISTS idx_board_transitions_card ON board_card_transitions(card_id, transitioned_at);
	CREATE INDEX IF NOT EXISTS idx_board_transitions_board ON board_card_transitions(board_id, transitioned_at DESC);
	CREATE INDEX IF NOT EXISTS idx_reminders_status_due ON task_reminders(status, due_unix);
	CREATE INDEX IF NOT EXISTS idx_reminders_ws_task ON task_reminders(workspace_id, task_id);
	CREATE INDEX IF NOT EXISTS idx_reminders_recipient ON task_reminders(recipient, due_unix);
	CREATE INDEX IF NOT EXISTS idx_watchers_ws_user ON task_watchers(workspace_id, user_id);
	CREATE INDEX IF NOT EXISTS idx_estimation_sessions_ws ON estimation_sessions(workspace_id, status);
	CREATE INDEX IF NOT EXISTS idx_estimation_rounds_session ON estimation_rounds(session_id, status);
	CREATE INDEX IF NOT EXISTS idx_estimation_rounds_task ON estimation_rounds(workspace_id, task_id);
	CREATE INDEX IF NOT EXISTS idx_habits_ws_owner ON habits(workspace_id, owner, archived);
	CREATE INDEX IF NOT EXISTS idx_habit_check_ins_day ON habit_check_ins(day);
	CREATE INDEX IF NOT EXISTS idx_focus_sessions_user ON focus_sessions(workspace_id, user, started_at);
	CREATE INDEX IF NOT EXISTS idx_focus_sessions_task ON focus_sessions(workspace_id, task_id);
	CREATE UNIQUE INDEX IF NOT EXISTS idx_focus_sessions_one_active ON focus_sessions(workspace_id, user) WHERE status IN ('running', 'paused');
	CREATE INDEX IF NOT EXISTS idx_focus_interruptions_session ON focus_interruptions(session_id);
	CREATE INDEX IF NOT EXISTS idx_retros_ws ON retros(workspace_id, phase);
	CREATE INDEX IF NOT EXISTS idx_retro_cards_retro ON retro_cards(retro_id, column_name);
	CREATE INDEX IF NOT EXISTS idx_retro_votes_retro_voter ON retro_votes(retro_id, voter);
	CREATE INDEX IF NOT EXISTS idx_retro_votes_card ON retro_votes(card_id);
	CREATE INDEX IF NOT EXISTS idx_retro_actions_ws ON retro_action_items(workspace_id, status);
	CREATE UNIQUE INDEX IF NOT EXISTS idx_handoffs_one_open_per_task ON handoffs(workspace_id, task_id) WHERE status IN ('draft', 'pending');
	CREATE INDEX IF NOT EXISTS idx_handoffs_to_user ON handoffs(workspace_id, to_user, status);
	CREATE INDEX IF NOT EXISTS idx_handoffs_from_user ON handoffs(workspace_id, from_user, status);
	CREATE INDEX IF NOT EXISTS idx_handoffs_expiry ON handoffs(status, expires_unix);
	CREATE INDEX IF NOT EXISTS idx_handoff_items_handoff ON handoff_checklist_items(handoff_id, position);
	`

	_, err = db.Exec(indexQuery)
	return err
}
