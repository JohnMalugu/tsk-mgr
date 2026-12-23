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
