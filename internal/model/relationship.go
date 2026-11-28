package model

import (
	"errors"
	"strings"
	"time"
)

var (
	_ = errors.New
	_ = strings.TrimSpace
	_ = time.Now
)

// BRM account type constants
const (
	BRMAccountTypeInternalBU       = "internal_bu"
	BRMAccountTypeEnterpriseClient = "enterprise_client"
	BRMAccountTypeStrategicPartner = "strategic_partner"
	BRMAccountTypeRegulatoryBody   = "regulatory_body"
)

// BRM account tier constants
const (
	BRMTierStrategic = "strategic"
	BRMTierKey       = "key"
	BRMTierStandard  = "standard"
)

// BRM account health status constants
const (
	BRMHealthHealthy  = "healthy"
	BRMHealthAtRisk   = "at_risk"
	BRMHealthCritical = "critical"
)

// IsValidBRMAccountType validates business account type
func IsValidBRMAccountType(at string) bool {
	switch at {
	case BRMAccountTypeInternalBU, BRMAccountTypeEnterpriseClient, BRMAccountTypeStrategicPartner, BRMAccountTypeRegulatoryBody:
		return true
	default:
		return false
	}
}

// IsValidBRMTier validates account tier
func IsValidBRMTier(tier string) bool {
	switch tier {
	case BRMTierStrategic, BRMTierKey, BRMTierStandard:
		return true
	default:
		return false
	}
}

// IsValidBRMHealth validates account health status
func IsValidBRMHealth(h string) bool {
	switch h {
	case BRMHealthHealthy, BRMHealthAtRisk, BRMHealthCritical:
		return true
	default:
		return false
	}
}

// RelationshipAccount represents an internal business unit, enterprise client, or strategic partner
type RelationshipAccount struct {
	ID               string    `json:"id"`
	WorkspaceID      string    `json:"workspace_id"`
	AccountCode      string    `json:"account_code"`
	Name             string    `json:"name"`
	AccountType      string    `json:"account_type"`
	Tier             string    `json:"tier"`
	ExecutiveSponsor string    `json:"executive_sponsor,omitempty"`
	BRMOwnerID       string    `json:"brm_owner_id,omitempty"`
	HealthStatus     string    `json:"health_status"`
	AnnualValue      float64   `json:"annual_value"`
	CreatedAt        time.Time `json:"created_at"`
	UpdatedAt        time.Time `json:"updated_at"`
}

// BRM stakeholder influence levels
const (
	BRMInfluenceExecutive     = "executive"
	BRMInfluenceDecisionMaker = "decision_maker"
	BRMInfluenceInfluencer    = "influencer"
	BRMInfluenceEndUser       = "end_user"
)

// BRM stakeholder sentiment ratings
const (
	BRMSentimentPromoter  = "promoter"
	BRMSentimentNeutral   = "neutral"
	BRMSentimentDetractor = "detractor"
)

// IsValidBRMInfluence validates stakeholder influence level
func IsValidBRMInfluence(lvl string) bool {
	switch lvl {
	case BRMInfluenceExecutive, BRMInfluenceDecisionMaker, BRMInfluenceInfluencer, BRMInfluenceEndUser:
		return true
	default:
		return false
	}
}

// IsValidBRMSentiment validates stakeholder sentiment
func IsValidBRMSentiment(s string) bool {
	switch s {
	case BRMSentimentPromoter, BRMSentimentNeutral, BRMSentimentDetractor:
		return true
	default:
		return false
	}
}

// RelationshipStakeholder represents a key business stakeholder contact for an account
type RelationshipStakeholder struct {
	ID             string     `json:"id"`
	WorkspaceID    string     `json:"workspace_id"`
	AccountID      string     `json:"account_id"`
	FullName       string     `json:"full_name"`
	Email          string     `json:"email"`
	RoleTitle      string     `json:"role_title,omitempty"`
	InfluenceLevel string     `json:"influence_level"`
	Sentiment      string     `json:"sentiment"`
	LastEngagedAt  *time.Time `json:"last_engaged_at,omitempty"`
	CreatedAt      time.Time  `json:"created_at"`
	UpdatedAt      time.Time  `json:"updated_at"`
}

// BRM engagement type constants
const (
	BRMEngagementQBR               = "qbr"
	BRMEngagementSteeringCommittee = "steering_committee"
	BRMEngagementEscalationReview  = "escalation_review"
	BRMEngagementRoadmapAlignment  = "roadmap_alignment"
	BRMEngagementExecutiveBriefing = "executive_briefing"
)

// IsValidBRMEngagementType validates engagement type
func IsValidBRMEngagementType(et string) bool {
	switch et {
	case BRMEngagementQBR, BRMEngagementSteeringCommittee, BRMEngagementEscalationReview,
		BRMEngagementRoadmapAlignment, BRMEngagementExecutiveBriefing:
		return true
	default:
		return false
	}
}

// RelationshipEngagement logs a formal QBR, steering review, or executive briefing with an account
type RelationshipEngagement struct {
	ID                 string    `json:"id"`
	WorkspaceID        string    `json:"workspace_id"`
	AccountID          string    `json:"account_id"`
	EngagementType     string    `json:"engagement_type"`
	Title              string    `json:"title"`
	Summary            string    `json:"summary,omitempty"`
	ConductedBy        string    `json:"conducted_by"`
	ConductedAt        time.Time `json:"conducted_at"`
	SatisfactionRating int       `json:"satisfaction_rating"`
	ActionItems        string    `json:"action_items,omitempty"`
	CreatedAt          time.Time `json:"created_at"`
}

// BRM commitment priority constants
const (
	BRMPriorityCritical = "critical"
	BRMPriorityHigh     = "high"
	BRMPriorityMedium   = "medium"
	BRMPriorityLow      = "low"
)

// BRM commitment lifecycle statuses
const (
	BRMCommitmentOpen       = "open"
	BRMCommitmentInProgress = "in_progress"
	BRMCommitmentFulfilled  = "fulfilled"
	BRMCommitmentAtRisk     = "at_risk"
	BRMCommitmentCancelled  = "cancelled"
)

// IsValidBRMPriority validates commitment priority
func IsValidBRMPriority(p string) bool {
	switch p {
	case BRMPriorityCritical, BRMPriorityHigh, BRMPriorityMedium, BRMPriorityLow:
		return true
	default:
		return false
	}
}

// IsValidBRMCommitmentStatus validates commitment lifecycle status
func IsValidBRMCommitmentStatus(st string) bool {
	switch st {
	case BRMCommitmentOpen, BRMCommitmentInProgress, BRMCommitmentFulfilled, BRMCommitmentAtRisk, BRMCommitmentCancelled:
		return true
	default:
		return false
	}
}

// RelationshipCommitment tracks service improvement agreements and action commitments made to stakeholders
type RelationshipCommitment struct {
	ID           string     `json:"id"`
	WorkspaceID  string     `json:"workspace_id"`
	AccountID    string     `json:"account_id"`
	EngagementID string     `json:"engagement_id,omitempty"`
	Title        string     `json:"title"`
	Description  string     `json:"description,omitempty"`
	OwnerID      string     `json:"owner_id,omitempty"`
	Priority     string     `json:"priority"`
	Status       string     `json:"status"`
	DueDate      *time.Time `json:"due_date,omitempty"`
	FulfilledAt  *time.Time `json:"fulfilled_at,omitempty"`
	CreatedAt    time.Time  `json:"created_at"`
	UpdatedAt    time.Time  `json:"updated_at"`
}
