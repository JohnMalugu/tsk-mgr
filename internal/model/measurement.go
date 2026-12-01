package model

import (
	"errors"
	"strings"
	"time"
)

var (
	_ = errors.New
	_ = strings.TrimSpace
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
