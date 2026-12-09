package repository

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"math"
	"strings"

	"github.com/JohnMalugu/tsk-mgr-api/internal/model"
)

var (
	ErrDataAssetNotFound      = errors.New("data asset not found")
	ErrDataAssetCodeConflict  = errors.New("data asset with this code already exists")
	ErrDataPolicyNotFound     = errors.New("data policy not found")
	ErrDataPolicyCodeConflict = errors.New("data policy with this code already exists")
	ErrDSARNotFound           = errors.New("data subject request not found")
	ErrAIModelNotFound        = errors.New("AI model record not found")
	ErrAIModelCodeConflict    = errors.New("AI model with this code already exists")
	ErrDQIncidentNotFound     = errors.New("data quality incident not found")
)

// DataGovRepository defines persistence operations for Enterprise Data Governance, Privacy & AI Compliance
type DataGovRepository interface {
	// Data Assets
	CreateAsset(ctx context.Context, a *model.DataAsset) error
	GetAssetByID(ctx context.Context, id string) (*model.DataAsset, error)
	UpdateAsset(ctx context.Context, a *model.DataAsset) error
	DeleteAsset(ctx context.Context, id string) error
	ListAssets(ctx context.Context, filter model.DataAssetFilter) ([]model.DataAsset, int, error)

	// Data Policies
	CreatePolicy(ctx context.Context, p *model.DataPolicy) error
	GetPolicyByID(ctx context.Context, id string) (*model.DataPolicy, error)
	UpdatePolicy(ctx context.Context, p *model.DataPolicy) error
	DeletePolicy(ctx context.Context, id string) error
	ListPolicies(ctx context.Context, filter model.DataPolicyFilter) ([]model.DataPolicy, int, error)

	// DSARs
	CreateDSAR(ctx context.Context, d *model.DataSubjectRequest) error
	GetDSARByID(ctx context.Context, id string) (*model.DataSubjectRequest, error)
	UpdateDSAR(ctx context.Context, d *model.DataSubjectRequest) error
	DeleteDSAR(ctx context.Context, id string) error
	ListDSARs(ctx context.Context, filter model.DSARFilter) ([]model.DataSubjectRequest, int, error)

	// AI Models
	CreateAIModel(ctx context.Context, m *model.AIModelRecord) error
	GetAIModelByID(ctx context.Context, id string) (*model.AIModelRecord, error)
	UpdateAIModel(ctx context.Context, m *model.AIModelRecord) error
	DeleteAIModel(ctx context.Context, id string) error
	ListAIModels(ctx context.Context, filter model.AIModelFilter) ([]model.AIModelRecord, int, error)

	// Data Quality Incidents
	CreateDQIncident(ctx context.Context, inc *model.DataQualityIncident) error
	GetDQIncidentByID(ctx context.Context, id string) (*model.DataQualityIncident, error)
	UpdateDQIncident(ctx context.Context, inc *model.DataQualityIncident) error
	DeleteDQIncident(ctx context.Context, id string) error
	ListDQIncidents(ctx context.Context, filter model.DQIncidentFilter) ([]model.DataQualityIncident, int, error)

	// Analytics
	GetDataGovAnalytics(ctx context.Context, workspaceID string) (*model.DataGovAnalytics, error)
}

type dataGovRepository struct {
	db *sql.DB
}

// NewDataGovRepository creates a SQLite-backed DataGovRepository
func NewDataGovRepository(db *sql.DB) DataGovRepository {
	return &dataGovRepository{db: db}
}

func (r *dataGovRepository) CreateAsset(ctx context.Context, a *model.DataAsset) error {
	query := `
		INSERT INTO datagov_assets (
			id, workspace_id, code, name, description, asset_type, classification,
			steward_id, retention_days, encryption_enabled, status, created_at, updated_at
		) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
	`
	_, err := r.db.ExecContext(ctx, query,
		a.ID, a.WorkspaceID, a.Code, a.Name, a.Description, a.AssetType, a.Classification,
		a.StewardID, a.RetentionDays, a.EncryptionEnabled, a.Status, a.CreatedAt, a.UpdatedAt,
	)
	if err != nil {
		if strings.Contains(err.Error(), "UNIQUE") {
			return ErrDataAssetCodeConflict
		}
		return err
	}
	return nil
}

func scanDataAsset(row interface{ Scan(dest ...any) error }) (*model.DataAsset, error) {
	var a model.DataAsset
	var desc, steward sql.NullString
	if err := row.Scan(
		&a.ID, &a.WorkspaceID, &a.Code, &a.Name, &desc, &a.AssetType, &a.Classification,
		&steward, &a.RetentionDays, &a.EncryptionEnabled, &a.Status, &a.CreatedAt, &a.UpdatedAt,
	); err != nil {
		return nil, err
	}
	a.Description = desc.String
	a.StewardID = steward.String
	return &a, nil
}

func (r *dataGovRepository) GetAssetByID(ctx context.Context, id string) (*model.DataAsset, error) {
	row := r.db.QueryRowContext(ctx, `
		SELECT id, workspace_id, code, name, description, asset_type, classification,
		       steward_id, retention_days, encryption_enabled, status, created_at, updated_at
		FROM datagov_assets WHERE id = ?
	`, id)
	a, err := scanDataAsset(row)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, ErrDataAssetNotFound
	}
	return a, err
}

func (r *dataGovRepository) UpdateAsset(ctx context.Context, a *model.DataAsset) error {
	res, err := r.db.ExecContext(ctx, `
		UPDATE datagov_assets
		SET name = ?, description = ?, classification = ?, steward_id = ?,
		    retention_days = ?, encryption_enabled = ?, status = ?, updated_at = ?
		WHERE id = ?
	`, a.Name, a.Description, a.Classification, a.StewardID,
		a.RetentionDays, a.EncryptionEnabled, a.Status, a.UpdatedAt, a.ID)
	if err != nil {
		return err
	}
	rows, _ := res.RowsAffected()
	if rows == 0 {
		return ErrDataAssetNotFound
	}
	return nil
}

func (r *dataGovRepository) DeleteAsset(ctx context.Context, id string) error {
	res, err := r.db.ExecContext(ctx, `DELETE FROM datagov_assets WHERE id = ?`, id)
	if err != nil {
		return err
	}
	rows, _ := res.RowsAffected()
	if rows == 0 {
		return ErrDataAssetNotFound
	}
	return nil
}

func (r *dataGovRepository) ListAssets(ctx context.Context, filter model.DataAssetFilter) ([]model.DataAsset, int, error) {
	where := []string{"1=1"}
	args := []interface{}{}

	if filter.WorkspaceID != "" {
		where = append(where, "workspace_id = ?")
		args = append(args, filter.WorkspaceID)
	}
	if filter.AssetType != "" {
		where = append(where, "asset_type = ?")
		args = append(args, filter.AssetType)
	}
	if filter.Classification != "" {
		where = append(where, "classification = ?")
		args = append(args, filter.Classification)
	}
	if filter.Status != "" {
		where = append(where, "status = ?")
		args = append(args, filter.Status)
	}
	if filter.Search != "" {
		where = append(where, "(LOWER(name) LIKE ? OR LOWER(code) LIKE ?)")
		q := "%" + strings.ToLower(filter.Search) + "%"
		args = append(args, q, q)
	}

	whereSQL := strings.Join(where, " AND ")
	var total int
	if err := r.db.QueryRowContext(ctx, fmt.Sprintf("SELECT COUNT(*) FROM datagov_assets WHERE %s", whereSQL), args...).Scan(&total); err != nil {
		return nil, 0, err
	}

	limit := filter.Limit
	if limit <= 0 {
		limit = 50
	}
	query := fmt.Sprintf(`
		SELECT id, workspace_id, code, name, description, asset_type, classification,
		       steward_id, retention_days, encryption_enabled, status, created_at, updated_at
		FROM datagov_assets WHERE %s
		ORDER BY created_at DESC LIMIT ? OFFSET ?
	`, whereSQL)
	queryArgs := append(args, limit, filter.Offset)

	rows, err := r.db.QueryContext(ctx, query, queryArgs...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	result := make([]model.DataAsset, 0)
	for rows.Next() {
		a, err := scanDataAsset(rows)
		if err != nil {
			return nil, 0, err
		}
		result = append(result, *a)
	}
	return result, total, rows.Err()
}

func (r *dataGovRepository) CreatePolicy(ctx context.Context, p *model.DataPolicy) error {
	query := `
		INSERT INTO datagov_policies (
			id, workspace_id, code, name, description, policy_type, regulation,
			retention_days, enforcement_mode, owner_id, status, created_at, updated_at
		) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
	`
	_, err := r.db.ExecContext(ctx, query,
		p.ID, p.WorkspaceID, p.Code, p.Name, p.Description, p.PolicyType, p.Regulation,
		p.RetentionDays, p.EnforcementMode, p.OwnerID, p.Status, p.CreatedAt, p.UpdatedAt,
	)
	if err != nil {
		if strings.Contains(err.Error(), "UNIQUE") {
			return ErrDataPolicyCodeConflict
		}
		return err
	}
	return nil
}

func scanDataPolicy(row interface{ Scan(dest ...any) error }) (*model.DataPolicy, error) {
	var p model.DataPolicy
	var desc, owner sql.NullString
	if err := row.Scan(
		&p.ID, &p.WorkspaceID, &p.Code, &p.Name, &desc, &p.PolicyType, &p.Regulation,
		&p.RetentionDays, &p.EnforcementMode, &owner, &p.Status, &p.CreatedAt, &p.UpdatedAt,
	); err != nil {
		return nil, err
	}
	p.Description = desc.String
	p.OwnerID = owner.String
	return &p, nil
}

func (r *dataGovRepository) GetPolicyByID(ctx context.Context, id string) (*model.DataPolicy, error) {
	row := r.db.QueryRowContext(ctx, `
		SELECT id, workspace_id, code, name, description, policy_type, regulation,
		       retention_days, enforcement_mode, owner_id, status, created_at, updated_at
		FROM datagov_policies WHERE id = ?
	`, id)
	p, err := scanDataPolicy(row)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, ErrDataPolicyNotFound
	}
	return p, err
}

func (r *dataGovRepository) UpdatePolicy(ctx context.Context, p *model.DataPolicy) error {
	res, err := r.db.ExecContext(ctx, `
		UPDATE datagov_policies
		SET name = ?, description = ?, retention_days = ?, enforcement_mode = ?,
		    status = ?, updated_at = ?
		WHERE id = ?
	`, p.Name, p.Description, p.RetentionDays, p.EnforcementMode, p.Status, p.UpdatedAt, p.ID)
	if err != nil {
		return err
	}
	rows, _ := res.RowsAffected()
	if rows == 0 {
		return ErrDataPolicyNotFound
	}
	return nil
}

func (r *dataGovRepository) DeletePolicy(ctx context.Context, id string) error {
	res, err := r.db.ExecContext(ctx, `DELETE FROM datagov_policies WHERE id = ?`, id)
	if err != nil {
		return err
	}
	rows, _ := res.RowsAffected()
	if rows == 0 {
		return ErrDataPolicyNotFound
	}
	return nil
}

func (r *dataGovRepository) ListPolicies(ctx context.Context, filter model.DataPolicyFilter) ([]model.DataPolicy, int, error) {
	where := []string{"1=1"}
	args := []interface{}{}

	if filter.WorkspaceID != "" {
		where = append(where, "workspace_id = ?")
		args = append(args, filter.WorkspaceID)
	}
	if filter.PolicyType != "" {
		where = append(where, "policy_type = ?")
		args = append(args, filter.PolicyType)
	}
	if filter.Regulation != "" {
		where = append(where, "regulation = ?")
		args = append(args, filter.Regulation)
	}
	if filter.Status != "" {
		where = append(where, "status = ?")
		args = append(args, filter.Status)
	}
	if filter.Search != "" {
		where = append(where, "(LOWER(name) LIKE ? OR LOWER(code) LIKE ?)")
		q := "%" + strings.ToLower(filter.Search) + "%"
		args = append(args, q, q)
	}

	whereSQL := strings.Join(where, " AND ")
	var total int
	if err := r.db.QueryRowContext(ctx, fmt.Sprintf("SELECT COUNT(*) FROM datagov_policies WHERE %s", whereSQL), args...).Scan(&total); err != nil {
		return nil, 0, err
	}

	limit := filter.Limit
	if limit <= 0 {
		limit = 50
	}
	query := fmt.Sprintf(`
		SELECT id, workspace_id, code, name, description, policy_type, regulation,
		       retention_days, enforcement_mode, owner_id, status, created_at, updated_at
		FROM datagov_policies WHERE %s
		ORDER BY created_at DESC LIMIT ? OFFSET ?
	`, whereSQL)
	queryArgs := append(args, limit, filter.Offset)

	rows, err := r.db.QueryContext(ctx, query, queryArgs...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	result := make([]model.DataPolicy, 0)
	for rows.Next() {
		p, err := scanDataPolicy(rows)
		if err != nil {
			return nil, 0, err
		}
		result = append(result, *p)
	}
	return result, total, rows.Err()
}

func (r *dataGovRepository) CreateDSAR(ctx context.Context, d *model.DataSubjectRequest) error {
	query := `
		INSERT INTO datagov_dsars (
			id, workspace_id, request_type, requester_email, regulation, status,
			assigned_to, notes, due_date, completed_at, created_at, updated_at
		) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
	`
	_, err := r.db.ExecContext(ctx, query,
		d.ID, d.WorkspaceID, d.RequestType, d.RequesterEmail, d.Regulation, d.Status,
		d.AssignedTo, d.Notes, d.DueDate, d.CompletedAt, d.CreatedAt, d.UpdatedAt,
	)
	return err
}

func scanDSAR(row interface{ Scan(dest ...any) error }) (*model.DataSubjectRequest, error) {
	var d model.DataSubjectRequest
	var assigned, notes sql.NullString
	var completedAt sql.NullTime
	if err := row.Scan(
		&d.ID, &d.WorkspaceID, &d.RequestType, &d.RequesterEmail, &d.Regulation, &d.Status,
		&assigned, &notes, &d.DueDate, &completedAt, &d.CreatedAt, &d.UpdatedAt,
	); err != nil {
		return nil, err
	}
	d.AssignedTo = assigned.String
	d.Notes = notes.String
	if completedAt.Valid {
		t := completedAt.Time
		d.CompletedAt = &t
	}
	return &d, nil
}

func (r *dataGovRepository) GetDSARByID(ctx context.Context, id string) (*model.DataSubjectRequest, error) {
	row := r.db.QueryRowContext(ctx, `
		SELECT id, workspace_id, request_type, requester_email, regulation, status,
		       assigned_to, notes, due_date, completed_at, created_at, updated_at
		FROM datagov_dsars WHERE id = ?
	`, id)
	d, err := scanDSAR(row)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, ErrDSARNotFound
	}
	return d, err
}

func (r *dataGovRepository) UpdateDSAR(ctx context.Context, d *model.DataSubjectRequest) error {
	res, err := r.db.ExecContext(ctx, `
		UPDATE datagov_dsars
		SET status = ?, assigned_to = ?, notes = ?, completed_at = ?, updated_at = ?
		WHERE id = ?
	`, d.Status, d.AssignedTo, d.Notes, d.CompletedAt, d.UpdatedAt, d.ID)
	if err != nil {
		return err
	}
	rows, _ := res.RowsAffected()
	if rows == 0 {
		return ErrDSARNotFound
	}
	return nil
}

func (r *dataGovRepository) DeleteDSAR(ctx context.Context, id string) error {
	res, err := r.db.ExecContext(ctx, `DELETE FROM datagov_dsars WHERE id = ?`, id)
	if err != nil {
		return err
	}
	rows, _ := res.RowsAffected()
	if rows == 0 {
		return ErrDSARNotFound
	}
	return nil
}

func (r *dataGovRepository) ListDSARs(ctx context.Context, filter model.DSARFilter) ([]model.DataSubjectRequest, int, error) {
	where := []string{"1=1"}
	args := []interface{}{}

	if filter.WorkspaceID != "" {
		where = append(where, "workspace_id = ?")
		args = append(args, filter.WorkspaceID)
	}
	if filter.RequestType != "" {
		where = append(where, "request_type = ?")
		args = append(args, filter.RequestType)
	}
	if filter.Regulation != "" {
		where = append(where, "regulation = ?")
		args = append(args, filter.Regulation)
	}
	if filter.Status != "" {
		where = append(where, "status = ?")
		args = append(args, filter.Status)
	}

	whereSQL := strings.Join(where, " AND ")
	var total int
	if err := r.db.QueryRowContext(ctx, fmt.Sprintf("SELECT COUNT(*) FROM datagov_dsars WHERE %s", whereSQL), args...).Scan(&total); err != nil {
		return nil, 0, err
	}

	limit := filter.Limit
	if limit <= 0 {
		limit = 50
	}
	query := fmt.Sprintf(`
		SELECT id, workspace_id, request_type, requester_email, regulation, status,
		       assigned_to, notes, due_date, completed_at, created_at, updated_at
		FROM datagov_dsars WHERE %s
		ORDER BY created_at DESC LIMIT ? OFFSET ?
	`, whereSQL)
	queryArgs := append(args, limit, filter.Offset)

	rows, err := r.db.QueryContext(ctx, query, queryArgs...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	result := make([]model.DataSubjectRequest, 0)
	for rows.Next() {
		d, err := scanDSAR(rows)
		if err != nil {
			return nil, 0, err
		}
		result = append(result, *d)
	}
	return result, total, rows.Err()
}

func (r *dataGovRepository) CreateAIModel(ctx context.Context, m *model.AIModelRecord) error {
	query := `
		INSERT INTO datagov_ai_models (
			id, workspace_id, code, name, model_type, version, risk_tier,
			training_asset_id, bias_audit_status, owner_id, status, last_audited_at,
			created_at, updated_at
		) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
	`
	_, err := r.db.ExecContext(ctx, query,
		m.ID, m.WorkspaceID, m.Code, m.Name, m.ModelType, m.Version, m.RiskTier,
		m.TrainingAssetID, m.BiasAuditStatus, m.OwnerID, m.Status, m.LastAuditedAt,
		m.CreatedAt, m.UpdatedAt,
	)
	if err != nil {
		if strings.Contains(err.Error(), "UNIQUE") {
			return ErrAIModelCodeConflict
		}
		return err
	}
	return nil
}

func scanAIModel(row interface{ Scan(dest ...any) error }) (*model.AIModelRecord, error) {
	var m model.AIModelRecord
	var trainAsset, owner sql.NullString
	var lastAudit sql.NullTime
	if err := row.Scan(
		&m.ID, &m.WorkspaceID, &m.Code, &m.Name, &m.ModelType, &m.Version, &m.RiskTier,
		&trainAsset, &m.BiasAuditStatus, &owner, &m.Status, &lastAudit,
		&m.CreatedAt, &m.UpdatedAt,
	); err != nil {
		return nil, err
	}
	m.TrainingAssetID = trainAsset.String
	m.OwnerID = owner.String
	if lastAudit.Valid {
		t := lastAudit.Time
		m.LastAuditedAt = &t
	}
	return &m, nil
}

func (r *dataGovRepository) GetAIModelByID(ctx context.Context, id string) (*model.AIModelRecord, error) {
	row := r.db.QueryRowContext(ctx, `
		SELECT id, workspace_id, code, name, model_type, version, risk_tier,
		       training_asset_id, bias_audit_status, owner_id, status, last_audited_at,
		       created_at, updated_at
		FROM datagov_ai_models WHERE id = ?
	`, id)
	m, err := scanAIModel(row)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, ErrAIModelNotFound
	}
	return m, err
}

func (r *dataGovRepository) UpdateAIModel(ctx context.Context, m *model.AIModelRecord) error {
	res, err := r.db.ExecContext(ctx, `
		UPDATE datagov_ai_models
		SET version = ?, risk_tier = ?, bias_audit_status = ?, status = ?,
		    last_audited_at = ?, updated_at = ?
		WHERE id = ?
	`, m.Version, m.RiskTier, m.BiasAuditStatus, m.Status, m.LastAuditedAt, m.UpdatedAt, m.ID)
	if err != nil {
		return err
	}
	rows, _ := res.RowsAffected()
	if rows == 0 {
		return ErrAIModelNotFound
	}
	return nil
}

func (r *dataGovRepository) DeleteAIModel(ctx context.Context, id string) error {
	res, err := r.db.ExecContext(ctx, `DELETE FROM datagov_ai_models WHERE id = ?`, id)
	if err != nil {
		return err
	}
	rows, _ := res.RowsAffected()
	if rows == 0 {
		return ErrAIModelNotFound
	}
	return nil
}

func (r *dataGovRepository) ListAIModels(ctx context.Context, filter model.AIModelFilter) ([]model.AIModelRecord, int, error) {
	where := []string{"1=1"}
	args := []interface{}{}

	if filter.WorkspaceID != "" {
		where = append(where, "workspace_id = ?")
		args = append(args, filter.WorkspaceID)
	}
	if filter.ModelType != "" {
		where = append(where, "model_type = ?")
		args = append(args, filter.ModelType)
	}
	if filter.RiskTier != "" {
		where = append(where, "risk_tier = ?")
		args = append(args, filter.RiskTier)
	}
	if filter.BiasAuditStatus != "" {
		where = append(where, "bias_audit_status = ?")
		args = append(args, filter.BiasAuditStatus)
	}
	if filter.Status != "" {
		where = append(where, "status = ?")
		args = append(args, filter.Status)
	}
	if filter.Search != "" {
		where = append(where, "(LOWER(name) LIKE ? OR LOWER(code) LIKE ?)")
		q := "%" + strings.ToLower(filter.Search) + "%"
		args = append(args, q, q)
	}

	whereSQL := strings.Join(where, " AND ")
	var total int
	if err := r.db.QueryRowContext(ctx, fmt.Sprintf("SELECT COUNT(*) FROM datagov_ai_models WHERE %s", whereSQL), args...).Scan(&total); err != nil {
		return nil, 0, err
	}

	limit := filter.Limit
	if limit <= 0 {
		limit = 50
	}
	query := fmt.Sprintf(`
		SELECT id, workspace_id, code, name, model_type, version, risk_tier,
		       training_asset_id, bias_audit_status, owner_id, status, last_audited_at,
		       created_at, updated_at
		FROM datagov_ai_models WHERE %s
		ORDER BY created_at DESC LIMIT ? OFFSET ?
	`, whereSQL)
	queryArgs := append(args, limit, filter.Offset)

	rows, err := r.db.QueryContext(ctx, query, queryArgs...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	result := make([]model.AIModelRecord, 0)
	for rows.Next() {
		m, err := scanAIModel(rows)
		if err != nil {
			return nil, 0, err
		}
		result = append(result, *m)
	}
	return result, total, rows.Err()
}

func (r *dataGovRepository) CreateDQIncident(ctx context.Context, inc *model.DataQualityIncident) error {
	query := `
		INSERT INTO datagov_incidents (
			id, workspace_id, asset_id, incident_type, severity, title, description,
			status, reported_by, resolved_by, resolved_at, created_at, updated_at
		) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
	`
	_, err := r.db.ExecContext(ctx, query,
		inc.ID, inc.WorkspaceID, inc.AssetID, inc.IncidentType, inc.Severity, inc.Title, inc.Description,
		inc.Status, inc.ReportedBy, inc.ResolvedBy, inc.ResolvedAt, inc.CreatedAt, inc.UpdatedAt,
	)
	return err
}

func scanDQIncident(row interface{ Scan(dest ...any) error }) (*model.DataQualityIncident, error) {
	var inc model.DataQualityIncident
	var desc, repBy, resBy sql.NullString
	var resAt sql.NullTime
	if err := row.Scan(
		&inc.ID, &inc.WorkspaceID, &inc.AssetID, &inc.IncidentType, &inc.Severity, &inc.Title, &desc,
		&inc.Status, &repBy, &resBy, &resAt, &inc.CreatedAt, &inc.UpdatedAt,
	); err != nil {
		return nil, err
	}
	inc.Description = desc.String
	inc.ReportedBy = repBy.String
	inc.ResolvedBy = resBy.String
	if resAt.Valid {
		t := resAt.Time
		inc.ResolvedAt = &t
	}
	return &inc, nil
}

func (r *dataGovRepository) GetDQIncidentByID(ctx context.Context, id string) (*model.DataQualityIncident, error) {
	row := r.db.QueryRowContext(ctx, `
		SELECT id, workspace_id, asset_id, incident_type, severity, title, description,
		       status, reported_by, resolved_by, resolved_at, created_at, updated_at
		FROM datagov_incidents WHERE id = ?
	`, id)
	inc, err := scanDQIncident(row)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, ErrDQIncidentNotFound
	}
	return inc, err
}

func (r *dataGovRepository) UpdateDQIncident(ctx context.Context, inc *model.DataQualityIncident) error {
	res, err := r.db.ExecContext(ctx, `
		UPDATE datagov_incidents
		SET status = ?, resolved_by = ?, resolved_at = ?, updated_at = ?
		WHERE id = ?
	`, inc.Status, inc.ResolvedBy, inc.ResolvedAt, inc.UpdatedAt, inc.ID)
	if err != nil {
		return err
	}
	rows, _ := res.RowsAffected()
	if rows == 0 {
		return ErrDQIncidentNotFound
	}
	return nil
}

func (r *dataGovRepository) DeleteDQIncident(ctx context.Context, id string) error {
	res, err := r.db.ExecContext(ctx, `DELETE FROM datagov_incidents WHERE id = ?`, id)
	if err != nil {
		return err
	}
	rows, _ := res.RowsAffected()
	if rows == 0 {
		return ErrDQIncidentNotFound
	}
	return nil
}

func (r *dataGovRepository) ListDQIncidents(ctx context.Context, filter model.DQIncidentFilter) ([]model.DataQualityIncident, int, error) {
	where := []string{"1=1"}
	args := []interface{}{}

	if filter.WorkspaceID != "" {
		where = append(where, "workspace_id = ?")
		args = append(args, filter.WorkspaceID)
	}
	if filter.AssetID != "" {
		where = append(where, "asset_id = ?")
		args = append(args, filter.AssetID)
	}
	if filter.IncidentType != "" {
		where = append(where, "incident_type = ?")
		args = append(args, filter.IncidentType)
	}
	if filter.Severity != "" {
		where = append(where, "severity = ?")
		args = append(args, filter.Severity)
	}
	if filter.Status != "" {
		where = append(where, "status = ?")
		args = append(args, filter.Status)
	}

	whereSQL := strings.Join(where, " AND ")
	var total int
	if err := r.db.QueryRowContext(ctx, fmt.Sprintf("SELECT COUNT(*) FROM datagov_incidents WHERE %s", whereSQL), args...).Scan(&total); err != nil {
		return nil, 0, err
	}

	limit := filter.Limit
	if limit <= 0 {
		limit = 50
	}
	query := fmt.Sprintf(`
		SELECT id, workspace_id, asset_id, incident_type, severity, title, description,
		       status, reported_by, resolved_by, resolved_at, created_at, updated_at
		FROM datagov_incidents WHERE %s
		ORDER BY created_at DESC LIMIT ? OFFSET ?
	`, whereSQL)
	queryArgs := append(args, limit, filter.Offset)

	rows, err := r.db.QueryContext(ctx, query, queryArgs...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	result := make([]model.DataQualityIncident, 0)
	for rows.Next() {
		inc, err := scanDQIncident(rows)
		if err != nil {
			return nil, 0, err
		}
		result = append(result, *inc)
	}
	return result, total, rows.Err()
}

func (r *dataGovRepository) GetDataGovAnalytics(ctx context.Context, workspaceID string) (*model.DataGovAnalytics, error) {
	stats := &model.DataGovAnalytics{
		ClassificationDistribution: make(map[string]int),
		AIRiskDistribution:         make(map[string]int),
	}

	// Data Assets
	_ = r.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM datagov_assets WHERE workspace_id = ?`, workspaceID).Scan(&stats.TotalAssets)
	_ = r.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM datagov_assets WHERE workspace_id = ? AND classification IN (?, ?)`, workspaceID, model.DataClassRestrictedPII, model.DataClassRegulatedPHI).Scan(&stats.SensitivePIIAssets)
	_ = r.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM datagov_assets WHERE workspace_id = ? AND encryption_enabled = 1`, workspaceID).Scan(&stats.EncryptedAssets)

	if stats.TotalAssets > 0 {
		stats.EncryptionCoveragePct = math.Round((float64(stats.EncryptedAssets)/float64(stats.TotalAssets))*10000) / 100
	}

	classRows, err := r.db.QueryContext(ctx, `SELECT classification, COUNT(*) FROM datagov_assets WHERE workspace_id = ? GROUP BY classification`, workspaceID)
	if err == nil {
		defer classRows.Close()
		for classRows.Next() {
			var cls string
			var cnt int
			if scanErr := classRows.Scan(&cls, &cnt); scanErr == nil {
				stats.ClassificationDistribution[cls] = cnt
			}
		}
	}

	// Policies
	_ = r.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM datagov_policies WHERE workspace_id = ? AND status = ?`, workspaceID, model.DataPolicyActive).Scan(&stats.ActivePolicies)

	// DSARs
	_ = r.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM datagov_dsars WHERE workspace_id = ?`, workspaceID).Scan(&stats.TotalDSARs)
	_ = r.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM datagov_dsars WHERE workspace_id = ? AND status IN (?, ?, ?)`, workspaceID, model.DSARStatusReceived, model.DSARStatusVerifying, model.DSARStatusInProgress).Scan(&stats.OpenDSARs)
	_ = r.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM datagov_dsars WHERE workspace_id = ? AND status = ?`, workspaceID, model.DSARStatusCompleted).Scan(&stats.CompletedDSARs)

	// AI Models
	_ = r.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM datagov_ai_models WHERE workspace_id = ?`, workspaceID).Scan(&stats.TotalAIModels)
	_ = r.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM datagov_ai_models WHERE workspace_id = ? AND risk_tier IN (?, ?)`, workspaceID, model.AIRiskHighRisk, model.AIRiskUnacceptable).Scan(&stats.HighRiskAIModels)
	_ = r.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM datagov_ai_models WHERE workspace_id = ? AND bias_audit_status IN (?, ?)`, workspaceID, model.AIBiasPassed, model.AIBiasMitigated).Scan(&stats.AuditedAIModels)

	riskRows, err := r.db.QueryContext(ctx, `SELECT risk_tier, COUNT(*) FROM datagov_ai_models WHERE workspace_id = ? GROUP BY risk_tier`, workspaceID)
	if err == nil {
		defer riskRows.Close()
		for riskRows.Next() {
			var rt string
			var cnt int
			if scanErr := riskRows.Scan(&rt, &cnt); scanErr == nil {
				stats.AIRiskDistribution[rt] = cnt
			}
		}
	}

	// DQ Incidents
	_ = r.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM datagov_incidents WHERE workspace_id = ? AND status IN (?, ?)`, workspaceID, model.DQStatusOpen, model.DQStatusInvestigating).Scan(&stats.OpenDQIncidents)
	_ = r.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM datagov_incidents WHERE workspace_id = ? AND status = ?`, workspaceID, model.DQStatusResolved).Scan(&stats.ResolvedDQIncidents)

	// Composite Data & AI Governance Health Index (0-100)
	encPart := 100.0
	if stats.TotalAssets > 0 {
		encPart = stats.EncryptionCoveragePct
	}
	aiPart := 100.0
	if stats.TotalAIModels > 0 {
		aiPart = (float64(stats.AuditedAIModels) / float64(stats.TotalAIModels)) * 100.0
	}
	dsarPart := 100.0
	if stats.TotalDSARs > 0 {
		dsarPart = (float64(stats.CompletedDSARs) / float64(stats.TotalDSARs)) * 100.0
	}

	health := 0.45*encPart + 0.30*aiPart + 0.25*dsarPart - float64(stats.OpenDQIncidents)*5.0
	if health < 0 {
		health = 0
	}
	if health > 100 {
		health = 100
	}
	stats.DataGovHealthIndex = math.Round(health*100) / 100

	return stats, nil
}
