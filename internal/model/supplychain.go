package model

import (
	"errors"
	"strings"
	"time"
)

// SupplyChainArtifactType categorizes a build artifact in the software supply chain
type SupplyChainArtifactType string

const (
	SCArtifactContainerImage SupplyChainArtifactType = "container_image"
	SCArtifactBinary         SupplyChainArtifactType = "binary"
	SCArtifactNPMPackage     SupplyChainArtifactType = "npm_package"
	SCArtifactGoModule       SupplyChainArtifactType = "go_module"
	SCArtifactHelmChart      SupplyChainArtifactType = "helm_chart"
	SCArtifactPythonWheel    SupplyChainArtifactType = "python_wheel"
)

// SupplyChainArtifactStatus represents the trust/verification posture of an artifact
type SupplyChainArtifactStatus string

const (
	SCStatusVerified    SupplyChainArtifactStatus = "verified"
	SCStatusQuarantined SupplyChainArtifactStatus = "quarantined"
	SCStatusDeprecated  SupplyChainArtifactStatus = "deprecated"
	SCStatusRevoked     SupplyChainArtifactStatus = "revoked"
)

// SupplyChainArtifact represents a versioned build output with SLSA provenance and signature tracking
type SupplyChainArtifact struct {
	ID           string                    `json:"id"`
	WorkspaceID  string                    `json:"workspace_id"`
	Code         string                    `json:"code"`
	Name         string                    `json:"name"`
	Version      string                    `json:"version"`
	ArtifactType SupplyChainArtifactType   `json:"artifact_type"`
	DigestSHA256 string                    `json:"digest_sha256"`
	RegistryURL  string                    `json:"registry_url,omitempty"`
	Signed       bool                      `json:"signed"`
	SLSALevel    int                       `json:"slsa_level"`
	Status       SupplyChainArtifactStatus `json:"status"`
	Owner        string                    `json:"owner,omitempty"`
	CreatedAt    time.Time                 `json:"created_at"`
	UpdatedAt    time.Time                 `json:"updated_at"`
}

// CreateSupplyChainArtifactRequest is the payload to register a build artifact
type CreateSupplyChainArtifactRequest struct {
	WorkspaceID  string                  `json:"workspace_id"`
	Name         string                  `json:"name"`
	Version      string                  `json:"version"`
	ArtifactType SupplyChainArtifactType `json:"artifact_type"`
	DigestSHA256 string                  `json:"digest_sha256,omitempty"`
	RegistryURL  string                  `json:"registry_url,omitempty"`
	Signed       bool                    `json:"signed"`
	SLSALevel    int                     `json:"slsa_level"`
	Owner        string                  `json:"owner,omitempty"`
}

// Validate checks CreateSupplyChainArtifactRequest fields
func (r *CreateSupplyChainArtifactRequest) Validate() error {
	if strings.TrimSpace(r.Name) == "" {
		return errors.New("artifact name is required")
	}
	if strings.TrimSpace(r.Version) == "" {
		return errors.New("artifact version is required")
	}
	if r.SLSALevel < 0 || r.SLSALevel > 4 {
		return errors.New("slsa_level must be between 0 and 4")
	}
	return nil
}

// UpdateSupplyChainArtifactRequest updates artifact signing, SLSA level, or status
type UpdateSupplyChainArtifactRequest struct {
	Signed    *bool                      `json:"signed,omitempty"`
	SLSALevel *int                       `json:"slsa_level,omitempty"`
	Status    *SupplyChainArtifactStatus `json:"status,omitempty"`
}
