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
