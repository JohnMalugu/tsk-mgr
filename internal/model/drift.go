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
