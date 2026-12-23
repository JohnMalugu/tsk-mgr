package model

import (
	"errors"
	"strings"
	"time"
)

// IAMRiskTier indicates the privilege sensitivity of an IAM role
type IAMRiskTier string

const (
	IAMRiskLow      IAMRiskTier = "low"
	IAMRiskMedium   IAMRiskTier = "medium"
	IAMRiskHigh     IAMRiskTier = "high"
	IAMRiskCritical IAMRiskTier = "critical"
)

// IAMRole represents a Zero-Trust RBAC/ABAC role in the enterprise directory
type IAMRole struct {
	ID           string      `json:"id"`
	WorkspaceID  string      `json:"workspace_id"`
	Code         string      `json:"code"`
	Name         string      `json:"name"`
	Description  string      `json:"description,omitempty"`
	RiskTier     IAMRiskTier `json:"risk_tier"`
	RequiresMFA  bool        `json:"requires_mfa"`
	MaxSessionHr int         `json:"max_session_hr"`
	Owner        string      `json:"owner,omitempty"`
	GrantCount   int         `json:"grant_count"`
	CreatedAt    time.Time   `json:"created_at"`
	UpdatedAt    time.Time   `json:"updated_at"`
}

// CreateIAMRoleRequest creates a new IAM role
type CreateIAMRoleRequest struct {
	WorkspaceID  string      `json:"workspace_id"`
	Name         string      `json:"name"`
	Description  string      `json:"description,omitempty"`
	RiskTier     IAMRiskTier `json:"risk_tier,omitempty"`
	RequiresMFA  *bool       `json:"requires_mfa,omitempty"`
	MaxSessionHr int         `json:"max_session_hr"`
	Owner        string      `json:"owner,omitempty"`
}

// Validate checks CreateIAMRoleRequest fields
func (r *CreateIAMRoleRequest) Validate() error {
	if strings.TrimSpace(r.Name) == "" {
		return errors.New("role name is required")
	}
	return nil
}

// UpdateIAMRoleRequest updates an IAM role's metadata or controls
type UpdateIAMRoleRequest struct {
	Name         *string      `json:"name,omitempty"`
	Description  *string      `json:"description,omitempty"`
	RiskTier     *IAMRiskTier `json:"risk_tier,omitempty"`
	RequiresMFA  *bool        `json:"requires_mfa,omitempty"`
	MaxSessionHr *int         `json:"max_session_hr,omitempty"`
}

// IAMPolicyEffect represents whether a policy rule allows or denies an action
type IAMPolicyEffect string

const (
	IAMPolicyAllow IAMPolicyEffect = "allow"
	IAMPolicyDeny  IAMPolicyEffect = "deny"
)

// IAMPolicy defines a fine-grained least-privilege policy rule attached to a role
type IAMPolicy struct {
	ID          string          `json:"id"`
	WorkspaceID string          `json:"workspace_id"`
	RoleID      string          `json:"role_id"`
	Name        string          `json:"name"`
	Effect      IAMPolicyEffect `json:"effect"`
	Resource    string          `json:"resource"`
	Action      string          `json:"action"`
	Condition   string          `json:"condition,omitempty"`
	CreatedAt   time.Time       `json:"created_at"`
}

// CreateIAMPolicyRequest attaches a policy rule to an IAM role
type CreateIAMPolicyRequest struct {
	WorkspaceID string          `json:"workspace_id"`
	RoleID      string          `json:"role_id"`
	Name        string          `json:"name"`
	Effect      IAMPolicyEffect `json:"effect,omitempty"`
	Resource    string          `json:"resource"`
	Action      string          `json:"action"`
	Condition   string          `json:"condition,omitempty"`
}

// Validate checks CreateIAMPolicyRequest fields
func (r *CreateIAMPolicyRequest) Validate() error {
	if strings.TrimSpace(r.RoleID) == "" {
		return errors.New("role_id is required")
	}
	if strings.TrimSpace(r.Name) == "" {
		return errors.New("policy name is required")
	}
	if strings.TrimSpace(r.Resource) == "" || strings.TrimSpace(r.Action) == "" {
		return errors.New("resource and action are required")
	}
	return nil
}

// IAMGrantStatus represents the active/revoked/expired state of a role grant
type IAMGrantStatus string

const (
	IAMGrantActive  IAMGrantStatus = "active"
	IAMGrantRevoked IAMGrantStatus = "revoked"
	IAMGrantExpired IAMGrantStatus = "expired"
)

// IAMAccessGrant records a principal's assignment to an IAM role
type IAMAccessGrant struct {
	ID          string         `json:"id"`
	WorkspaceID string         `json:"workspace_id"`
	RoleID      string         `json:"role_id"`
	Principal   string         `json:"principal"`
	GrantedBy   string         `json:"granted_by"`
	Reason      string         `json:"reason,omitempty"`
	Status      IAMGrantStatus `json:"status"`
	ExpiresAt   *time.Time     `json:"expires_at,omitempty"`
	GrantedAt   time.Time      `json:"granted_at"`
	RevokedAt   *time.Time     `json:"revoked_at,omitempty"`
}

// GrantAccessRequest assigns an IAM role to a principal
type GrantAccessRequest struct {
	WorkspaceID string `json:"workspace_id"`
	RoleID      string `json:"role_id"`
	Principal   string `json:"principal"`
	GrantedBy   string `json:"granted_by"`
	Reason      string `json:"reason,omitempty"`
	TTLHours    int    `json:"ttl_hours,omitempty"`
}

// Validate checks GrantAccessRequest fields
func (r *GrantAccessRequest) Validate() error {
	if strings.TrimSpace(r.RoleID) == "" {
		return errors.New("role_id is required")
	}
	if strings.TrimSpace(r.Principal) == "" {
		return errors.New("principal is required")
	}
	return nil
}
