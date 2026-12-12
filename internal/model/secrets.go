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
