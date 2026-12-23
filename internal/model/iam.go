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

// IAMReviewStatus represents the decision state of a periodic access review
type IAMReviewStatus string

const (
	IAMReviewPending  IAMReviewStatus = "pending"
	IAMReviewApproved IAMReviewStatus = "approved"
	IAMReviewRevoked  IAMReviewStatus = "revoked"
)

// IAMAccessReview records a periodic certification review of an access grant
type IAMAccessReview struct {
	ID          string          `json:"id"`
	WorkspaceID string          `json:"workspace_id"`
	GrantID     string          `json:"grant_id"`
	Reviewer    string          `json:"reviewer"`
	Status      IAMReviewStatus `json:"status"`
	Notes       string          `json:"notes,omitempty"`
	ReviewedAt  *time.Time      `json:"reviewed_at,omitempty"`
	CreatedAt   time.Time       `json:"created_at"`
}

// CreateAccessReviewRequest initiates a certification review for a grant
type CreateAccessReviewRequest struct {
	WorkspaceID string `json:"workspace_id"`
	GrantID     string `json:"grant_id"`
	Reviewer    string `json:"reviewer"`
	Notes       string `json:"notes,omitempty"`
}

// Validate checks CreateAccessReviewRequest fields
func (r *CreateAccessReviewRequest) Validate() error {
	if strings.TrimSpace(r.GrantID) == "" {
		return errors.New("grant_id is required")
	}
	if strings.TrimSpace(r.Reviewer) == "" {
		return errors.New("reviewer is required")
	}
	return nil
}

// DecideAccessReviewRequest certifies or revokes a pending access review
type DecideAccessReviewRequest struct {
	Status IAMReviewStatus `json:"status"`
	Notes  string          `json:"notes,omitempty"`
}

// IAMSessionStatus represents the state of a privileged break-glass session
type IAMSessionStatus string

const (
	IAMSessionActive     IAMSessionStatus = "active"
	IAMSessionTerminated IAMSessionStatus = "terminated"
	IAMSessionExpired    IAMSessionStatus = "expired"
)

// IAMPrivilegedSession tracks a time-bound just-in-time (JIT) break-glass session
type IAMPrivilegedSession struct {
	ID            string           `json:"id"`
	WorkspaceID   string           `json:"workspace_id"`
	RoleID        string           `json:"role_id"`
	Principal     string           `json:"principal"`
	Justification string           `json:"justification"`
	TicketRef     string           `json:"ticket_ref,omitempty"`
	MFAVerified   bool             `json:"mfa_verified"`
	Status        IAMSessionStatus `json:"status"`
	StartedAt     time.Time        `json:"started_at"`
	ExpiresAt     time.Time        `json:"expires_at"`
	EndedAt       *time.Time       `json:"ended_at,omitempty"`
}

// StartPrivilegedSessionRequest starts a JIT break-glass privileged session
type StartPrivilegedSessionRequest struct {
	WorkspaceID   string `json:"workspace_id"`
	RoleID        string `json:"role_id"`
	Principal     string `json:"principal"`
	Justification string `json:"justification"`
	TicketRef     string `json:"ticket_ref,omitempty"`
	MFAVerified   bool   `json:"mfa_verified"`
	DurationMins  int    `json:"duration_mins"`
}

// Validate checks StartPrivilegedSessionRequest fields
func (r *StartPrivilegedSessionRequest) Validate() error {
	if strings.TrimSpace(r.RoleID) == "" {
		return errors.New("role_id is required")
	}
	if strings.TrimSpace(r.Principal) == "" {
		return errors.New("principal is required")
	}
	if strings.TrimSpace(r.Justification) == "" {
		return errors.New("justification is required")
	}
	return nil
}

// IAMRoleFilter filters IAM role listing queries
type IAMRoleFilter struct {
	WorkspaceID string
	RiskTier    string
	Search      string
	Limit       int
	Offset      int
}

// IAMAccessGrantFilter filters access grant queries
type IAMAccessGrantFilter struct {
	WorkspaceID string
	RoleID      string
	Principal   string
	Status      string
	Limit       int
	Offset      int
}

// IAMAccessReviewFilter filters access review queries
type IAMAccessReviewFilter struct {
	WorkspaceID string
	GrantID     string
	Status      string
	Limit       int
	Offset      int
}

// IAMPrivilegedSessionFilter filters privileged break-glass session queries
type IAMPrivilegedSessionFilter struct {
	WorkspaceID string
	RoleID      string
	Principal   string
	Status      string
	Limit       int
	Offset      int
}

// IAMAnalytics summarizes workspace Zero-Trust IAM posture, MFA enforcement, and access governance
type IAMAnalytics struct {
	WorkspaceID              string         `json:"workspace_id"`
	TotalRoles               int            `json:"total_roles"`
	MFAEnforcedRoles         int            `json:"mfa_enforced_roles"`
	MFACoveragePct           float64        `json:"mfa_coverage_pct"`
	TotalPolicies            int            `json:"total_policies"`
	ActiveGrants             int            `json:"active_grants"`
	RevokedGrants            int            `json:"revoked_grants"`
	PendingReviews           int            `json:"pending_reviews"`
	CompletedReviews         int            `json:"completed_reviews"`
	ReviewCompletionRatePct  float64        `json:"review_completion_rate_pct"`
	ActivePrivilegedSessions int            `json:"active_privileged_sessions"`
	TotalPrivilegedSessions  int            `json:"total_privileged_sessions"`
	RiskTierBreakdown        map[string]int `json:"risk_tier_breakdown"`
	ZeroTrustPostureScore    float64        `json:"zero_trust_posture_score"`
	EvaluatedAt              time.Time      `json:"evaluated_at"`
}
