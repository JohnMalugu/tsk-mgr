package model

import (
	"errors"
	"strings"
	"time"
)

// Strategic pillar category constants (ITIL 4 Strategy Management)
const (
	StrategyCategoryGrowth                = "growth"
	StrategyCategoryOperationalExcellence = "operational_excellence"
	StrategyCategoryDigitalTransformation = "digital_transformation"
	StrategyCategorySecurityResilience    = "security_resilience"
	StrategyCategorySustainability        = "sustainability"
	StrategyCategoryCustomerCentricity    = "customer_centricity"
)

// Strategic pillar lifecycle status constants
const (
	StrategyPillarDraft    = "draft"
	StrategyPillarActive   = "active"
	StrategyPillarPaused   = "paused"
	StrategyPillarAchieved = "achieved"
	StrategyPillarRetired  = "retired"
)

// IsValidStrategyCategory validates a strategic pillar category
func IsValidStrategyCategory(cat string) bool {
	switch cat {
	case StrategyCategoryGrowth, StrategyCategoryOperationalExcellence, StrategyCategoryDigitalTransformation,
		StrategyCategorySecurityResilience, StrategyCategorySustainability, StrategyCategoryCustomerCentricity:
		return true
	default:
		return false
	}
}

// IsValidStrategyPillarStatus validates a pillar lifecycle status
func IsValidStrategyPillarStatus(st string) bool {
	switch st {
	case StrategyPillarDraft, StrategyPillarActive, StrategyPillarPaused, StrategyPillarAchieved, StrategyPillarRetired:
		return true
	default:
		return false
	}
}

// StrategicPillar represents a multi-year enterprise strategic theme or executive pillar
type StrategicPillar struct {
	ID               string    `json:"id"`
	WorkspaceID      string    `json:"workspace_id"`
	Code             string    `json:"code"`
	Name             string    `json:"name"`
	Description      string    `json:"description,omitempty"`
	Category         string    `json:"category"`
	Horizon          string    `json:"horizon"`
	ExecutiveSponsor string    `json:"executive_sponsor,omitempty"`
	OwnerID          string    `json:"owner_id,omitempty"`
	BudgetAllocated  float64   `json:"budget_allocated"`
	Status           string    `json:"status"`
	CreatedAt        time.Time `json:"created_at"`
	UpdatedAt        time.Time `json:"updated_at"`
}

// Strategic objective status constants
const (
	StrategyObjNotStarted = "not_started"
	StrategyObjOnTrack    = "on_track"
	StrategyObjAtRisk     = "at_risk"
	StrategyObjBehind     = "behind"
	StrategyObjCompleted  = "completed"
	StrategyObjCancelled  = "cancelled"
)

// Strategic objective priority constants
const (
	StrategyPriorityCritical = "critical"
	StrategyPriorityHigh     = "high"
	StrategyPriorityMedium   = "medium"
	StrategyPriorityLow      = "low"
)

// Strategic initiative status constants
const (
	StrategyInitProposed   = "proposed"
	StrategyInitApproved   = "approved"
	StrategyInitInProgress = "in_progress"
	StrategyInitCompleted  = "completed"
	StrategyInitOnHold     = "on_hold"
	StrategyInitCancelled  = "cancelled"
)

// IsValidStrategyObjectiveStatus validates a strategic objective status
func IsValidStrategyObjectiveStatus(st string) bool {
	switch st {
	case StrategyObjNotStarted, StrategyObjOnTrack, StrategyObjAtRisk,
		StrategyObjBehind, StrategyObjCompleted, StrategyObjCancelled:
		return true
	default:
		return false
	}
}

// IsValidStrategyPriority validates a strategic priority
func IsValidStrategyPriority(p string) bool {
	switch p {
	case StrategyPriorityCritical, StrategyPriorityHigh, StrategyPriorityMedium, StrategyPriorityLow:
		return true
	default:
		return false
	}
}

// IsValidStrategyInitiativeStatus validates a strategic initiative status
func IsValidStrategyInitiativeStatus(st string) bool {
	switch st {
	case StrategyInitProposed, StrategyInitApproved, StrategyInitInProgress,
		StrategyInitCompleted, StrategyInitOnHold, StrategyInitCancelled:
		return true
	default:
		return false
	}
}

// StrategicObjective represents a measurable strategic goal aligned to a StrategicPillar
type StrategicObjective struct {
	ID          string     `json:"id"`
	WorkspaceID string     `json:"workspace_id"`
	PillarID    string     `json:"pillar_id"`
	Code        string     `json:"code"`
	Title       string     `json:"title"`
	Description string     `json:"description,omitempty"`
	OwnerID     string     `json:"owner_id,omitempty"`
	Timeframe   string     `json:"timeframe,omitempty"`
	Priority    string     `json:"priority"`
	ProgressPct float64    `json:"progress_pct"`
	Status      string     `json:"status"`
	TargetDate  *time.Time `json:"target_date,omitempty"`
	CompletedAt *time.Time `json:"completed_at,omitempty"`
	CreatedAt   time.Time  `json:"created_at"`
	UpdatedAt   time.Time  `json:"updated_at"`
}

// StrategicInitiative represents a funded execution program delivering a StrategicObjective
type StrategicInitiative struct {
	ID               string     `json:"id"`
	WorkspaceID      string     `json:"workspace_id"`
	ObjectiveID      string     `json:"objective_id"`
	Name             string     `json:"name"`
	Description      string     `json:"description,omitempty"`
	LeadID           string     `json:"lead_id,omitempty"`
	InvestmentAmount float64    `json:"investment_amount"`
	ExpectedROIPct   float64    `json:"expected_roi_pct"`
	Status           string     `json:"status"`
	StartDate        *time.Time `json:"start_date,omitempty"`
	TargetDate       *time.Time `json:"target_date,omitempty"`
	CreatedAt        time.Time  `json:"created_at"`
	UpdatedAt        time.Time  `json:"updated_at"`
}

// Request DTOs & Validation Rules

// CreateStrategicPillarRequest payload for creating a multi-year strategic pillar
type CreateStrategicPillarRequest struct {
	WorkspaceID      string  `json:"workspace_id"`
	Code             string  `json:"code"`
	Name             string  `json:"name"`
	Description      string  `json:"description,omitempty"`
	Category         string  `json:"category"`
	Horizon          string  `json:"horizon"`
	ExecutiveSponsor string  `json:"executive_sponsor,omitempty"`
	OwnerID          string  `json:"owner_id,omitempty"`
	BudgetAllocated  float64 `json:"budget_allocated"`
	Status           string  `json:"status"`
}

func (r *CreateStrategicPillarRequest) Validate() error {
	if strings.TrimSpace(r.Name) == "" {
		return errors.New("name is required")
	}
	if r.Category != "" && !IsValidStrategyCategory(r.Category) {
		return errors.New("invalid category")
	}
	if r.Status != "" && !IsValidStrategyPillarStatus(r.Status) {
		return errors.New("invalid status")
	}
	if r.BudgetAllocated < 0 {
		return errors.New("budget_allocated cannot be negative")
	}
	return nil
}

// UpdateStrategicPillarRequest payload for modifying a strategic pillar
type UpdateStrategicPillarRequest struct {
	Name             *string  `json:"name,omitempty"`
	Description      *string  `json:"description,omitempty"`
	Horizon          *string  `json:"horizon,omitempty"`
	ExecutiveSponsor *string  `json:"executive_sponsor,omitempty"`
	OwnerID          *string  `json:"owner_id,omitempty"`
	BudgetAllocated  *float64 `json:"budget_allocated,omitempty"`
	Status           *string  `json:"status,omitempty"`
}

func (r *UpdateStrategicPillarRequest) Validate() error {
	if r.Name != nil && strings.TrimSpace(*r.Name) == "" {
		return errors.New("name cannot be empty")
	}
	if r.Status != nil && !IsValidStrategyPillarStatus(*r.Status) {
		return errors.New("invalid status")
	}
	if r.BudgetAllocated != nil && *r.BudgetAllocated < 0 {
		return errors.New("budget_allocated cannot be negative")
	}
	return nil
}

// CreateStrategicObjectiveRequest payload for registering a strategic objective
type CreateStrategicObjectiveRequest struct {
	WorkspaceID string     `json:"workspace_id"`
	PillarID    string     `json:"pillar_id"`
	Code        string     `json:"code"`
	Title       string     `json:"title"`
	Description string     `json:"description,omitempty"`
	OwnerID     string     `json:"owner_id,omitempty"`
	Timeframe   string     `json:"timeframe,omitempty"`
	Priority    string     `json:"priority"`
	ProgressPct float64    `json:"progress_pct"`
	Status      string     `json:"status"`
	TargetDate  *time.Time `json:"target_date,omitempty"`
}

func (r *CreateStrategicObjectiveRequest) Validate() error {
	if strings.TrimSpace(r.PillarID) == "" {
		return errors.New("pillar_id is required")
	}
	if strings.TrimSpace(r.Title) == "" {
		return errors.New("title is required")
	}
	if r.Priority != "" && !IsValidStrategyPriority(r.Priority) {
		return errors.New("invalid priority")
	}
	if r.Status != "" && !IsValidStrategyObjectiveStatus(r.Status) {
		return errors.New("invalid status")
	}
	if r.ProgressPct < 0 || r.ProgressPct > 100 {
		return errors.New("progress_pct must be between 0 and 100")
	}
	return nil
}

// UpdateStrategicObjectiveRequest payload for updating objective progress or status
type UpdateStrategicObjectiveRequest struct {
	Title       *string    `json:"title,omitempty"`
	Description *string    `json:"description,omitempty"`
	OwnerID     *string    `json:"owner_id,omitempty"`
	Timeframe   *string    `json:"timeframe,omitempty"`
	Priority    *string    `json:"priority,omitempty"`
	ProgressPct *float64   `json:"progress_pct,omitempty"`
	Status      *string    `json:"status,omitempty"`
	TargetDate  *time.Time `json:"target_date,omitempty"`
}

func (r *UpdateStrategicObjectiveRequest) Validate() error {
	if r.Title != nil && strings.TrimSpace(*r.Title) == "" {
		return errors.New("title cannot be empty")
	}
	if r.Priority != nil && !IsValidStrategyPriority(*r.Priority) {
		return errors.New("invalid priority")
	}
	if r.Status != nil && !IsValidStrategyObjectiveStatus(*r.Status) {
		return errors.New("invalid status")
	}
	if r.ProgressPct != nil && (*r.ProgressPct < 0 || *r.ProgressPct > 100) {
		return errors.New("progress_pct must be between 0 and 100")
	}
	return nil
}

// CreateStrategicInitiativeRequest payload for registering a strategic investment initiative
type CreateStrategicInitiativeRequest struct {
	WorkspaceID      string     `json:"workspace_id"`
	ObjectiveID      string     `json:"objective_id"`
	Name             string     `json:"name"`
	Description      string     `json:"description,omitempty"`
	LeadID           string     `json:"lead_id,omitempty"`
	InvestmentAmount float64    `json:"investment_amount"`
	ExpectedROIPct   float64    `json:"expected_roi_pct"`
	Status           string     `json:"status"`
	StartDate        *time.Time `json:"start_date,omitempty"`
	TargetDate       *time.Time `json:"target_date,omitempty"`
}

func (r *CreateStrategicInitiativeRequest) Validate() error {
	if strings.TrimSpace(r.ObjectiveID) == "" {
		return errors.New("objective_id is required")
	}
	if strings.TrimSpace(r.Name) == "" {
		return errors.New("name is required")
	}
	if r.Status != "" && !IsValidStrategyInitiativeStatus(r.Status) {
		return errors.New("invalid status")
	}
	if r.InvestmentAmount < 0 {
		return errors.New("investment_amount cannot be negative")
	}
	return nil
}

// UpdateStrategicInitiativeRequest payload for advancing a strategic initiative
type UpdateStrategicInitiativeRequest struct {
	Name             *string    `json:"name,omitempty"`
	Description      *string    `json:"description,omitempty"`
	LeadID           *string    `json:"lead_id,omitempty"`
	InvestmentAmount *float64   `json:"investment_amount,omitempty"`
	ExpectedROIPct   *float64   `json:"expected_roi_pct,omitempty"`
	Status           *string    `json:"status,omitempty"`
	TargetDate       *time.Time `json:"target_date,omitempty"`
}

func (r *UpdateStrategicInitiativeRequest) Validate() error {
	if r.Name != nil && strings.TrimSpace(*r.Name) == "" {
		return errors.New("name cannot be empty")
	}
	if r.Status != nil && !IsValidStrategyInitiativeStatus(*r.Status) {
		return errors.New("invalid status")
	}
	if r.InvestmentAmount != nil && *r.InvestmentAmount < 0 {
		return errors.New("investment_amount cannot be negative")
	}
	return nil
}

// Query Filters

// StrategicPillarFilter defines query criteria for strategic pillars
type StrategicPillarFilter struct {
	WorkspaceID string
	Category    string
	Status      string
	Search      string
	Limit       int
	Offset      int
}

// StrategicObjectiveFilter defines query criteria for strategic objectives
type StrategicObjectiveFilter struct {
	WorkspaceID string
	PillarID    string
	Priority    string
	Status      string
	OwnerID     string
	Search      string
	Limit       int
	Offset      int
}

// StrategicInitiativeFilter defines query criteria for strategic initiatives
type StrategicInitiativeFilter struct {
	WorkspaceID string
	ObjectiveID string
	Status      string
	LeadID      string
	Search      string
	Limit       int
	Offset      int
}

// StrategyAnalytics represents executive Strategy Management execution posture KPIs
type StrategyAnalytics struct {
	TotalPillars            int            `json:"total_pillars"`
	ActivePillars           int            `json:"active_pillars"`
	TotalObjectives         int            `json:"total_objectives"`
	CompletedObjectives     int            `json:"completed_objectives"`
	AtRiskObjectives        int            `json:"at_risk_objectives"`
	AvgObjectiveProgress    float64        `json:"avg_objective_progress"`
	TotalInitiatives        int            `json:"total_initiatives"`
	InProgressInitiatives   int            `json:"in_progress_initiatives"`
	CompletedInitiatives    int            `json:"completed_initiatives"`
	TotalBudgetAllocated    float64        `json:"total_budget_allocated"`
	TotalInvestment         float64        `json:"total_investment"`
	AvgExpectedROIPct       float64        `json:"avg_expected_roi_pct"`
	CategoryDistribution    map[string]int `json:"category_distribution"`
	ObjectiveStatusDist     map[string]int `json:"objective_status_distribution"`
	StrategyExecutionIndex  float64        `json:"strategy_execution_index"`
}
