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

// SBOMFormat represents the Software Bill of Materials specification format
type SBOMFormat string

const (
	SBOMFormatSPDX      SBOMFormat = "spdx"
	SBOMFormatCycloneDX SBOMFormat = "cyclonedx"
)

// SBOMDocument represents a Software Bill of Materials attached to an artifact
type SBOMDocument struct {
	ID               string     `json:"id"`
	WorkspaceID      string     `json:"workspace_id"`
	ArtifactID       string     `json:"artifact_id"`
	Format           SBOMFormat `json:"format"`
	SpecVersion      string     `json:"spec_version"`
	PackageCount     int        `json:"package_count"`
	LicenseRiskCount int        `json:"license_risk_count"`
	GeneratedBy      string     `json:"generated_by"`
	GeneratedAt      time.Time  `json:"generated_at"`
}

// CreateSBOMDocumentRequest registers an SBOM for an artifact
type CreateSBOMDocumentRequest struct {
	WorkspaceID      string     `json:"workspace_id"`
	ArtifactID       string     `json:"artifact_id"`
	Format           SBOMFormat `json:"format"`
	SpecVersion      string     `json:"spec_version,omitempty"`
	PackageCount     int        `json:"package_count"`
	LicenseRiskCount int        `json:"license_risk_count"`
	GeneratedBy      string     `json:"generated_by,omitempty"`
}

// Validate checks CreateSBOMDocumentRequest fields
func (r *CreateSBOMDocumentRequest) Validate() error {
	if strings.TrimSpace(r.ArtifactID) == "" {
		return errors.New("artifact_id is required")
	}
	if r.PackageCount < 0 || r.LicenseRiskCount < 0 {
		return errors.New("package_count and license_risk_count cannot be negative")
	}
	return nil
}

// AttestationPredicateType represents the cryptographic provenance predicate standard
type AttestationPredicateType string

const (
	PredicateSLSAV1    AttestationPredicateType = "slsa_v1"
	PredicateInToto    AttestationPredicateType = "in_toto"
	PredicateCosignSig AttestationPredicateType = "cosign_sig"
)

// ProvenanceAttestation records a build provenance attestation for an artifact
type ProvenanceAttestation struct {
	ID            string                   `json:"id"`
	WorkspaceID   string                   `json:"workspace_id"`
	ArtifactID    string                   `json:"artifact_id"`
	BuilderID     string                   `json:"builder_id"`
	SourceRepo    string                   `json:"source_repo"`
	SourceCommit  string                   `json:"source_commit"`
	PredicateType AttestationPredicateType `json:"predicate_type"`
	Verified      bool                     `json:"verified"`
	VerifiedAt    *time.Time               `json:"verified_at,omitempty"`
	CreatedAt     time.Time                `json:"created_at"`
}

// CreateAttestationRequest attaches a provenance attestation to an artifact
type CreateAttestationRequest struct {
	WorkspaceID   string                   `json:"workspace_id"`
	ArtifactID    string                   `json:"artifact_id"`
	BuilderID     string                   `json:"builder_id"`
	SourceRepo    string                   `json:"source_repo"`
	SourceCommit  string                   `json:"source_commit"`
	PredicateType AttestationPredicateType `json:"predicate_type"`
}

// Validate checks CreateAttestationRequest fields
func (r *CreateAttestationRequest) Validate() error {
	if strings.TrimSpace(r.ArtifactID) == "" {
		return errors.New("artifact_id is required")
	}
	if strings.TrimSpace(r.BuilderID) == "" {
		return errors.New("builder_id is required")
	}
	return nil
}

// SupplyChainPolicyType categorizes a supply-chain admission or dependency rule
type SupplyChainPolicyType string

const (
	SCPolicyLicenseBlock     SupplyChainPolicyType = "license_block"
	SCPolicyCVSSThreshold    SupplyChainPolicyType = "cvss_threshold"
	SCPolicyRequireSignature SupplyChainPolicyType = "require_signature"
	SCPolicyMinSLSALevel     SupplyChainPolicyType = "min_slsa_level"
	SCPolicyApprovedRegistry SupplyChainPolicyType = "approved_registry"
)

// SupplyChainEnforcement represents the enforcement action for a supply-chain policy
type SupplyChainEnforcement string

const (
	SCEnforceAudit SupplyChainEnforcement = "audit"
	SCEnforceWarn  SupplyChainEnforcement = "warn"
	SCEnforceBlock SupplyChainEnforcement = "block"
)

// SupplyChainPolicy represents an enforceable supply-chain security policy
type SupplyChainPolicy struct {
	ID          string                 `json:"id"`
	WorkspaceID string                 `json:"workspace_id"`
	Name        string                 `json:"name"`
	PolicyType  SupplyChainPolicyType  `json:"policy_type"`
	RuleExpr    string                 `json:"rule_expr"`
	Enforcement SupplyChainEnforcement `json:"enforcement"`
	Enabled     bool                   `json:"enabled"`
	CreatedAt   time.Time              `json:"created_at"`
	UpdatedAt   time.Time              `json:"updated_at"`
}

// CreateSupplyChainPolicyRequest creates a new supply-chain security policy
type CreateSupplyChainPolicyRequest struct {
	WorkspaceID string                 `json:"workspace_id"`
	Name        string                 `json:"name"`
	PolicyType  SupplyChainPolicyType  `json:"policy_type"`
	RuleExpr    string                 `json:"rule_expr"`
	Enforcement SupplyChainEnforcement `json:"enforcement"`
	Enabled     *bool                  `json:"enabled,omitempty"`
}

// Validate checks CreateSupplyChainPolicyRequest fields
func (r *CreateSupplyChainPolicyRequest) Validate() error {
	if strings.TrimSpace(r.Name) == "" {
		return errors.New("policy name is required")
	}
	if strings.TrimSpace(r.RuleExpr) == "" {
		return errors.New("rule_expr is required")
	}
	return nil
}

// SupplyChainViolationStatus represents the triage state of a policy violation
type SupplyChainViolationStatus string

const (
	SCViolationOpen       SupplyChainViolationStatus = "open"
	SCViolationWaived     SupplyChainViolationStatus = "waived"
	SCViolationRemediated SupplyChainViolationStatus = "remediated"
)

// SupplyChainViolation records a detected policy breach on an artifact or dependency
type SupplyChainViolation struct {
	ID          string                     `json:"id"`
	WorkspaceID string                     `json:"workspace_id"`
	ArtifactID  string                     `json:"artifact_id"`
	PolicyID    string                     `json:"policy_id,omitempty"`
	Severity    string                     `json:"severity"`
	PackageName string                     `json:"package_name,omitempty"`
	Description string                     `json:"description"`
	Status      SupplyChainViolationStatus `json:"status"`
	Resolution  string                     `json:"resolution,omitempty"`
	DetectedAt  time.Time                  `json:"detected_at"`
	ResolvedAt  *time.Time                 `json:"resolved_at,omitempty"`
	UpdatedAt   time.Time                  `json:"updated_at"`
}

// CreateSupplyChainViolationRequest logs a policy violation against an artifact
type CreateSupplyChainViolationRequest struct {
	WorkspaceID string `json:"workspace_id"`
	ArtifactID  string `json:"artifact_id"`
	PolicyID    string `json:"policy_id,omitempty"`
	Severity    string `json:"severity"`
	PackageName string `json:"package_name,omitempty"`
	Description string `json:"description"`
}

// Validate checks CreateSupplyChainViolationRequest fields
func (r *CreateSupplyChainViolationRequest) Validate() error {
	if strings.TrimSpace(r.ArtifactID) == "" {
		return errors.New("artifact_id is required")
	}
	if strings.TrimSpace(r.Description) == "" {
		return errors.New("violation description is required")
	}
	return nil
}

// ResolveSupplyChainViolationRequest resolves or waives a supply-chain violation
type ResolveSupplyChainViolationRequest struct {
	Status     SupplyChainViolationStatus `json:"status,omitempty"`
	Resolution string                     `json:"resolution"`
}

// SupplyChainArtifactFilter filters artifact listing queries
type SupplyChainArtifactFilter struct {
	WorkspaceID  string
	ArtifactType string
	Status       string
	Signed       *bool
	Search       string
	Limit        int
	Offset       int
}

// SBOMFilter filters SBOM document queries
type SBOMFilter struct {
	WorkspaceID string
	ArtifactID  string
	Format      string
	Limit       int
	Offset      int
}

// AttestationFilter filters provenance attestation queries
type AttestationFilter struct {
	WorkspaceID string
	ArtifactID  string
	Verified    *bool
	Limit       int
	Offset      int
}

// SupplyChainPolicyFilter filters dependency policy queries
type SupplyChainPolicyFilter struct {
	WorkspaceID string
	PolicyType  string
	Enforcement string
	Limit       int
	Offset      int
}

// SupplyChainViolationFilter filters violation queries
type SupplyChainViolationFilter struct {
	WorkspaceID string
	ArtifactID  string
	Severity    string
	Status      string
	Limit       int
	Offset      int
}

// SupplyChainAnalytics summarizes workspace artifact provenance, SBOM coverage, and policy compliance
type SupplyChainAnalytics struct {
	WorkspaceID           string         `json:"workspace_id"`
	TotalArtifacts        int            `json:"total_artifacts"`
	VerifiedArtifacts     int            `json:"verified_artifacts"`
	QuarantinedArtifacts  int            `json:"quarantined_artifacts"`
	SignedCoveragePct     float64        `json:"signed_coverage_pct"`
	AvgSLSALevel          float64        `json:"avg_slsa_level"`
	TotalSBOMs            int            `json:"total_sboms"`
	TotalTrackedPackages  int            `json:"total_tracked_packages"`
	VerifiedAttestations  int            `json:"verified_attestations"`
	ActivePolicies        int            `json:"active_policies"`
	OpenViolations        int            `json:"open_violations"`
	RemediatedViolations  int            `json:"remediated_violations"`
	ArtifactTypeBreakdown map[string]int `json:"artifact_type_breakdown"`
	SupplyChainTrustIndex float64        `json:"supply_chain_trust_index"`
	EvaluatedAt           time.Time      `json:"evaluated_at"`
}
