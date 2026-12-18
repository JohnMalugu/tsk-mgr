package service

import (
	"fmt"
	"sync"
	"testing"

	"github.com/JohnMalugu/tsk-mgr-api/internal/db"
	"github.com/JohnMalugu/tsk-mgr-api/internal/model"
	"github.com/JohnMalugu/tsk-mgr-api/internal/repository"
)

func setupBillingTestService(t *testing.T) BillingService {
	t.Helper()
	sqliteDB, err := db.InitDB(":memory:")
	if err != nil {
		t.Fatalf("InitDB failed: %v", err)
	}
	sqliteDB.SetMaxOpenConns(1)
	t.Cleanup(func() { _ = sqliteDB.Close() })

	repo := repository.NewBillingRepository(sqliteDB)
	return NewBillingService(repo)
}

func TestBilling_PlansSubscriptionsAndUsageMetering(t *testing.T) {
	svc := setupBillingTestService(t)

	// 1. Create an Enterprise billing plan ($499/mo)
	plan, err := svc.CreatePlan(model.CreateBillingPlanRequest{
		WorkspaceID:       "ws_bill",
		Name:              "Enterprise Annual",
		Tier:              model.BillingTierEnterprise,
		MonthlyPriceCents: 49900,
		AnnualPriceCents:  480000,
		IncludedSeats:     25,
		APIQuotaMonthly:   5000000,
	})
	if err != nil {
		t.Fatalf("CreatePlan failed: %v", err)
	}
	if plan.Currency != "USD" || plan.Status != model.BillingPlanActive {
		t.Fatalf("unexpected plan: %+v", plan)
	}

	// 2. Enroll a tenant on an annual subscription and scale seats
	sub, err := svc.CreateSubscription(model.CreateSubscriptionRequest{
		WorkspaceID:    "ws_bill",
		PlanID:         plan.ID,
		TenantID:       "tenant_acme",
		BillingCycle:   model.BillingCycleAnnual,
		SeatsAllocated: 30,
	})
	if err != nil || sub.Status != model.SubStatusActive {
		t.Fatalf("CreateSubscription failed: err=%v sub=%+v", err, sub)
	}

	seats := 40
	sub, err = svc.UpdateSubscription(sub.ID, model.UpdateSubscriptionRequest{SeatsAllocated: &seats})
	if err != nil || sub.SeatsAllocated != 40 {
		t.Fatalf("UpdateSubscription failed: err=%v seats=%d", err, sub.SeatsAllocated)
	}

	// 3. Record idempotent usage metering event (1000 AI tokens @ 2 cents each = 2000 cents)
	ev, err := svc.RecordUsage(model.RecordUsageMeterRequest{
		WorkspaceID:    "ws_bill",
		SubscriptionID: sub.ID,
		MetricKey:      "ai_tokens",
		Quantity:       1000,
		UnitPriceCents: 2.0,
		IdempotencyKey: "evt-unique-001",
	})
	if err != nil || ev.TenantID != "tenant_acme" {
		t.Fatalf("RecordUsage failed: err=%v ev=%+v", err, ev)
	}

	// Duplicate idempotency key must fail
	if _, err := svc.RecordUsage(model.RecordUsageMeterRequest{
		WorkspaceID:    "ws_bill",
		SubscriptionID: sub.ID,
		MetricKey:      "ai_tokens",
		Quantity:       1000,
		UnitPriceCents: 2.0,
		IdempotencyKey: "evt-unique-001",
	}); err == nil {
		t.Fatalf("expected error for duplicate idempotency_key")
	}

	// 4. Verify MRR (annual 480000 / 12 = 40000) and metered revenue (2000)
	analytics, err := svc.GetAnalytics("ws_bill")
	if err != nil {
		t.Fatalf("GetAnalytics failed: %v", err)
	}
	if analytics.MRRCents != 40000 || analytics.ARRCents != 480000 || analytics.MeteredRevenueCents != 2000 {
		t.Fatalf("unexpected revenue analytics: %+v", analytics)
	}
}

func TestBilling_EntitlementsAdjustmentsAndConcurrency(t *testing.T) {
	svc := setupBillingTestService(t)

	plan, err := svc.CreatePlan(model.CreateBillingPlanRequest{
		WorkspaceID:       "ws_bill_ent",
		Name:              "Growth Monthly",
		Tier:              model.BillingTierGrowth,
		MonthlyPriceCents: 19900,
	})
	if err != nil {
		t.Fatalf("CreatePlan failed: %v", err)
	}

	sub, err := svc.CreateSubscription(model.CreateSubscriptionRequest{
		WorkspaceID: "ws_bill_ent",
		PlanID:      plan.ID,
		TenantID:    "tenant_globex",
	})
	if err != nil {
		t.Fatalf("CreateSubscription failed: %v", err)
	}

	// Entitlement quota enforcement: limit=100, consume 60 -> ok, consume 50 -> quota exceeded error
	ent, err := svc.CreateEntitlement(model.CreateEntitlementRequest{
		WorkspaceID:    "ws_bill_ent",
		SubscriptionID: sub.ID,
		FeatureKey:     "custom_webhooks",
		LimitValue:     100,
	})
	if err != nil {
		t.Fatalf("CreateEntitlement failed: %v", err)
	}

	ent, err = svc.ConsumeEntitlement(ent.ID, model.ConsumeEntitlementRequest{Units: 60})
	if err != nil || ent.UsedValue != 60 {
		t.Fatalf("ConsumeEntitlement (60) failed: err=%v used=%d", err, ent.UsedValue)
	}
	if _, err := svc.ConsumeEntitlement(ent.ID, model.ConsumeEntitlementRequest{Units: 50}); err == nil {
		t.Fatalf("expected quota exceeded error when consuming 50 over 60/100")
	}

	// Credit & overage adjustments
	_, err = svc.CreateAdjustment(model.CreateBillingAdjustmentRequest{
		WorkspaceID:    "ws_bill_ent",
		SubscriptionID: sub.ID,
		AdjustmentType: model.AdjustmentSLACredit,
		AmountCents:    2500,
		Reason:         "SLA credit for brief outage",
	})
	if err != nil {
		t.Fatalf("CreateAdjustment (credit) failed: %v", err)
	}
	_, err = svc.CreateAdjustment(model.CreateBillingAdjustmentRequest{
		WorkspaceID:    "ws_bill_ent",
		SubscriptionID: sub.ID,
		AdjustmentType: model.AdjustmentOverageCharge,
		AmountCents:    5000,
		Reason:         "API overage tier 2",
	})
	if err != nil {
		t.Fatalf("CreateAdjustment (overage) failed: %v", err)
	}

	// Concurrent usage metering
	var wg sync.WaitGroup
	errs := make(chan error, 10)
	for i := 0; i < 10; i++ {
		wg.Add(1)
		go func(idx int) {
			defer wg.Done()
			_, err := svc.RecordUsage(model.RecordUsageMeterRequest{
				WorkspaceID:    "ws_bill_ent",
				SubscriptionID: sub.ID,
				MetricKey:      "api_calls",
				Quantity:       100,
				UnitPriceCents: 1.0,
				IdempotencyKey: fmt.Sprintf("conc-idem-%d", idx),
			})
			if err != nil {
				errs <- err
			}
		}(i)
	}
	wg.Wait()
	close(errs)
	for err := range errs {
		t.Fatalf("concurrent billing usage error: %v", err)
	}

	analytics, err := svc.GetAnalytics("ws_bill_ent")
	if err != nil {
		t.Fatalf("GetAnalytics failed: %v", err)
	}
	if analytics.TotalUsageEvents != 10 || analytics.TotalCreditsCents != 2500 || analytics.TotalOveragesCents != 5000 {
		t.Fatalf("unexpected billing analytics: %+v", analytics)
	}
	if analytics.RevenueHealthIndex != 100 {
		t.Fatalf("expected RevenueHealthIndex 100, got %.2f", analytics.RevenueHealthIndex)
	}
}
