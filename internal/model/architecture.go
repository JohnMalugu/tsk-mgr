package model

import (
	"errors"
	"strings"
	"time"
)

// Architecture domain constants (TOGAF / ITIL 4 Architecture Management)
const (
	ArchDomainBusiness    = "business"
	ArchDomainApplication = "application"
	ArchDomainData        = "data"
	ArchDomainTechnology  = "technology"
	ArchDomainSecurity    = "security"
	ArchDomainIntegration = "integration"
)

// Architecture blueprint lifecycle statuses
const (
	ArchBlueprintDraft      = "draft"
	ArchBlueprintInReview   = "in_review"
	ArchBlueprintApproved   = "approved"
	ArchBlueprintDeprecated = "deprecated"
	ArchBlueprintRetired    = "retired"
)

// IsValidArchDomain validates an architecture domain
func IsValidArchDomain(d string) bool {
	switch d {
	case ArchDomainBusiness, ArchDomainApplication, ArchDomainData,
		ArchDomainTechnology, ArchDomainSecurity, ArchDomainIntegration:
		return true
	default:
		return false
	}
}

// IsValidArchBlueprintStatus validates a blueprint lifecycle status
func IsValidArchBlueprintStatus(st string) bool {
	switch st {
	case ArchBlueprintDraft, ArchBlueprintInReview, ArchBlueprintApproved,
		ArchBlueprintDeprecated, ArchBlueprintRetired:
		return true
	default:
		return false
	}
}

// ArchitectureBlueprint represents an enterprise reference architecture or domain blueprint
type ArchitectureBlueprint struct {
	ID           string     `json:"id"`
	WorkspaceID  string     `json:"workspace_id"`
	Code         string     `json:"code"`
	Name         string     `json:"name"`
	Domain       string     `json:"domain"`
	Version      string     `json:"version"`
	Description  string     `json:"description,omitempty"`
	OwnerID      string     `json:"owner_id,omitempty"`
	Status       string     `json:"status"`
	NextReviewAt *time.Time `json:"next_review_at,omitempty"`
	CreatedAt    time.Time  `json:"created_at"`
	UpdatedAt    time.Time  `json:"updated_at"`
}

// ADR lifecycle status constants
const (
	ADRStatusProposed   = "proposed"
	ADRStatusAccepted   = "accepted"
	ADRStatusSuperseded = "superseded"
	ADRStatusDeprecated = "deprecated"
	ADRStatusRejected   = "rejected"
)

// ADR impact level constants
const (
	ADRImpactStrategic = "strategic"
	ADRImpactHigh      = "high"
	ADRImpactMedium    = "medium"
	ADRImpactLow       = "low"
)

// IsValidADRStatus validates an ADR lifecycle status
func IsValidADRStatus(st string) bool {
	switch st {
	case ADRStatusProposed, ADRStatusAccepted, ADRStatusSuperseded, ADRStatusDeprecated, ADRStatusRejected:
		return true
	default:
		return false
	}
}

// IsValidADRImpact validates an ADR impact level
func IsValidADRImpact(imp string) bool {
	switch imp {
	case ADRImpactStrategic, ADRImpactHigh, ADRImpactMedium, ADRImpactLow:
		return true
	default:
		return false
	}
}

// ArchitectureDecision represents a formal Architecture Decision Record (ADR)
type ArchitectureDecision struct {
	ID           string     `json:"id"`
	WorkspaceID  string     `json:"workspace_id"`
	BlueprintID  string     `json:"blueprint_id,omitempty"`
	ADRCode      string     `json:"adr_code"`
	Title        string     `json:"title"`
	Context      string     `json:"context"`
	Decision     string     `json:"decision"`
	Consequences string     `json:"consequences,omitempty"`
	Status       string     `json:"status"`
	ImpactLevel  string     `json:"impact_level"`
	AuthorID     string     `json:"author_id,omitempty"`
	ApproverID   string     `json:"approver_id,omitempty"`
	ApprovedAt   *time.Time `json:"approved_at,omitempty"`
	CreatedAt    time.Time  `json:"created_at"`
	UpdatedAt    time.Time  `json:"updated_at"`
}

// Technology Radar quadrant constants
const (
	TechQuadrantLanguagesFrameworks = "languages_frameworks"
	TechQuadrantPlatforms           = "platforms"
	TechQuadrantTools               = "tools"
	TechQuadrantTechniques          = "techniques"
	TechQuadrantDataManagement      = "data_management"
)

// Technology Radar adoption ring constants
const (
	TechRingAdopt  = "adopt"
	TechRingTrial  = "trial"
	TechRingAssess = "assess"
	TechRingHold   = "hold"
)

// IsValidTechQuadrant validates a technology radar quadrant
func IsValidTechQuadrant(q string) bool {
	switch q {
	case TechQuadrantLanguagesFrameworks, TechQuadrantPlatforms, TechQuadrantTools,
		TechQuadrantTechniques, TechQuadrantDataManagement:
		return true
	default:
		return false
	}
}

// IsValidTechRing validates a technology radar adoption ring
func IsValidTechRing(r string) bool {
	switch r {
	case TechRingAdopt, TechRingTrial, TechRingAssess, TechRingHold:
		return true
	default:
		return false
	}
}

// TechnologyStandard represents an evaluated or governed technology on the enterprise Tech Radar
type TechnologyStandard struct {
	ID          string     `json:"id"`
	WorkspaceID string     `json:"workspace_id"`
	Name        string     `json:"name"`
	Quadrant    string     `json:"quadrant"`
	Ring        string     `json:"ring"`
	Version     string     `json:"version,omitempty"`
	Rationale   string     `json:"rationale,omitempty"`
	OwnerID     string     `json:"owner_id,omitempty"`
	SunsetAt    *time.Time `json:"sunset_at,omitempty"`
	CreatedAt   time.Time  `json:"created_at"`
	UpdatedAt   time.Time  `json:"updated_at"`
}

// Architecture Review Board (ARB) review type constants
const (
	ArchReviewDesign          = "design_review"
	ArchReviewSecurity        = "security_review"
	ArchReviewCloudReadiness  = "cloud_readiness"
	ArchReviewComplianceGate  = "compliance_gate"
	ArchReviewExceptionReview = "exception_review"
)

// Architecture Review Board (ARB) outcome constants
const (
	ArchOutcomePending                = "pending"
	ArchOutcomeApproved               = "approved"
	ArchOutcomeApprovedWithConditions = "approved_with_conditions"
	ArchOutcomeChangesRequested       = "changes_requested"
	ArchOutcomeRejected               = "rejected"
)

// IsValidArchReviewType validates an ARB review type
func IsValidArchReviewType(rt string) bool {
	switch rt {
	case ArchReviewDesign, ArchReviewSecurity, ArchReviewCloudReadiness,
		ArchReviewComplianceGate, ArchReviewExceptionReview:
		return true
	default:
		return false
	}
}

// IsValidArchReviewOutcome validates an ARB review outcome
func IsValidArchReviewOutcome(o string) bool {
	switch o {
	case ArchOutcomePending, ArchOutcomeApproved, ArchOutcomeApprovedWithConditions,
		ArchOutcomeChangesRequested, ArchOutcomeRejected:
		return true
	default:
		return false
	}
}

// ArchitectureReview records an Architecture Review Board (ARB) governance gate review
type ArchitectureReview struct {
	ID          string     `json:"id"`
	WorkspaceID string     `json:"workspace_id"`
	BlueprintID string     `json:"blueprint_id,omitempty"`
	ReviewType  string     `json:"review_type"`
	Title       string     `json:"title"`
	ReviewerID  string     `json:"reviewer_id,omitempty"`
	Outcome     string     `json:"outcome"`
	RiskScore   int        `json:"risk_score"`
	Conditions  string     `json:"conditions,omitempty"`
	ReviewedAt  *time.Time `json:"reviewed_at,omitempty"`
	CreatedAt   time.Time  `json:"created_at"`
	UpdatedAt   time.Time  `json:"updated_at"`
}

// Request DTOs & Validation Rules

// CreateArchBlueprintRequest payload for registering an enterprise architecture blueprint
type CreateArchBlueprintRequest struct {
	WorkspaceID  string     `json:"workspace_id"`
	Code         string     `json:"code"`
	Name         string     `json:"name"`
	Domain       string     `json:"domain"`
	Version      string     `json:"version"`
	Description  string     `json:"description,omitempty"`
	OwnerID      string     `json:"owner_id,omitempty"`
	Status       string     `json:"status"`
	NextReviewAt *time.Time `json:"next_review_at,omitempty"`
}

func (r *CreateArchBlueprintRequest) Validate() error {
	if strings.TrimSpace(r.Name) == "" {
		return errors.New("name is required")
	}
	if r.Domain != "" && !IsValidArchDomain(r.Domain) {
		return errors.New("invalid domain")
	}
	if r.Status != "" && !IsValidArchBlueprintStatus(r.Status) {
		return errors.New("invalid status")
	}
	return nil
}

// UpdateArchBlueprintRequest payload for updating an architecture blueprint
type UpdateArchBlueprintRequest struct {
	Name         *string    `json:"name,omitempty"`
	Version      *string    `json:"version,omitempty"`
	Description  *string    `json:"description,omitempty"`
	OwnerID      *string    `json:"owner_id,omitempty"`
	Status       *string    `json:"status,omitempty"`
	NextReviewAt *time.Time `json:"next_review_at,omitempty"`
}

func (r *UpdateArchBlueprintRequest) Validate() error {
	if r.Name != nil && strings.TrimSpace(*r.Name) == "" {
		return errors.New("name cannot be empty")
	}
	if r.Status != nil && !IsValidArchBlueprintStatus(*r.Status) {
		return errors.New("invalid status")
	}
	return nil
}

// CreateArchDecisionRequest payload for authoring an Architecture Decision Record (ADR)
type CreateArchDecisionRequest struct {
	WorkspaceID  string `json:"workspace_id"`
	BlueprintID  string `json:"blueprint_id,omitempty"`
	ADRCode      string `json:"adr_code"`
	Title        string `json:"title"`
	Context      string `json:"context"`
	Decision     string `json:"decision"`
	Consequences string `json:"consequences,omitempty"`
	Status       string `json:"status"`
	ImpactLevel  string `json:"impact_level"`
	AuthorID     string `json:"author_id,omitempty"`
}

func (r *CreateArchDecisionRequest) Validate() error {
	if strings.TrimSpace(r.Title) == "" {
		return errors.New("title is required")
	}
	if strings.TrimSpace(r.Context) == "" {
		return errors.New("context is required")
	}
	if strings.TrimSpace(r.Decision) == "" {
		return errors.New("decision is required")
	}
	if r.Status != "" && !IsValidADRStatus(r.Status) {
		return errors.New("invalid status")
	}
	if r.ImpactLevel != "" && !IsValidADRImpact(r.ImpactLevel) {
		return errors.New("invalid impact_level")
	}
	return nil
}

// UpdateArchDecisionRequest payload for advancing an ADR's status or details
type UpdateArchDecisionRequest struct {
	Title        *string `json:"title,omitempty"`
	Context      *string `json:"context,omitempty"`
	Decision     *string `json:"decision,omitempty"`
	Consequences *string `json:"consequences,omitempty"`
	Status       *string `json:"status,omitempty"`
	ImpactLevel  *string `json:"impact_level,omitempty"`
	ApproverID   *string `json:"approver_id,omitempty"`
}

func (r *UpdateArchDecisionRequest) Validate() error {
	if r.Title != nil && strings.TrimSpace(*r.Title) == "" {
		return errors.New("title cannot be empty")
	}
	if r.Status != nil && !IsValidADRStatus(*r.Status) {
		return errors.New("invalid status")
	}
	if r.ImpactLevel != nil && !IsValidADRImpact(*r.ImpactLevel) {
		return errors.New("invalid impact_level")
	}
	return nil
}

// CreateTechStandardRequest payload for adding a technology to the enterprise Tech Radar
type CreateTechStandardRequest struct {
	WorkspaceID string     `json:"workspace_id"`
	Name        string     `json:"name"`
	Quadrant    string     `json:"quadrant"`
	Ring        string     `json:"ring"`
	Version     string     `json:"version,omitempty"`
	Rationale   string     `json:"rationale,omitempty"`
	OwnerID     string     `json:"owner_id,omitempty"`
	SunsetAt    *time.Time `json:"sunset_at,omitempty"`
}

func (r *CreateTechStandardRequest) Validate() error {
	if strings.TrimSpace(r.Name) == "" {
		return errors.New("name is required")
	}
	if r.Quadrant != "" && !IsValidTechQuadrant(r.Quadrant) {
		return errors.New("invalid quadrant")
	}
	if r.Ring != "" && !IsValidTechRing(r.Ring) {
		return errors.New("invalid ring")
	}
	return nil
}

// UpdateTechStandardRequest payload for moving a technology across radar rings or updating metadata
type UpdateTechStandardRequest struct {
	Ring      *string    `json:"ring,omitempty"`
	Version   *string    `json:"version,omitempty"`
	Rationale *string    `json:"rationale,omitempty"`
	OwnerID   *string    `json:"owner_id,omitempty"`
	SunsetAt  *time.Time `json:"sunset_at,omitempty"`
}

func (r *UpdateTechStandardRequest) Validate() error {
	if r.Ring != nil && !IsValidTechRing(*r.Ring) {
		return errors.New("invalid ring")
	}
	return nil
}

// CreateArchReviewRequest payload for scheduling or logging an ARB governance review
type CreateArchReviewRequest struct {
	WorkspaceID string `json:"workspace_id"`
	BlueprintID string `json:"blueprint_id,omitempty"`
	ReviewType  string `json:"review_type"`
	Title       string `json:"title"`
	ReviewerID  string `json:"reviewer_id,omitempty"`
	RiskScore   int    `json:"risk_score"`
	Conditions  string `json:"conditions,omitempty"`
}

func (r *CreateArchReviewRequest) Validate() error {
	if strings.TrimSpace(r.Title) == "" {
		return errors.New("title is required")
	}
	if r.ReviewType != "" && !IsValidArchReviewType(r.ReviewType) {
		return errors.New("invalid review_type")
	}
	if r.RiskScore < 0 || r.RiskScore > 100 {
		return errors.New("risk_score must be between 0 and 100")
	}
	return nil
}

// CompleteArchReviewRequest payload for recording the ARB review decision
type CompleteArchReviewRequest struct {
	Outcome    string `json:"outcome"`
	RiskScore  *int   `json:"risk_score,omitempty"`
	ReviewerID string `json:"reviewer_id,omitempty"`
	Conditions string `json:"conditions,omitempty"`
}

func (r *CompleteArchReviewRequest) Validate() error {
	if !IsValidArchReviewOutcome(r.Outcome) || r.Outcome == ArchOutcomePending {
		return errors.New("valid final outcome is required")
	}
	if r.RiskScore != nil && (*r.RiskScore < 0 || *r.RiskScore > 100) {
		return errors.New("risk_score must be between 0 and 100")
	}
	return nil
}

// Query Filters

// ArchBlueprintFilter defines query criteria for enterprise architecture blueprints
type ArchBlueprintFilter struct {
	WorkspaceID string
	Domain      string
	Status      string
	OwnerID     string
	Search      string
	Limit       int
	Offset      int
}

// ArchDecisionFilter defines query criteria for ADRs
type ArchDecisionFilter struct {
	WorkspaceID string
	BlueprintID string
	Status      string
	ImpactLevel string
	Search      string
	Limit       int
	Offset      int
}

// TechStandardFilter defines query criteria for Technology Radar entries
type TechStandardFilter struct {
	WorkspaceID string
	Quadrant    string
	Ring        string
	Search      string
	Limit       int
	Offset      int
}

// ArchReviewFilter defines query criteria for ARB reviews
type ArchReviewFilter struct {
	WorkspaceID string
	BlueprintID string
	ReviewType  string
	Outcome     string
	Limit       int
	Offset      int
}

// ArchitectureAnalytics represents executive Architecture Management & Governance KPIs
type ArchitectureAnalytics struct {
	TotalBlueprints         int            `json:"total_blueprints"`
	ApprovedBlueprints      int            `json:"approved_blueprints"`
	DeprecatedBlueprints    int            `json:"deprecated_blueprints"`
	TotalDecisions          int            `json:"total_decisions"`
	AcceptedDecisions       int            `json:"accepted_decisions"`
	ProposedDecisions       int            `json:"proposed_decisions"`
	TotalStandards          int            `json:"total_standards"`
	AdoptStandards          int            `json:"adopt_standards"`
	HoldStandards           int            `json:"hold_standards"`
	TotalReviews            int            `json:"total_reviews"`
	PendingReviews          int            `json:"pending_reviews"`
	ApprovedReviews         int            `json:"approved_reviews"`
	ReviewApprovalRate      float64        `json:"review_approval_rate"`
	AvgReviewRiskScore      float64        `json:"avg_review_risk_score"`
	DomainDistribution      map[string]int `json:"domain_distribution"`
	RingDistribution        map[string]int `json:"ring_distribution"`
	ArchitectureHealthIndex float64        `json:"architecture_health_index"`
}
