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

// Request DTOs and validation rules for Business Relationship Management API

// CreateBRMAccountRequest payload for registering a business account or stakeholder organization
type CreateBRMAccountRequest struct {
	WorkspaceID      string  `json:"workspace_id"`
	AccountCode      string  `json:"account_code"`
	Name             string  `json:"name"`
	AccountType      string  `json:"account_type"`
	Tier             string  `json:"tier"`
	ExecutiveSponsor string  `json:"executive_sponsor,omitempty"`
	BRMOwnerID       string  `json:"brm_owner_id,omitempty"`
	HealthStatus     string  `json:"health_status"`
	AnnualValue      float64 `json:"annual_value"`
}

func (r *CreateBRMAccountRequest) Validate() error {
	if strings.TrimSpace(r.Name) == "" {
		return errors.New("name is required")
	}
	if r.AccountType != "" && !IsValidBRMAccountType(r.AccountType) {
		return errors.New("invalid account_type")
	}
	if r.Tier != "" && !IsValidBRMTier(r.Tier) {
		return errors.New("invalid tier")
	}
	if r.HealthStatus != "" && !IsValidBRMHealth(r.HealthStatus) {
		return errors.New("invalid health_status")
	}
	if r.AnnualValue < 0 {
		return errors.New("annual_value cannot be negative")
	}
	return nil
}

// UpdateBRMAccountRequest payload for updating a business account
type UpdateBRMAccountRequest struct {
	Name             *string  `json:"name,omitempty"`
	Tier             *string  `json:"tier,omitempty"`
	ExecutiveSponsor *string  `json:"executive_sponsor,omitempty"`
	BRMOwnerID       *string  `json:"brm_owner_id,omitempty"`
	HealthStatus     *string  `json:"health_status,omitempty"`
	AnnualValue      *float64 `json:"annual_value,omitempty"`
}

func (r *UpdateBRMAccountRequest) Validate() error {
	if r.Name != nil && strings.TrimSpace(*r.Name) == "" {
		return errors.New("name cannot be empty")
	}
	if r.Tier != nil && !IsValidBRMTier(*r.Tier) {
		return errors.New("invalid tier")
	}
	if r.HealthStatus != nil && !IsValidBRMHealth(*r.HealthStatus) {
		return errors.New("invalid health_status")
	}
	if r.AnnualValue != nil && *r.AnnualValue < 0 {
		return errors.New("annual_value cannot be negative")
	}
	return nil
}

// CreateBRMStakeholderRequest payload for registering a stakeholder contact
type CreateBRMStakeholderRequest struct {
	WorkspaceID    string `json:"workspace_id"`
	AccountID      string `json:"account_id"`
	FullName       string `json:"full_name"`
	Email          string `json:"email"`
	RoleTitle      string `json:"role_title,omitempty"`
	InfluenceLevel string `json:"influence_level"`
	Sentiment      string `json:"sentiment"`
}

func (r *CreateBRMStakeholderRequest) Validate() error {
	if strings.TrimSpace(r.AccountID) == "" {
		return errors.New("account_id is required")
	}
	if strings.TrimSpace(r.FullName) == "" {
		return errors.New("full_name is required")
	}
	if strings.TrimSpace(r.Email) == "" {
		return errors.New("email is required")
	}
	if r.InfluenceLevel != "" && !IsValidBRMInfluence(r.InfluenceLevel) {
		return errors.New("invalid influence_level")
	}
	if r.Sentiment != "" && !IsValidBRMSentiment(r.Sentiment) {
		return errors.New("invalid sentiment")
	}
	return nil
}

// UpdateBRMStakeholderRequest payload for updating stakeholder sentiment or role
type UpdateBRMStakeholderRequest struct {
	RoleTitle      *string `json:"role_title,omitempty"`
	InfluenceLevel *string `json:"influence_level,omitempty"`
	Sentiment      *string `json:"sentiment,omitempty"`
}

func (r *UpdateBRMStakeholderRequest) Validate() error {
	if r.InfluenceLevel != nil && !IsValidBRMInfluence(*r.InfluenceLevel) {
		return errors.New("invalid influence_level")
	}
	if r.Sentiment != nil && !IsValidBRMSentiment(*r.Sentiment) {
		return errors.New("invalid sentiment")
	}
	return nil
}

// LogBRMEngagementRequest payload for recording a QBR or stakeholder engagement
type LogBRMEngagementRequest struct {
	WorkspaceID        string     `json:"workspace_id"`
	AccountID          string     `json:"account_id"`
	EngagementType     string     `json:"engagement_type"`
	Title              string     `json:"title"`
	Summary            string     `json:"summary,omitempty"`
	ConductedBy        string     `json:"conducted_by"`
	ConductedAt        *time.Time `json:"conducted_at,omitempty"`
	SatisfactionRating int        `json:"satisfaction_rating"`
	ActionItems        string     `json:"action_items,omitempty"`
}

func (r *LogBRMEngagementRequest) Validate() error {
	if strings.TrimSpace(r.AccountID) == "" {
		return errors.New("account_id is required")
	}
	if strings.TrimSpace(r.Title) == "" {
		return errors.New("title is required")
	}
	if r.EngagementType != "" && !IsValidBRMEngagementType(r.EngagementType) {
		return errors.New("invalid engagement_type")
	}
	if r.SatisfactionRating < 1 || r.SatisfactionRating > 5 {
		return errors.New("satisfaction_rating must be between 1 and 5")
	}
	return nil
}

// CreateBRMCommitmentRequest payload for creating a stakeholder commitment or improvement action
type CreateBRMCommitmentRequest struct {
	WorkspaceID  string     `json:"workspace_id"`
	AccountID    string     `json:"account_id"`
	EngagementID string     `json:"engagement_id,omitempty"`
	Title        string     `json:"title"`
	Description  string     `json:"description,omitempty"`
	OwnerID      string     `json:"owner_id,omitempty"`
	Priority     string     `json:"priority"`
	DueDate      *time.Time `json:"due_date,omitempty"`
}

func (r *CreateBRMCommitmentRequest) Validate() error {
	if strings.TrimSpace(r.AccountID) == "" {
		return errors.New("account_id is required")
	}
	if strings.TrimSpace(r.Title) == "" {
		return errors.New("title is required")
	}
	if r.Priority != "" && !IsValidBRMPriority(r.Priority) {
		return errors.New("invalid priority")
	}
	return nil
}

// UpdateBRMCommitmentRequest payload for advancing a commitment's status or priority
type UpdateBRMCommitmentRequest struct {
	Status      *string    `json:"status,omitempty"`
	Priority    *string    `json:"priority,omitempty"`
	OwnerID     *string    `json:"owner_id,omitempty"`
	Description *string    `json:"description,omitempty"`
	DueDate     *time.Time `json:"due_date,omitempty"`
}

func (r *UpdateBRMCommitmentRequest) Validate() error {
	if r.Status != nil && !IsValidBRMCommitmentStatus(*r.Status) {
		return errors.New("invalid status")
	}
	if r.Priority != nil && !IsValidBRMPriority(*r.Priority) {
		return errors.New("invalid priority")
	}
	return nil
}

// Query filters and executive BRM posture analytics models

// BRMAccountFilter defines query criteria for business accounts
type BRMAccountFilter struct {
	WorkspaceID  string
	AccountType  string
	Tier         string
	HealthStatus string
	BRMOwnerID   string
	Search       string
	Limit        int
	Offset       int
}

// BRMStakeholderFilter defines query criteria for stakeholder contacts
type BRMStakeholderFilter struct {
	WorkspaceID    string
	AccountID      string
	InfluenceLevel string
	Sentiment      string
	Search         string
	Limit          int
	Offset         int
}

// BRMEngagementFilter defines query criteria for stakeholder engagements and QBRs
type BRMEngagementFilter struct {
	WorkspaceID    string
	AccountID      string
	EngagementType string
	Limit          int
	Offset         int
}

// BRMCommitmentFilter defines query criteria for relationship commitments
type BRMCommitmentFilter struct {
	WorkspaceID  string
	AccountID    string
	EngagementID string
	Priority     string
	Status       string
	OwnerID      string
	Limit        int
	Offset       int
}

// RelationshipAnalytics represents executive BRM posture, stakeholder sentiment, and commitment fulfillment KPIs
type RelationshipAnalytics struct {
	TotalAccounts             int            `json:"total_accounts"`
	StrategicAccounts         int            `json:"strategic_accounts"`
	AtRiskAccounts            int            `json:"at_risk_accounts"`
	CriticalAccounts          int            `json:"critical_accounts"`
	TotalStakeholders         int            `json:"total_stakeholders"`
	PromoterStakeholders      int            `json:"promoter_stakeholders"`
	DetractorStakeholders     int            `json:"detractor_stakeholders"`
	TotalEngagements          int            `json:"total_engagements"`
	AvgEngagementRating       float64        `json:"avg_engagement_rating"`
	OpenCommitments           int            `json:"open_commitments"`
	FulfilledCommitments      int            `json:"fulfilled_commitments"`
	CommitmentFulfillmentRate float64        `json:"commitment_fulfillment_rate"`
	TierDistribution          map[string]int `json:"tier_distribution"`
	HealthDistribution        map[string]int `json:"health_distribution"`
	BRMHealthIndex            float64        `json:"brm_health_index"`
}
