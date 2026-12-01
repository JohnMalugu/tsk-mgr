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
	ErrMetricDefNotFound        = errors.New("metric definition not found")
	ErrMetricDefCodeConflict    = errors.New("metric definition with this code already exists")
	ErrMetricDataPointNotFound  = errors.New("metric data point not found")
	ErrDashboardNotFound        = errors.New("measurement dashboard not found")
	ErrScheduledReportNotFound  = errors.New("scheduled report not found")
)

// MeasurementRepository defines persistence operations for ITIL 4 Measurement & Reporting
type MeasurementRepository interface {
	// Metric Definitions
	CreateMetric(ctx context.Context, m *model.MetricDefinition) error
	GetMetricByID(ctx context.Context, id string) (*model.MetricDefinition, error)
	GetMetricByCode(ctx context.Context, workspaceID, code string) (*model.MetricDefinition, error)
	UpdateMetric(ctx context.Context, m *model.MetricDefinition) error
	DeleteMetric(ctx context.Context, id string) error
	ListMetrics(ctx context.Context, filter model.MetricDefinitionFilter) ([]model.MetricDefinition, int, error)

	// Data Points
	CreateDataPoint(ctx context.Context, dp *model.MetricDataPoint) error
	GetDataPointByID(ctx context.Context, id string) (*model.MetricDataPoint, error)
	DeleteDataPoint(ctx context.Context, id string) error
	ListDataPoints(ctx context.Context, filter model.MetricDataPointFilter) ([]model.MetricDataPoint, int, error)

	// Dashboards
	CreateDashboard(ctx context.Context, d *model.MeasurementDashboard) error
	GetDashboardByID(ctx context.Context, id string) (*model.MeasurementDashboard, error)
	UpdateDashboard(ctx context.Context, d *model.MeasurementDashboard) error
	DeleteDashboard(ctx context.Context, id string) error
	ListDashboards(ctx context.Context, filter model.MeasurementDashboardFilter) ([]model.MeasurementDashboard, int, error)

	// Scheduled Reports
	CreateReport(ctx context.Context, rep *model.ScheduledReport) error
	GetReportByID(ctx context.Context, id string) (*model.ScheduledReport, error)
	UpdateReport(ctx context.Context, rep *model.ScheduledReport) error
	DeleteReport(ctx context.Context, id string) error
	ListReports(ctx context.Context, filter model.ScheduledReportFilter) ([]model.ScheduledReport, int, error)

	// Analytics
	GetMeasurementAnalytics(ctx context.Context, workspaceID string) (*model.MeasurementAnalytics, error)
}

type measurementRepository struct {
	db *sql.DB
}

// NewMeasurementRepository creates a SQLite-backed MeasurementRepository
func NewMeasurementRepository(db *sql.DB) MeasurementRepository {
	return &measurementRepository{db: db}
}

// CreateMetric inserts a new governed KPI metric definition
func (r *measurementRepository) CreateMetric(ctx context.Context, m *model.MetricDefinition) error {
	query := `
		INSERT INTO measurement_metrics (
			id, workspace_id, code, name, description, metric_type, category,
			unit, direction, target_value, warning_threshold, critical_threshold,
			cadence, owner_id, is_active, created_at, updated_at
		) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
	`
	_, err := r.db.ExecContext(ctx, query,
		m.ID, m.WorkspaceID, m.Code, m.Name, m.Description, m.MetricType, m.Category,
		m.Unit, m.Direction, m.TargetValue, m.WarningThreshold, m.CriticalThreshold,
		m.Cadence, m.OwnerID, m.IsActive, m.CreatedAt, m.UpdatedAt,
	)
	if err != nil {
		if strings.Contains(err.Error(), "UNIQUE") {
			return ErrMetricDefCodeConflict
		}
		return err
	}
	return nil
}

func scanMetricDefinition(row interface{ Scan(dest ...any) error }) (*model.MetricDefinition, error) {
	var m model.MetricDefinition
	var desc, owner sql.NullString
	if err := row.Scan(
		&m.ID, &m.WorkspaceID, &m.Code, &m.Name, &desc, &m.MetricType, &m.Category,
		&m.Unit, &m.Direction, &m.TargetValue, &m.WarningThreshold, &m.CriticalThreshold,
		&m.Cadence, &owner, &m.IsActive, &m.CreatedAt, &m.UpdatedAt,
	); err != nil {
		return nil, err
	}
	m.Description = desc.String
	m.OwnerID = owner.String
	return &m, nil
}

// GetMetricByID fetches a metric definition by ID
func (r *measurementRepository) GetMetricByID(ctx context.Context, id string) (*model.MetricDefinition, error) {
	row := r.db.QueryRowContext(ctx, `
		SELECT id, workspace_id, code, name, description, metric_type, category,
		       unit, direction, target_value, warning_threshold, critical_threshold,
		       cadence, owner_id, is_active, created_at, updated_at
		FROM measurement_metrics WHERE id = ?
	`, id)
	m, err := scanMetricDefinition(row)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, ErrMetricDefNotFound
	}
	return m, err
}

// GetMetricByCode fetches a metric definition by workspace and code
func (r *measurementRepository) GetMetricByCode(ctx context.Context, workspaceID, code string) (*model.MetricDefinition, error) {
	row := r.db.QueryRowContext(ctx, `
		SELECT id, workspace_id, code, name, description, metric_type, category,
		       unit, direction, target_value, warning_threshold, critical_threshold,
		       cadence, owner_id, is_active, created_at, updated_at
		FROM measurement_metrics WHERE workspace_id = ? AND code = ?
	`, workspaceID, code)
	m, err := scanMetricDefinition(row)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, ErrMetricDefNotFound
	}
	return m, err
}

// UpdateMetric updates an existing metric definition
func (r *measurementRepository) UpdateMetric(ctx context.Context, m *model.MetricDefinition) error {
	res, err := r.db.ExecContext(ctx, `
		UPDATE measurement_metrics
		SET name = ?, description = ?, target_value = ?, warning_threshold = ?,
		    critical_threshold = ?, cadence = ?, owner_id = ?, is_active = ?, updated_at = ?
		WHERE id = ?
	`, m.Name, m.Description, m.TargetValue, m.WarningThreshold, m.CriticalThreshold,
		m.Cadence, m.OwnerID, m.IsActive, m.UpdatedAt, m.ID)
	if err != nil {
		return err
	}
	rows, _ := res.RowsAffected()
	if rows == 0 {
		return ErrMetricDefNotFound
	}
	return nil
}

// DeleteMetric deletes a metric definition by ID
func (r *measurementRepository) DeleteMetric(ctx context.Context, id string) error {
	res, err := r.db.ExecContext(ctx, `DELETE FROM measurement_metrics WHERE id = ?`, id)
	if err != nil {
		return err
	}
	rows, _ := res.RowsAffected()
	if rows == 0 {
		return ErrMetricDefNotFound
	}
	return nil
}

// ListMetrics queries metric definitions with filtering and pagination
func (r *measurementRepository) ListMetrics(ctx context.Context, filter model.MetricDefinitionFilter) ([]model.MetricDefinition, int, error) {
	where := []string{"1=1"}
	args := []interface{}{}

	if filter.WorkspaceID != "" {
		where = append(where, "workspace_id = ?")
		args = append(args, filter.WorkspaceID)
	}
	if filter.MetricType != "" {
		where = append(where, "metric_type = ?")
		args = append(args, filter.MetricType)
	}
	if filter.Category != "" {
		where = append(where, "category = ?")
		args = append(args, filter.Category)
	}
	if filter.Cadence != "" {
		where = append(where, "cadence = ?")
		args = append(args, filter.Cadence)
	}
	if filter.ActiveOnly {
		where = append(where, "is_active = 1")
	}
	if filter.Search != "" {
		where = append(where, "(LOWER(name) LIKE ? OR LOWER(code) LIKE ? OR LOWER(description) LIKE ?)")
		q := "%" + strings.ToLower(filter.Search) + "%"
		args = append(args, q, q, q)
	}

	whereSQL := strings.Join(where, " AND ")
	var total int
	if err := r.db.QueryRowContext(ctx, fmt.Sprintf("SELECT COUNT(*) FROM measurement_metrics WHERE %s", whereSQL), args...).Scan(&total); err != nil {
		return nil, 0, err
	}

	limit := filter.Limit
	if limit <= 0 {
		limit = 50
	}
	query := fmt.Sprintf(`
		SELECT id, workspace_id, code, name, description, metric_type, category,
		       unit, direction, target_value, warning_threshold, critical_threshold,
		       cadence, owner_id, is_active, created_at, updated_at
		FROM measurement_metrics WHERE %s
		ORDER BY created_at DESC LIMIT ? OFFSET ?
	`, whereSQL)
	queryArgs := append(args, limit, filter.Offset)

	rows, err := r.db.QueryContext(ctx, query, queryArgs...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	result := make([]model.MetricDefinition, 0)
	for rows.Next() {
		m, err := scanMetricDefinition(rows)
		if err != nil {
			return nil, 0, err
		}
		result = append(result, *m)
	}
	return result, total, rows.Err()
}

// CreateDataPoint inserts a new time-series metric observation
func (r *measurementRepository) CreateDataPoint(ctx context.Context, dp *model.MetricDataPoint) error {
	query := `
		INSERT INTO measurement_datapoints (
			id, workspace_id, metric_id, value, status, source, notes,
			recorded_by, recorded_at, created_at
		) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
	`
	_, err := r.db.ExecContext(ctx, query,
		dp.ID, dp.WorkspaceID, dp.MetricID, dp.Value, dp.Status,
		dp.Source, dp.Notes, dp.RecordedBy, dp.RecordedAt, dp.CreatedAt,
	)
	return err
}

func scanMetricDataPoint(row interface{ Scan(dest ...any) error }) (*model.MetricDataPoint, error) {
	var dp model.MetricDataPoint
	var source, notes, recordedBy sql.NullString
	if err := row.Scan(
		&dp.ID, &dp.WorkspaceID, &dp.MetricID, &dp.Value, &dp.Status,
		&source, &notes, &recordedBy, &dp.RecordedAt, &dp.CreatedAt,
	); err != nil {
		return nil, err
	}
	dp.Source = source.String
	dp.Notes = notes.String
	dp.RecordedBy = recordedBy.String
	return &dp, nil
}

// GetDataPointByID fetches a metric data point by ID
func (r *measurementRepository) GetDataPointByID(ctx context.Context, id string) (*model.MetricDataPoint, error) {
	row := r.db.QueryRowContext(ctx, `
		SELECT id, workspace_id, metric_id, value, status, source, notes,
		       recorded_by, recorded_at, created_at
		FROM measurement_datapoints WHERE id = ?
	`, id)
	dp, err := scanMetricDataPoint(row)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, ErrMetricDataPointNotFound
	}
	return dp, err
}

// DeleteDataPoint deletes a metric data point by ID
func (r *measurementRepository) DeleteDataPoint(ctx context.Context, id string) error {
	res, err := r.db.ExecContext(ctx, `DELETE FROM measurement_datapoints WHERE id = ?`, id)
	if err != nil {
		return err
	}
	rows, _ := res.RowsAffected()
	if rows == 0 {
		return ErrMetricDataPointNotFound
	}
	return nil
}

// ListDataPoints queries metric data points with filtering and pagination
func (r *measurementRepository) ListDataPoints(ctx context.Context, filter model.MetricDataPointFilter) ([]model.MetricDataPoint, int, error) {
	where := []string{"1=1"}
	args := []interface{}{}

	if filter.WorkspaceID != "" {
		where = append(where, "workspace_id = ?")
		args = append(args, filter.WorkspaceID)
	}
	if filter.MetricID != "" {
		where = append(where, "metric_id = ?")
		args = append(args, filter.MetricID)
	}
	if filter.Status != "" {
		where = append(where, "status = ?")
		args = append(args, filter.Status)
	}
	if filter.Source != "" {
		where = append(where, "source = ?")
		args = append(args, filter.Source)
	}

	whereSQL := strings.Join(where, " AND ")
	var total int
	if err := r.db.QueryRowContext(ctx, fmt.Sprintf("SELECT COUNT(*) FROM measurement_datapoints WHERE %s", whereSQL), args...).Scan(&total); err != nil {
		return nil, 0, err
	}

	limit := filter.Limit
	if limit <= 0 {
		limit = 50
	}
	query := fmt.Sprintf(`
		SELECT id, workspace_id, metric_id, value, status, source, notes,
		       recorded_by, recorded_at, created_at
		FROM measurement_datapoints WHERE %s
		ORDER BY recorded_at DESC LIMIT ? OFFSET ?
	`, whereSQL)
	queryArgs := append(args, limit, filter.Offset)

	rows, err := r.db.QueryContext(ctx, query, queryArgs...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	result := make([]model.MetricDataPoint, 0)
	for rows.Next() {
		dp, err := scanMetricDataPoint(rows)
		if err != nil {
			return nil, 0, err
		}
		result = append(result, *dp)
	}
	return result, total, rows.Err()
}

// CreateDashboard inserts a new executive or operational dashboard
func (r *measurementRepository) CreateDashboard(ctx context.Context, d *model.MeasurementDashboard) error {
	query := `
		INSERT INTO measurement_dashboards (
			id, workspace_id, name, description, dashboard_type, visibility,
			layout_json, owner_id, is_default, created_at, updated_at
		) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
	`
	_, err := r.db.ExecContext(ctx, query,
		d.ID, d.WorkspaceID, d.Name, d.Description, d.DashboardType, d.Visibility,
		d.LayoutJSON, d.OwnerID, d.IsDefault, d.CreatedAt, d.UpdatedAt,
	)
	return err
}

func scanDashboard(row interface{ Scan(dest ...any) error }) (*model.MeasurementDashboard, error) {
	var d model.MeasurementDashboard
	var desc, layout, owner sql.NullString
	if err := row.Scan(
		&d.ID, &d.WorkspaceID, &d.Name, &desc, &d.DashboardType, &d.Visibility,
		&layout, &owner, &d.IsDefault, &d.CreatedAt, &d.UpdatedAt,
	); err != nil {
		return nil, err
	}
	d.Description = desc.String
	d.LayoutJSON = layout.String
	d.OwnerID = owner.String
	return &d, nil
}

// GetDashboardByID fetches a dashboard by ID
func (r *measurementRepository) GetDashboardByID(ctx context.Context, id string) (*model.MeasurementDashboard, error) {
	row := r.db.QueryRowContext(ctx, `
		SELECT id, workspace_id, name, description, dashboard_type, visibility,
		       layout_json, owner_id, is_default, created_at, updated_at
		FROM measurement_dashboards WHERE id = ?
	`, id)
	d, err := scanDashboard(row)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, ErrDashboardNotFound
	}
	return d, err
}

// UpdateDashboard updates an existing dashboard
func (r *measurementRepository) UpdateDashboard(ctx context.Context, d *model.MeasurementDashboard) error {
	res, err := r.db.ExecContext(ctx, `
		UPDATE measurement_dashboards
		SET name = ?, description = ?, visibility = ?, layout_json = ?, is_default = ?, updated_at = ?
		WHERE id = ?
	`, d.Name, d.Description, d.Visibility, d.LayoutJSON, d.IsDefault, d.UpdatedAt, d.ID)
	if err != nil {
		return err
	}
	rows, _ := res.RowsAffected()
	if rows == 0 {
		return ErrDashboardNotFound
	}
	return nil
}

// DeleteDashboard removes a dashboard by ID
func (r *measurementRepository) DeleteDashboard(ctx context.Context, id string) error {
	res, err := r.db.ExecContext(ctx, `DELETE FROM measurement_dashboards WHERE id = ?`, id)
	if err != nil {
		return err
	}
	rows, _ := res.RowsAffected()
	if rows == 0 {
		return ErrDashboardNotFound
	}
	return nil
}

// ListDashboards queries dashboards with filtering and pagination
func (r *measurementRepository) ListDashboards(ctx context.Context, filter model.MeasurementDashboardFilter) ([]model.MeasurementDashboard, int, error) {
	where := []string{"1=1"}
	args := []interface{}{}

	if filter.WorkspaceID != "" {
		where = append(where, "workspace_id = ?")
		args = append(args, filter.WorkspaceID)
	}
	if filter.DashboardType != "" {
		where = append(where, "dashboard_type = ?")
		args = append(args, filter.DashboardType)
	}
	if filter.Visibility != "" {
		where = append(where, "visibility = ?")
		args = append(args, filter.Visibility)
	}
	if filter.Search != "" {
		where = append(where, "(LOWER(name) LIKE ? OR LOWER(description) LIKE ?)")
		q := "%" + strings.ToLower(filter.Search) + "%"
		args = append(args, q, q)
	}

	whereSQL := strings.Join(where, " AND ")
	var total int
	if err := r.db.QueryRowContext(ctx, fmt.Sprintf("SELECT COUNT(*) FROM measurement_dashboards WHERE %s", whereSQL), args...).Scan(&total); err != nil {
		return nil, 0, err
	}

	limit := filter.Limit
	if limit <= 0 {
		limit = 50
	}
	query := fmt.Sprintf(`
		SELECT id, workspace_id, name, description, dashboard_type, visibility,
		       layout_json, owner_id, is_default, created_at, updated_at
		FROM measurement_dashboards WHERE %s
		ORDER BY is_default DESC, created_at DESC LIMIT ? OFFSET ?
	`, whereSQL)
	queryArgs := append(args, limit, filter.Offset)

	rows, err := r.db.QueryContext(ctx, query, queryArgs...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	result := make([]model.MeasurementDashboard, 0)
	for rows.Next() {
		d, err := scanDashboard(rows)
		if err != nil {
			return nil, 0, err
		}
		result = append(result, *d)
	}
	return result, total, rows.Err()
}

// CreateReport inserts a new scheduled governance report
func (r *measurementRepository) CreateReport(ctx context.Context, rep *model.ScheduledReport) error {
	query := `
		INSERT INTO measurement_reports (
			id, workspace_id, dashboard_id, name, format, schedule, recipients,
			owner_id, is_active, last_status, last_generated_at, created_at, updated_at
		) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
	`
	_, err := r.db.ExecContext(ctx, query,
		rep.ID, rep.WorkspaceID, rep.DashboardID, rep.Name, rep.Format, rep.Schedule,
		rep.Recipients, rep.OwnerID, rep.IsActive, rep.LastStatus, rep.LastGeneratedAt,
		rep.CreatedAt, rep.UpdatedAt,
	)
	return err
}

func scanScheduledReport(row interface{ Scan(dest ...any) error }) (*model.ScheduledReport, error) {
	var rep model.ScheduledReport
	var dashID, owner sql.NullString
	var lastGen sql.NullTime
	if err := row.Scan(
		&rep.ID, &rep.WorkspaceID, &dashID, &rep.Name, &rep.Format, &rep.Schedule,
		&rep.Recipients, &owner, &rep.IsActive, &rep.LastStatus, &lastGen,
		&rep.CreatedAt, &rep.UpdatedAt,
	); err != nil {
		return nil, err
	}
	rep.DashboardID = dashID.String
	rep.OwnerID = owner.String
	if lastGen.Valid {
		t := lastGen.Time
		rep.LastGeneratedAt = &t
	}
	return &rep, nil
}

// GetReportByID fetches a scheduled report by ID
func (r *measurementRepository) GetReportByID(ctx context.Context, id string) (*model.ScheduledReport, error) {
	row := r.db.QueryRowContext(ctx, `
		SELECT id, workspace_id, dashboard_id, name, format, schedule, recipients,
		       owner_id, is_active, last_status, last_generated_at, created_at, updated_at
		FROM measurement_reports WHERE id = ?
	`, id)
	rep, err := scanScheduledReport(row)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, ErrScheduledReportNotFound
	}
	return rep, err
}

// UpdateReport updates a scheduled report configuration or generation status
func (r *measurementRepository) UpdateReport(ctx context.Context, rep *model.ScheduledReport) error {
	res, err := r.db.ExecContext(ctx, `
		UPDATE measurement_reports
		SET name = ?, format = ?, schedule = ?, recipients = ?, is_active = ?,
		    last_status = ?, last_generated_at = ?, updated_at = ?
		WHERE id = ?
	`, rep.Name, rep.Format, rep.Schedule, rep.Recipients, rep.IsActive,
		rep.LastStatus, rep.LastGeneratedAt, rep.UpdatedAt, rep.ID)
	if err != nil {
		return err
	}
	rows, _ := res.RowsAffected()
	if rows == 0 {
		return ErrScheduledReportNotFound
	}
	return nil
}

// DeleteReport removes a scheduled report by ID
func (r *measurementRepository) DeleteReport(ctx context.Context, id string) error {
	res, err := r.db.ExecContext(ctx, `DELETE FROM measurement_reports WHERE id = ?`, id)
	if err != nil {
		return err
	}
	rows, _ := res.RowsAffected()
	if rows == 0 {
		return ErrScheduledReportNotFound
	}
	return nil
}

// ListReports queries scheduled reports with filtering and pagination
func (r *measurementRepository) ListReports(ctx context.Context, filter model.ScheduledReportFilter) ([]model.ScheduledReport, int, error) {
	where := []string{"1=1"}
	args := []interface{}{}

	if filter.WorkspaceID != "" {
		where = append(where, "workspace_id = ?")
		args = append(args, filter.WorkspaceID)
	}
	if filter.DashboardID != "" {
		where = append(where, "dashboard_id = ?")
		args = append(args, filter.DashboardID)
	}
	if filter.Schedule != "" {
		where = append(where, "schedule = ?")
		args = append(args, filter.Schedule)
	}
	if filter.ActiveOnly {
		where = append(where, "is_active = 1")
	}

	whereSQL := strings.Join(where, " AND ")
	var total int
	if err := r.db.QueryRowContext(ctx, fmt.Sprintf("SELECT COUNT(*) FROM measurement_reports WHERE %s", whereSQL), args...).Scan(&total); err != nil {
		return nil, 0, err
	}

	limit := filter.Limit
	if limit <= 0 {
		limit = 50
	}
	query := fmt.Sprintf(`
		SELECT id, workspace_id, dashboard_id, name, format, schedule, recipients,
		       owner_id, is_active, last_status, last_generated_at, created_at, updated_at
		FROM measurement_reports WHERE %s
		ORDER BY created_at DESC LIMIT ? OFFSET ?
	`, whereSQL)
	queryArgs := append(args, limit, filter.Offset)

	rows, err := r.db.QueryContext(ctx, query, queryArgs...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	result := make([]model.ScheduledReport, 0)
	for rows.Next() {
		rep, err := scanScheduledReport(rows)
		if err != nil {
			return nil, 0, err
		}
		result = append(result, *rep)
	}
	return result, total, rows.Err()
}

// GetMeasurementAnalytics aggregates executive Measurement & Reporting posture KPIs
func (r *measurementRepository) GetMeasurementAnalytics(ctx context.Context, workspaceID string) (*model.MeasurementAnalytics, error) {
	stats := &model.MeasurementAnalytics{
		CategoryDistribution: make(map[string]int),
		StatusDistribution:   make(map[string]int),
	}

	// Metric counts
	_ = r.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM measurement_metrics WHERE workspace_id = ?`, workspaceID).Scan(&stats.TotalMetrics)
	_ = r.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM measurement_metrics WHERE workspace_id = ? AND is_active = 1`, workspaceID).Scan(&stats.ActiveMetrics)

	// Category distribution
	catRows, err := r.db.QueryContext(ctx, `SELECT category, COUNT(*) FROM measurement_metrics WHERE workspace_id = ? GROUP BY category`, workspaceID)
	if err == nil {
		defer catRows.Close()
		for catRows.Next() {
			var cat string
			var cnt int
			if scanErr := catRows.Scan(&cat, &cnt); scanErr == nil {
				stats.CategoryDistribution[cat] = cnt
			}
		}
	}

	// Data point counts & status distribution
	_ = r.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM measurement_datapoints WHERE workspace_id = ?`, workspaceID).Scan(&stats.TotalDataPoints)
	_ = r.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM measurement_datapoints WHERE workspace_id = ? AND status = ?`, workspaceID, model.MetricStatusOnTarget).Scan(&stats.OnTargetPoints)
	_ = r.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM measurement_datapoints WHERE workspace_id = ? AND status = ?`, workspaceID, model.MetricStatusWarning).Scan(&stats.WarningPoints)
	_ = r.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM measurement_datapoints WHERE workspace_id = ? AND status = ?`, workspaceID, model.MetricStatusBreached).Scan(&stats.BreachedPoints)

	stRows, err := r.db.QueryContext(ctx, `SELECT status, COUNT(*) FROM measurement_datapoints WHERE workspace_id = ? GROUP BY status`, workspaceID)
	if err == nil {
		defer stRows.Close()
		for stRows.Next() {
			var st string
			var cnt int
			if scanErr := stRows.Scan(&st, &cnt); scanErr == nil {
				stats.StatusDistribution[st] = cnt
			}
		}
	}

	if stats.TotalDataPoints > 0 {
		stats.TargetAchievementRate = math.Round((float64(stats.OnTargetPoints)/float64(stats.TotalDataPoints))*10000) / 100
	}

	// Dashboards & reports
	_ = r.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM measurement_dashboards WHERE workspace_id = ?`, workspaceID).Scan(&stats.TotalDashboards)
	_ = r.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM measurement_reports WHERE workspace_id = ?`, workspaceID).Scan(&stats.TotalScheduledReports)
	_ = r.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM measurement_reports WHERE workspace_id = ? AND is_active = 1`, workspaceID).Scan(&stats.ActiveScheduledReports)

	// Composite Measurement Health Index (0-100)
	// Weighted: 55% target achievement rate, 25% active KPI governance ratio, 20% non-breach ratio
	achScore := 100.0
	nonBreachScore := 100.0
	if stats.TotalDataPoints > 0 {
		achScore = stats.TargetAchievementRate
		nonBreachScore = (float64(stats.TotalDataPoints-stats.BreachedPoints) / float64(stats.TotalDataPoints)) * 100.0
	}
	activeScore := 100.0
	if stats.TotalMetrics > 0 {
		activeScore = (float64(stats.ActiveMetrics) / float64(stats.TotalMetrics)) * 100.0
	}

	health := 0.55*achScore + 0.25*activeScore + 0.20*nonBreachScore
	if health < 0 {
		health = 0
	}
	if health > 100 {
		health = 100
	}
	stats.MeasurementHealthIndex = math.Round(health*100) / 100

	return stats, nil
}
