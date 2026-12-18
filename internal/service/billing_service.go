package service

import (
	"fmt"
	"strings"
	"time"

	"github.com/JohnMalugu/tsk-mgr-api/internal/model"
	"github.com/JohnMalugu/tsk-mgr-api/internal/repository"
	"github.com/google/uuid"
)

// BillingService defines business logic for multi-tenant SaaS billing, metering, and entitlements
type BillingService interface {
	CreatePlan(req model.CreateBillingPlanRequest) (*model.BillingPlan, error)
	GetPlan(id string) (*model.BillingPlan, error)
	ListPlans(filter model.BillingPlanFilter) ([]model.BillingPlan, int, error)
	DeletePlan(id string) error

	CreateSubscription(req model.CreateSubscriptionRequest) (*model.TenantSubscription, error)
	GetSubscription(id string) (*model.TenantSubscription, error)
	ListSubscriptions(filter model.SubscriptionFilter) ([]model.TenantSubscription, int, error)
	UpdateSubscription(id string, req model.UpdateSubscriptionRequest) (*model.TenantSubscription, error)
	CancelSubscription(id string) (*model.TenantSubscription, error)
	DeleteSubscription(id string) error

	RecordUsage(req model.RecordUsageMeterRequest) (*model.UsageMeterEvent, error)
	ListUsage(filter model.UsageMeterFilter) ([]model.UsageMeterEvent, int, error)

	CreateEntitlement(req model.CreateEntitlementRequest) (*model.TenantEntitlement, error)
	ListEntitlements(filter model.EntitlementFilter) ([]model.TenantEntitlement, int, error)
	ConsumeEntitlement(id string, req model.ConsumeEntitlementRequest) (*model.TenantEntitlement, error)
	DeleteEntitlement(id string) error

	CreateAdjustment(req model.CreateBillingAdjustmentRequest) (*model.BillingCreditAdjustment, error)
	ListAdjustments(filter model.BillingAdjustmentFilter) ([]model.BillingCreditAdjustment, int, error)
	DeleteAdjustment(id string) error

	GetAnalytics(workspaceID string) (*model.BillingAnalytics, error)
}

type billingService struct {
	repo repository.BillingRepository
}

// NewBillingService creates a new BillingService
func NewBillingService(repo repository.BillingRepository) BillingService {
	return &billingService{repo: repo}
}

func (s *billingService) CreatePlan(req model.CreateBillingPlanRequest) (*model.BillingPlan, error) {
	if err := req.Validate(); err != nil {
		return nil, err
	}
	now := time.Now().UTC()
	ws := req.WorkspaceID
	if ws == "" {
		ws = "ws_1"
	}
	tier := req.Tier
	if tier == "" {
		tier = model.BillingTierStarter
	}
	curr := strings.ToUpper(strings.TrimSpace(req.Currency))
	if curr == "" {
		curr = "USD"
	}
	seats := req.IncludedSeats
	if seats == 0 {
		seats = 5
	}
	annual := req.AnnualPriceCents
	if annual == 0 && req.MonthlyPriceCents > 0 {
		annual = req.MonthlyPriceCents * 10
	}

	p := &model.BillingPlan{
		ID:                "bpln_" + uuid.New().String(),
		WorkspaceID:       ws,
		Code:              "PLN-" + strings.ToUpper(uuid.New().String()[:6]),
		Name:              strings.TrimSpace(req.Name),
		Tier:              tier,
		MonthlyPriceCents: req.MonthlyPriceCents,
		AnnualPriceCents:  annual,
		Currency:          curr,
		IncludedSeats:     seats,
		APIQuotaMonthly:   req.APIQuotaMonthly,
		Status:            model.BillingPlanActive,
		CreatedAt:         now,
		UpdatedAt:         now,
	}

	if err := s.repo.CreatePlan(p); err != nil {
		return nil, err
	}
	return p, nil
}

func (s *billingService) GetPlan(id string) (*model.BillingPlan, error) {
	return s.repo.GetPlanByID(id)
}

func (s *billingService) ListPlans(filter model.BillingPlanFilter) ([]model.BillingPlan, int, error) {
	return s.repo.ListPlans(filter)
}

func (s *billingService) DeletePlan(id string) error {
	return s.repo.DeletePlan(id)
}

func (s *billingService) CreateSubscription(req model.CreateSubscriptionRequest) (*model.TenantSubscription, error) {
	if err := req.Validate(); err != nil {
		return nil, err
	}
	plan, err := s.repo.GetPlanByID(req.PlanID)
	if err != nil {
		return nil, err
	}

	now := time.Now().UTC()
	ws := req.WorkspaceID
	if ws == "" {
		ws = plan.WorkspaceID
	}
	cycle := req.BillingCycle
	if cycle == "" {
		cycle = model.BillingCycleMonthly
	}
	seats := req.SeatsAllocated
	if seats == 0 {
		seats = plan.IncludedSeats
	}

	status := model.SubStatusActive
	periodEnd := now.AddDate(0, 1, 0)
	if cycle == model.BillingCycleAnnual {
		periodEnd = now.AddDate(1, 0, 0)
	}
	if req.TrialDays > 0 {
		status = model.SubStatusTrialing
		periodEnd = now.AddDate(0, 0, req.TrialDays)
	}

	sub := &model.TenantSubscription{
		ID:                 "sub_" + uuid.New().String(),
		WorkspaceID:        ws,
		PlanID:             plan.ID,
		TenantID:           strings.TrimSpace(req.TenantID),
		BillingCycle:       cycle,
		SeatsAllocated:     seats,
		Status:             status,
		CurrentPeriodStart: now,
		CurrentPeriodEnd:   periodEnd,
		CreatedAt:          now,
		UpdatedAt:          now,
	}

	if err := s.repo.CreateSubscription(sub); err != nil {
		return nil, err
	}
	return sub, nil
}

func (s *billingService) GetSubscription(id string) (*model.TenantSubscription, error) {
	return s.repo.GetSubscriptionByID(id)
}

func (s *billingService) ListSubscriptions(filter model.SubscriptionFilter) ([]model.TenantSubscription, int, error) {
	return s.repo.ListSubscriptions(filter)
}

func (s *billingService) UpdateSubscription(id string, req model.UpdateSubscriptionRequest) (*model.TenantSubscription, error) {
	sub, err := s.repo.GetSubscriptionByID(id)
	if err != nil {
		return nil, err
	}
	if req.SeatsAllocated != nil {
		if *req.SeatsAllocated < 1 {
			return nil, fmt.Errorf("seats_allocated must be at least 1")
		}
		sub.SeatsAllocated = *req.SeatsAllocated
	}
	if req.Status != nil {
		sub.Status = *req.Status
	}
	if err := s.repo.UpdateSubscription(sub); err != nil {
		return nil, err
	}
	return sub, nil
}

func (s *billingService) CancelSubscription(id string) (*model.TenantSubscription, error) {
	sub, err := s.repo.GetSubscriptionByID(id)
	if err != nil {
		return nil, err
	}
	now := time.Now().UTC()
	sub.Status = model.SubStatusCanceled
	sub.CanceledAt = &now
	if err := s.repo.UpdateSubscription(sub); err != nil {
		return nil, err
	}
	return sub, nil
}

func (s *billingService) DeleteSubscription(id string) error {
	return s.repo.DeleteSubscription(id)
}

func (s *billingService) RecordUsage(req model.RecordUsageMeterRequest) (*model.UsageMeterEvent, error) {
	if err := req.Validate(); err != nil {
		return nil, err
	}
	sub, err := s.repo.GetSubscriptionByID(req.SubscriptionID)
	if err != nil {
		return nil, err
	}
	ws := req.WorkspaceID
	if ws == "" {
		ws = sub.WorkspaceID
	}
	tenantID := strings.TrimSpace(req.TenantID)
	if tenantID == "" {
		tenantID = sub.TenantID
	}
	idem := strings.TrimSpace(req.IdempotencyKey)
	if idem == "" {
		idem = "idem_" + uuid.New().String()
	}

	ev := &model.UsageMeterEvent{
		ID:             "use_" + uuid.New().String(),
		WorkspaceID:    ws,
		SubscriptionID: sub.ID,
		TenantID:       tenantID,
		MetricKey:      strings.TrimSpace(req.MetricKey),
		Quantity:       req.Quantity,
		UnitPriceCents: req.UnitPriceCents,
		IdempotencyKey: idem,
		RecordedAt:     time.Now().UTC(),
	}

	if err := s.repo.RecordUsageEvent(ev); err != nil {
		return nil, err
	}
	return ev, nil
}

func (s *billingService) ListUsage(filter model.UsageMeterFilter) ([]model.UsageMeterEvent, int, error) {
	return s.repo.ListUsageEvents(filter)
}

func (s *billingService) CreateEntitlement(req model.CreateEntitlementRequest) (*model.TenantEntitlement, error) {
	if err := req.Validate(); err != nil {
		return nil, err
	}
	sub, err := s.repo.GetSubscriptionByID(req.SubscriptionID)
	if err != nil {
		return nil, err
	}
	now := time.Now().UTC()
	ws := req.WorkspaceID
	if ws == "" {
		ws = sub.WorkspaceID
	}
	en := true
	if req.Enabled != nil {
		en = *req.Enabled
	}

	e := &model.TenantEntitlement{
		ID:             "ent_" + uuid.New().String(),
		WorkspaceID:    ws,
		SubscriptionID: sub.ID,
		FeatureKey:     strings.TrimSpace(req.FeatureKey),
		LimitValue:     req.LimitValue,
		UsedValue:      0,
		Enabled:        en,
		CreatedAt:      now,
		UpdatedAt:      now,
	}

	if err := s.repo.CreateEntitlement(e); err != nil {
		return nil, err
	}
	return e, nil
}

func (s *billingService) ListEntitlements(filter model.EntitlementFilter) ([]model.TenantEntitlement, int, error) {
	return s.repo.ListEntitlements(filter)
}

func (s *billingService) ConsumeEntitlement(id string, req model.ConsumeEntitlementRequest) (*model.TenantEntitlement, error) {
	if req.Units <= 0 {
		return nil, fmt.Errorf("units must be greater than zero")
	}
	e, err := s.repo.GetEntitlementByID(id)
	if err != nil {
		return nil, err
	}
	if !e.Enabled {
		return nil, fmt.Errorf("entitlement %s is disabled", e.FeatureKey)
	}
	if e.LimitValue > 0 && e.UsedValue+req.Units > e.LimitValue {
		return nil, fmt.Errorf("entitlement quota exceeded for %s (%d/%d)", e.FeatureKey, e.UsedValue+req.Units, e.LimitValue)
	}
	newUsed := e.UsedValue + req.Units
	if err := s.repo.UpdateEntitlementUsage(e.ID, newUsed); err != nil {
		return nil, err
	}
	return s.repo.GetEntitlementByID(e.ID)
}

func (s *billingService) DeleteEntitlement(id string) error {
	return s.repo.DeleteEntitlement(id)
}

func (s *billingService) CreateAdjustment(req model.CreateBillingAdjustmentRequest) (*model.BillingCreditAdjustment, error) {
	if err := req.Validate(); err != nil {
		return nil, err
	}
	sub, err := s.repo.GetSubscriptionByID(req.SubscriptionID)
	if err != nil {
		return nil, err
	}
	ws := req.WorkspaceID
	if ws == "" {
		ws = sub.WorkspaceID
	}
	at := req.AdjustmentType
	if at == "" {
		at = model.AdjustmentPromoCredit
	}
	appliedBy := strings.TrimSpace(req.AppliedBy)
	if appliedBy == "" {
		appliedBy = "billing-system"
	}

	adj := &model.BillingCreditAdjustment{
		ID:             "adj_" + uuid.New().String(),
		WorkspaceID:    ws,
		SubscriptionID: sub.ID,
		AdjustmentType: at,
		AmountCents:    req.AmountCents,
		Reason:         strings.TrimSpace(req.Reason),
		AppliedBy:      appliedBy,
		AppliedAt:      time.Now().UTC(),
	}

	if err := s.repo.CreateAdjustment(adj); err != nil {
		return nil, err
	}
	return adj, nil
}

func (s *billingService) ListAdjustments(filter model.BillingAdjustmentFilter) ([]model.BillingCreditAdjustment, int, error) {
	return s.repo.ListAdjustments(filter)
}

func (s *billingService) DeleteAdjustment(id string) error {
	return s.repo.DeleteAdjustment(id)
}

func (s *billingService) GetAnalytics(workspaceID string) (*model.BillingAnalytics, error) {
	if workspaceID == "" {
		workspaceID = "ws_1"
	}
	return s.repo.GetBillingAnalytics(workspaceID)
}
