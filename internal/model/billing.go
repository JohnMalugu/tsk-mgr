package model

import (
	"errors"
	"strings"
	"time"
)

// BillingPlanTier represents the commercial tier of a subscription plan
type BillingPlanTier string

const (
	BillingTierFree       BillingPlanTier = "free"
	BillingTierStarter    BillingPlanTier = "starter"
	BillingTierGrowth     BillingPlanTier = "growth"
	BillingTierEnterprise BillingPlanTier = "enterprise"
)

// BillingPlanStatus represents the availability status of a pricing plan
type BillingPlanStatus string

const (
	BillingPlanActive   BillingPlanStatus = "active"
	BillingPlanLegacy   BillingPlanStatus = "legacy"
	BillingPlanArchived BillingPlanStatus = "archived"
)

// BillingPlan represents a commercial SaaS subscription plan
type BillingPlan struct {
	ID                string            `json:"id"`
	WorkspaceID       string            `json:"workspace_id"`
	Code              string            `json:"code"`
	Name              string            `json:"name"`
	Tier              BillingPlanTier   `json:"tier"`
	MonthlyPriceCents int64             `json:"monthly_price_cents"`
	AnnualPriceCents  int64             `json:"annual_price_cents"`
	Currency          string            `json:"currency"`
	IncludedSeats     int               `json:"included_seats"`
	APIQuotaMonthly   int64             `json:"api_quota_monthly"`
	Status            BillingPlanStatus `json:"status"`
	CreatedAt         time.Time         `json:"created_at"`
	UpdatedAt         time.Time         `json:"updated_at"`
}

// CreateBillingPlanRequest is the payload to create a commercial plan
type CreateBillingPlanRequest struct {
	WorkspaceID       string          `json:"workspace_id"`
	Name              string          `json:"name"`
	Tier              BillingPlanTier `json:"tier"`
	MonthlyPriceCents int64           `json:"monthly_price_cents"`
	AnnualPriceCents  int64           `json:"annual_price_cents"`
	Currency          string          `json:"currency,omitempty"`
	IncludedSeats     int             `json:"included_seats"`
	APIQuotaMonthly   int64           `json:"api_quota_monthly"`
}

// Validate checks CreateBillingPlanRequest fields
func (r *CreateBillingPlanRequest) Validate() error {
	if strings.TrimSpace(r.Name) == "" {
		return errors.New("plan name is required")
	}
	if r.MonthlyPriceCents < 0 || r.AnnualPriceCents < 0 {
		return errors.New("plan prices cannot be negative")
	}
	if r.IncludedSeats < 0 {
		return errors.New("included_seats cannot be negative")
	}
	return nil
}
