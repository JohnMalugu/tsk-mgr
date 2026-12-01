package service

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"

	"github.com/JohnMalugu/tsk-mgr-api/internal/model"
	"github.com/JohnMalugu/tsk-mgr-api/internal/repository"
)

var (
	_ = uuid.New
	_ = fmt.Sprintf
	_ = strings.TrimSpace
	_ = time.Now
)

var (
	ErrMetricDefNotFound       = repository.ErrMetricDefNotFound
	ErrMetricDefCodeConflict   = repository.ErrMetricDefCodeConflict
	ErrMetricDataPointNotFound = repository.ErrMetricDataPointNotFound
	ErrDashboardNotFound       = repository.ErrDashboardNotFound
	ErrScheduledReportNotFound = repository.ErrScheduledReportNotFound
)

// MeasurementService defines business logic and KPI threshold governance for ITIL 4 Measurement & Reporting
type MeasurementService interface {
	// Metric Definitions
	CreateMetric(ctx context.Context, workspaceID string, req model.CreateMetricDefinitionRequest) (*model.MetricDefinition, error)
	GetMetricByID(ctx context.Context, id string) (*model.MetricDefinition, error)
	GetMetricByCode(ctx context.Context, workspaceID, code string) (*model.MetricDefinition, error)
	UpdateMetric(ctx context.Context, id string, req model.UpdateMetricDefinitionRequest) (*model.MetricDefinition, error)
	DeleteMetric(ctx context.Context, id string) error
	ListMetrics(ctx context.Context, filter model.MetricDefinitionFilter) ([]model.MetricDefinition, int, error)

	// Data Points
	RecordDataPoint(ctx context.Context, workspaceID string, req model.RecordMetricDataPointRequest) (*model.MetricDataPoint, error)
	GetDataPointByID(ctx context.Context, id string) (*model.MetricDataPoint, error)
	DeleteDataPoint(ctx context.Context, id string) error
	ListDataPoints(ctx context.Context, filter model.MetricDataPointFilter) ([]model.MetricDataPoint, int, error)

	// Dashboards
	CreateDashboard(ctx context.Context, workspaceID string, req model.CreateDashboardRequest) (*model.MeasurementDashboard, error)
	GetDashboardByID(ctx context.Context, id string) (*model.MeasurementDashboard, error)
	UpdateDashboard(ctx context.Context, id string, req model.UpdateDashboardRequest) (*model.MeasurementDashboard, error)
	DeleteDashboard(ctx context.Context, id string) error
	ListDashboards(ctx context.Context, filter model.MeasurementDashboardFilter) ([]model.MeasurementDashboard, int, error)

	// Scheduled Reports
	CreateReport(ctx context.Context, workspaceID string, req model.CreateScheduledReportRequest) (*model.ScheduledReport, error)
	GetReportByID(ctx context.Context, id string) (*model.ScheduledReport, error)
	UpdateReport(ctx context.Context, id string, req model.UpdateScheduledReportRequest) (*model.ScheduledReport, error)
	DeleteReport(ctx context.Context, id string) error
	ListReports(ctx context.Context, filter model.ScheduledReportFilter) ([]model.ScheduledReport, int, error)
	GenerateReport(ctx context.Context, id string) (*model.ScheduledReport, error)

	// Analytics
	GetMeasurementAnalytics(ctx context.Context, workspaceID string) (*model.MeasurementAnalytics, error)
}

type measurementService struct {
	repo repository.MeasurementRepository
}

// NewMeasurementService constructs an ITIL 4 Measurement & Reporting service
func NewMeasurementService(repo repository.MeasurementRepository) MeasurementService {
	return &measurementService{repo: repo}
}

// evaluateMetricStatus classifies an observation value against a metric's direction and thresholds
func evaluateMetricStatus(m *model.MetricDefinition, value float64) string {
	if m.Direction == model.MetricDirectionLowerIsBetter {
		if m.CriticalThreshold > 0 && value >= m.CriticalThreshold {
			return model.MetricStatusBreached
		}
		if m.WarningThreshold > 0 && value >= m.WarningThreshold {
			return model.MetricStatusWarning
		}
		if m.CriticalThreshold == 0 && m.WarningThreshold == 0 && m.TargetValue > 0 && value > m.TargetValue {
			return model.MetricStatusWarning
		}
		return model.MetricStatusOnTarget
	}

	// higher_is_better (default)
	if m.CriticalThreshold > 0 && value <= m.CriticalThreshold {
		return model.MetricStatusBreached
	}
	if m.WarningThreshold > 0 && value <= m.WarningThreshold {
		return model.MetricStatusWarning
	}
	if m.CriticalThreshold == 0 && m.WarningThreshold == 0 && m.TargetValue > 0 && value < m.TargetValue {
		return model.MetricStatusWarning
	}
	return model.MetricStatusOnTarget
}

// CreateMetric validates and registers a new governed KPI metric definition
func (s *measurementService) CreateMetric(ctx context.Context, workspaceID string, req model.CreateMetricDefinitionRequest) (*model.MetricDefinition, error) {
	if req.WorkspaceID == "" {
		req.WorkspaceID = workspaceID
	}
	if err := req.Validate(); err != nil {
		return nil, err
	}

	code := strings.TrimSpace(req.Code)
	if code == "" {
		code = fmt.Sprintf("KPI-%s", strings.ToUpper(uuid.New().String()[:8]))
	}
	mt := req.MetricType
	if mt == "" {
		mt = model.MetricTypeKPI
	}
	cat := req.Category
	if cat == "" {
		cat = model.MetricCategoryServiceDelivery
	}
	unit := strings.TrimSpace(req.Unit)
	if unit == "" {
		unit = "percent"
	}
	dir := req.Direction
	if dir == "" {
		dir = model.MetricDirectionHigherIsBetter
	}
	cad := req.Cadence
	if cad == "" {
		cad = model.MetricCadenceMonthly
	}

	now := time.Now().UTC()
	m := &model.MetricDefinition{
		ID:                "met_" + uuid.New().String(),
		WorkspaceID:       req.WorkspaceID,
		Code:              code,
		Name:              strings.TrimSpace(req.Name),
		Description:       strings.TrimSpace(req.Description),
		MetricType:        mt,
		Category:          cat,
		Unit:              unit,
		Direction:         dir,
		TargetValue:       req.TargetValue,
		WarningThreshold:  req.WarningThreshold,
		CriticalThreshold: req.CriticalThreshold,
		Cadence:           cad,
		OwnerID:           strings.TrimSpace(req.OwnerID),
		IsActive:          true,
		CreatedAt:         now,
		UpdatedAt:         now,
	}

	if err := s.repo.CreateMetric(ctx, m); err != nil {
		return nil, err
	}
	return m, nil
}

func (s *measurementService) GetMetricByID(ctx context.Context, id string) (*model.MetricDefinition, error) {
	return s.repo.GetMetricByID(ctx, id)
}

func (s *measurementService) GetMetricByCode(ctx context.Context, workspaceID, code string) (*model.MetricDefinition, error) {
	return s.repo.GetMetricByCode(ctx, workspaceID, code)
}

func (s *measurementService) UpdateMetric(ctx context.Context, id string, req model.UpdateMetricDefinitionRequest) (*model.MetricDefinition, error) {
	if err := req.Validate(); err != nil {
		return nil, err
	}
	m, err := s.repo.GetMetricByID(ctx, id)
	if err != nil {
		return nil, err
	}
	if req.Name != nil {
		m.Name = strings.TrimSpace(*req.Name)
	}
	if req.Description != nil {
		m.Description = strings.TrimSpace(*req.Description)
	}
	if req.TargetValue != nil {
		m.TargetValue = *req.TargetValue
	}
	if req.WarningThreshold != nil {
		m.WarningThreshold = *req.WarningThreshold
	}
	if req.CriticalThreshold != nil {
		m.CriticalThreshold = *req.CriticalThreshold
	}
	if req.Cadence != nil {
		m.Cadence = *req.Cadence
	}
	if req.OwnerID != nil {
		m.OwnerID = strings.TrimSpace(*req.OwnerID)
	}
	if req.IsActive != nil {
		m.IsActive = *req.IsActive
	}
	m.UpdatedAt = time.Now().UTC()

	if err := s.repo.UpdateMetric(ctx, m); err != nil {
		return nil, err
	}
	return m, nil
}

func (s *measurementService) DeleteMetric(ctx context.Context, id string) error {
	return s.repo.DeleteMetric(ctx, id)
}

func (s *measurementService) ListMetrics(ctx context.Context, filter model.MetricDefinitionFilter) ([]model.MetricDefinition, int, error) {
	return s.repo.ListMetrics(ctx, filter)
}

// RecordDataPoint ingests a new metric observation and automatically evaluates its threshold status
func (s *measurementService) RecordDataPoint(ctx context.Context, workspaceID string, req model.RecordMetricDataPointRequest) (*model.MetricDataPoint, error) {
	if req.WorkspaceID == "" {
		req.WorkspaceID = workspaceID
	}
	if err := req.Validate(); err != nil {
		return nil, err
	}

	metric, err := s.repo.GetMetricByID(ctx, req.MetricID)
	if err != nil {
		return nil, err
	}

	now := time.Now().UTC()
	recordedAt := now
	if req.RecordedAt != nil {
		recordedAt = req.RecordedAt.UTC()
	}

	dp := &model.MetricDataPoint{
		ID:          "dp_" + uuid.New().String(),
		WorkspaceID: req.WorkspaceID,
		MetricID:    req.MetricID,
		Value:       req.Value,
		Status:      evaluateMetricStatus(metric, req.Value),
		Source:      strings.TrimSpace(req.Source),
		Notes:       strings.TrimSpace(req.Notes),
		RecordedBy:  strings.TrimSpace(req.RecordedBy),
		RecordedAt:  recordedAt,
		CreatedAt:   now,
	}

	if err := s.repo.CreateDataPoint(ctx, dp); err != nil {
		return nil, err
	}
	return dp, nil
}

func (s *measurementService) GetDataPointByID(ctx context.Context, id string) (*model.MetricDataPoint, error) {
	return s.repo.GetDataPointByID(ctx, id)
}

func (s *measurementService) DeleteDataPoint(ctx context.Context, id string) error {
	return s.repo.DeleteDataPoint(ctx, id)
}

func (s *measurementService) ListDataPoints(ctx context.Context, filter model.MetricDataPointFilter) ([]model.MetricDataPoint, int, error) {
	return s.repo.ListDataPoints(ctx, filter)
}

// Dashboard & Report stubs
func (s *measurementService) CreateDashboard(ctx context.Context, workspaceID string, req model.CreateDashboardRequest) (*model.MeasurementDashboard, error) {
	return nil, nil
}
func (s *measurementService) GetDashboardByID(ctx context.Context, id string) (*model.MeasurementDashboard, error) {
	return nil, ErrDashboardNotFound
}
func (s *measurementService) UpdateDashboard(ctx context.Context, id string, req model.UpdateDashboardRequest) (*model.MeasurementDashboard, error) {
	return nil, ErrDashboardNotFound
}
func (s *measurementService) DeleteDashboard(ctx context.Context, id string) error {
	return nil
}
func (s *measurementService) ListDashboards(ctx context.Context, filter model.MeasurementDashboardFilter) ([]model.MeasurementDashboard, int, error) {
	return nil, 0, nil
}
func (s *measurementService) CreateReport(ctx context.Context, workspaceID string, req model.CreateScheduledReportRequest) (*model.ScheduledReport, error) {
	return nil, nil
}
func (s *measurementService) GetReportByID(ctx context.Context, id string) (*model.ScheduledReport, error) {
	return nil, ErrScheduledReportNotFound
}
func (s *measurementService) UpdateReport(ctx context.Context, id string, req model.UpdateScheduledReportRequest) (*model.ScheduledReport, error) {
	return nil, ErrScheduledReportNotFound
}
func (s *measurementService) DeleteReport(ctx context.Context, id string) error {
	return nil
}
func (s *measurementService) ListReports(ctx context.Context, filter model.ScheduledReportFilter) ([]model.ScheduledReport, int, error) {
	return nil, 0, nil
}
func (s *measurementService) GenerateReport(ctx context.Context, id string) (*model.ScheduledReport, error) {
	return nil, ErrScheduledReportNotFound
}

// Analytics stub
func (s *measurementService) GetMeasurementAnalytics(ctx context.Context, workspaceID string) (*model.MeasurementAnalytics, error) {
	return &model.MeasurementAnalytics{}, nil
}
