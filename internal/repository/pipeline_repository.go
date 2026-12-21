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
