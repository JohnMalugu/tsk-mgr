package model

import (
	"errors"
	"strings"
	"time"
)

// DRTier represents the business criticality tier of a disaster recovery plan
type DRTier string

const (
	DRTierMissionCritical  DRTier = "mission_critical"
	DRTierBusinessCritical DRTier = "business_critical"
	DRTierOperational      DRTier = "operational"
	DRTierDeferred         DRTier = "deferred"
)

// DRReplicationMode represents the cross-region data replication strategy
type DRReplicationMode string

const (
	DRRepSynchronous      DRReplicationMode = "synchronous"
	DRRepAsynchronous     DRReplicationMode = "asynchronous"
	DRRepSnapshotShipping DRReplicationMode = "snapshot_shipping"
	DRRepActiveActive     DRReplicationMode = "active_active"
)

// DRPlanStatus represents the operational readiness state of a DR plan
type DRPlanStatus string

const (
	DRPlanReady       DRPlanStatus = "ready"
	DRPlanDegraded    DRPlanStatus = "degraded"
	DRPlanFailingOver DRPlanStatus = "failing_over"
	DRPlanFailedOver  DRPlanStatus = "failed_over"
)

// FailoverPlan represents a multi-region disaster recovery failover plan with RPO/RTO targets
type FailoverPlan struct {
	ID              string            `json:"id"`
	WorkspaceID     string            `json:"workspace_id"`
	Code            string            `json:"code"`
	Name            string            `json:"name"`
	ServiceName     string            `json:"service_name"`
	Tier            DRTier            `json:"tier"`
	PrimaryRegion   string            `json:"primary_region"`
	FailoverRegion  string            `json:"failover_region"`
	RPOMinutes      int               `json:"rpo_minutes"`
	RTOMinutes      int               `json:"rto_minutes"`
	ReplicationMode DRReplicationMode `json:"replication_mode"`
	Status          DRPlanStatus      `json:"status"`
	LastTestedAt    *time.Time        `json:"last_tested_at,omitempty"`
	Owner           string            `json:"owner,omitempty"`
	CreatedAt       time.Time         `json:"created_at"`
	UpdatedAt       time.Time         `json:"updated_at"`
}

// CreateFailoverPlanRequest is the payload to register a multi-region failover plan
type CreateFailoverPlanRequest struct {
	WorkspaceID     string            `json:"workspace_id"`
	Name            string            `json:"name"`
	ServiceName     string            `json:"service_name"`
	Tier            DRTier            `json:"tier"`
	PrimaryRegion   string            `json:"primary_region"`
	FailoverRegion  string            `json:"failover_region"`
	RPOMinutes      int               `json:"rpo_minutes"`
	RTOMinutes      int               `json:"rto_minutes"`
	ReplicationMode DRReplicationMode `json:"replication_mode"`
	Owner           string            `json:"owner,omitempty"`
}

// Validate checks CreateFailoverPlanRequest fields
func (r *CreateFailoverPlanRequest) Validate() error {
	if strings.TrimSpace(r.Name) == "" {
		return errors.New("failover plan name is required")
	}
	if strings.TrimSpace(r.ServiceName) == "" {
		return errors.New("service_name is required")
	}
	if strings.TrimSpace(r.PrimaryRegion) == "" || strings.TrimSpace(r.FailoverRegion) == "" {
		return errors.New("primary_region and failover_region are required")
	}
	if r.RPOMinutes < 0 || r.RTOMinutes < 0 {
		return errors.New("rpo_minutes and rto_minutes cannot be negative")
	}
	return nil
}

// UpdateFailoverPlanRequest updates a failover plan's targets or operational status
type UpdateFailoverPlanRequest struct {
	RPOMinutes      *int               `json:"rpo_minutes,omitempty"`
	RTOMinutes      *int               `json:"rto_minutes,omitempty"`
	ReplicationMode *DRReplicationMode `json:"replication_mode,omitempty"`
	Status          *DRPlanStatus      `json:"status,omitempty"`
}

// DRBackupType represents the type of backup snapshot captured
type DRBackupType string

const (
	DRBackupFull        DRBackupType = "full"
	DRBackupIncremental DRBackupType = "incremental"
	DRBackupWALArchive  DRBackupType = "wal_archive"
	DRBackupConfigState DRBackupType = "config_state"
)

// DRBackupStatus represents the verification state of a backup snapshot
type DRBackupStatus string

const (
	DRBackupCompleted DRBackupStatus = "completed"
	DRBackupVerifying DRBackupStatus = "verifying"
	DRBackupVerified  DRBackupStatus = "verified"
	DRBackupCorrupted DRBackupStatus = "corrupted"
	DRBackupExpired   DRBackupStatus = "expired"
)

// DRBackupSnapshot represents an encrypted/immutable backup artifact in a DR vault
type DRBackupSnapshot struct {
	ID             string         `json:"id"`
	WorkspaceID    string         `json:"workspace_id"`
	PlanID         string         `json:"plan_id"`
	StorageVault   string         `json:"storage_vault"`
	BackupType     DRBackupType   `json:"backup_type"`
	SizeGB         float64        `json:"size_gb"`
	Encrypted      bool           `json:"encrypted"`
	Immutable      bool           `json:"immutable"`
	ChecksumSHA256 string         `json:"checksum_sha256"`
	Status         DRBackupStatus `json:"status"`
	VerifiedAt     *time.Time     `json:"verified_at,omitempty"`
	CreatedAt      time.Time      `json:"created_at"`
}

// CreateDRBackupRequest registers a new backup snapshot
type CreateDRBackupRequest struct {
	WorkspaceID    string       `json:"workspace_id"`
	PlanID         string       `json:"plan_id"`
	StorageVault   string       `json:"storage_vault"`
	BackupType     DRBackupType `json:"backup_type"`
	SizeGB         float64      `json:"size_gb"`
	Encrypted      bool         `json:"encrypted"`
	Immutable      bool         `json:"immutable"`
	ChecksumSHA256 string       `json:"checksum_sha256,omitempty"`
}

// Validate checks CreateDRBackupRequest fields
func (r *CreateDRBackupRequest) Validate() error {
	if strings.TrimSpace(r.PlanID) == "" {
		return errors.New("plan_id is required")
	}
	if strings.TrimSpace(r.StorageVault) == "" {
		return errors.New("storage_vault is required")
	}
	if r.SizeGB < 0 {
		return errors.New("size_gb cannot be negative")
	}
	return nil
}

// DRDrillType represents the scope of a disaster recovery failover drill
type DRDrillType string

const (
	DRDrillTabletop           DRDrillType = "tabletop"
	DRDrillPartialFailover    DRDrillType = "partial_failover"
	DRDrillFullRegionFailover DRDrillType = "full_region_failover"
	DRDrillRestoreValidation  DRDrillType = "restore_validation"
)

// DRDrillStatus represents the outcome of a failover drill
type DRDrillStatus string

const (
	DRDrillScheduled DRDrillStatus = "scheduled"
	DRDrillRunning   DRDrillStatus = "running"
	DRDrillPassed    DRDrillStatus = "passed"
	DRDrillFailed    DRDrillStatus = "failed"
)

// DRFailoverDrill records a failover test and evaluates achieved RPO/RTO against plan targets
type DRFailoverDrill struct {
	ID                 string        `json:"id"`
	WorkspaceID        string        `json:"workspace_id"`
	PlanID             string        `json:"plan_id"`
	DrillType          DRDrillType   `json:"drill_type"`
	AchievedRPOMinutes int           `json:"achieved_rpo_minutes"`
	AchievedRTOMinutes int           `json:"achieved_rto_minutes"`
	RPOMet             bool          `json:"rpo_met"`
	RTOMet             bool          `json:"rto_met"`
	Status             DRDrillStatus `json:"status"`
	Findings           string        `json:"findings,omitempty"`
	StartedAt          time.Time     `json:"started_at"`
	CompletedAt        *time.Time    `json:"completed_at,omitempty"`
	CreatedAt          time.Time     `json:"created_at"`
}

// CreateDRDrillRequest starts a new failover drill for a plan
type CreateDRDrillRequest struct {
	WorkspaceID string      `json:"workspace_id"`
	PlanID      string      `json:"plan_id"`
	DrillType   DRDrillType `json:"drill_type"`
}

// Validate checks CreateDRDrillRequest fields
func (r *CreateDRDrillRequest) Validate() error {
	if strings.TrimSpace(r.PlanID) == "" {
		return errors.New("plan_id is required")
	}
	return nil
}

// CompleteDRDrillRequest records achieved RPO/RTO and findings for a drill
type CompleteDRDrillRequest struct {
	AchievedRPOMinutes int    `json:"achieved_rpo_minutes"`
	AchievedRTOMinutes int    `json:"achieved_rto_minutes"`
	Findings           string `json:"findings,omitempty"`
}

// DRReplicationAlert records a cross-region replication lag breach
type DRReplicationAlert struct {
	ID               string     `json:"id"`
	WorkspaceID      string     `json:"workspace_id"`
	PlanID           string     `json:"plan_id"`
	LagSeconds       int        `json:"lag_seconds"`
	ThresholdSeconds int        `json:"threshold_seconds"`
	Severity         string     `json:"severity"`
	Status           string     `json:"status"`
	Resolution       string     `json:"resolution,omitempty"`
	DetectedAt       time.Time  `json:"detected_at"`
	ResolvedAt       *time.Time `json:"resolved_at,omitempty"`
}

// CreateDRReplicationAlertRequest logs a replication lag alert
type CreateDRReplicationAlertRequest struct {
	WorkspaceID      string `json:"workspace_id"`
	PlanID           string `json:"plan_id"`
	LagSeconds       int    `json:"lag_seconds"`
	ThresholdSeconds int    `json:"threshold_seconds"`
	Severity         string `json:"severity,omitempty"`
}

// Validate checks CreateDRReplicationAlertRequest fields
func (r *CreateDRReplicationAlertRequest) Validate() error {
	if strings.TrimSpace(r.PlanID) == "" {
		return errors.New("plan_id is required")
	}
	if r.LagSeconds < 0 {
		return errors.New("lag_seconds cannot be negative")
	}
	return nil
}

// ResolveDRReplicationAlertRequest resolves an open replication lag alert
type ResolveDRReplicationAlertRequest struct {
	Resolution string `json:"resolution"`
}

// FailoverPlanFilter filters failover plan queries
type FailoverPlanFilter struct {
	WorkspaceID string
	Tier        string
	Status      string
	Search      string
	Limit       int
	Offset      int
}

// DRBackupFilter filters backup snapshot queries
type DRBackupFilter struct {
	WorkspaceID string
	PlanID      string
	Status      string
	Limit       int
	Offset      int
}

// DRDrillFilter filters failover drill queries
type DRDrillFilter struct {
	WorkspaceID string
	PlanID      string
	Status      string
	Limit       int
	Offset      int
}

// DRReplicationAlertFilter filters replication alert queries
type DRReplicationAlertFilter struct {
	WorkspaceID string
	PlanID      string
	Status      string
	Limit       int
	Offset      int
}

// DRAnalytics summarizes workspace multi-region disaster recovery readiness
type DRAnalytics struct {
	WorkspaceID              string         `json:"workspace_id"`
	TotalPlans               int            `json:"total_plans"`
	ReadyPlans               int            `json:"ready_plans"`
	DegradedPlans            int            `json:"degraded_plans"`
	AvgTargetRPOMinutes      float64        `json:"avg_target_rpo_minutes"`
	AvgTargetRTOMinutes      float64        `json:"avg_target_rto_minutes"`
	TotalBackups             int            `json:"total_backups"`
	VerifiedBackups          int            `json:"verified_backups"`
	ImmutableBackups         int            `json:"immutable_backups"`
	TotalBackupGB            float64        `json:"total_backup_gb"`
	TotalDrills              int            `json:"total_drills"`
	PassedDrills             int            `json:"passed_drills"`
	DrillPassRatePct         float64        `json:"drill_pass_rate_pct"`
	OpenReplicationAlerts    int            `json:"open_replication_alerts"`
	ReplicationModeBreakdown map[string]int `json:"replication_mode_breakdown"`
	DRReadinessIndex         float64        `json:"dr_readiness_index"`
	EvaluatedAt              time.Time      `json:"evaluated_at"`
}
