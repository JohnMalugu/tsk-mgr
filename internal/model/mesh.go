package model

import (
	"errors"
	"strings"
	"time"
)

// MeshProtocol represents the L4/L7 protocol spoken by a service mesh node
type MeshProtocol string

const (
	MeshProtocolHTTP  MeshProtocol = "http"
	MeshProtocolGRPC  MeshProtocol = "grpc"
	MeshProtocolTCP   MeshProtocol = "tcp"
	MeshProtocolHTTP2 MeshProtocol = "http2"
)

// MeshMTLSMode represents the mutual TLS enforcement mode for a mesh service
type MeshMTLSMode string

const (
	MeshMTLSStrict     MeshMTLSMode = "strict"
	MeshMTLSPermissive MeshMTLSMode = "permissive"
	MeshMTLSDisabled   MeshMTLSMode = "disabled"
)

// MeshNode represents a registered microservice workload in the multi-region service mesh
type MeshNode struct {
	ID          string       `json:"id"`
	WorkspaceID string       `json:"workspace_id"`
	Code        string       `json:"code"`
	ServiceName string       `json:"service_name"`
	Namespace   string       `json:"namespace"`
	Region      string       `json:"region"`
	Protocol    MeshProtocol `json:"protocol"`
	MTLSMode    MeshMTLSMode `json:"mtls_mode"`
	SidecarVer  string       `json:"sidecar_version"`
	Healthy     bool         `json:"healthy"`
	Owner       string       `json:"owner,omitempty"`
	CreatedAt   time.Time    `json:"created_at"`
	UpdatedAt   time.Time    `json:"updated_at"`
}

// RegisterMeshNodeRequest registers a microservice workload into the mesh
type RegisterMeshNodeRequest struct {
	WorkspaceID string       `json:"workspace_id"`
	ServiceName string       `json:"service_name"`
	Namespace   string       `json:"namespace,omitempty"`
	Region      string       `json:"region,omitempty"`
	Protocol    MeshProtocol `json:"protocol,omitempty"`
	MTLSMode    MeshMTLSMode `json:"mtls_mode,omitempty"`
	SidecarVer  string       `json:"sidecar_version,omitempty"`
	Owner       string       `json:"owner,omitempty"`
}

// Validate checks RegisterMeshNodeRequest fields
func (r *RegisterMeshNodeRequest) Validate() error {
	if strings.TrimSpace(r.ServiceName) == "" {
		return errors.New("service_name is required")
	}
	return nil
}

// UpdateMeshNodeRequest updates a mesh node's mTLS mode, sidecar version, or health
type UpdateMeshNodeRequest struct {
	MTLSMode   *MeshMTLSMode `json:"mtls_mode,omitempty"`
	SidecarVer *string       `json:"sidecar_version,omitempty"`
	Healthy    *bool         `json:"healthy,omitempty"`
}

// MeshTrafficRule defines weighted L7 traffic routing, retries, and timeouts for a mesh node
type MeshTrafficRule struct {
	ID            string    `json:"id"`
	WorkspaceID   string    `json:"workspace_id"`
	NodeID        string    `json:"node_id"`
	Name          string    `json:"name"`
	MatchPrefix   string    `json:"match_prefix"`
	TargetSubset  string    `json:"target_subset"`
	WeightPct     int       `json:"weight_pct"`
	TimeoutMs     int       `json:"timeout_ms"`
	RetryAttempts int       `json:"retry_attempts"`
	Enabled       bool      `json:"enabled"`
	CreatedAt     time.Time `json:"created_at"`
}

// CreateTrafficRuleRequest configures a weighted L7 traffic rule
type CreateTrafficRuleRequest struct {
	WorkspaceID   string `json:"workspace_id"`
	NodeID        string `json:"node_id"`
	Name          string `json:"name"`
	MatchPrefix   string `json:"match_prefix,omitempty"`
	TargetSubset  string `json:"target_subset"`
	WeightPct     int    `json:"weight_pct"`
	TimeoutMs     int    `json:"timeout_ms"`
	RetryAttempts int    `json:"retry_attempts"`
}

// Validate checks CreateTrafficRuleRequest fields
func (r *CreateTrafficRuleRequest) Validate() error {
	if strings.TrimSpace(r.NodeID) == "" {
		return errors.New("node_id is required")
	}
	if strings.TrimSpace(r.Name) == "" {
		return errors.New("rule name is required")
	}
	if strings.TrimSpace(r.TargetSubset) == "" {
		return errors.New("target_subset is required")
	}
	return nil
}

// MeshCertStatus represents the lifecycle state of a workload SPIFFE/mTLS certificate
type MeshCertStatus string

const (
	MeshCertActive  MeshCertStatus = "active"
	MeshCertRotated MeshCertStatus = "rotated"
	MeshCertRevoked MeshCertStatus = "revoked"
)

// MeshMTLSCert represents an issued X.509 SPIFFE identity certificate for a mesh node
type MeshMTLSCert struct {
	ID            string         `json:"id"`
	WorkspaceID   string         `json:"workspace_id"`
	NodeID        string         `json:"node_id"`
	SPIFFEID      string         `json:"spiffe_id"`
	SerialNumber  string         `json:"serial_number"`
	Issuer        string         `json:"issuer"`
	Status        MeshCertStatus `json:"status"`
	IssuedAt      time.Time      `json:"issued_at"`
	ExpiresAt     time.Time      `json:"expires_at"`
	RotatedAt     *time.Time     `json:"rotated_at,omitempty"`
}

// IssueMTLSCertRequest issues a SPIFFE mTLS certificate for a mesh node
type IssueMTLSCertRequest struct {
	WorkspaceID string `json:"workspace_id"`
	NodeID      string `json:"node_id"`
	SPIFFEID    string `json:"spiffe_id,omitempty"`
	Issuer      string `json:"issuer,omitempty"`
	TTLHours    int    `json:"ttl_hours"`
}

// Validate checks IssueMTLSCertRequest fields
func (r *IssueMTLSCertRequest) Validate() error {
	if strings.TrimSpace(r.NodeID) == "" {
		return errors.New("node_id is required")
	}
	return nil
}

// CircuitBreakerState represents the live state of a mesh circuit breaker
type CircuitBreakerState string

const (
	CircuitClosed   CircuitBreakerState = "closed"
	CircuitOpen     CircuitBreakerState = "open"
	CircuitHalfOpen CircuitBreakerState = "half_open"
)

// MeshCircuitBreaker defines outlier detection and circuit-breaking thresholds for a mesh node
type MeshCircuitBreaker struct {
	ID                  string              `json:"id"`
	WorkspaceID         string              `json:"workspace_id"`
	NodeID              string              `json:"node_id"`
	MaxConnections      int                 `json:"max_connections"`
	MaxPendingRequests  int                 `json:"max_pending_requests"`
	Consecutive5xxLimit int                 `json:"consecutive_5xx_limit"`
	State               CircuitBreakerState `json:"state"`
	TripCount           int                 `json:"trip_count"`
	LastTrippedAt       *time.Time          `json:"last_tripped_at,omitempty"`
	CreatedAt           time.Time           `json:"created_at"`
	UpdatedAt           time.Time           `json:"updated_at"`
}

// CreateCircuitBreakerRequest attaches a circuit breaker policy to a mesh node
type CreateCircuitBreakerRequest struct {
	WorkspaceID         string `json:"workspace_id"`
	NodeID              string `json:"node_id"`
	MaxConnections      int    `json:"max_connections"`
	MaxPendingRequests  int    `json:"max_pending_requests"`
	Consecutive5xxLimit int    `json:"consecutive_5xx_limit"`
}

// Validate checks CreateCircuitBreakerRequest fields
func (r *CreateCircuitBreakerRequest) Validate() error {
	if strings.TrimSpace(r.NodeID) == "" {
		return errors.New("node_id is required")
	}
	return nil
}

// CanaryRolloutStatus represents the progression state of a mesh canary rollout
type CanaryRolloutStatus string

const (
	CanaryProgressing CanaryRolloutStatus = "progressing"
	CanaryPromoted    CanaryRolloutStatus = "promoted"
	CanaryRolledBack  CanaryRolloutStatus = "rolled_back"
)

// MeshCanaryRollout tracks progressive traffic shifting between baseline and canary versions
type MeshCanaryRollout struct {
	ID              string              `json:"id"`
	WorkspaceID     string              `json:"workspace_id"`
	NodeID          string              `json:"node_id"`
	BaselineVersion string              `json:"baseline_version"`
	CanaryVersion   string              `json:"canary_version"`
	CanaryWeightPct int                 `json:"canary_weight_pct"`
	ErrorRatePct    float64             `json:"error_rate_pct"`
	Status          CanaryRolloutStatus `json:"status"`
	StartedAt       time.Time           `json:"started_at"`
	CompletedAt     *time.Time          `json:"completed_at,omitempty"`
}

// CreateCanaryRolloutRequest starts a progressive canary rollout for a mesh node
type CreateCanaryRolloutRequest struct {
	WorkspaceID     string `json:"workspace_id"`
	NodeID          string `json:"node_id"`
	BaselineVersion string `json:"baseline_version"`
	CanaryVersion   string `json:"canary_version"`
	CanaryWeightPct int    `json:"canary_weight_pct"`
}

// Validate checks CreateCanaryRolloutRequest fields
func (r *CreateCanaryRolloutRequest) Validate() error {
	if strings.TrimSpace(r.NodeID) == "" {
		return errors.New("node_id is required")
	}
	if strings.TrimSpace(r.CanaryVersion) == "" {
		return errors.New("canary_version is required")
	}
	return nil
}

// AdvanceCanaryRequest shifts traffic weight or completes/rolls back a canary rollout
type AdvanceCanaryRequest struct {
	CanaryWeightPct int                 `json:"canary_weight_pct"`
	ErrorRatePct    float64             `json:"error_rate_pct"`
	Status          CanaryRolloutStatus `json:"status,omitempty"`
}

// MeshNodeFilter filters mesh node queries
type MeshNodeFilter struct {
	WorkspaceID string
	Region      string
	Protocol    string
	MTLSMode    string
	Search      string
	Limit       int
	Offset      int
}

// MeshCertFilter filters mTLS certificate queries
type MeshCertFilter struct {
	WorkspaceID string
	NodeID      string
	Status      string
	Limit       int
	Offset      int
}

// MeshCanaryFilter filters canary rollout queries
type MeshCanaryFilter struct {
	WorkspaceID string
	NodeID      string
	Status      string
	Limit       int
	Offset      int
}

// MeshAnalytics summarizes workspace multi-region service mesh health, mTLS coverage, and resilience
type MeshAnalytics struct {
	WorkspaceID           string         `json:"workspace_id"`
	TotalNodes            int            `json:"total_nodes"`
	HealthyNodes          int            `json:"healthy_nodes"`
	StrictMTLSNodes       int            `json:"strict_mtls_nodes"`
	MTLSCoveragePct       float64        `json:"mtls_coverage_pct"`
	TotalTrafficRules     int            `json:"total_traffic_rules"`
	ActiveCerts           int            `json:"active_certs"`
	OpenCircuitBreakers   int            `json:"open_circuit_breakers"`
	TotalCircuitBreakers  int            `json:"total_circuit_breakers"`
	ActiveCanaries        int            `json:"active_canaries"`
	PromotedCanaries      int            `json:"promoted_canaries"`
	RolledBackCanaries    int            `json:"rolled_back_canaries"`
	RegionBreakdown       map[string]int `json:"region_breakdown"`
	MeshResilienceScore   float64        `json:"mesh_resilience_score"`
	EvaluatedAt           time.Time      `json:"evaluated_at"`
}
