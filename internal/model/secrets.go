package model

import (
	"errors"
	"strings"
	"time"
)

// SecretType categorizes a managed secret in the enterprise vault
type SecretType string

const (
	SecretTypeAPICredential SecretType = "api_credential"
	SecretTypeDBPassword    SecretType = "db_password"
	SecretTypeSigningKey    SecretType = "signing_key"
	SecretTypeOAuthClient   SecretType = "oauth_client"
	SecretTypeSSHKey        SecretType = "ssh_key"
	SecretTypeGeneric       SecretType = "generic"
)

// SecretStatus represents the lifecycle state of a managed secret
type SecretStatus string

const (
	SecretStatusActive     SecretStatus = "active"
	SecretStatusRotating   SecretStatus = "rotating"
	SecretStatusDeprecated SecretStatus = "deprecated"
	SecretStatusRevoked    SecretStatus = "revoked"
)

// ManagedSecret represents a versioned secret entry tracked in the vault
type ManagedSecret struct {
	ID                   string       `json:"id"`
	WorkspaceID          string       `json:"workspace_id"`
	Path                 string       `json:"path"`
	Name                 string       `json:"name"`
	Description          string       `json:"description,omitempty"`
	SecretType           SecretType   `json:"secret_type"`
	Environment          string       `json:"environment"`
	CurrentVersion       int          `json:"current_version"`
	ChecksumSHA256       string       `json:"checksum_sha256"`
	RotationIntervalDays int          `json:"rotation_interval_days"`
	LastRotatedAt        *time.Time   `json:"last_rotated_at,omitempty"`
	NextRotationAt       *time.Time   `json:"next_rotation_at,omitempty"`
	Status               SecretStatus `json:"status"`
	Owner                string       `json:"owner,omitempty"`
	CreatedAt            time.Time    `json:"created_at"`
	UpdatedAt            time.Time    `json:"updated_at"`
}

// SecretVersion stores immutable metadata for each rotation version of a secret
type SecretVersion struct {
	ID             string    `json:"id"`
	WorkspaceID    string    `json:"workspace_id"`
	SecretID       string    `json:"secret_id"`
	VersionNumber  int       `json:"version_number"`
	ChecksumSHA256 string    `json:"checksum_sha256"`
	RotatedBy      string    `json:"rotated_by"`
	ChangeNote     string    `json:"change_note,omitempty"`
	CreatedAt      time.Time `json:"created_at"`
}

// CreateSecretRequest is the payload to register a new managed secret
type CreateSecretRequest struct {
	WorkspaceID          string     `json:"workspace_id"`
	Path                 string     `json:"path"`
	Name                 string     `json:"name"`
	Description          string     `json:"description,omitempty"`
	SecretType           SecretType `json:"secret_type"`
	Environment          string     `json:"environment"`
	Value                string     `json:"value"`
	RotationIntervalDays int        `json:"rotation_interval_days"`
	Owner                string     `json:"owner,omitempty"`
	Actor                string     `json:"actor,omitempty"`
}

// Validate checks CreateSecretRequest fields
func (r *CreateSecretRequest) Validate() error {
	if strings.TrimSpace(r.Name) == "" {
		return errors.New("secret name is required")
	}
	if strings.TrimSpace(r.Value) == "" {
		return errors.New("secret value is required")
	}
	if r.RotationIntervalDays < 0 {
		return errors.New("rotation_interval_days cannot be negative")
	}
	return nil
}

// UpdateSecretRequest is the payload to update secret metadata
type UpdateSecretRequest struct {
	Name                 *string       `json:"name,omitempty"`
	Description          *string       `json:"description,omitempty"`
	Environment          *string       `json:"environment,omitempty"`
	RotationIntervalDays *int          `json:"rotation_interval_days,omitempty"`
	Status               *SecretStatus `json:"status,omitempty"`
	Owner                *string       `json:"owner,omitempty"`
}

// RotateSecretRequest is the payload to rotate a secret to a new version
type RotateSecretRequest struct {
	NewValue   string `json:"new_value"`
	RotatedBy  string `json:"rotated_by,omitempty"`
	ChangeNote string `json:"change_note,omitempty"`
}

// Validate checks RotateSecretRequest fields
func (r *RotateSecretRequest) Validate() error {
	if strings.TrimSpace(r.NewValue) == "" {
		return errors.New("new_value is required for rotation")
	}
	return nil
}

// CertificateStatus represents the lifecycle status of a TLS certificate
type CertificateStatus string

const (
	CertStatusActive       CertificateStatus = "active"
	CertStatusExpiringSoon CertificateStatus = "expiring_soon"
	CertStatusExpired      CertificateStatus = "expired"
	CertStatusRevoked      CertificateStatus = "revoked"
)

// SecretAccessAction represents an audited action against a secret or certificate
type SecretAccessAction string

const (
	SecretActionCreate SecretAccessAction = "create"
	SecretActionRead   SecretAccessAction = "read"
	SecretActionRotate SecretAccessAction = "rotate"
	SecretActionRevoke SecretAccessAction = "revoke"
	SecretActionRenew  SecretAccessAction = "renew"
)

// TLSCertificate represents a managed X.509/TLS certificate tracked for expiry and renewal
type TLSCertificate struct {
	ID          string            `json:"id"`
	WorkspaceID string            `json:"workspace_id"`
	Domain      string            `json:"domain"`
	Issuer      string            `json:"issuer"`
	Fingerprint string            `json:"fingerprint"`
	KeyAlgo     string            `json:"key_algo"`
	AutoRenew   bool              `json:"auto_renew"`
	NotBefore   time.Time         `json:"not_before"`
	NotAfter    time.Time         `json:"not_after"`
	Status      CertificateStatus `json:"status"`
	Owner       string            `json:"owner,omitempty"`
	CreatedAt   time.Time         `json:"created_at"`
	UpdatedAt   time.Time         `json:"updated_at"`
}

// SecretAccessLog records an immutable audit event for secret or certificate operations
type SecretAccessLog struct {
	ID          string             `json:"id"`
	WorkspaceID string             `json:"workspace_id"`
	ResourceID  string             `json:"resource_id"`
	Action      SecretAccessAction `json:"action"`
	Actor       string             `json:"actor"`
	Detail      string             `json:"detail,omitempty"`
	OccurredAt  time.Time          `json:"occurred_at"`
}

// CreateCertificateRequest is the payload to register a TLS certificate
type CreateCertificateRequest struct {
	WorkspaceID string `json:"workspace_id"`
	Domain      string `json:"domain"`
	Issuer      string `json:"issuer"`
	Fingerprint string `json:"fingerprint,omitempty"`
	KeyAlgo     string `json:"key_algo,omitempty"`
	AutoRenew   bool   `json:"auto_renew"`
	ValidDays   int    `json:"valid_days"`
	Owner       string `json:"owner,omitempty"`
	Actor       string `json:"actor,omitempty"`
}

// Validate checks CreateCertificateRequest fields
func (r *CreateCertificateRequest) Validate() error {
	if strings.TrimSpace(r.Domain) == "" {
		return errors.New("certificate domain is required")
	}
	if strings.TrimSpace(r.Issuer) == "" {
		return errors.New("certificate issuer is required")
	}
	return nil
}

// RenewCertificateRequest is the payload to renew an existing TLS certificate
type RenewCertificateRequest struct {
	ValidDays   int    `json:"valid_days"`
	Fingerprint string `json:"fingerprint,omitempty"`
	Actor       string `json:"actor,omitempty"`
}

// ManagedSecretFilter filters managed secret listing queries
type ManagedSecretFilter struct {
	WorkspaceID string
	Environment string
	SecretType  string
	Status      string
	Search      string
	Limit       int
	Offset      int
}

// TLSCertificateFilter filters TLS certificate queries
type TLSCertificateFilter struct {
	WorkspaceID string
	Status      string
	Domain      string
	Limit       int
	Offset      int
}

// SecretAccessLogFilter filters vault access audit log queries
type SecretAccessLogFilter struct {
	WorkspaceID string
	ResourceID  string
	Action      string
	Actor       string
	Limit       int
	Offset      int
}

// SecretsAnalytics summarizes workspace secrets vault and certificate security posture
type SecretsAnalytics struct {
	WorkspaceID          string         `json:"workspace_id"`
	TotalSecrets         int            `json:"total_secrets"`
	ActiveSecrets        int            `json:"active_secrets"`
	RevokedSecrets       int            `json:"revoked_secrets"`
	RotationOverdueCount int            `json:"rotation_overdue_count"`
	TotalCertificates    int            `json:"total_certificates"`
	ExpiringSoonCerts    int            `json:"expiring_soon_certs"`
	ExpiredCerts         int            `json:"expired_certs"`
	TotalAccessEvents    int            `json:"total_access_events"`
	TypeBreakdown        map[string]int `json:"type_breakdown"`
	SecretsHygieneScore  float64        `json:"secrets_hygiene_score"`
	EvaluatedAt          time.Time      `json:"evaluated_at"`
}
