package model

import (
	"errors"
	"strings"
	"time"
)

// Service Design Package (SDP) type constants (ITIL 4 Service Design)
const (
	DesignTypeNewService          = "new_service"
	DesignTypeMajorUpgrade        = "major_upgrade"
	DesignTypeCloudMigration      = "cloud_migration"
	DesignTypeRetirement          = "retirement"
	DesignTypePlatformIntegration = "platform_integration"
)

// Service tier criticality constants
const (
	DesignTier0MissionCritical  = "tier_0_mission_critical"
	DesignTier1BusinessCritical = "tier_1_business_critical"
	DesignTier2Important        = "tier_2_important"
	DesignTier3Standard         = "tier_3_standard"
)

// Service Design Package lifecycle statuses
const (
	DesignStatusDraft      = "draft"
	DesignStatusInDesign   = "in_design"
	DesignStatusPeerReview = "peer_review"
	DesignStatusApproved   = "approved"
	DesignStatusHandedOver = "handed_over"
	DesignStatusArchived   = "archived"
)

// IsValidDesignType validates an SDP type
func IsValidDesignType(dt string) bool {
	switch dt {
	case DesignTypeNewService, DesignTypeMajorUpgrade, DesignTypeCloudMigration,
		DesignTypeRetirement, DesignTypePlatformIntegration:
		return true
	default:
		return false
	}
}

// IsValidDesignTier validates a service tier
func IsValidDesignTier(t string) bool {
	switch t {
	case DesignTier0MissionCritical, DesignTier1BusinessCritical, DesignTier2Important, DesignTier3Standard:
		return true
	default:
		return false
	}
}

// IsValidDesignStatus validates an SDP lifecycle status
func IsValidDesignStatus(st string) bool {
	switch st {
	case DesignStatusDraft, DesignStatusInDesign, DesignStatusPeerReview,
		DesignStatusApproved, DesignStatusHandedOver, DesignStatusArchived:
		return true
	default:
		return false
	}
}

// ServiceDesignPackage represents an ITIL 4 Service Design Package (SDP)
type ServiceDesignPackage struct {
	ID            string     `json:"id"`
	WorkspaceID   string     `json:"workspace_id"`
	Code          string     `json:"code"`
	Name          string     `json:"name"`
	Description   string     `json:"description,omitempty"`
	PackageType   string     `json:"package_type"`
	ServiceTier   string     `json:"service_tier"`
	OwnerID       string     `json:"owner_id,omitempty"`
	Status        string     `json:"status"`
	TargetGoLive  *time.Time `json:"target_go_live,omitempty"`
	CreatedAt     time.Time  `json:"created_at"`
	UpdatedAt     time.Time  `json:"updated_at"`
}

// NFR category constants
const (
	NFRCategoryAvailability    = "availability"
	NFRCategoryPerformance     = "performance"
	NFRCategorySecurity        = "security"
	NFRCategoryScalability     = "scalability"
	NFRCategoryMaintainability = "maintainability"
	NFRCategoryUsability       = "usability"
	NFRCategoryCompliance      = "compliance"
)

// NFR priority constants (MoSCoW)
const (
	NFRPriorityMustHave   = "must_have"
	NFRPriorityShouldHave = "should_have"
	NFRPriorityCouldHave  = "could_have"
)

// NFR verification status constants
const (
	NFRStatusDraft    = "draft"
	NFRStatusInReview = "in_review"
	NFRStatusVerified = "verified"
	NFRStatusWaived   = "waived"
	NFRStatusFailed   = "failed"
)

// IsValidNFRCategory validates an NFR category
func IsValidNFRCategory(cat string) bool {
	switch cat {
	case NFRCategoryAvailability, NFRCategoryPerformance, NFRCategorySecurity,
		NFRCategoryScalability, NFRCategoryMaintainability, NFRCategoryUsability, NFRCategoryCompliance:
		return true
	default:
		return false
	}
}

// IsValidNFRPriority validates an NFR priority
func IsValidNFRPriority(p string) bool {
	return p == NFRPriorityMustHave || p == NFRPriorityShouldHave || p == NFRPriorityCouldHave
}

// IsValidNFRStatus validates an NFR verification status
func IsValidNFRStatus(st string) bool {
	switch st {
	case NFRStatusDraft, NFRStatusInReview, NFRStatusVerified, NFRStatusWaived, NFRStatusFailed:
		return true
	default:
		return false
	}
}

// DesignRequirement represents a non-functional or operational requirement linked to an SDP
type DesignRequirement struct {
	ID                 string     `json:"id"`
	WorkspaceID        string     `json:"workspace_id"`
	PackageID          string     `json:"package_id"`
	Category           string     `json:"category"`
	Title              string     `json:"title"`
	AcceptanceCriteria string     `json:"acceptance_criteria"`
	Priority           string     `json:"priority"`
	Status             string     `json:"status"`
	VerifiedBy         string     `json:"verified_by,omitempty"`
	VerifiedAt         *time.Time `json:"verified_at,omitempty"`
	CreatedAt          time.Time  `json:"created_at"`
	UpdatedAt          time.Time  `json:"updated_at"`
}

// Operational Readiness Review (ORR) check area constants
const (
	ORRAreaMonitoringAlerting = "monitoring_alerting"
	ORRAreaRunbooksKB         = "runbooks_kb"
	ORRAreaBackupDR           = "backup_dr"
	ORRAreaSecuritySignoff    = "security_signoff"
	ORRAreaCapacityTested     = "capacity_tested"
	ORRAreaSupportTrained     = "support_trained"
	ORRAreaRollbackVerified   = "rollback_verified"
)

// ORR check status constants
const (
	ORRStatusPending       = "pending"
	ORRStatusPassed        = "passed"
	ORRStatusFailed        = "failed"
	ORRStatusNotApplicable = "not_applicable"
)

// IsValidORRArea validates an ORR check area
func IsValidORRArea(area string) bool {
	switch area {
	case ORRAreaMonitoringAlerting, ORRAreaRunbooksKB, ORRAreaBackupDR, ORRAreaSecuritySignoff,
		ORRAreaCapacityTested, ORRAreaSupportTrained, ORRAreaRollbackVerified:
		return true
	default:
		return false
	}
}

// IsValidORRStatus validates an ORR check status
func IsValidORRStatus(st string) bool {
	switch st {
	case ORRStatusPending, ORRStatusPassed, ORRStatusFailed, ORRStatusNotApplicable:
		return true
	default:
		return false
	}
}

// OperationalReadinessCheck represents a pre-production operational readiness gate item
type OperationalReadinessCheck struct {
	ID          string     `json:"id"`
	WorkspaceID string     `json:"workspace_id"`
	PackageID   string     `json:"package_id"`
	CheckArea   string     `json:"check_area"`
	Title       string     `json:"title"`
	OwnerID     string     `json:"owner_id,omitempty"`
	Status      string     `json:"status"`
	EvidenceURL string     `json:"evidence_url,omitempty"`
	Notes       string     `json:"notes,omitempty"`
	CheckedAt   *time.Time `json:"checked_at,omitempty"`
	CreatedAt   time.Time  `json:"created_at"`
	UpdatedAt   time.Time  `json:"updated_at"`
}

// Request DTOs & Validation Rules

// CreateDesignPackageRequest payload for creating an ITIL 4 Service Design Package (SDP)
type CreateDesignPackageRequest struct {
	WorkspaceID  string     `json:"workspace_id"`
	Code         string     `json:"code"`
	Name         string     `json:"name"`
	Description  string     `json:"description,omitempty"`
	PackageType  string     `json:"package_type"`
	ServiceTier  string     `json:"service_tier"`
	OwnerID      string     `json:"owner_id,omitempty"`
	Status       string     `json:"status"`
	TargetGoLive *time.Time `json:"target_go_live,omitempty"`
}

func (r *CreateDesignPackageRequest) Validate() error {
	if strings.TrimSpace(r.Name) == "" {
		return errors.New("name is required")
	}
	if r.PackageType != "" && !IsValidDesignType(r.PackageType) {
		return errors.New("invalid package_type")
	}
	if r.ServiceTier != "" && !IsValidDesignTier(r.ServiceTier) {
		return errors.New("invalid service_tier")
	}
	if r.Status != "" && !IsValidDesignStatus(r.Status) {
		return errors.New("invalid status")
	}
	return nil
}

// UpdateDesignPackageRequest payload for updating an SDP
type UpdateDesignPackageRequest struct {
	Name         *string    `json:"name,omitempty"`
	Description  *string    `json:"description,omitempty"`
	ServiceTier  *string    `json:"service_tier,omitempty"`
	OwnerID      *string    `json:"owner_id,omitempty"`
	Status       *string    `json:"status,omitempty"`
	TargetGoLive *time.Time `json:"target_go_live,omitempty"`
}

func (r *UpdateDesignPackageRequest) Validate() error {
	if r.Name != nil && strings.TrimSpace(*r.Name) == "" {
		return errors.New("name cannot be empty")
	}
	if r.ServiceTier != nil && !IsValidDesignTier(*r.ServiceTier) {
		return errors.New("invalid service_tier")
	}
	if r.Status != nil && !IsValidDesignStatus(*r.Status) {
		return errors.New("invalid status")
	}
	return nil
}

// CreateDesignRequirementRequest payload for adding an NFR to an SDP
type CreateDesignRequirementRequest struct {
	WorkspaceID        string `json:"workspace_id"`
	PackageID          string `json:"package_id"`
	Category           string `json:"category"`
	Title              string `json:"title"`
	AcceptanceCriteria string `json:"acceptance_criteria"`
	Priority           string `json:"priority"`
}

func (r *CreateDesignRequirementRequest) Validate() error {
	if strings.TrimSpace(r.PackageID) == "" {
		return errors.New("package_id is required")
	}
	if strings.TrimSpace(r.Title) == "" {
		return errors.New("title is required")
	}
	if strings.TrimSpace(r.AcceptanceCriteria) == "" {
		return errors.New("acceptance_criteria is required")
	}
	if r.Category != "" && !IsValidNFRCategory(r.Category) {
		return errors.New("invalid category")
	}
	if r.Priority != "" && !IsValidNFRPriority(r.Priority) {
		return errors.New("invalid priority")
	}
	return nil
}

// UpdateDesignRequirementRequest payload for updating or verifying an NFR
type UpdateDesignRequirementRequest struct {
	Title              *string `json:"title,omitempty"`
	AcceptanceCriteria *string `json:"acceptance_criteria,omitempty"`
	Priority           *string `json:"priority,omitempty"`
	Status             *string `json:"status,omitempty"`
	VerifiedBy         *string `json:"verified_by,omitempty"`
}

func (r *UpdateDesignRequirementRequest) Validate() error {
	if r.Title != nil && strings.TrimSpace(*r.Title) == "" {
		return errors.New("title cannot be empty")
	}
	if r.Priority != nil && !IsValidNFRPriority(*r.Priority) {
		return errors.New("invalid priority")
	}
	if r.Status != nil && !IsValidNFRStatus(*r.Status) {
		return errors.New("invalid status")
	}
	return nil
}

// CreateORRCheckRequest payload for creating an Operational Readiness Review check
type CreateORRCheckRequest struct {
	WorkspaceID string `json:"workspace_id"`
	PackageID   string `json:"package_id"`
	CheckArea   string `json:"check_area"`
	Title       string `json:"title"`
	OwnerID     string `json:"owner_id,omitempty"`
	EvidenceURL string `json:"evidence_url,omitempty"`
	Notes       string `json:"notes,omitempty"`
}

func (r *CreateORRCheckRequest) Validate() error {
	if strings.TrimSpace(r.PackageID) == "" {
		return errors.New("package_id is required")
	}
	if strings.TrimSpace(r.Title) == "" {
		return errors.New("title is required")
	}
	if r.CheckArea != "" && !IsValidORRArea(r.CheckArea) {
		return errors.New("invalid check_area")
	}
	return nil
}

// UpdateORRCheckRequest payload for evaluating or updating an ORR check
type UpdateORRCheckRequest struct {
	Status      *string `json:"status,omitempty"`
	OwnerID     *string `json:"owner_id,omitempty"`
	EvidenceURL *string `json:"evidence_url,omitempty"`
	Notes       *string `json:"notes,omitempty"`
}

func (r *UpdateORRCheckRequest) Validate() error {
	if r.Status != nil && !IsValidORRStatus(*r.Status) {
		return errors.New("invalid status")
	}
	return nil
}

// Query Filters

// DesignPackageFilter defines query criteria for Service Design Packages
type DesignPackageFilter struct {
	WorkspaceID string
	PackageType string
	ServiceTier string
	Status      string
	Search      string
	Limit       int
	Offset      int
}

// DesignRequirementFilter defines query criteria for NFR requirements
type DesignRequirementFilter struct {
	WorkspaceID string
	PackageID   string
	Category    string
	Priority    string
	Status      string
	Limit       int
	Offset      int
}

// ORRCheckFilter defines query criteria for Operational Readiness checks
type ORRCheckFilter struct {
	WorkspaceID string
	PackageID   string
	CheckArea   string
	Status      string
	Limit       int
	Offset      int
}

// DesignAnalytics represents executive Service Design & Operational Readiness posture KPIs
type DesignAnalytics struct {
	TotalPackages              int            `json:"total_packages"`
	ApprovedPackages           int            `json:"approved_packages"`
	HandedOverPackages         int            `json:"handed_over_packages"`
	TotalRequirements          int            `json:"total_requirements"`
	VerifiedRequirements       int            `json:"verified_requirements"`
	FailedRequirements         int            `json:"failed_requirements"`
	NFRVerificationRate        float64        `json:"nfr_verification_rate"`
	TotalORRChecks             int            `json:"total_orr_checks"`
	PassedORRChecks            int            `json:"passed_orr_checks"`
	FailedORRChecks            int            `json:"failed_orr_checks"`
	ORRPassRate                float64        `json:"orr_pass_rate"`
	TierDistribution           map[string]int `json:"tier_distribution"`
	NFRCategoryDistribution    map[string]int `json:"nfr_category_distribution"`
	ServiceDesignReadinessIndex float64       `json:"service_design_readiness_index"`
}
