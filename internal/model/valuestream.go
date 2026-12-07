package model

import (
	"errors"
	"strings"
	"time"
)

// Value stream stage type constants (ITIL 4 Business Analysis / Value Stream Mapping)
const (
	VSStageIdeation  = "ideation"
	VSStageDiscovery = "discovery"
	VSStageDesign    = "design"
	VSStageBuild     = "build"
	VSStageVerify    = "verify"
	VSStageDeploy    = "deploy"
	VSStageOperate   = "operate"
	VSStageSupport   = "support"
)

// Value stream stage lifecycle status constants
const (
	VSStatusActive     = "active"
	VSStatusOptimizing = "optimizing"
	VSStatusDeprecated = "deprecated"
)

func IsValidVSStageType(st string) bool {
	switch st {
	case VSStageIdeation, VSStageDiscovery, VSStageDesign, VSStageBuild,
		VSStageVerify, VSStageDeploy, VSStageOperate, VSStageSupport:
		return true
	default:
		return false
	}
}

func IsValidVSStatus(st string) bool {
	return st == VSStatusActive || st == VSStatusOptimizing || st == VSStatusDeprecated
}

// ValueStreamStage represents a mapped step in an ITIL 4 Value Stream
type ValueStreamStage struct {
	ID            string    `json:"id"`
	WorkspaceID   string    `json:"workspace_id"`
	StreamName    string    `json:"stream_name"`
	Code          string    `json:"code"`
	Name          string    `json:"name"`
	StageType     string    `json:"stage_type"`
	SequenceOrder int       `json:"sequence_order"`
	ProcessHours  float64   `json:"process_hours"`
	WaitHours     float64   `json:"wait_hours"`
	PercentCA     float64   `json:"percent_ca"`
	IsBottleneck  bool      `json:"is_bottleneck"`
	OwnerID       string    `json:"owner_id,omitempty"`
	Status        string    `json:"status"`
	CreatedAt     time.Time `json:"created_at"`
	UpdatedAt     time.Time `json:"updated_at"`
}

// CreateVSStageRequest payload for mapping a value stream stage
type CreateVSStageRequest struct {
	WorkspaceID   string  `json:"workspace_id"`
	StreamName    string  `json:"stream_name"`
	Code          string  `json:"code"`
	Name          string  `json:"name"`
	StageType     string  `json:"stage_type"`
	SequenceOrder int     `json:"sequence_order"`
	ProcessHours  float64 `json:"process_hours"`
	WaitHours     float64 `json:"wait_hours"`
	PercentCA     float64 `json:"percent_ca"`
	IsBottleneck  bool    `json:"is_bottleneck"`
	OwnerID       string  `json:"owner_id,omitempty"`
	Status        string  `json:"status"`
}

func (r *CreateVSStageRequest) Validate() error {
	if strings.TrimSpace(r.StreamName) == "" {
		return errors.New("stream_name is required")
	}
	if strings.TrimSpace(r.Name) == "" {
		return errors.New("name is required")
	}
	if r.StageType != "" && !IsValidVSStageType(r.StageType) {
		return errors.New("invalid stage_type")
	}
	if r.Status != "" && !IsValidVSStatus(r.Status) {
		return errors.New("invalid status")
	}
	if r.ProcessHours < 0 || r.WaitHours < 0 {
		return errors.New("process_hours and wait_hours cannot be negative")
	}
	if r.PercentCA < 0 || r.PercentCA > 100 {
		return errors.New("percent_ca must be between 0 and 100")
	}
	return nil
}

// UpdateVSStageRequest payload for optimizing a value stream stage
type UpdateVSStageRequest struct {
	Name          *string  `json:"name,omitempty"`
	SequenceOrder *int     `json:"sequence_order,omitempty"`
	ProcessHours  *float64 `json:"process_hours,omitempty"`
	WaitHours     *float64 `json:"wait_hours,omitempty"`
	PercentCA     *float64 `json:"percent_ca,omitempty"`
	IsBottleneck  *bool    `json:"is_bottleneck,omitempty"`
	OwnerID       *string  `json:"owner_id,omitempty"`
	Status        *string  `json:"status,omitempty"`
}

func (r *UpdateVSStageRequest) Validate() error {
	if r.Name != nil && strings.TrimSpace(*r.Name) == "" {
		return errors.New("name cannot be empty")
	}
	if r.Status != nil && !IsValidVSStatus(*r.Status) {
		return errors.New("invalid status")
	}
	if r.ProcessHours != nil && *r.ProcessHours < 0 {
		return errors.New("process_hours cannot be negative")
	}
	if r.WaitHours != nil && *r.WaitHours < 0 {
		return errors.New("wait_hours cannot be negative")
	}
	if r.PercentCA != nil && (*r.PercentCA < 0 || *r.PercentCA > 100) {
		return errors.New("percent_ca must be between 0 and 100")
	}
	return nil
}

// ValueStreamStageFilter defines query criteria for value stream stages
type ValueStreamStageFilter struct {
	WorkspaceID    string
	StreamName     string
	StageType      string
	Status         string
	BottleneckOnly bool
	Limit          int
	Offset         int
}

// ValueStreamAnalytics represents executive Lean Flow Efficiency & Value Stream KPIs
type ValueStreamAnalytics struct {
	TotalStages               int            `json:"total_stages"`
	ActiveStages              int            `json:"active_stages"`
	BottleneckStages          int            `json:"bottleneck_stages"`
	TotalProcessHours         float64        `json:"total_process_hours"`
	TotalWaitHours            float64        `json:"total_wait_hours"`
	TotalLeadTimeHours        float64        `json:"total_lead_time_hours"`
	FlowEfficiencyPct         float64        `json:"flow_efficiency_pct"`
	AvgPercentCA              float64        `json:"avg_percent_ca"`
	StageTypeDistribution     map[string]int `json:"stage_type_distribution"`
	ValueStreamEfficiencyIndex float64       `json:"value_stream_efficiency_index"`
}
