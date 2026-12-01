package model

import (
	"errors"
	"strings"
	"time"
)

// Metric type constants (ITIL 4 Measurement & Reporting)
const (
	MetricTypeKPI         = "kpi"
	MetricTypeKRI         = "kri"
	MetricTypeSLI         = "sli"
	MetricTypeOKRKR       = "okr_kr"
	MetricTypeOperational = "operational"
)

// Metric category constants
const (
	MetricCategoryServiceDelivery    = "service_delivery"
	MetricCategoryReliability        = "reliability"
	MetricCategoryFinancial          = "financial"
	MetricCategorySecurity           = "security"
	MetricCategoryCustomerExperience = "customer_experience"
	MetricCategoryVelocity           = "velocity"
)

// Metric direction constants
const (
	MetricDirectionHigherIsBetter = "higher_is_better"
	MetricDirectionLowerIsBetter  = "lower_is_better"
)

// Metric reporting cadence constants
const (
	MetricCadenceRealtime  = "realtime"
	MetricCadenceDaily     = "daily"
	MetricCadenceWeekly    = "weekly"
	MetricCadenceMonthly   = "monthly"
	MetricCadenceQuarterly = "quarterly"
)

// IsValidMetricType validates a metric type
func IsValidMetricType(mt string) bool {
	switch mt {
	case MetricTypeKPI, MetricTypeKRI, MetricTypeSLI, MetricTypeOKRKR, MetricTypeOperational:
		return true
	default:
		return false
	}
}

// IsValidMetricCategory validates a metric category
func IsValidMetricCategory(cat string) bool {
	switch cat {
	case MetricCategoryServiceDelivery, MetricCategoryReliability, MetricCategoryFinancial,
		MetricCategorySecurity, MetricCategoryCustomerExperience, MetricCategoryVelocity:
		return true
	default:
		return false
	}
}

// IsValidMetricDirection validates a metric optimization direction
func IsValidMetricDirection(dir string) bool {
	return dir == MetricDirectionHigherIsBetter || dir == MetricDirectionLowerIsBetter
}

// IsValidMetricCadence validates a reporting cadence
func IsValidMetricCadence(cad string) bool {
	switch cad {
	case MetricCadenceRealtime, MetricCadenceDaily, MetricCadenceWeekly, MetricCadenceMonthly, MetricCadenceQuarterly:
		return true
	default:
		return false
	}
}

// MetricDefinition defines a governed KPI, KRI, SLI, or OKR Key Result
type MetricDefinition struct {
	ID                string    `json:"id"`
	WorkspaceID       string    `json:"workspace_id"`
	Code              string    `json:"code"`
	Name              string    `json:"name"`
	Description       string    `json:"description,omitempty"`
	MetricType        string    `json:"metric_type"`
	Category          string    `json:"category"`
	Unit              string    `json:"unit"`
	Direction         string    `json:"direction"`
	TargetValue       float64   `json:"target_value"`
	WarningThreshold  float64   `json:"warning_threshold"`
	CriticalThreshold float64   `json:"critical_threshold"`
	Cadence           string    `json:"cadence"`
	OwnerID           string    `json:"owner_id,omitempty"`
	IsActive          bool      `json:"is_active"`
	CreatedAt         time.Time `json:"created_at"`
	UpdatedAt         time.Time `json:"updated_at"`
}

// Metric threshold evaluation status constants
const (
	MetricStatusOnTarget = "on_target"
	MetricStatusWarning  = "warning"
	MetricStatusBreached = "breached"
)

// IsValidMetricStatus validates a threshold evaluation status
func IsValidMetricStatus(st string) bool {
	return st == MetricStatusOnTarget || st == MetricStatusWarning || st == MetricStatusBreached
}

// MetricDataPoint records a time-series observation against a MetricDefinition
type MetricDataPoint struct {
	ID          string    `json:"id"`
	WorkspaceID string    `json:"workspace_id"`
	MetricID    string    `json:"metric_id"`
	Value       float64   `json:"value"`
	Status      string    `json:"status"`
	Source      string    `json:"source,omitempty"`
	Notes       string    `json:"notes,omitempty"`
	RecordedBy  string    `json:"recorded_by,omitempty"`
	RecordedAt  time.Time `json:"recorded_at"`
	CreatedAt   time.Time `json:"created_at"`
}

// Dashboard type constants
const (
	DashboardTypeExecutive   = "executive"
	DashboardTypeOperational = "operational"
	DashboardTypeTactical    = "tactical"
	DashboardTypeCompliance  = "compliance"
	DashboardTypeBoard       = "board"
)

// Dashboard visibility constants
const (
	DashboardVisibilityPrivate   = "private"
	DashboardVisibilityTeam      = "team"
	DashboardVisibilityWorkspace = "workspace"
	DashboardVisibilityPublic    = "public"
)

// IsValidDashboardType validates a dashboard type
func IsValidDashboardType(dt string) bool {
	switch dt {
	case DashboardTypeExecutive, DashboardTypeOperational, DashboardTypeTactical,
		DashboardTypeCompliance, DashboardTypeBoard:
		return true
	default:
		return false
	}
}

// IsValidDashboardVisibility validates a dashboard visibility level
func IsValidDashboardVisibility(v string) bool {
	switch v {
	case DashboardVisibilityPrivate, DashboardVisibilityTeam, DashboardVisibilityWorkspace, DashboardVisibilityPublic:
		return true
	default:
		return false
	}
}

// MeasurementDashboard represents a curated executive or operational KPI dashboard
type MeasurementDashboard struct {
	ID            string    `json:"id"`
	WorkspaceID   string    `json:"workspace_id"`
	Name          string    `json:"name"`
	Description   string    `json:"description,omitempty"`
	DashboardType string    `json:"dashboard_type"`
	Visibility    string    `json:"visibility"`
	LayoutJSON    string    `json:"layout_json,omitempty"`
	OwnerID       string    `json:"owner_id,omitempty"`
	IsDefault     bool      `json:"is_default"`
	CreatedAt     time.Time `json:"created_at"`
	UpdatedAt     time.Time `json:"updated_at"`
}

// Scheduled report format constants
const (
	ReportFormatPDF  = "pdf"
	ReportFormatCSV  = "csv"
	ReportFormatJSON = "json"
	ReportFormatHTML = "html"
)

// Scheduled report cadence constants
const (
	ReportScheduleDaily     = "daily"
	ReportScheduleWeekly    = "weekly"
	ReportScheduleMonthly   = "monthly"
	ReportScheduleQuarterly = "quarterly"
)

// Scheduled report execution status constants
const (
	ReportStatusPending   = "pending"
	ReportStatusGenerated = "generated"
	ReportStatusFailed    = "failed"
)

// IsValidReportFormat validates a report output format
func IsValidReportFormat(f string) bool {
	switch f {
	case ReportFormatPDF, ReportFormatCSV, ReportFormatJSON, ReportFormatHTML:
		return true
	default:
		return false
	}
}

// IsValidReportSchedule validates a report schedule cadence
func IsValidReportSchedule(s string) bool {
	switch s {
	case ReportScheduleDaily, ReportScheduleWeekly, ReportScheduleMonthly, ReportScheduleQuarterly:
		return true
	default:
		return false
	}
}

// ScheduledReport defines an automated governance or executive KPI report delivery
type ScheduledReport struct {
	ID              string     `json:"id"`
	WorkspaceID     string     `json:"workspace_id"`
	DashboardID     string     `json:"dashboard_id,omitempty"`
	Name            string     `json:"name"`
	Format          string     `json:"format"`
	Schedule        string     `json:"schedule"`
	Recipients      string     `json:"recipients"`
	OwnerID         string     `json:"owner_id,omitempty"`
	IsActive        bool       `json:"is_active"`
	LastStatus      string     `json:"last_status"`
	LastGeneratedAt *time.Time `json:"last_generated_at,omitempty"`
	CreatedAt       time.Time  `json:"created_at"`
	UpdatedAt       time.Time  `json:"updated_at"`
}

// Request DTOs & Validation Rules

// CreateMetricDefinitionRequest payload for registering a governed KPI/KRI/SLI
type CreateMetricDefinitionRequest struct {
	WorkspaceID       string  `json:"workspace_id"`
	Code              string  `json:"code"`
	Name              string  `json:"name"`
	Description       string  `json:"description,omitempty"`
	MetricType        string  `json:"metric_type"`
	Category          string  `json:"category"`
	Unit              string  `json:"unit"`
	Direction         string  `json:"direction"`
	TargetValue       float64 `json:"target_value"`
	WarningThreshold  float64 `json:"warning_threshold"`
	CriticalThreshold float64 `json:"critical_threshold"`
	Cadence           string  `json:"cadence"`
	OwnerID           string  `json:"owner_id,omitempty"`
}

func (r *CreateMetricDefinitionRequest) Validate() error {
	if strings.TrimSpace(r.Name) == "" {
		return errors.New("name is required")
	}
	if r.MetricType != "" && !IsValidMetricType(r.MetricType) {
		return errors.New("invalid metric_type")
	}
	if r.Category != "" && !IsValidMetricCategory(r.Category) {
		return errors.New("invalid category")
	}
	if r.Direction != "" && !IsValidMetricDirection(r.Direction) {
		return errors.New("invalid direction")
	}
	if r.Cadence != "" && !IsValidMetricCadence(r.Cadence) {
		return errors.New("invalid cadence")
	}
	return nil
}

// UpdateMetricDefinitionRequest payload for modifying a metric definition's targets or metadata
type UpdateMetricDefinitionRequest struct {
	Name              *string  `json:"name,omitempty"`
	Description       *string  `json:"description,omitempty"`
	TargetValue       *float64 `json:"target_value,omitempty"`
	WarningThreshold  *float64 `json:"warning_threshold,omitempty"`
	CriticalThreshold *float64 `json:"critical_threshold,omitempty"`
	Cadence           *string  `json:"cadence,omitempty"`
	OwnerID           *string  `json:"owner_id,omitempty"`
	IsActive          *bool    `json:"is_active,omitempty"`
}

func (r *UpdateMetricDefinitionRequest) Validate() error {
	if r.Name != nil && strings.TrimSpace(*r.Name) == "" {
		return errors.New("name cannot be empty")
	}
	if r.Cadence != nil && !IsValidMetricCadence(*r.Cadence) {
		return errors.New("invalid cadence")
	}
	return nil
}

// RecordMetricDataPointRequest payload for ingesting a metric observation
type RecordMetricDataPointRequest struct {
	WorkspaceID string     `json:"workspace_id"`
	MetricID    string     `json:"metric_id"`
	Value       float64    `json:"value"`
	Source      string     `json:"source,omitempty"`
	Notes       string     `json:"notes,omitempty"`
	RecordedBy  string     `json:"recorded_by,omitempty"`
	RecordedAt  *time.Time `json:"recorded_at,omitempty"`
}

func (r *RecordMetricDataPointRequest) Validate() error {
	if strings.TrimSpace(r.MetricID) == "" {
		return errors.New("metric_id is required")
	}
	return nil
}

// CreateDashboardRequest payload for creating an executive or operational dashboard
type CreateDashboardRequest struct {
	WorkspaceID   string `json:"workspace_id"`
	Name          string `json:"name"`
	Description   string `json:"description,omitempty"`
	DashboardType string `json:"dashboard_type"`
	Visibility    string `json:"visibility"`
	LayoutJSON    string `json:"layout_json,omitempty"`
	OwnerID       string `json:"owner_id,omitempty"`
	IsDefault     bool   `json:"is_default"`
}

func (r *CreateDashboardRequest) Validate() error {
	if strings.TrimSpace(r.Name) == "" {
		return errors.New("name is required")
	}
	if r.DashboardType != "" && !IsValidDashboardType(r.DashboardType) {
		return errors.New("invalid dashboard_type")
	}
	if r.Visibility != "" && !IsValidDashboardVisibility(r.Visibility) {
		return errors.New("invalid visibility")
	}
	return nil
}

// UpdateDashboardRequest payload for updating a dashboard
type UpdateDashboardRequest struct {
	Name        *string `json:"name,omitempty"`
	Description *string `json:"description,omitempty"`
	Visibility  *string `json:"visibility,omitempty"`
	LayoutJSON  *string `json:"layout_json,omitempty"`
	IsDefault   *bool   `json:"is_default,omitempty"`
}

func (r *UpdateDashboardRequest) Validate() error {
	if r.Name != nil && strings.TrimSpace(*r.Name) == "" {
		return errors.New("name cannot be empty")
	}
	if r.Visibility != nil && !IsValidDashboardVisibility(*r.Visibility) {
		return errors.New("invalid visibility")
	}
	return nil
}

// CreateScheduledReportRequest payload for defining a recurring governance report
type CreateScheduledReportRequest struct {
	WorkspaceID string `json:"workspace_id"`
	DashboardID string `json:"dashboard_id,omitempty"`
	Name        string `json:"name"`
	Format      string `json:"format"`
	Schedule    string `json:"schedule"`
	Recipients  string `json:"recipients"`
	OwnerID     string `json:"owner_id,omitempty"`
}

func (r *CreateScheduledReportRequest) Validate() error {
	if strings.TrimSpace(r.Name) == "" {
		return errors.New("name is required")
	}
	if strings.TrimSpace(r.Recipients) == "" {
		return errors.New("recipients is required")
	}
	if r.Format != "" && !IsValidReportFormat(r.Format) {
		return errors.New("invalid format")
	}
	if r.Schedule != "" && !IsValidReportSchedule(r.Schedule) {
		return errors.New("invalid schedule")
	}
	return nil
}

// UpdateScheduledReportRequest payload for updating a scheduled report
type UpdateScheduledReportRequest struct {
	Name       *string `json:"name,omitempty"`
	Format     *string `json:"format,omitempty"`
	Schedule   *string `json:"schedule,omitempty"`
	Recipients *string `json:"recipients,omitempty"`
	IsActive   *bool   `json:"is_active,omitempty"`
}

func (r *UpdateScheduledReportRequest) Validate() error {
	if r.Name != nil && strings.TrimSpace(*r.Name) == "" {
		return errors.New("name cannot be empty")
	}
	if r.Format != nil && !IsValidReportFormat(*r.Format) {
		return errors.New("invalid format")
	}
	if r.Schedule != nil && !IsValidReportSchedule(*r.Schedule) {
		return errors.New("invalid schedule")
	}
	return nil
}

// Query Filters & Executive Posture Analytics

// MetricDefinitionFilter defines query criteria for KPI metric definitions
type MetricDefinitionFilter struct {
	WorkspaceID string
	MetricType  string
	Category    string
	Cadence     string
	ActiveOnly  bool
	Search      string
	Limit       int
	Offset      int
}

// MetricDataPointFilter defines query criteria for metric time-series observations
type MetricDataPointFilter struct {
	WorkspaceID string
	MetricID    string
	Status      string
	Source      string
	Limit       int
	Offset      int
}

// MeasurementDashboardFilter defines query criteria for dashboards
type MeasurementDashboardFilter struct {
	WorkspaceID   string
	DashboardType string
	Visibility    string
	Search        string
	Limit         int
	Offset        int
}

// ScheduledReportFilter defines query criteria for scheduled reports
type ScheduledReportFilter struct {
	WorkspaceID string
	DashboardID string
	Schedule    string
	ActiveOnly  bool
	Limit       int
	Offset      int
}

// MeasurementAnalytics represents executive Measurement & Reporting posture KPIs
type MeasurementAnalytics struct {
	TotalMetrics           int            `json:"total_metrics"`
	ActiveMetrics          int            `json:"active_metrics"`
	TotalDataPoints        int            `json:"total_data_points"`
	OnTargetPoints         int            `json:"on_target_points"`
	WarningPoints          int            `json:"warning_points"`
	BreachedPoints         int            `json:"breached_points"`
	TargetAchievementRate  float64        `json:"target_achievement_rate"`
	TotalDashboards        int            `json:"total_dashboards"`
	TotalScheduledReports  int            `json:"total_scheduled_reports"`
	ActiveScheduledReports int            `json:"active_scheduled_reports"`
	CategoryDistribution   map[string]int `json:"category_distribution"`
	StatusDistribution     map[string]int `json:"status_distribution"`
	MeasurementHealthIndex float64        `json:"measurement_health_index"`
}
