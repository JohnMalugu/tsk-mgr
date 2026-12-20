package repository

import (
	"database/sql"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/JohnMalugu/tsk-mgr-api/internal/model"
)

// RunbookRepository defines persistence operations for operational runbooks, steps, executions, schedules, and approvals
type RunbookRepository interface {
	CreateRunbook(rb *model.OpsRunbook) error
	GetRunbookByID(id string) (*model.OpsRunbook, error)
	ListRunbooks(filter model.RunbookFilter) ([]model.OpsRunbook, int, error)
	UpdateRunbook(rb *model.OpsRunbook) error
	IncrementRunbookExecutions(id string) error
	DeleteRunbook(id string) error

	CreateStep(step *model.OpsRunbookStep) error
	ListStepsByRunbook(runbookID string) ([]model.OpsRunbookStep, error)
	DeleteStep(id string) error

	CreateExecution(ex *model.OpsRunbookExecution) error
	GetExecutionByID(id string) (*model.OpsRunbookExecution, error)
	ListExecutions(filter model.RunbookExecutionFilter) ([]model.OpsRunbookExecution, int, error)
	UpdateExecution(ex *model.OpsRunbookExecution) error
	DeleteExecution(id string) error

	CreateSchedule(sc *model.OpsRunbookSchedule) error
	ListSchedules(filter model.OpsRunbookScheduleFilter) ([]model.OpsRunbookSchedule, int, error)
	DeleteSchedule(id string) error

	CreateApproval(app *model.OpsRunbookApproval) error
	GetApprovalByID(id string) (*model.OpsRunbookApproval, error)
	ListApprovals(filter model.OpsRunbookApprovalFilter) ([]model.OpsRunbookApproval, int, error)
	DecideApproval(id, approver string, status model.OpsRunbookApprovalStatus, comment string, at time.Time) error
	DeleteApproval(id string) error

	GetRunbookAnalytics(workspaceID string) (*model.RunbookAnalytics, error)
}

type sqliteRunbookRepository struct {
	db *sql.DB
}

// NewRunbookRepository creates a new SQLite-backed RunbookRepository
func NewRunbookRepository(db *sql.DB) RunbookRepository {
	return &sqliteRunbookRepository{db: db}
}

func scanOpsRunbook(row interface{ Scan(...any) error }) (*model.OpsRunbook, error) {
	var rb model.OpsRunbook
	var steps, owner sql.NullString
	err := row.Scan(
		&rb.ID, &rb.WorkspaceID, &rb.Code, &rb.Title, &rb.Category, &rb.ServiceName,
		&rb.AutomationLevel, &rb.EstimatedMinutes, &steps, &rb.Status, &owner,
		&rb.ExecutionCount, &rb.CreatedAt, &rb.UpdatedAt,
	)
	if err != nil {
		return nil, err
	}
	rb.StepsMarkdown = steps.String
	rb.Owner = owner.String
	return &rb, nil
}

func (r *sqliteRunbookRepository) CreateRunbook(rb *model.OpsRunbook) error {
	query := `
		INSERT INTO ops_runbooks (
			id, workspace_id, code, title, category, service_name, automation_level,
			estimated_minutes, steps_markdown, status, owner, execution_count, created_at, updated_at
		) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
	`
	_, err := r.db.Exec(
		query,
		rb.ID, rb.WorkspaceID, rb.Code, rb.Title, rb.Category, rb.ServiceName,
		rb.AutomationLevel, rb.EstimatedMinutes, rb.StepsMarkdown, rb.Status,
		rb.Owner, rb.ExecutionCount, rb.CreatedAt, rb.UpdatedAt,
	)
	return err
}

func (r *sqliteRunbookRepository) GetRunbookByID(id string) (*model.OpsRunbook, error) {
	query := `
		SELECT id, workspace_id, code, title, category, service_name, automation_level,
		       estimated_minutes, steps_markdown, status, owner, execution_count, created_at, updated_at
		FROM ops_runbooks WHERE id = ?
	`
	rb, err := scanOpsRunbook(r.db.QueryRow(query, id))
	if errors.Is(err, sql.ErrNoRows) {
		return nil, fmt.Errorf("runbook not found: %s", id)
	}
	return rb, err
}

func (r *sqliteRunbookRepository) ListRunbooks(filter model.RunbookFilter) ([]model.OpsRunbook, int, error) {
	var conds []string
	var args []any

	if filter.WorkspaceID != "" {
		conds = append(conds, "workspace_id = ?")
		args = append(args, filter.WorkspaceID)
	}
	if filter.Category != "" {
		conds = append(conds, "category = ?")
		args = append(args, filter.Category)
	}
	if filter.ServiceName != "" {
		conds = append(conds, "service_name = ?")
		args = append(args, filter.ServiceName)
	}
	if filter.AutomationLevel != "" {
		conds = append(conds, "automation_level = ?")
		args = append(args, filter.AutomationLevel)
	}
	if filter.Search != "" {
		conds = append(conds, "(title LIKE ? OR code LIKE ? OR service_name LIKE ?)")
		like := "%" + filter.Search + "%"
		args = append(args, like, like, like)
	}

	where := ""
	if len(conds) > 0 {
		where = "WHERE " + strings.Join(conds, " AND ")
	}

	var total int
	if err := r.db.QueryRow("SELECT COUNT(*) FROM ops_runbooks "+where, args...).Scan(&total); err != nil {
		return nil, 0, err
	}

	limit := filter.Limit
	if limit <= 0 {
		limit = 50
	}
	offset := filter.Offset
	if offset < 0 {
		offset = 0
	}

	query := fmt.Sprintf(`
		SELECT id, workspace_id, code, title, category, service_name, automation_level,
		       estimated_minutes, steps_markdown, status, owner, execution_count, created_at, updated_at
		FROM ops_runbooks %s
		ORDER BY execution_count DESC, updated_at DESC
		LIMIT ? OFFSET ?
	`, where)

	rows, err := r.db.Query(query, append(args, limit, offset)...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	items := make([]model.OpsRunbook, 0)
	for rows.Next() {
		rb, err := scanOpsRunbook(rows)
		if err != nil {
			return nil, 0, err
		}
		items = append(items, *rb)
	}
	return items, total, rows.Err()
}

func (r *sqliteRunbookRepository) UpdateRunbook(rb *model.OpsRunbook) error {
	rb.UpdatedAt = time.Now().UTC()
	query := `
		UPDATE ops_runbooks
		SET title = ?, automation_level = ?, estimated_minutes = ?, steps_markdown = ?, status = ?, updated_at = ?
		WHERE id = ?
	`
	res, err := r.db.Exec(
		query,
		rb.Title, rb.AutomationLevel, rb.EstimatedMinutes, rb.StepsMarkdown, rb.Status, rb.UpdatedAt, rb.ID,
	)
	if err != nil {
		return err
	}
	affected, _ := res.RowsAffected()
	if affected == 0 {
		return fmt.Errorf("runbook not found: %s", rb.ID)
	}
	return nil
}

func (r *sqliteRunbookRepository) IncrementRunbookExecutions(id string) error {
	_, err := r.db.Exec(`UPDATE ops_runbooks SET execution_count = execution_count + 1, updated_at = ? WHERE id = ?`, time.Now().UTC(), id)
	return err
}

func (r *sqliteRunbookRepository) DeleteRunbook(id string) error {
	res, err := r.db.Exec("DELETE FROM ops_runbooks WHERE id = ?", id)
	if err != nil {
		return err
	}
	affected, _ := res.RowsAffected()
	if affected == 0 {
		return fmt.Errorf("runbook not found: %s", id)
	}
	return nil
}

func (r *sqliteRunbookRepository) CreateStep(step *model.OpsRunbookStep) error {
	contInt := 0
	if step.ContinueOnError {
		contInt = 1
	}
	query := `
		INSERT INTO ops_runbook_steps (
			id, workspace_id, runbook_id, step_order, title, step_type,
			command_or_url, timeout_seconds, continue_on_error, created_at
		) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
	`
	_, err := r.db.Exec(
		query,
		step.ID, step.WorkspaceID, step.RunbookID, step.StepOrder, step.Title,
		step.StepType, step.CommandOrURL, step.TimeoutSeconds, contInt, step.CreatedAt,
	)
	return err
}

func (r *sqliteRunbookRepository) ListStepsByRunbook(runbookID string) ([]model.OpsRunbookStep, error) {
	query := `
		SELECT id, workspace_id, runbook_id, step_order, title, step_type,
		       command_or_url, timeout_seconds, continue_on_error, created_at
		FROM ops_runbook_steps
		WHERE runbook_id = ?
		ORDER BY step_order ASC, created_at ASC
	`
	rows, err := r.db.Query(query, runbookID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	steps := make([]model.OpsRunbookStep, 0)
	for rows.Next() {
		var st model.OpsRunbookStep
		var cmd sql.NullString
		var contInt int
		if err := rows.Scan(
			&st.ID, &st.WorkspaceID, &st.RunbookID, &st.StepOrder, &st.Title,
			&st.StepType, &cmd, &st.TimeoutSeconds, &contInt, &st.CreatedAt,
		); err != nil {
			return nil, err
		}
		st.CommandOrURL = cmd.String
		st.ContinueOnError = contInt != 0
		steps = append(steps, st)
	}
	return steps, rows.Err()
}

func (r *sqliteRunbookRepository) DeleteStep(id string) error {
	res, err := r.db.Exec("DELETE FROM ops_runbook_steps WHERE id = ?", id)
	if err != nil {
		return err
	}
	affected, _ := res.RowsAffected()
	if affected == 0 {
		return fmt.Errorf("runbook step not found: %s", id)
	}
	return nil
}

func scanOpsRunbookExecution(row interface{ Scan(...any) error }) (*model.OpsRunbookExecution, error) {
	var ex model.OpsRunbookExecution
	var trigBy, out sql.NullString
	var comp sql.NullTime
	err := row.Scan(
		&ex.ID, &ex.WorkspaceID, &ex.RunbookID, &trigBy, &ex.TriggerSource,
		&ex.Environment, &ex.Status, &ex.DurationSeconds, &out, &ex.StartedAt, &comp,
	)
	if err != nil {
		return nil, err
	}
	ex.TriggeredBy = trigBy.String
	ex.OutputSummary = out.String
	if comp.Valid {
		t := comp.Time
		ex.CompletedAt = &t
	}
	return &ex, nil
}

func (r *sqliteRunbookRepository) CreateExecution(ex *model.OpsRunbookExecution) error {
	query := `
		INSERT INTO ops_runbook_executions (
			id, workspace_id, runbook_id, triggered_by, trigger_source, environment,
			status, duration_seconds, output_summary, started_at, completed_at
		) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
	`
	_, err := r.db.Exec(
		query,
		ex.ID, ex.WorkspaceID, ex.RunbookID, ex.TriggeredBy, ex.TriggerSource,
		ex.Environment, ex.Status, ex.DurationSeconds, ex.OutputSummary, ex.StartedAt, ex.CompletedAt,
	)
	return err
}

func (r *sqliteRunbookRepository) GetExecutionByID(id string) (*model.OpsRunbookExecution, error) {
	query := `
		SELECT id, workspace_id, runbook_id, triggered_by, trigger_source, environment,
		       status, duration_seconds, output_summary, started_at, completed_at
		FROM ops_runbook_executions WHERE id = ?
	`
	ex, err := scanOpsRunbookExecution(r.db.QueryRow(query, id))
	if errors.Is(err, sql.ErrNoRows) {
		return nil, fmt.Errorf("runbook execution not found: %s", id)
	}
	return ex, err
}

func (r *sqliteRunbookRepository) ListExecutions(filter model.RunbookExecutionFilter) ([]model.OpsRunbookExecution, int, error) {
	var conds []string
	var args []any

	if filter.WorkspaceID != "" {
		conds = append(conds, "workspace_id = ?")
		args = append(args, filter.WorkspaceID)
	}
	if filter.RunbookID != "" {
		conds = append(conds, "runbook_id = ?")
		args = append(args, filter.RunbookID)
	}
	if filter.Status != "" {
		conds = append(conds, "status = ?")
		args = append(args, filter.Status)
	}

	where := ""
	if len(conds) > 0 {
		where = "WHERE " + strings.Join(conds, " AND ")
	}

	var total int
	if err := r.db.QueryRow("SELECT COUNT(*) FROM ops_runbook_executions "+where, args...).Scan(&total); err != nil {
		return nil, 0, err
	}

	limit := filter.Limit
	if limit <= 0 {
		limit = 50
	}
	offset := filter.Offset
	if offset < 0 {
		offset = 0
	}

	query := fmt.Sprintf(`
		SELECT id, workspace_id, runbook_id, triggered_by, trigger_source, environment,
		       status, duration_seconds, output_summary, started_at, completed_at
		FROM ops_runbook_executions %s
		ORDER BY started_at DESC
		LIMIT ? OFFSET ?
	`, where)

	rows, err := r.db.Query(query, append(args, limit, offset)...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	items := make([]model.OpsRunbookExecution, 0)
	for rows.Next() {
		ex, err := scanOpsRunbookExecution(rows)
		if err != nil {
			return nil, 0, err
		}
		items = append(items, *ex)
	}
	return items, total, rows.Err()
}

func (r *sqliteRunbookRepository) UpdateExecution(ex *model.OpsRunbookExecution) error {
	query := `
		UPDATE ops_runbook_executions
		SET status = ?, duration_seconds = ?, output_summary = ?, completed_at = ?
		WHERE id = ?
	`
	res, err := r.db.Exec(query, ex.Status, ex.DurationSeconds, ex.OutputSummary, ex.CompletedAt, ex.ID)
	if err != nil {
		return err
	}
	affected, _ := res.RowsAffected()
	if affected == 0 {
		return fmt.Errorf("runbook execution not found: %s", ex.ID)
	}
	return nil
}

func (r *sqliteRunbookRepository) DeleteExecution(id string) error {
	res, err := r.db.Exec("DELETE FROM ops_runbook_executions WHERE id = ?", id)
	if err != nil {
		return err
	}
	affected, _ := res.RowsAffected()
	if affected == 0 {
		return fmt.Errorf("runbook execution not found: %s", id)
	}
	return nil
}

func (r *sqliteRunbookRepository) CreateSchedule(sc *model.OpsRunbookSchedule) error {
	enInt := 0
	if sc.Enabled {
		enInt = 1
	}
	query := `
		INSERT INTO ops_runbook_schedules (
			id, workspace_id, runbook_id, cron_expr, environment, enabled,
			last_run_at, next_run_at, created_by, created_at, updated_at
		) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
	`
	_, err := r.db.Exec(
		query,
		sc.ID, sc.WorkspaceID, sc.RunbookID, sc.CronExpr, sc.Environment, enInt,
		sc.LastRunAt, sc.NextRunAt, sc.CreatedBy, sc.CreatedAt, sc.UpdatedAt,
	)
	return err
}

func (r *sqliteRunbookRepository) ListSchedules(filter model.OpsRunbookScheduleFilter) ([]model.OpsRunbookSchedule, int, error) {
	var conds []string
	var args []any

	if filter.WorkspaceID != "" {
		conds = append(conds, "workspace_id = ?")
		args = append(args, filter.WorkspaceID)
	}
	if filter.RunbookID != "" {
		conds = append(conds, "runbook_id = ?")
		args = append(args, filter.RunbookID)
	}
	if filter.Enabled != nil {
		if *filter.Enabled {
			conds = append(conds, "enabled = 1")
		} else {
			conds = append(conds, "enabled = 0")
		}
	}

	where := ""
	if len(conds) > 0 {
		where = "WHERE " + strings.Join(conds, " AND ")
	}

	var total int
	if err := r.db.QueryRow("SELECT COUNT(*) FROM ops_runbook_schedules "+where, args...).Scan(&total); err != nil {
		return nil, 0, err
	}

	limit := filter.Limit
	if limit <= 0 {
		limit = 50
	}
	offset := filter.Offset
	if offset < 0 {
		offset = 0
	}

	query := fmt.Sprintf(`
		SELECT id, workspace_id, runbook_id, cron_expr, environment, enabled,
		       last_run_at, next_run_at, created_by, created_at, updated_at
		FROM ops_runbook_schedules %s
		ORDER BY created_at DESC
		LIMIT ? OFFSET ?
	`, where)

	rows, err := r.db.Query(query, append(args, limit, offset)...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	items := make([]model.OpsRunbookSchedule, 0)
	for rows.Next() {
		var sc model.OpsRunbookSchedule
		var enInt int
		var lastRun, nextRun sql.NullTime
		var createdBy sql.NullString
		if err := rows.Scan(
			&sc.ID, &sc.WorkspaceID, &sc.RunbookID, &sc.CronExpr, &sc.Environment, &enInt,
			&lastRun, &nextRun, &createdBy, &sc.CreatedAt, &sc.UpdatedAt,
		); err != nil {
			return nil, 0, err
		}
		sc.Enabled = enInt != 0
		sc.CreatedBy = createdBy.String
		if lastRun.Valid {
			t := lastRun.Time
			sc.LastRunAt = &t
		}
		if nextRun.Valid {
			t := nextRun.Time
			sc.NextRunAt = &t
		}
		items = append(items, sc)
	}
	return items, total, rows.Err()
}

func (r *sqliteRunbookRepository) DeleteSchedule(id string) error {
	res, err := r.db.Exec("DELETE FROM ops_runbook_schedules WHERE id = ?", id)
	if err != nil {
		return err
	}
	affected, _ := res.RowsAffected()
	if affected == 0 {
		return fmt.Errorf("runbook schedule not found: %s", id)
	}
	return nil
}

func scanOpsRunbookApproval(row interface{ Scan(...any) error }) (*model.OpsRunbookApproval, error) {
	var a model.OpsRunbookApproval
	var reqBy, appr, comm sql.NullString
	var decided sql.NullTime
	err := row.Scan(
		&a.ID, &a.WorkspaceID, &a.ExecutionID, &reqBy, &appr, &a.Status, &comm, &decided, &a.CreatedAt,
	)
	if err != nil {
		return nil, err
	}
	a.RequestedBy = reqBy.String
	a.Approver = appr.String
	a.Comment = comm.String
	if decided.Valid {
		t := decided.Time
		a.DecidedAt = &t
	}
	return &a, nil
}

func (r *sqliteRunbookRepository) CreateApproval(app *model.OpsRunbookApproval) error {
	query := `
		INSERT INTO ops_runbook_approvals (
			id, workspace_id, execution_id, requested_by, approver, status, comment, decided_at, created_at
		) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?)
	`
	_, err := r.db.Exec(
		query,
		app.ID, app.WorkspaceID, app.ExecutionID, app.RequestedBy, app.Approver,
		app.Status, app.Comment, app.DecidedAt, app.CreatedAt,
	)
	return err
}

func (r *sqliteRunbookRepository) GetApprovalByID(id string) (*model.OpsRunbookApproval, error) {
	query := `
		SELECT id, workspace_id, execution_id, requested_by, approver, status, comment, decided_at, created_at
		FROM ops_runbook_approvals WHERE id = ?
	`
	a, err := scanOpsRunbookApproval(r.db.QueryRow(query, id))
	if errors.Is(err, sql.ErrNoRows) {
		return nil, fmt.Errorf("runbook approval not found: %s", id)
	}
	return a, err
}

func (r *sqliteRunbookRepository) ListApprovals(filter model.OpsRunbookApprovalFilter) ([]model.OpsRunbookApproval, int, error) {
	var conds []string
	var args []any

	if filter.WorkspaceID != "" {
		conds = append(conds, "workspace_id = ?")
		args = append(args, filter.WorkspaceID)
	}
	if filter.ExecutionID != "" {
		conds = append(conds, "execution_id = ?")
		args = append(args, filter.ExecutionID)
	}
	if filter.Status != "" {
		conds = append(conds, "status = ?")
		args = append(args, filter.Status)
	}

	where := ""
	if len(conds) > 0 {
		where = "WHERE " + strings.Join(conds, " AND ")
	}

	var total int
	if err := r.db.QueryRow("SELECT COUNT(*) FROM ops_runbook_approvals "+where, args...).Scan(&total); err != nil {
		return nil, 0, err
	}

	limit := filter.Limit
	if limit <= 0 {
		limit = 50
	}
	offset := filter.Offset
	if offset < 0 {
		offset = 0
	}

	query := fmt.Sprintf(`
		SELECT id, workspace_id, execution_id, requested_by, approver, status, comment, decided_at, created_at
		FROM ops_runbook_approvals %s
		ORDER BY created_at DESC
		LIMIT ? OFFSET ?
	`, where)

	rows, err := r.db.Query(query, append(args, limit, offset)...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	items := make([]model.OpsRunbookApproval, 0)
	for rows.Next() {
		a, err := scanOpsRunbookApproval(rows)
		if err != nil {
			return nil, 0, err
		}
		items = append(items, *a)
	}
	return items, total, rows.Err()
}

func (r *sqliteRunbookRepository) DecideApproval(id, approver string, status model.OpsRunbookApprovalStatus, comment string, at time.Time) error {
	res, err := r.db.Exec(
		`UPDATE ops_runbook_approvals SET approver = ?, status = ?, comment = ?, decided_at = ? WHERE id = ?`,
		approver, status, comment, at, id,
	)
	if err != nil {
		return err
	}
	affected, _ := res.RowsAffected()
	if affected == 0 {
		return fmt.Errorf("runbook approval not found: %s", id)
	}
	return nil
}

func (r *sqliteRunbookRepository) DeleteApproval(id string) error {
	res, err := r.db.Exec("DELETE FROM ops_runbook_approvals WHERE id = ?", id)
	if err != nil {
		return err
	}
	affected, _ := res.RowsAffected()
	if affected == 0 {
		return fmt.Errorf("runbook approval not found: %s", id)
	}
	return nil
}

func (r *sqliteRunbookRepository) GetRunbookAnalytics(workspaceID string) (*model.RunbookAnalytics, error) {
	a := &model.RunbookAnalytics{
		WorkspaceID:       workspaceID,
		CategoryBreakdown: make(map[string]int),
		EvaluatedAt:       time.Now().UTC(),
	}

	_ = r.db.QueryRow(`SELECT COUNT(*) FROM ops_runbooks WHERE workspace_id = ?`, workspaceID).Scan(&a.TotalRunbooks)
	_ = r.db.QueryRow(`SELECT COUNT(*) FROM ops_runbooks WHERE workspace_id = ? AND automation_level IN ('semi_automated','fully_automated')`, workspaceID).Scan(&a.AutomatedRunbooks)
	if a.TotalRunbooks > 0 {
		a.AutomationCoveragePct = (float64(a.AutomatedRunbooks) / float64(a.TotalRunbooks)) * 100.0
	}

	_ = r.db.QueryRow(`SELECT COUNT(*) FROM ops_runbook_executions WHERE workspace_id = ?`, workspaceID).Scan(&a.TotalExecutions)
	_ = r.db.QueryRow(`SELECT COUNT(*) FROM ops_runbook_executions WHERE workspace_id = ? AND status = 'succeeded'`, workspaceID).Scan(&a.SucceededExecutions)
	_ = r.db.QueryRow(`SELECT COUNT(*) FROM ops_runbook_executions WHERE workspace_id = ? AND status = 'failed'`, workspaceID).Scan(&a.FailedExecutions)

	finished := a.SucceededExecutions + a.FailedExecutions
	if finished > 0 {
		a.ExecutionSuccessRatePct = (float64(a.SucceededExecutions) / float64(finished)) * 100.0
	}

	var avgDur sql.NullFloat64
	_ = r.db.QueryRow(`SELECT AVG(duration_seconds) FROM ops_runbook_executions WHERE workspace_id = ? AND status = 'succeeded'`, workspaceID).Scan(&avgDur)
	if avgDur.Valid {
		a.AvgDurationSeconds = avgDur.Float64
	}

	rows, err := r.db.Query(`SELECT category, COUNT(*) FROM ops_runbooks WHERE workspace_id = ? GROUP BY category`, workspaceID)
	if err == nil {
		defer rows.Close()
		for rows.Next() {
			var k string
			var v int
			if scanErr := rows.Scan(&k, &v); scanErr == nil {
				a.CategoryBreakdown[k] = v
			}
		}
	}

	// Composite OperationalAutomationIndex (0-100): automation coverage (50%) + execution success rate (50%)
	succ := a.ExecutionSuccessRatePct
	if finished == 0 {
		succ = 100.0
	}
	idx := (a.AutomationCoveragePct * 0.5) + (succ * 0.5)
	if idx < 0 {
		idx = 0
	}
	if idx > 100 {
		idx = 100
	}
	a.OperationalAutomationIndex = idx

	return a, nil
}
