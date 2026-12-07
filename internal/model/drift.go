package model

import (
	"errors"
	"strings"
	"time"
)

// Configuration baseline type constants (ITIL 4 Service Configuration & Drift Management)
const (
	BaselineTypeK8sManifest     = "kubernetes_manifest"
	BaselineTypeTerraformState  = "terraform_state"
	BaselineTypeIAMPolicy       = "iam_policy"
	BaselineTypeOSHardening     = "os_hardening"
	BaselineTypeDatabaseConfig  = "database_config"
	BaselineTypeNetworkFirewall = "network_firewall"
)

// Baseline status constants
const (
	BaselineStatusDraft      = "draft"
	BaselineStatusActive     = "active"
	BaselineStatusSuperseded = "superseded"
	BaselineStatusArchived   = "archived"
)

// Drift type constants
const (
	DriftTypeModified             = "modified"
	DriftTypeAdded                = "added"
	DriftTypeRemoved              = "removed"
	DriftTypePermissionEscalation = "permission_escalation"
	DriftTypeUnencrypted          = "unencrypted"
)

// Drift severity constants
const (
	DriftSeverityCritical = "critical"
	DriftSeverityHigh     = "high"
	DriftSeverityMedium   = "medium"
	DriftSeverityLow      = "low"
)

// Drift finding status constants
const (
	DriftStatusOpen          = "open"
	DriftStatusRemediating   = "remediating"
	DriftStatusRemediated    = "remediated"
	DriftStatusAccepted      = "accepted"
	DriftStatusFalsePositive = "false_positive"
)

func IsValidBaselineType(bt string) bool {
	switch bt {
	case BaselineTypeK8sManifest, BaselineTypeTerraformState, BaselineTypeIAMPolicy,
		BaselineTypeOSHardening, BaselineTypeDatabaseConfig, BaselineTypeNetworkFirewall:
		return true
	default:
		return false
	}
}

func IsValidBaselineStatus(st string) bool {
	switch st {
	case BaselineStatusDraft, BaselineStatusActive, BaselineStatusSuperseded, BaselineStatusArchived:
		return true
	default:
		return false
	}
}

func IsValidDriftType(dt string) bool {
	switch dt {
	case DriftTypeModified, DriftTypeAdded, DriftTypeRemoved, DriftTypePermissionEscalation, DriftTypeUnencrypted:
		return true
	default:
		return false
	}
}

func IsValidDriftSeverity(sev string) bool {
	switch sev {
	case DriftSeverityCritical, DriftSeverityHigh, DriftSeverityMedium, DriftSeverityLow:
		return true
	default:
		return false
	}
}

func IsValidDriftStatus(st string) bool {
	switch st {
	case DriftStatusOpen, DriftStatusRemediating, DriftStatusRemediated, DriftStatusAccepted, DriftStatusFalsePositive:
		return true
	default:
		return false
	}
}

// ConfigBaseline represents an approved golden configuration baseline
type ConfigBaseline struct {
	ID            string     `json:"id"`
	WorkspaceID   string     `json:"workspace_id"`
	Code          string     `json:"code"`
	Name          string     `json:"name"`
	BaselineType  string     `json:"baseline_type"`
	Environment   string     `json:"environment"`
	Version       string     `json:"version"`
	Checksum      string     `json:"checksum,omitempty"`
	OwnerID       string     `json:"owner_id,omitempty"`
	Status        string     `json:"status"`
	LastCheckedAt *time.Time `json:"last_checked_at,omitempty"`
	CreatedAt     time.Time  `json:"created_at"`
	UpdatedAt     time.Time  `json:"updated_at"`
}

// DriftFinding represents a detected configuration deviation from an approved baseline
type DriftFinding struct {
	ID           string     `json:"id"`
	WorkspaceID  string     `json:"workspace_id"`
	BaselineID   string     `json:"baseline_id"`
	ResourceID   string     `json:"resource_id"`
	DriftType    string     `json:"drift_type"`
	Severity     string     `json:"severity"`
	Summary      string     `json:"summary"`
	ExpectedVal  string     `json:"expected_val,omitempty"`
	ActualVal    string     `json:"actual_val,omitempty"`
	Status       string     `json:"status"`
	DetectedAt   time.Time  `json:"detected_at"`
	RemediatedAt *time.Time `json:"remediated_at,omitempty"`
	RemediatedBy string     `json:"remediated_by,omitempty"`
	CreatedAt    time.Time  `json:"created_at"`
	UpdatedAt    time.Time  `json:"updated_at"`
}

// Request DTOs & Validation Rules

type CreateConfigBaselineRequest struct {
	WorkspaceID  string `json:"workspace_id"`
	Code         string `json:"code"`
	Name         string `json:"name"`
	BaselineType string `json:"baseline_type"`
	Environment  string `json:"environment"`
	Version      string `json:"version"`
	Checksum     string `json:"checksum,omitempty"`
	OwnerID      string `json:"owner_id,omitempty"`
	Status       string `json:"status"`
}

func (r *CreateConfigBaselineRequest) Validate() error {
	if strings.TrimSpace(r.Name) == "" {
		return errors.New("name is required")
	}
	if r.BaselineType != "" && !IsValidBaselineType(r.BaselineType) {
		return errors.New("invalid baseline_type")
	}
	if r.Status != "" && !IsValidBaselineStatus(r.Status) {
		return errors.New("invalid status")
	}
	return nil
}

type UpdateConfigBaselineRequest struct {
	Name     *string `json:"name,omitempty"`
	Version  *string `json:"version,omitempty"`
	Checksum *string `json:"checksum,omitempty"`
	OwnerID  *string `json:"owner_id,omitempty"`
	Status   *string `json:"status,omitempty"`
}

func (r *UpdateConfigBaselineRequest) Validate() error {
	if r.Name != nil && strings.TrimSpace(*r.Name) == "" {
		return errors.New("name cannot be empty")
	}
	if r.Status != nil && !IsValidBaselineStatus(*r.Status) {
		return errors.New("invalid status")
	}
	return nil
}

type RecordDriftFindingRequest struct {
	WorkspaceID string `json:"workspace_id"`
	BaselineID  string `json:"baseline_id"`
	ResourceID  string `json:"resource_id"`
	DriftType   string `json:"drift_type"`
	Severity    string `json:"severity"`
	Summary     string `json:"summary"`
	ExpectedVal string `json:"expected_val,omitempty"`
	ActualVal   string `json:"actual_val,omitempty"`
}

func (r *RecordDriftFindingRequest) Validate() error {
	if strings.TrimSpace(r.BaselineID) == "" {
		return errors.New("baseline_id is required")
	}
	if strings.TrimSpace(r.ResourceID) == "" {
		return errors.New("resource_id is required")
	}
	if strings.TrimSpace(r.Summary) == "" {
		return errors.New("summary is required")
	}
	if r.DriftType != "" && !IsValidDriftType(r.DriftType) {
		return errors.New("invalid drift_type")
	}
	if r.Severity != "" && !IsValidDriftSeverity(r.Severity) {
		return errors.New("invalid severity")
	}
	return nil
}

type RemediateDriftRequest struct {
	RemediatedBy string `json:"remediated_by,omitempty"`
	Status       string `json:"status,omitempty"`
}

// Query Filters

type ConfigBaselineFilter struct {
	WorkspaceID  string
	BaselineType string
	Environment  string
	Status       string
	Search       string
	Limit        int
	Offset       int
}

type DriftFindingFilter struct {
	WorkspaceID string
	BaselineID  string
	DriftType   string
	Severity    string
	Status      string
	Limit       int
	Offset      int
}

// DriftAnalytics represents executive Configuration Integrity & Drift Detection KPIs
type DriftAnalytics struct {
	TotalBaselines        int            `json:"total_baselines"`
	ActiveBaselines       int            `json:"active_baselines"`
	TotalFindings         int            `json:"total_findings"`
	OpenFindings          int            `json:"open_findings"`
	RemediatedFindings    int            `json:"remediated_findings"`
	CriticalOpenFindings  int            `json:"critical_open_findings"`
	RemediationRatePct    float64        `json:"remediation_rate_pct"`
	SeverityDistribution  map[string]int `json:"severity_distribution"`
	DriftTypeDistribution map[string]int `json:"drift_type_distribution"`
	ConfigIntegrityIndex  float64        `json:"config_integrity_index"`
}
