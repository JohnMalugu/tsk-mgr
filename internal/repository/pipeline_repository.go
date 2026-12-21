package repository

import (
	"database/sql"
	"fmt"
	"strings"
	"time"

	"github.com/JohnMalugu/tsk-mgr-api/internal/model"
)

// DataPipelineRepository defines persistence operations for data pipelines, runs, quality checks, and schema contracts
type DataPipelineRepository interface {
	CreatePipeline(p *model.DataPipeline) error
	GetPipelineByID(id string) (*model.DataPipeline, error)
	ListPipelines(filter model.DataPipelineFilter) ([]model.DataPipeline, int, error)
	UpdatePipeline(p *model.DataPipeline) error
	IncrementPipelineRuns(id string) error
	DeletePipeline(id string) error

	CreateRun(run *model.DataPipelineRun) error
	GetRunByID(id string) (*model.DataPipelineRun, error)
	ListRuns(filter model.DataPipelineRunFilter) ([]model.DataPipelineRun, int, error)
	UpdateRun(run *model.DataPipelineRun) error
	DeleteRun(id string) error

	CreateQualityCheck(qc *model.PipelineQualityCheck) error
	ListQualityChecks(filter model.QualityCheckFilter) ([]model.PipelineQualityCheck, int, error)
	DeleteQualityCheck(id string) error

	CreateSchemaContract(sc *model.SchemaContract) error
	ListSchemaContracts(filter model.SchemaContractFilter) ([]model.SchemaContract, int, error)
	DeleteSchemaContract(id string) error

	GetPipelineAnalytics(workspaceID string) (*model.DataPipelineAnalytics, error)
}

type sqliteDataPipelineRepository struct {
	db *sql.DB
}

// NewDataPipelineRepository creates a new SQLite-backed DataPipelineRepository
func NewDataPipelineRepository(db *sql.DB) DataPipelineRepository {
	return &sqliteDataPipelineRepository{db: db}
}

func scanDataPipeline(row interface{ Scan(...any) error }) (*model.DataPipeline, error) {
	var p model.DataPipeline
	var cron, owner sql.NullString
	err := row.Scan(
		&p.ID, &p.WorkspaceID, &p.Code, &p.Name, &p.Engine,
		&p.SourceSystem, &p.TargetSystem, &cron, &owner,
		&p.SLACommitMins, &p.Status, &p.RunCount, &p.CreatedAt, &p.UpdatedAt,
	)
	if err != nil {
		return nil, err
	}
	if cron.Valid {
		p.ScheduleCron = cron.String
	}
	if owner.Valid {
		p.Owner = owner.String
	}
	return &p, nil
}

func (r *sqliteDataPipelineRepository) CreatePipeline(p *model.DataPipeline) error {
	_, err := r.db.Exec(`
		INSERT INTO data_pipelines (
			id, workspace_id, code, name, engine, source_system, target_system,
			schedule_cron, owner, sla_commit_mins, status, run_count, created_at, updated_at
		) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		p.ID, p.WorkspaceID, p.Code, p.Name, p.Engine, p.SourceSystem, p.TargetSystem,
		p.ScheduleCron, p.Owner, p.SLACommitMins, p.Status, p.RunCount, p.CreatedAt, p.UpdatedAt,
	)
	return err
}

func (r *sqliteDataPipelineRepository) GetPipelineByID(id string) (*model.DataPipeline, error) {
	row := r.db.QueryRow(`
		SELECT id, workspace_id, code, name, engine, source_system, target_system,
		       schedule_cron, owner, sla_commit_mins, status, run_count, created_at, updated_at
		FROM data_pipelines WHERE id = ?`, id)
	p, err := scanDataPipeline(row)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, fmt.Errorf("data pipeline not found: %s", id)
		}
		return nil, err
	}
	return p, nil
}

func (r *sqliteDataPipelineRepository) ListPipelines(filter model.DataPipelineFilter) ([]model.DataPipeline, int, error) {
	conds := []string{"1=1"}
	args := []any{}
	if filter.WorkspaceID != "" {
		conds = append(conds, "workspace_id = ?")
		args = append(args, filter.WorkspaceID)
	}
	if filter.Engine != "" {
		conds = append(conds, "engine = ?")
		args = append(args, filter.Engine)
	}
	if filter.Status != "" {
		conds = append(conds, "status = ?")
		args = append(args, filter.Status)
	}
	if filter.Search != "" {
		conds = append(conds, "(name LIKE ? OR code LIKE ? OR source_system LIKE ? OR target_system LIKE ?)")
		q := "%" + filter.Search + "%"
		args = append(args, q, q, q, q)
	}
	where := "WHERE " + strings.Join(conds, " AND ")

	var total int
	if err := r.db.QueryRow("SELECT COUNT(*) FROM data_pipelines "+where, args...).Scan(&total); err != nil {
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
		SELECT id, workspace_id, code, name, engine, source_system, target_system,
		       schedule_cron, owner, sla_commit_mins, status, run_count, created_at, updated_at
		FROM data_pipelines %s
		ORDER BY created_at DESC LIMIT ? OFFSET ?`, where)
	rows, err := r.db.Query(query, append(args, limit, offset)...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	items := make([]model.DataPipeline, 0)
	for rows.Next() {
		p, err := scanDataPipeline(rows)
		if err != nil {
			return nil, 0, err
		}
		items = append(items, *p)
	}
	return items, total, rows.Err()
}

func (r *sqliteDataPipelineRepository) UpdatePipeline(p *model.DataPipeline) error {
	p.UpdatedAt = time.Now().UTC()
	res, err := r.db.Exec(`
		UPDATE data_pipelines
		SET name = ?, schedule_cron = ?, owner = ?, sla_commit_mins = ?, status = ?, updated_at = ?
		WHERE id = ?`,
		p.Name, p.ScheduleCron, p.Owner, p.SLACommitMins, p.Status, p.UpdatedAt, p.ID,
	)
	if err != nil {
		return err
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return fmt.Errorf("data pipeline not found: %s", p.ID)
	}
	return nil
}

func (r *sqliteDataPipelineRepository) IncrementPipelineRuns(id string) error {
	_, err := r.db.Exec(`UPDATE data_pipelines SET run_count = run_count + 1, updated_at = ? WHERE id = ?`, time.Now().UTC(), id)
	return err
}

func (r *sqliteDataPipelineRepository) DeletePipeline(id string) error {
	res, err := r.db.Exec("DELETE FROM data_pipelines WHERE id = ?", id)
	if err != nil {
		return err
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return fmt.Errorf("data pipeline not found: %s", id)
	}
	return nil
}

func scanDataPipelineRun(row interface{ Scan(...any) error }) (*model.DataPipelineRun, error) {
	var run model.DataPipelineRun
	var trigBy, errMsg sql.NullString
	var compAt sql.NullTime
	err := row.Scan(
		&run.ID, &run.WorkspaceID, &run.PipelineID, &trigBy, &run.TriggerType,
		&run.Status, &run.RowsProcessed, &run.BytesProcessed, &run.DurationSeconds,
		&errMsg, &run.StartedAt, &compAt,
	)
	if err != nil {
		return nil, err
	}
	if trigBy.Valid {
		run.TriggeredBy = trigBy.String
	}
	if errMsg.Valid {
		run.ErrorMessage = errMsg.String
	}
	if compAt.Valid {
		t := compAt.Time
		run.CompletedAt = &t
	}
	return &run, nil
}

func (r *sqliteDataPipelineRepository) CreateRun(run *model.DataPipelineRun) error {
	_, err := r.db.Exec(`
		INSERT INTO data_pipeline_runs (
			id, workspace_id, pipeline_id, triggered_by, trigger_type, status,
			rows_processed, bytes_processed, duration_seconds, error_message, started_at, completed_at
		) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		run.ID, run.WorkspaceID, run.PipelineID, run.TriggeredBy, run.TriggerType, run.Status,
		run.RowsProcessed, run.BytesProcessed, run.DurationSeconds, run.ErrorMessage, run.StartedAt, run.CompletedAt,
	)
	return err
}

func (r *sqliteDataPipelineRepository) GetRunByID(id string) (*model.DataPipelineRun, error) {
	row := r.db.QueryRow(`
		SELECT id, workspace_id, pipeline_id, triggered_by, trigger_type, status,
		       rows_processed, bytes_processed, duration_seconds, error_message, started_at, completed_at
		FROM data_pipeline_runs WHERE id = ?`, id)
	run, err := scanDataPipelineRun(row)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, fmt.Errorf("pipeline run not found: %s", id)
		}
		return nil, err
	}
	return run, nil
}

func (r *sqliteDataPipelineRepository) ListRuns(filter model.DataPipelineRunFilter) ([]model.DataPipelineRun, int, error) {
	conds := []string{"1=1"}
	args := []any{}
	if filter.WorkspaceID != "" {
		conds = append(conds, "workspace_id = ?")
		args = append(args, filter.WorkspaceID)
	}
	if filter.PipelineID != "" {
		conds = append(conds, "pipeline_id = ?")
		args = append(args, filter.PipelineID)
	}
	if filter.Status != "" {
		conds = append(conds, "status = ?")
		args = append(args, filter.Status)
	}
	where := "WHERE " + strings.Join(conds, " AND ")

	var total int
	if err := r.db.QueryRow("SELECT COUNT(*) FROM data_pipeline_runs "+where, args...).Scan(&total); err != nil {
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
		SELECT id, workspace_id, pipeline_id, triggered_by, trigger_type, status,
		       rows_processed, bytes_processed, duration_seconds, error_message, started_at, completed_at
		FROM data_pipeline_runs %s
		ORDER BY started_at DESC LIMIT ? OFFSET ?`, where)
	rows, err := r.db.Query(query, append(args, limit, offset)...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	items := make([]model.DataPipelineRun, 0)
	for rows.Next() {
		run, err := scanDataPipelineRun(rows)
		if err != nil {
			return nil, 0, err
		}
		items = append(items, *run)
	}
	return items, total, rows.Err()
}

func (r *sqliteDataPipelineRepository) UpdateRun(run *model.DataPipelineRun) error {
	res, err := r.db.Exec(`
		UPDATE data_pipeline_runs
		SET status = ?, rows_processed = ?, bytes_processed = ?, duration_seconds = ?, error_message = ?, completed_at = ?
		WHERE id = ?`,
		run.Status, run.RowsProcessed, run.BytesProcessed, run.DurationSeconds, run.ErrorMessage, run.CompletedAt, run.ID,
	)
	if err != nil {
		return err
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return fmt.Errorf("pipeline run not found: %s", run.ID)
	}
	return nil
}

func (r *sqliteDataPipelineRepository) DeleteRun(id string) error {
	res, err := r.db.Exec("DELETE FROM data_pipeline_runs WHERE id = ?", id)
	if err != nil {
		return err
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return fmt.Errorf("pipeline run not found: %s", id)
	}
	return nil
}

func (r *sqliteDataPipelineRepository) CreateQualityCheck(qc *model.PipelineQualityCheck) error {
	_, err := r.db.Exec(`
		INSERT INTO data_pipeline_quality_checks (
			id, workspace_id, pipeline_id, run_id, check_name, dimension,
			status, failed_rows, details, evaluated_at
		) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		qc.ID, qc.WorkspaceID, qc.PipelineID, qc.RunID, qc.CheckName, qc.Dimension,
		qc.Status, qc.FailedRows, qc.Details, qc.EvaluatedAt,
	)
	return err
}

func (r *sqliteDataPipelineRepository) ListQualityChecks(filter model.QualityCheckFilter) ([]model.PipelineQualityCheck, int, error) {
	conds := []string{"1=1"}
	args := []any{}
	if filter.WorkspaceID != "" {
		conds = append(conds, "workspace_id = ?")
		args = append(args, filter.WorkspaceID)
	}
	if filter.PipelineID != "" {
		conds = append(conds, "pipeline_id = ?")
		args = append(args, filter.PipelineID)
	}
	if filter.Status != "" {
		conds = append(conds, "status = ?")
		args = append(args, filter.Status)
	}
	where := "WHERE " + strings.Join(conds, " AND ")

	var total int
	if err := r.db.QueryRow("SELECT COUNT(*) FROM data_pipeline_quality_checks "+where, args...).Scan(&total); err != nil {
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
		SELECT id, workspace_id, pipeline_id, run_id, check_name, dimension,
		       status, failed_rows, details, evaluated_at
		FROM data_pipeline_quality_checks %s
		ORDER BY evaluated_at DESC LIMIT ? OFFSET ?`, where)
	rows, err := r.db.Query(query, append(args, limit, offset)...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	items := make([]model.PipelineQualityCheck, 0)
	for rows.Next() {
		var qc model.PipelineQualityCheck
		var runID, details sql.NullString
		if err := rows.Scan(
			&qc.ID, &qc.WorkspaceID, &qc.PipelineID, &runID, &qc.CheckName,
			&qc.Dimension, &qc.Status, &qc.FailedRows, &details, &qc.EvaluatedAt,
		); err != nil {
			return nil, 0, err
		}
		if runID.Valid {
			qc.RunID = runID.String
		}
		if details.Valid {
			qc.Details = details.String
		}
		items = append(items, qc)
	}
	return items, total, rows.Err()
}

func (r *sqliteDataPipelineRepository) DeleteQualityCheck(id string) error {
	res, err := r.db.Exec("DELETE FROM data_pipeline_quality_checks WHERE id = ?", id)
	if err != nil {
		return err
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return fmt.Errorf("quality check not found: %s", id)
	}
	return nil
}

func (r *sqliteDataPipelineRepository) CreateSchemaContract(sc *model.SchemaContract) error {
	_, err := r.db.Exec(`
		INSERT INTO data_pipeline_schema_contracts (
			id, workspace_id, pipeline_id, dataset_name, version, format,
			compatibility, breaking_detected, owner, created_at, updated_at
		) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		sc.ID, sc.WorkspaceID, sc.PipelineID, sc.DatasetName, sc.Version, sc.Format,
		sc.Compatibility, sc.BreakingDetected, sc.Owner, sc.CreatedAt, sc.UpdatedAt,
	)
	return err
}

func (r *sqliteDataPipelineRepository) ListSchemaContracts(filter model.SchemaContractFilter) ([]model.SchemaContract, int, error) {
	conds := []string{"1=1"}
	args := []any{}
	if filter.WorkspaceID != "" {
		conds = append(conds, "workspace_id = ?")
		args = append(args, filter.WorkspaceID)
	}
	if filter.PipelineID != "" {
		conds = append(conds, "pipeline_id = ?")
		args = append(args, filter.PipelineID)
	}
	where := "WHERE " + strings.Join(conds, " AND ")

	var total int
	if err := r.db.QueryRow("SELECT COUNT(*) FROM data_pipeline_schema_contracts "+where, args...).Scan(&total); err != nil {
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
		SELECT id, workspace_id, pipeline_id, dataset_name, version, format,
		       compatibility, breaking_detected, owner, created_at, updated_at
		FROM data_pipeline_schema_contracts %s
		ORDER BY created_at DESC LIMIT ? OFFSET ?`, where)
	rows, err := r.db.Query(query, append(args, limit, offset)...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	items := make([]model.SchemaContract, 0)
	for rows.Next() {
		var sc model.SchemaContract
		var owner sql.NullString
		if err := rows.Scan(
			&sc.ID, &sc.WorkspaceID, &sc.PipelineID, &sc.DatasetName, &sc.Version,
			&sc.Format, &sc.Compatibility, &sc.BreakingDetected, &owner, &sc.CreatedAt, &sc.UpdatedAt,
		); err != nil {
			return nil, 0, err
		}
		if owner.Valid {
			sc.Owner = owner.String
		}
		items = append(items, sc)
	}
	return items, total, rows.Err()
}

func (r *sqliteDataPipelineRepository) DeleteSchemaContract(id string) error {
	res, err := r.db.Exec("DELETE FROM data_pipeline_schema_contracts WHERE id = ?", id)
	if err != nil {
		return err
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return fmt.Errorf("schema contract not found: %s", id)
	}
	return nil
}

func (r *sqliteDataPipelineRepository) GetPipelineAnalytics(workspaceID string) (*model.DataPipelineAnalytics, error) {
	a := &model.DataPipelineAnalytics{
		WorkspaceID:     workspaceID,
		EngineBreakdown: make(map[string]int),
		EvaluatedAt:     time.Now().UTC(),
	}

	_ = r.db.QueryRow(`SELECT COUNT(*) FROM data_pipelines WHERE workspace_id = ?`, workspaceID).Scan(&a.TotalPipelines)
	_ = r.db.QueryRow(`SELECT COUNT(*) FROM data_pipelines WHERE workspace_id = ? AND status = 'active'`, workspaceID).Scan(&a.ActivePipelines)

	engRows, err := r.db.Query(`SELECT engine, COUNT(*) FROM data_pipelines WHERE workspace_id = ? GROUP BY engine`, workspaceID)
	if err == nil {
		defer engRows.Close()
		for engRows.Next() {
			var eng string
			var cnt int
			if err := engRows.Scan(&eng, &cnt); err == nil {
				a.EngineBreakdown[eng] = cnt
			}
		}
	}

	_ = r.db.QueryRow(`SELECT COUNT(*) FROM data_pipeline_runs WHERE workspace_id = ?`, workspaceID).Scan(&a.TotalRuns)
	_ = r.db.QueryRow(`SELECT COUNT(*) FROM data_pipeline_runs WHERE workspace_id = ? AND status = 'succeeded'`, workspaceID).Scan(&a.SucceededRuns)
	_ = r.db.QueryRow(`SELECT COUNT(*) FROM data_pipeline_runs WHERE workspace_id = ? AND status = 'failed'`, workspaceID).Scan(&a.FailedRuns)

	var sumRows sql.NullInt64
	_ = r.db.QueryRow(`SELECT SUM(rows_processed) FROM data_pipeline_runs WHERE workspace_id = ?`, workspaceID).Scan(&sumRows)
	if sumRows.Valid {
		a.TotalRowsProcessed = sumRows.Int64
	}
	var avgDur sql.NullFloat64
	_ = r.db.QueryRow(`SELECT AVG(duration_seconds) FROM data_pipeline_runs WHERE workspace_id = ? AND duration_seconds > 0`, workspaceID).Scan(&avgDur)
	if avgDur.Valid {
		a.AvgDurationSeconds = avgDur.Float64
	}
	if a.TotalRuns > 0 {
		a.RunSuccessRatePct = (float64(a.SucceededRuns) / float64(a.TotalRuns)) * 100.0
	}

	_ = r.db.QueryRow(`SELECT COUNT(*) FROM data_pipeline_quality_checks WHERE workspace_id = ?`, workspaceID).Scan(&a.QualityChecksTotal)
	_ = r.db.QueryRow(`SELECT COUNT(*) FROM data_pipeline_quality_checks WHERE workspace_id = ? AND status = 'passed'`, workspaceID).Scan(&a.QualityChecksPassed)
	if a.QualityChecksTotal > 0 {
		a.QualityPassRatePct = (float64(a.QualityChecksPassed) / float64(a.QualityChecksTotal)) * 100.0
	}

	_ = r.db.QueryRow(`SELECT COUNT(*) FROM data_pipeline_schema_contracts WHERE workspace_id = ?`, workspaceID).Scan(&a.TotalSchemaContracts)
	_ = r.db.QueryRow(`SELECT COUNT(*) FROM data_pipeline_schema_contracts WHERE workspace_id = ? AND breaking_detected = 1`, workspaceID).Scan(&a.BreakingContracts)

	// Composite Data Reliability Score (0-100)
	score := 100.0
	if a.TotalRuns > 0 {
		score = 0.5*a.RunSuccessRatePct + 0.5*100.0
	}
	if a.QualityChecksTotal > 0 {
		score = 0.5*score + 0.5*a.QualityPassRatePct
	}
	score -= float64(a.BreakingContracts) * 10.0
	if score < 0 {
		score = 0
	}
	if score > 100 {
		score = 100
	}
	a.DataReliabilityScore = score
	return a, nil
}
