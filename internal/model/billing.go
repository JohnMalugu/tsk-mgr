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

// BillingCycle represents the subscription billing interval
type BillingCycle string

const (
	BillingCycleMonthly BillingCycle = "monthly"
	BillingCycleAnnual  BillingCycle = "annual"
)

// SubscriptionStatus represents the lifecycle state of a tenant subscription
type SubscriptionStatus string

const (
	SubStatusTrialing SubscriptionStatus = "trialing"
	SubStatusActive   SubscriptionStatus = "active"
	SubStatusPastDue  SubscriptionStatus = "past_due"
	SubStatusCanceled SubscriptionStatus = "canceled"
)

// TenantSubscription represents a tenant's active or historical subscription to a plan
type TenantSubscription struct {
	ID                 string             `json:"id"`
	WorkspaceID        string             `json:"workspace_id"`
	PlanID             string             `json:"plan_id"`
	TenantID           string             `json:"tenant_id"`
	BillingCycle       BillingCycle       `json:"billing_cycle"`
	SeatsAllocated     int                `json:"seats_allocated"`
	Status             SubscriptionStatus `json:"status"`
	CurrentPeriodStart time.Time          `json:"current_period_start"`
	CurrentPeriodEnd   time.Time          `json:"current_period_end"`
	CanceledAt         *time.Time         `json:"canceled_at,omitempty"`
	CreatedAt          time.Time          `json:"created_at"`
	UpdatedAt          time.Time          `json:"updated_at"`
}

// CreateSubscriptionRequest enrolls a tenant into a billing plan
type CreateSubscriptionRequest struct {
	WorkspaceID    string       `json:"workspace_id"`
	PlanID         string       `json:"plan_id"`
	TenantID       string       `json:"tenant_id"`
	BillingCycle   BillingCycle `json:"billing_cycle"`
	SeatsAllocated int          `json:"seats_allocated"`
	TrialDays      int          `json:"trial_days,omitempty"`
}

// Validate checks CreateSubscriptionRequest fields
func (r *CreateSubscriptionRequest) Validate() error {
	if strings.TrimSpace(r.PlanID) == "" {
		return errors.New("plan_id is required")
	}
	if strings.TrimSpace(r.TenantID) == "" {
		return errors.New("tenant_id is required")
	}
	if r.SeatsAllocated < 0 {
		return errors.New("seats_allocated cannot be negative")
	}
	return nil
}

// UpdateSubscriptionRequest updates seat allocation or billing status
type UpdateSubscriptionRequest struct {
	SeatsAllocated *int                `json:"seats_allocated,omitempty"`
	Status         *SubscriptionStatus `json:"status,omitempty"`
}

// UsageMeterEvent records a billable usage telemetry unit for a subscription
type UsageMeterEvent struct {
	ID             string    `json:"id"`
	WorkspaceID    string    `json:"workspace_id"`
	SubscriptionID string    `json:"subscription_id"`
	TenantID       string    `json:"tenant_id"`
	MetricKey      string    `json:"metric_key"`
	Quantity       float64   `json:"quantity"`
	UnitPriceCents float64   `json:"unit_price_cents"`
	IdempotencyKey string    `json:"idempotency_key"`
	RecordedAt     time.Time `json:"recorded_at"`
}

// RecordUsageMeterRequest ingests a billable usage event
type RecordUsageMeterRequest struct {
	WorkspaceID    string  `json:"workspace_id"`
	SubscriptionID string  `json:"subscription_id"`
	TenantID       string  `json:"tenant_id,omitempty"`
	MetricKey      string  `json:"metric_key"`
	Quantity       float64 `json:"quantity"`
	UnitPriceCents float64 `json:"unit_price_cents"`
	IdempotencyKey string  `json:"idempotency_key,omitempty"`
}

// Validate checks RecordUsageMeterRequest fields
func (r *RecordUsageMeterRequest) Validate() error {
	if strings.TrimSpace(r.SubscriptionID) == "" {
		return errors.New("subscription_id is required")
	}
	if strings.TrimSpace(r.MetricKey) == "" {
		return errors.New("metric_key is required")
	}
	if r.Quantity <= 0 {
		return errors.New("quantity must be greater than zero")
	}
	return nil
}

// TenantEntitlement tracks a feature quota or boolean entitlement granted to a subscription
type TenantEntitlement struct {
	ID             string    `json:"id"`
	WorkspaceID    string    `json:"workspace_id"`
	SubscriptionID string    `json:"subscription_id"`
	FeatureKey     string    `json:"feature_key"`
	LimitValue     int64     `json:"limit_value"`
	UsedValue      int64     `json:"used_value"`
	Enabled        bool      `json:"enabled"`
	CreatedAt      time.Time `json:"created_at"`
	UpdatedAt      time.Time `json:"updated_at"`
}

// CreateEntitlementRequest grants a feature entitlement to a subscription
type CreateEntitlementRequest struct {
	WorkspaceID    string `json:"workspace_id"`
	SubscriptionID string `json:"subscription_id"`
	FeatureKey     string `json:"feature_key"`
	LimitValue     int64  `json:"limit_value"`
	Enabled        *bool  `json:"enabled,omitempty"`
}

// Validate checks CreateEntitlementRequest fields
func (r *CreateEntitlementRequest) Validate() error {
	if strings.TrimSpace(r.SubscriptionID) == "" {
		return errors.New("subscription_id is required")
	}
	if strings.TrimSpace(r.FeatureKey) == "" {
		return errors.New("feature_key is required")
	}
	if r.LimitValue < 0 {
		return errors.New("limit_value cannot be negative")
	}
	return nil
}

// ConsumeEntitlementRequest consumes quota units from a tenant entitlement
type ConsumeEntitlementRequest struct {
	Units int64 `json:"units"`
}

// BillingAdjustmentType represents the type of financial credit or charge adjustment
type BillingAdjustmentType string

const (
	AdjustmentPromoCredit   BillingAdjustmentType = "promo_credit"
	AdjustmentSLACredit     BillingAdjustmentType = "sla_credit"
	AdjustmentOverageCharge BillingAdjustmentType = "overage_charge"
	AdjustmentRefund        BillingAdjustmentType = "refund"
)

// BillingCreditAdjustment records a credit, refund, or overage adjustment on a subscription
type BillingCreditAdjustment struct {
	ID             string                `json:"id"`
	WorkspaceID    string                `json:"workspace_id"`
	SubscriptionID string                `json:"subscription_id"`
	AdjustmentType BillingAdjustmentType `json:"adjustment_type"`
	AmountCents    int64                 `json:"amount_cents"`
	Reason         string                `json:"reason"`
	AppliedBy      string                `json:"applied_by"`
	AppliedAt      time.Time             `json:"applied_at"`
}

// CreateBillingAdjustmentRequest applies a credit or overage adjustment
type CreateBillingAdjustmentRequest struct {
	WorkspaceID    string                `json:"workspace_id"`
	SubscriptionID string                `json:"subscription_id"`
	AdjustmentType BillingAdjustmentType `json:"adjustment_type"`
	AmountCents    int64                 `json:"amount_cents"`
	Reason         string                `json:"reason"`
	AppliedBy      string                `json:"applied_by,omitempty"`
}

// Validate checks CreateBillingAdjustmentRequest fields
func (r *CreateBillingAdjustmentRequest) Validate() error {
	if strings.TrimSpace(r.SubscriptionID) == "" {
		return errors.New("subscription_id is required")
	}
	if r.AmountCents <= 0 {
		return errors.New("amount_cents must be greater than zero")
	}
	if strings.TrimSpace(r.Reason) == "" {
		return errors.New("reason is required")
	}
	return nil
}

// BillingPlanFilter filters billing plan queries
type BillingPlanFilter struct {
	WorkspaceID string
	Tier        string
	Status      string
	Limit       int
	Offset      int
}

// SubscriptionFilter filters tenant subscription queries
type SubscriptionFilter struct {
	WorkspaceID string
	PlanID      string
	TenantID    string
	Status      string
	Limit       int
	Offset      int
}

// UsageMeterFilter filters usage metering event queries
type UsageMeterFilter struct {
	WorkspaceID    string
	SubscriptionID string
	MetricKey      string
	Limit          int
	Offset         int
}

// EntitlementFilter filters tenant entitlement queries
type EntitlementFilter struct {
	WorkspaceID    string
	SubscriptionID string
	FeatureKey     string
	Limit          int
	Offset         int
}

// BillingAdjustmentFilter filters billing adjustment queries
type BillingAdjustmentFilter struct {
	WorkspaceID    string
	SubscriptionID string
	AdjustmentType string
	Limit          int
	Offset         int
}

// BillingAnalytics summarizes multi-tenant SaaS revenue, metering, and subscription health
type BillingAnalytics struct {
	WorkspaceID           string         `json:"workspace_id"`
	TotalPlans            int            `json:"total_plans"`
	TotalSubscriptions    int            `json:"total_subscriptions"`
	ActiveSubscriptions   int            `json:"active_subscriptions"`
	TrialingSubscriptions int            `json:"trialing_subscriptions"`
	PastDueSubscriptions  int            `json:"past_due_subscriptions"`
	CanceledSubscriptions int            `json:"canceled_subscriptions"`
	MRRCents              int64          `json:"mrr_cents"`
	ARRCents              int64          `json:"arr_cents"`
	TotalUsageEvents      int            `json:"total_usage_events"`
	MeteredRevenueCents   int64          `json:"metered_revenue_cents"`
	TotalCreditsCents     int64          `json:"total_credits_cents"`
	TotalOveragesCents    int64          `json:"total_overages_cents"`
	ChurnRatePct          float64        `json:"churn_rate_pct"`
	PlanTierBreakdown     map[string]int `json:"plan_tier_breakdown"`
	RevenueHealthIndex    float64        `json:"revenue_health_index"`
	EvaluatedAt           time.Time      `json:"evaluated_at"`
}
