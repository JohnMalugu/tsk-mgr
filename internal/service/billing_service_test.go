package service

import (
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
