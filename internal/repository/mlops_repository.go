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

	CreateVersion(v *model.MLModelVersion) error
	ListVersionsByModel(modelID string) ([]model.MLModelVersion, error)
	PromoteVersion(id string, stage model.MLModelStage) error
	DeleteVersion(id string) error

	CreateEndpoint(ep *model.InferenceEndpoint) error
	GetEndpointByID(id string) (*model.InferenceEndpoint, error)
	ListEndpoints(filter model.InferenceEndpointFilter) ([]model.InferenceEndpoint, int, error)
	UpdateEndpoint(ep *model.InferenceEndpoint) error
	DeleteEndpoint(id string) error

	CreateBenchmark(b *model.EvalBenchmark) error
	ListBenchmarks(filter model.EvalBenchmarkFilter) ([]model.EvalBenchmark, int, error)
	DeleteBenchmark(id string) error

	GetMLOpsAnalytics(workspaceID string) (*model.MLOpsAnalytics, error)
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

func (r *sqliteMLOpsRepository) CreateVersion(v *model.MLModelVersion) error {
	_, err := r.db.Exec(`
		INSERT INTO mlops_model_versions (
			id, workspace_id, model_id, version, stage, artifact_uri, param_count_m, created_by, created_at
		) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		v.ID, v.WorkspaceID, v.ModelID, v.Version, v.Stage, v.ArtifactURI, v.ParamCountM, v.CreatedBy, v.CreatedAt,
	)
	return err
}

func (r *sqliteMLOpsRepository) ListVersionsByModel(modelID string) ([]model.MLModelVersion, error) {
	rows, err := r.db.Query(`
		SELECT id, workspace_id, model_id, version, stage, artifact_uri, param_count_m, created_by, created_at
		FROM mlops_model_versions WHERE model_id = ? ORDER BY created_at DESC`, modelID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	items := make([]model.MLModelVersion, 0)
	for rows.Next() {
		var v model.MLModelVersion
		var createdBy sql.NullString
		if err := rows.Scan(
			&v.ID, &v.WorkspaceID, &v.ModelID, &v.Version, &v.Stage,
			&v.ArtifactURI, &v.ParamCountM, &createdBy, &v.CreatedAt,
		); err != nil {
			return nil, err
		}
		if createdBy.Valid {
			v.CreatedBy = createdBy.String
		}
		items = append(items, v)
	}
	return items, rows.Err()
}

func (r *sqliteMLOpsRepository) PromoteVersion(id string, stage model.MLModelStage) error {
	res, err := r.db.Exec(`UPDATE mlops_model_versions SET stage = ? WHERE id = ?`, stage, id)
	if err != nil {
		return err
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return fmt.Errorf("model version not found: %s", id)
	}
	return nil
}

func (r *sqliteMLOpsRepository) DeleteVersion(id string) error {
	res, err := r.db.Exec("DELETE FROM mlops_model_versions WHERE id = ?", id)
	if err != nil {
		return err
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return fmt.Errorf("model version not found: %s", id)
	}
	return nil
}

func scanInferenceEndpoint(row interface{ Scan(...any) error }) (*model.InferenceEndpoint, error) {
	var ep model.InferenceEndpoint
	err := row.Scan(
		&ep.ID, &ep.WorkspaceID, &ep.ModelID, &ep.Version, &ep.Name,
		&ep.Environment, &ep.Accelerator, &ep.Replicas, &ep.P95LatencyMs,
		&ep.Status, &ep.CreatedAt, &ep.UpdatedAt,
	)
	if err != nil {
		return nil, err
	}
	return &ep, nil
}

func (r *sqliteMLOpsRepository) CreateEndpoint(ep *model.InferenceEndpoint) error {
	_, err := r.db.Exec(`
		INSERT INTO mlops_inference_endpoints (
			id, workspace_id, model_id, version, name, environment,
			accelerator, replicas, p95_latency_ms, status, created_at, updated_at
		) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		ep.ID, ep.WorkspaceID, ep.ModelID, ep.Version, ep.Name, ep.Environment,
		ep.Accelerator, ep.Replicas, ep.P95LatencyMs, ep.Status, ep.CreatedAt, ep.UpdatedAt,
	)
	return err
}

func (r *sqliteMLOpsRepository) GetEndpointByID(id string) (*model.InferenceEndpoint, error) {
	row := r.db.QueryRow(`
		SELECT id, workspace_id, model_id, version, name, environment,
		       accelerator, replicas, p95_latency_ms, status, created_at, updated_at
		FROM mlops_inference_endpoints WHERE id = ?`, id)
	ep, err := scanInferenceEndpoint(row)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, fmt.Errorf("inference endpoint not found: %s", id)
		}
		return nil, err
	}
	return ep, nil
}

func (r *sqliteMLOpsRepository) ListEndpoints(filter model.InferenceEndpointFilter) ([]model.InferenceEndpoint, int, error) {
	conds := []string{"1=1"}
	args := []any{}
	if filter.WorkspaceID != "" {
		conds = append(conds, "workspace_id = ?")
		args = append(args, filter.WorkspaceID)
	}
	if filter.ModelID != "" {
		conds = append(conds, "model_id = ?")
		args = append(args, filter.ModelID)
	}
	if filter.Environment != "" {
		conds = append(conds, "environment = ?")
		args = append(args, filter.Environment)
	}
	if filter.Status != "" {
		conds = append(conds, "status = ?")
		args = append(args, filter.Status)
	}
	where := "WHERE " + strings.Join(conds, " AND ")

	var total int
	if err := r.db.QueryRow("SELECT COUNT(*) FROM mlops_inference_endpoints "+where, args...).Scan(&total); err != nil {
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
		SELECT id, workspace_id, model_id, version, name, environment,
		       accelerator, replicas, p95_latency_ms, status, created_at, updated_at
		FROM mlops_inference_endpoints %s
		ORDER BY created_at DESC LIMIT ? OFFSET ?`, where)
	rows, err := r.db.Query(query, append(args, limit, offset)...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	items := make([]model.InferenceEndpoint, 0)
	for rows.Next() {
		ep, err := scanInferenceEndpoint(rows)
		if err != nil {
			return nil, 0, err
		}
		items = append(items, *ep)
	}
	return items, total, rows.Err()
}

func (r *sqliteMLOpsRepository) UpdateEndpoint(ep *model.InferenceEndpoint) error {
	ep.UpdatedAt = time.Now().UTC()
	res, err := r.db.Exec(`
		UPDATE mlops_inference_endpoints
		SET replicas = ?, p95_latency_ms = ?, status = ?, updated_at = ?
		WHERE id = ?`,
		ep.Replicas, ep.P95LatencyMs, ep.Status, ep.UpdatedAt, ep.ID,
	)
	if err != nil {
		return err
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return fmt.Errorf("inference endpoint not found: %s", ep.ID)
	}
	return nil
}

func (r *sqliteMLOpsRepository) DeleteEndpoint(id string) error {
	res, err := r.db.Exec("DELETE FROM mlops_inference_endpoints WHERE id = ?", id)
	if err != nil {
		return err
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return fmt.Errorf("inference endpoint not found: %s", id)
	}
	return nil
}

func (r *sqliteMLOpsRepository) CreateBenchmark(b *model.EvalBenchmark) error {
	_, err := r.db.Exec(`
		INSERT INTO mlops_eval_benchmarks (
			id, workspace_id, model_id, version, suite_name, metric_name,
			score, threshold, passed, evaluated_at
		) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		b.ID, b.WorkspaceID, b.ModelID, b.Version, b.SuiteName, b.MetricName,
		b.Score, b.Threshold, b.Passed, b.EvaluatedAt,
	)
	return err
}

func (r *sqliteMLOpsRepository) ListBenchmarks(filter model.EvalBenchmarkFilter) ([]model.EvalBenchmark, int, error) {
	conds := []string{"1=1"}
	args := []any{}
	if filter.WorkspaceID != "" {
		conds = append(conds, "workspace_id = ?")
		args = append(args, filter.WorkspaceID)
	}
	if filter.ModelID != "" {
		conds = append(conds, "model_id = ?")
		args = append(args, filter.ModelID)
	}
	if filter.SuiteName != "" {
		conds = append(conds, "suite_name = ?")
		args = append(args, filter.SuiteName)
	}
	if filter.Passed != nil {
		conds = append(conds, "passed = ?")
		args = append(args, *filter.Passed)
	}
	where := "WHERE " + strings.Join(conds, " AND ")

	var total int
	if err := r.db.QueryRow("SELECT COUNT(*) FROM mlops_eval_benchmarks "+where, args...).Scan(&total); err != nil {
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
		SELECT id, workspace_id, model_id, version, suite_name, metric_name,
		       score, threshold, passed, evaluated_at
		FROM mlops_eval_benchmarks %s
		ORDER BY evaluated_at DESC LIMIT ? OFFSET ?`, where)
	rows, err := r.db.Query(query, append(args, limit, offset)...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	items := make([]model.EvalBenchmark, 0)
	for rows.Next() {
		var b model.EvalBenchmark
		if err := rows.Scan(
			&b.ID, &b.WorkspaceID, &b.ModelID, &b.Version, &b.SuiteName,
			&b.MetricName, &b.Score, &b.Threshold, &b.Passed, &b.EvaluatedAt,
		); err != nil {
			return nil, 0, err
		}
		items = append(items, b)
	}
	return items, total, rows.Err()
}

func (r *sqliteMLOpsRepository) DeleteBenchmark(id string) error {
	res, err := r.db.Exec("DELETE FROM mlops_eval_benchmarks WHERE id = ?", id)
	if err != nil {
		return err
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return fmt.Errorf("eval benchmark not found: %s", id)
	}
	return nil
}

func (r *sqliteMLOpsRepository) GetMLOpsAnalytics(workspaceID string) (*model.MLOpsAnalytics, error) {
	a := &model.MLOpsAnalytics{
		WorkspaceID:        workspaceID,
		FrameworkBreakdown: make(map[string]int),
		EvaluatedAt:        time.Now().UTC(),
	}

	_ = r.db.QueryRow(`SELECT COUNT(*) FROM mlops_models WHERE workspace_id = ?`, workspaceID).Scan(&a.TotalModels)
	_ = r.db.QueryRow(`SELECT COUNT(*) FROM mlops_model_versions WHERE workspace_id = ?`, workspaceID).Scan(&a.TotalVersions)
	_ = r.db.QueryRow(`SELECT COUNT(*) FROM mlops_model_versions WHERE workspace_id = ? AND stage = 'production'`, workspaceID).Scan(&a.ProductionVersions)

	fwRows, err := r.db.Query(`SELECT framework, COUNT(*) FROM mlops_models WHERE workspace_id = ? GROUP BY framework`, workspaceID)
	if err == nil {
		defer fwRows.Close()
		for fwRows.Next() {
			var fw string
			var cnt int
			if err := fwRows.Scan(&fw, &cnt); err == nil {
				a.FrameworkBreakdown[fw] = cnt
			}
		}
	}

	_ = r.db.QueryRow(`SELECT COUNT(*) FROM mlops_inference_endpoints WHERE workspace_id = ?`, workspaceID).Scan(&a.TotalEndpoints)
	_ = r.db.QueryRow(`SELECT COUNT(*) FROM mlops_inference_endpoints WHERE workspace_id = ? AND status = 'healthy'`, workspaceID).Scan(&a.HealthyEndpoints)
	var avgP95 sql.NullFloat64
	_ = r.db.QueryRow(`SELECT AVG(p95_latency_ms) FROM mlops_inference_endpoints WHERE workspace_id = ? AND p95_latency_ms > 0`, workspaceID).Scan(&avgP95)
	if avgP95.Valid {
		a.AvgEndpointP95Ms = avgP95.Float64
	}

	_ = r.db.QueryRow(`SELECT COUNT(*) FROM mlops_eval_benchmarks WHERE workspace_id = ?`, workspaceID).Scan(&a.TotalBenchmarks)
	_ = r.db.QueryRow(`SELECT COUNT(*) FROM mlops_eval_benchmarks WHERE workspace_id = ? AND passed = 1`, workspaceID).Scan(&a.PassedBenchmarks)
	if a.TotalBenchmarks > 0 {
		a.BenchmarkPassRatePct = (float64(a.PassedBenchmarks) / float64(a.TotalBenchmarks)) * 100.0
	}

	// Composite MLOps Readiness Score (0-100)
	endpointHealth := 100.0
	if a.TotalEndpoints > 0 {
		endpointHealth = (float64(a.HealthyEndpoints) / float64(a.TotalEndpoints)) * 100.0
	}
	evalScore := 100.0
	if a.TotalBenchmarks > 0 {
		evalScore = a.BenchmarkPassRatePct
	}
	score := 0.5*endpointHealth + 0.5*evalScore
	if score < 0 {
		score = 0
	}
	if score > 100 {
		score = 100
	}
	a.MLOpsReadinessScore = score
	return a, nil
}
