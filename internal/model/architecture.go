package model

import (
	"errors"
	"strings"
	"time"
)

var (
	_ = errors.New
	_ = strings.TrimSpace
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
