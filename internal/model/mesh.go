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
