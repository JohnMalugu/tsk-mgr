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
	ErrDriftBaselineNotFound     = errors.New("configuration baseline not found")
	ErrDriftBaselineCodeConflict = errors.New("configuration baseline with this code already exists")
	ErrDriftFindingNotFound      = errors.New("drift finding not found")
)

// DriftRepository defines persistence operations for ITIL 4 Configuration Drift Detection
type DriftRepository interface {
	// Baselines
	CreateBaseline(ctx context.Context, b *model.ConfigBaseline) error
	GetBaselineByID(ctx context.Context, id string) (*model.ConfigBaseline, error)
	UpdateBaseline(ctx context.Context, b *model.ConfigBaseline) error
	DeleteBaseline(ctx context.Context, id string) error
	ListBaselines(ctx context.Context, filter model.ConfigBaselineFilter) ([]model.ConfigBaseline, int, error)

	// Findings
	CreateFinding(ctx context.Context, f *model.DriftFinding) error
	GetFindingByID(ctx context.Context, id string) (*model.DriftFinding, error)
	UpdateFinding(ctx context.Context, f *model.DriftFinding) error
	DeleteFinding(ctx context.Context, id string) error
	ListFindings(ctx context.Context, filter model.DriftFindingFilter) ([]model.DriftFinding, int, error)

	// Analytics
	GetDriftAnalytics(ctx context.Context, workspaceID string) (*model.DriftAnalytics, error)
}

type driftRepository struct {
	db *sql.DB
}

// NewDriftRepository creates a SQLite-backed DriftRepository
func NewDriftRepository(db *sql.DB) DriftRepository {
	return &driftRepository{db: db}
}

func (r *driftRepository) CreateBaseline(ctx context.Context, b *model.ConfigBaseline) error {
	query := `
		INSERT INTO drift_baselines (
			id, workspace_id, code, name, baseline_type, environment, version,
			checksum, owner_id, status, last_checked_at, created_at, updated_at
		) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
	`
	_, err := r.db.ExecContext(ctx, query,
		b.ID, b.WorkspaceID, b.Code, b.Name, b.BaselineType, b.Environment, b.Version,
		b.Checksum, b.OwnerID, b.Status, b.LastCheckedAt, b.CreatedAt, b.UpdatedAt,
	)
	if err != nil {
		if strings.Contains(err.Error(), "UNIQUE") {
			return ErrDriftBaselineCodeConflict
		}
		return err
	}
	return nil
}

func scanConfigBaseline(row interface{ Scan(dest ...any) error }) (*model.ConfigBaseline, error) {
	var b model.ConfigBaseline
	var checksum, owner sql.NullString
	var lastChecked sql.NullTime
	if err := row.Scan(
		&b.ID, &b.WorkspaceID, &b.Code, &b.Name, &b.BaselineType, &b.Environment, &b.Version,
		&checksum, &owner, &b.Status, &lastChecked, &b.CreatedAt, &b.UpdatedAt,
	); err != nil {
		return nil, err
	}
	b.Checksum = checksum.String
	b.OwnerID = owner.String
	if lastChecked.Valid {
		t := lastChecked.Time
		b.LastCheckedAt = &t
	}
	return &b, nil
}

func (r *driftRepository) GetBaselineByID(ctx context.Context, id string) (*model.ConfigBaseline, error) {
	row := r.db.QueryRowContext(ctx, `
		SELECT id, workspace_id, code, name, baseline_type, environment, version,
		       checksum, owner_id, status, last_checked_at, created_at, updated_at
		FROM drift_baselines WHERE id = ?
	`, id)
	b, err := scanConfigBaseline(row)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, ErrDriftBaselineNotFound
	}
	return b, err
}

func (r *driftRepository) UpdateBaseline(ctx context.Context, b *model.ConfigBaseline) error {
	res, err := r.db.ExecContext(ctx, `
		UPDATE drift_baselines
		SET name = ?, version = ?, checksum = ?, owner_id = ?, status = ?,
		    last_checked_at = ?, updated_at = ?
		WHERE id = ?
	`, b.Name, b.Version, b.Checksum, b.OwnerID, b.Status, b.LastCheckedAt, b.UpdatedAt, b.ID)
	if err != nil {
		return err
	}
	rows, _ := res.RowsAffected()
	if rows == 0 {
		return ErrDriftBaselineNotFound
	}
	return nil
}

func (r *driftRepository) DeleteBaseline(ctx context.Context, id string) error {
	res, err := r.db.ExecContext(ctx, `DELETE FROM drift_baselines WHERE id = ?`, id)
	if err != nil {
		return err
	}
	rows, _ := res.RowsAffected()
	if rows == 0 {
		return ErrDriftBaselineNotFound
	}
	return nil
}

func (r *driftRepository) ListBaselines(ctx context.Context, filter model.ConfigBaselineFilter) ([]model.ConfigBaseline, int, error) {
	where := []string{"1=1"}
	args := []interface{}{}

	if filter.WorkspaceID != "" {
		where = append(where, "workspace_id = ?")
		args = append(args, filter.WorkspaceID)
	}
	if filter.BaselineType != "" {
		where = append(where, "baseline_type = ?")
		args = append(args, filter.BaselineType)
	}
	if filter.Environment != "" {
		where = append(where, "environment = ?")
		args = append(args, filter.Environment)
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
	if err := r.db.QueryRowContext(ctx, fmt.Sprintf("SELECT COUNT(*) FROM drift_baselines WHERE %s", whereSQL), args...).Scan(&total); err != nil {
		return nil, 0, err
	}

	limit := filter.Limit
	if limit <= 0 {
		limit = 50
	}
	query := fmt.Sprintf(`
		SELECT id, workspace_id, code, name, baseline_type, environment, version,
		       checksum, owner_id, status, last_checked_at, created_at, updated_at
		FROM drift_baselines WHERE %s
		ORDER BY created_at DESC LIMIT ? OFFSET ?
	`, whereSQL)
	queryArgs := append(args, limit, filter.Offset)

	rows, err := r.db.QueryContext(ctx, query, queryArgs...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	result := make([]model.ConfigBaseline, 0)
	for rows.Next() {
		b, err := scanConfigBaseline(rows)
		if err != nil {
			return nil, 0, err
		}
		result = append(result, *b)
	}
	return result, total, rows.Err()
}

func (r *driftRepository) CreateFinding(ctx context.Context, f *model.DriftFinding) error {
	query := `
		INSERT INTO drift_findings (
			id, workspace_id, baseline_id, resource_id, drift_type, severity,
			summary, expected_val, actual_val, status, detected_at, remediated_at,
			remediated_by, created_at, updated_at
		) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
	`
	_, err := r.db.ExecContext(ctx, query,
		f.ID, f.WorkspaceID, f.BaselineID, f.ResourceID, f.DriftType, f.Severity,
		f.Summary, f.ExpectedVal, f.ActualVal, f.Status, f.DetectedAt, f.RemediatedAt,
		f.RemediatedBy, f.CreatedAt, f.UpdatedAt,
	)
	return err
}

func scanDriftFinding(row interface{ Scan(dest ...any) error }) (*model.DriftFinding, error) {
	var f model.DriftFinding
	var exp, act, remBy sql.NullString
	var remAt sql.NullTime
	if err := row.Scan(
		&f.ID, &f.WorkspaceID, &f.BaselineID, &f.ResourceID, &f.DriftType, &f.Severity,
		&f.Summary, &exp, &act, &f.Status, &f.DetectedAt, &remAt,
		&remBy, &f.CreatedAt, &f.UpdatedAt,
	); err != nil {
		return nil, err
	}
	f.ExpectedVal = exp.String
	f.ActualVal = act.String
	f.RemediatedBy = remBy.String
	if remAt.Valid {
		t := remAt.Time
		f.RemediatedAt = &t
	}
	return &f, nil
}

func (r *driftRepository) GetFindingByID(ctx context.Context, id string) (*model.DriftFinding, error) {
	row := r.db.QueryRowContext(ctx, `
		SELECT id, workspace_id, baseline_id, resource_id, drift_type, severity,
		       summary, expected_val, actual_val, status, detected_at, remediated_at,
		       remediated_by, created_at, updated_at
		FROM drift_findings WHERE id = ?
	`, id)
	f, err := scanDriftFinding(row)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, ErrDriftFindingNotFound
	}
	return f, err
}

func (r *driftRepository) UpdateFinding(ctx context.Context, f *model.DriftFinding) error {
	res, err := r.db.ExecContext(ctx, `
		UPDATE drift_findings
		SET status = ?, remediated_at = ?, remediated_by = ?, updated_at = ?
		WHERE id = ?
	`, f.Status, f.RemediatedAt, f.RemediatedBy, f.UpdatedAt, f.ID)
	if err != nil {
		return err
	}
	rows, _ := res.RowsAffected()
	if rows == 0 {
		return ErrDriftFindingNotFound
	}
	return nil
}

func (r *driftRepository) DeleteFinding(ctx context.Context, id string) error {
	res, err := r.db.ExecContext(ctx, `DELETE FROM drift_findings WHERE id = ?`, id)
	if err != nil {
		return err
	}
	rows, _ := res.RowsAffected()
	if rows == 0 {
		return ErrDriftFindingNotFound
	}
	return nil
}

func (r *driftRepository) ListFindings(ctx context.Context, filter model.DriftFindingFilter) ([]model.DriftFinding, int, error) {
	where := []string{"1=1"}
	args := []interface{}{}

	if filter.WorkspaceID != "" {
		where = append(where, "workspace_id = ?")
		args = append(args, filter.WorkspaceID)
	}
	if filter.BaselineID != "" {
		where = append(where, "baseline_id = ?")
		args = append(args, filter.BaselineID)
	}
	if filter.DriftType != "" {
		where = append(where, "drift_type = ?")
		args = append(args, filter.DriftType)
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
	if err := r.db.QueryRowContext(ctx, fmt.Sprintf("SELECT COUNT(*) FROM drift_findings WHERE %s", whereSQL), args...).Scan(&total); err != nil {
		return nil, 0, err
	}

	limit := filter.Limit
	if limit <= 0 {
		limit = 50
	}
	query := fmt.Sprintf(`
		SELECT id, workspace_id, baseline_id, resource_id, drift_type, severity,
		       summary, expected_val, actual_val, status, detected_at, remediated_at,
		       remediated_by, created_at, updated_at
		FROM drift_findings WHERE %s
		ORDER BY detected_at DESC LIMIT ? OFFSET ?
	`, whereSQL)
	queryArgs := append(args, limit, filter.Offset)

	rows, err := r.db.QueryContext(ctx, query, queryArgs...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	result := make([]model.DriftFinding, 0)
	for rows.Next() {
		f, err := scanDriftFinding(rows)
		if err != nil {
			return nil, 0, err
		}
		result = append(result, *f)
	}
	return result, total, rows.Err()
}

func (r *driftRepository) GetDriftAnalytics(ctx context.Context, workspaceID string) (*model.DriftAnalytics, error) {
	stats := &model.DriftAnalytics{
		SeverityDistribution:  make(map[string]int),
		DriftTypeDistribution: make(map[string]int),
	}

	_ = r.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM drift_baselines WHERE workspace_id = ?`, workspaceID).Scan(&stats.TotalBaselines)
	_ = r.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM drift_baselines WHERE workspace_id = ? AND status = ?`, workspaceID, model.BaselineStatusActive).Scan(&stats.ActiveBaselines)

	_ = r.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM drift_findings WHERE workspace_id = ?`, workspaceID).Scan(&stats.TotalFindings)
	_ = r.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM drift_findings WHERE workspace_id = ? AND status IN (?, ?)`, workspaceID, model.DriftStatusOpen, model.DriftStatusRemediating).Scan(&stats.OpenFindings)
	_ = r.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM drift_findings WHERE workspace_id = ? AND status = ?`, workspaceID, model.DriftStatusRemediated).Scan(&stats.RemediatedFindings)
	_ = r.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM drift_findings WHERE workspace_id = ? AND status IN (?, ?) AND severity = ?`, workspaceID, model.DriftStatusOpen, model.DriftStatusRemediating, model.DriftSeverityCritical).Scan(&stats.CriticalOpenFindings)

	if stats.TotalFindings > 0 {
		stats.RemediationRatePct = math.Round((float64(stats.RemediatedFindings)/float64(stats.TotalFindings))*10000) / 100
	}

	sevRows, err := r.db.QueryContext(ctx, `SELECT severity, COUNT(*) FROM drift_findings WHERE workspace_id = ? GROUP BY severity`, workspaceID)
	if err == nil {
		defer sevRows.Close()
		for sevRows.Next() {
			var sev string
			var cnt int
			if scanErr := sevRows.Scan(&sev, &cnt); scanErr == nil {
				stats.SeverityDistribution[sev] = cnt
			}
		}
	}

	typeRows, err := r.db.QueryContext(ctx, `SELECT drift_type, COUNT(*) FROM drift_findings WHERE workspace_id = ? GROUP BY drift_type`, workspaceID)
	if err == nil {
		defer typeRows.Close()
		for typeRows.Next() {
			var dt string
			var cnt int
			if scanErr := typeRows.Scan(&dt, &cnt); scanErr == nil {
				stats.DriftTypeDistribution[dt] = cnt
			}
		}
	}

	// Composite Config Integrity Index (0-100)
	// Weighted: remediation rate minus critical open finding penalty
	integrity := 100.0
	if stats.TotalFindings > 0 {
		integrity = stats.RemediationRatePct
	}
	integrity -= float64(stats.CriticalOpenFindings) * 15.0
	if integrity < 0 {
		integrity = 0
	}
	if integrity > 100 {
		integrity = 100
	}
	stats.ConfigIntegrityIndex = math.Round(integrity*100) / 100

	return stats, nil
}
