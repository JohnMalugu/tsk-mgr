package model

import (
	"errors"
	"strings"
	"time"
)

// SLIType represents the Service Level Indicator category measured by an SLO
type SLIType string

const (
	SLIAvailability SLIType = "availability"
	SLILatency      SLIType = "latency"
	SLIThroughput   SLIType = "throughput"
	SLIErrorRate    SLIType = "error_rate"
	SLISaturation   SLIType = "saturation"
)

// SLOStatus represents the current error-budget posture of an SLO
type SLOStatus string

const (
	SLOStatusHealthy  SLOStatus = "healthy"
	SLOStatusWarning  SLOStatus = "warning"
	SLOStatusBreached SLOStatus = "breached"
	SLOStatusPaused   SLOStatus = "paused"
)

// SLO represents a managed Service Level Objective with error budget tracking
type SLO struct {
	ID                      string    `json:"id"`
	WorkspaceID             string    `json:"workspace_id"`
	Code                    string    `json:"code"`
	Name                    string    `json:"name"`
	ServiceName             string    `json:"service_name"`
	SLIType                 SLIType   `json:"sli_type"`
	TargetPct               float64   `json:"target_pct"`
	WindowDays              int       `json:"window_days"`
	ErrorBudgetTotalMinutes float64   `json:"error_budget_total_minutes"`
	ErrorBudgetRemainingPct float64   `json:"error_budget_remaining_pct"`
	BurnRate                float64   `json:"burn_rate"`
	Status                  SLOStatus `json:"status"`
	Owner                   string    `json:"owner,omitempty"`
	CreatedAt               time.Time `json:"created_at"`
	UpdatedAt               time.Time `json:"updated_at"`
}

// CreateSLORequest is the payload to register a new SLO
type CreateSLORequest struct {
	WorkspaceID string  `json:"workspace_id"`
	Name        string  `json:"name"`
	ServiceName string  `json:"service_name"`
	SLIType     SLIType `json:"sli_type"`
	TargetPct   float64 `json:"target_pct"`
	WindowDays  int     `json:"window_days"`
	Owner       string  `json:"owner,omitempty"`
}

// Validate checks CreateSLORequest fields
func (r *CreateSLORequest) Validate() error {
	if strings.TrimSpace(r.Name) == "" {
		return errors.New("slo name is required")
	}
	if strings.TrimSpace(r.ServiceName) == "" {
		return errors.New("service_name is required")
	}
	if r.TargetPct <= 0 || r.TargetPct >= 100 {
		return errors.New("target_pct must be between 0 and 100 (exclusive)")
	}
	return nil
}

// RecordSLOBurnRequest records downtime/error consumption against an SLO error budget
type RecordSLOBurnRequest struct {
	BurnedMinutes float64 `json:"burned_minutes"`
	BurnRate      float64 `json:"burn_rate"`
}
