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
