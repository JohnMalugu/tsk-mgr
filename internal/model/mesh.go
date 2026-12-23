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
