package model

import (
	"errors"
	"strings"
	"time"
)

// Infrastructure cluster type constants (ITIL 4 Infrastructure & Platform Management)
const (
	InfraTypeKubernetes         = "kubernetes"
	InfraTypeVMCluster          = "vm_cluster"
	InfraTypeServerlessPlatform = "serverless_platform"
	InfraTypeDatabaseCluster    = "database_cluster"
	InfraTypeEdgeNetwork        = "edge_network"
)

// Cloud/hosting provider constants
const (
	InfraProviderAWS    = "aws"
	InfraProviderGCP    = "gcp"
	InfraProviderAzure  = "azure"
	InfraProviderOnPrem = "on_prem"
	InfraProviderHybrid = "hybrid"
)

// Environment tier constants
const (
	InfraEnvProduction  = "production"
	InfraEnvStaging     = "staging"
	InfraEnvDevelopment = "development"
	InfraEnvDR          = "dr"
)

// Cluster health status constants
const (
	InfraHealthHealthy     = "healthy"
	InfraHealthDegraded    = "degraded"
	InfraHealthCritical    = "critical"
	InfraHealthMaintenance = "maintenance"
)

// Maintenance window type constants
const (
	MaintTypePatching     = "patching"
	MaintTypeKernelUpgrade = "kernel_upgrade"
	MaintTypeHardwareSwap = "hardware_swap"
	MaintTypeDRFailover   = "dr_failover"
	MaintTypeCertRotation = "certificate_rotation"
)

// Maintenance window status constants
const (
	MaintStatusScheduled  = "scheduled"
	MaintStatusInProgress = "in_progress"
	MaintStatusCompleted  = "completed"
	MaintStatusCancelled  = "cancelled"
)

func IsValidInfraType(t string) bool {
	switch t {
	case InfraTypeKubernetes, InfraTypeVMCluster, InfraTypeServerlessPlatform,
		InfraTypeDatabaseCluster, InfraTypeEdgeNetwork:
		return true
	default:
		return false
	}
}

func IsValidInfraProvider(p string) bool {
	switch p {
	case InfraProviderAWS, InfraProviderGCP, InfraProviderAzure, InfraProviderOnPrem, InfraProviderHybrid:
		return true
	default:
		return false
	}
}

func IsValidInfraEnv(e string) bool {
	switch e {
	case InfraEnvProduction, InfraEnvStaging, InfraEnvDevelopment, InfraEnvDR:
		return true
	default:
		return false
	}
}

func IsValidInfraHealth(h string) bool {
	switch h {
	case InfraHealthHealthy, InfraHealthDegraded, InfraHealthCritical, InfraHealthMaintenance:
		return true
	default:
		return false
	}
}

func IsValidMaintType(mt string) bool {
	switch mt {
	case MaintTypePatching, MaintTypeKernelUpgrade, MaintTypeHardwareSwap, MaintTypeDRFailover, MaintTypeCertRotation:
		return true
	default:
		return false
	}
}

func IsValidMaintStatus(st string) bool {
	switch st {
	case MaintStatusScheduled, MaintStatusInProgress, MaintStatusCompleted, MaintStatusCancelled:
		return true
	default:
		return false
	}
}

// InfraCluster represents a managed cloud or on-prem infrastructure cluster/platform
type InfraCluster struct {
	ID             string    `json:"id"`
	WorkspaceID    string    `json:"workspace_id"`
	Code           string    `json:"code"`
	Name           string    `json:"name"`
	ClusterType    string    `json:"cluster_type"`
	Provider       string    `json:"provider"`
	Environment    string    `json:"environment"`
	Region         string    `json:"region"`
	NodeCount      int       `json:"node_count"`
	UtilizationPct float64   `json:"utilization_pct"`
	HealthStatus   string    `json:"health_status"`
	OwnerID        string    `json:"owner_id,omitempty"`
	CreatedAt      time.Time `json:"created_at"`
	UpdatedAt      time.Time `json:"updated_at"`
}

// MaintenanceWindow represents a planned infrastructure maintenance or patching window
type MaintenanceWindow struct {
	ID          string     `json:"id"`
	WorkspaceID string     `json:"workspace_id"`
	ClusterID   string     `json:"cluster_id"`
	MaintType   string     `json:"maint_type"`
	Title       string     `json:"title"`
	Description string     `json:"description,omitempty"`
	OwnerID     string     `json:"owner_id,omitempty"`
	Status      string     `json:"status"`
	StartTime   time.Time  `json:"start_time"`
	EndTime     time.Time  `json:"end_time"`
	CompletedAt *time.Time `json:"completed_at,omitempty"`
	CreatedAt   time.Time  `json:"created_at"`
	UpdatedAt   time.Time  `json:"updated_at"`
}

// CreateInfraClusterRequest payload for registering an infrastructure cluster
type CreateInfraClusterRequest struct {
	WorkspaceID    string  `json:"workspace_id"`
	Code           string  `json:"code"`
	Name           string  `json:"name"`
	ClusterType    string  `json:"cluster_type"`
	Provider       string  `json:"provider"`
	Environment    string  `json:"environment"`
	Region         string  `json:"region"`
	NodeCount      int     `json:"node_count"`
	UtilizationPct float64 `json:"utilization_pct"`
	HealthStatus   string  `json:"health_status"`
	OwnerID        string  `json:"owner_id,omitempty"`
}

func (r *CreateInfraClusterRequest) Validate() error {
	if strings.TrimSpace(r.Name) == "" {
		return errors.New("name is required")
	}
	if r.ClusterType != "" && !IsValidInfraType(r.ClusterType) {
		return errors.New("invalid cluster_type")
	}
	if r.Provider != "" && !IsValidInfraProvider(r.Provider) {
		return errors.New("invalid provider")
	}
	if r.Environment != "" && !IsValidInfraEnv(r.Environment) {
		return errors.New("invalid environment")
	}
	if r.HealthStatus != "" && !IsValidInfraHealth(r.HealthStatus) {
		return errors.New("invalid health_status")
	}
	if r.NodeCount < 0 {
		return errors.New("node_count cannot be negative")
	}
	if r.UtilizationPct < 0 || r.UtilizationPct > 100 {
		return errors.New("utilization_pct must be between 0 and 100")
	}
	return nil
}

// UpdateInfraClusterRequest payload for updating a cluster's capacity or health
type UpdateInfraClusterRequest struct {
	Name           *string  `json:"name,omitempty"`
	NodeCount      *int     `json:"node_count,omitempty"`
	UtilizationPct *float64 `json:"utilization_pct,omitempty"`
	HealthStatus   *string  `json:"health_status,omitempty"`
	OwnerID        *string  `json:"owner_id,omitempty"`
}

func (r *UpdateInfraClusterRequest) Validate() error {
	if r.Name != nil && strings.TrimSpace(*r.Name) == "" {
		return errors.New("name cannot be empty")
	}
	if r.NodeCount != nil && *r.NodeCount < 0 {
		return errors.New("node_count cannot be negative")
	}
	if r.UtilizationPct != nil && (*r.UtilizationPct < 0 || *r.UtilizationPct > 100) {
		return errors.New("utilization_pct must be between 0 and 100")
	}
	if r.HealthStatus != nil && !IsValidInfraHealth(*r.HealthStatus) {
		return errors.New("invalid health_status")
	}
	return nil
}

// CreateMaintenanceWindowRequest payload for scheduling an infrastructure maintenance window
type CreateMaintenanceWindowRequest struct {
	WorkspaceID string     `json:"workspace_id"`
	ClusterID   string     `json:"cluster_id"`
	MaintType   string     `json:"maint_type"`
	Title       string     `json:"title"`
	Description string     `json:"description,omitempty"`
	OwnerID     string     `json:"owner_id,omitempty"`
	StartTime   *time.Time `json:"start_time,omitempty"`
	EndTime     *time.Time `json:"end_time,omitempty"`
}

func (r *CreateMaintenanceWindowRequest) Validate() error {
	if strings.TrimSpace(r.ClusterID) == "" {
		return errors.New("cluster_id is required")
	}
	if strings.TrimSpace(r.Title) == "" {
		return errors.New("title is required")
	}
	if r.MaintType != "" && !IsValidMaintType(r.MaintType) {
		return errors.New("invalid maint_type")
	}
	if r.StartTime != nil && r.EndTime != nil && r.EndTime.Before(*r.StartTime) {
		return errors.New("end_time cannot be before start_time")
	}
	return nil
}

// Query Filters

type InfraClusterFilter struct {
	WorkspaceID  string
	ClusterType  string
	Provider     string
	Environment  string
	HealthStatus string
	Search       string
	Limit        int
	Offset       int
}

type MaintenanceWindowFilter struct {
	WorkspaceID string
	ClusterID   string
	MaintType   string
	Status      string
	Limit       int
	Offset      int
}

// InfraAnalytics represents executive Infrastructure & Platform Management posture KPIs
type InfraAnalytics struct {
	TotalClusters        int            `json:"total_clusters"`
	ProductionClusters   int            `json:"production_clusters"`
	HealthyClusters      int            `json:"healthy_clusters"`
	DegradedClusters     int            `json:"degraded_clusters"`
	CriticalClusters     int            `json:"critical_clusters"`
	TotalNodes           int            `json:"total_nodes"`
	AvgUtilizationPct    float64        `json:"avg_utilization_pct"`
	ScheduledMaintenance int            `json:"scheduled_maintenance"`
	CompletedMaintenance int            `json:"completed_maintenance"`
	ProviderDistribution map[string]int `json:"provider_distribution"`
	HealthDistribution   map[string]int `json:"health_distribution"`
	InfraHealthIndex     float64        `json:"infra_health_index"`
}
