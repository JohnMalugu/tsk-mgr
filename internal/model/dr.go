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
