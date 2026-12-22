package repository

import (
	"database/sql"
	"fmt"
	"strings"
	"time"

	"github.com/JohnMalugu/tsk-mgr-api/internal/model"
)

// MLOpsRepository defines persistence operations for ML models, versions, inference endpoints, and eval benchmarks
type MLOpsRepository interface {
	CreateModel(m *model.MLModel) error
	GetModelByID(id string) (*model.MLModel, error)
	ListModels(filter model.MLModelFilter) ([]model.MLModel, int, error)
	UpdateModelLatestVersion(id, version string) error
	DeleteModel(id string) error
}

type sqliteMLOpsRepository struct {
	db *sql.DB
}

// NewMLOpsRepository creates a new SQLite-backed MLOpsRepository
func NewMLOpsRepository(db *sql.DB) MLOpsRepository {
	return &sqliteMLOpsRepository{db: db}
}

func scanMLModel(row interface{ Scan(...any) error }) (*model.MLModel, error) {
	var m model.MLModel
	var owner, desc, latest sql.NullString
	err := row.Scan(
		&m.ID, &m.WorkspaceID, &m.Code, &m.Name, &m.Framework, &m.TaskType,
		&owner, &desc, &latest, &m.VersionCount, &m.CreatedAt, &m.UpdatedAt,
	)
	if err != nil {
		return nil, err
	}
	if owner.Valid {
		m.Owner = owner.String
	}
	if desc.Valid {
		m.Description = desc.String
	}
	if latest.Valid {
		m.LatestVersion = latest.String
	}
	return &m, nil
}

func (r *sqliteMLOpsRepository) CreateModel(m *model.MLModel) error {
	_, err := r.db.Exec(`
		INSERT INTO mlops_models (
			id, workspace_id, code, name, framework, task_type,
			owner, description, latest_version, version_count, created_at, updated_at
		) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		m.ID, m.WorkspaceID, m.Code, m.Name, m.Framework, m.TaskType,
		m.Owner, m.Description, m.LatestVersion, m.VersionCount, m.CreatedAt, m.UpdatedAt,
	)
	return err
}

func (r *sqliteMLOpsRepository) GetModelByID(id string) (*model.MLModel, error) {
	row := r.db.QueryRow(`
		SELECT id, workspace_id, code, name, framework, task_type,
		       owner, description, latest_version, version_count, created_at, updated_at
		FROM mlops_models WHERE id = ?`, id)
	m, err := scanMLModel(row)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, fmt.Errorf("ML model not found: %s", id)
		}
		return nil, err
	}
	return m, nil
}

func (r *sqliteMLOpsRepository) ListModels(filter model.MLModelFilter) ([]model.MLModel, int, error) {
	conds := []string{"1=1"}
	args := []any{}
	if filter.WorkspaceID != "" {
		conds = append(conds, "workspace_id = ?")
		args = append(args, filter.WorkspaceID)
	}
	if filter.Framework != "" {
		conds = append(conds, "framework = ?")
		args = append(args, filter.Framework)
	}
	if filter.TaskType != "" {
		conds = append(conds, "task_type = ?")
		args = append(args, filter.TaskType)
	}
	if filter.Search != "" {
		conds = append(conds, "(name LIKE ? OR code LIKE ? OR description LIKE ?)")
		q := "%" + filter.Search + "%"
		args = append(args, q, q, q)
	}
	where := "WHERE " + strings.Join(conds, " AND ")

	var total int
	if err := r.db.QueryRow("SELECT COUNT(*) FROM mlops_models "+where, args...).Scan(&total); err != nil {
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
		SELECT id, workspace_id, code, name, framework, task_type,
		       owner, description, latest_version, version_count, created_at, updated_at
		FROM mlops_models %s
		ORDER BY created_at DESC LIMIT ? OFFSET ?`, where)
	rows, err := r.db.Query(query, append(args, limit, offset)...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	items := make([]model.MLModel, 0)
	for rows.Next() {
		m, err := scanMLModel(rows)
		if err != nil {
			return nil, 0, err
		}
		items = append(items, *m)
	}
	return items, total, rows.Err()
}

func (r *sqliteMLOpsRepository) UpdateModelLatestVersion(id, version string) error {
	_, err := r.db.Exec(`
		UPDATE mlops_models
		SET latest_version = ?, version_count = version_count + 1, updated_at = ?
		WHERE id = ?`,
		version, time.Now().UTC(), id,
	)
	return err
}

func (r *sqliteMLOpsRepository) DeleteModel(id string) error {
	res, err := r.db.Exec("DELETE FROM mlops_models WHERE id = ?", id)
	if err != nil {
		return err
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return fmt.Errorf("ML model not found: %s", id)
	}
	return nil
}
