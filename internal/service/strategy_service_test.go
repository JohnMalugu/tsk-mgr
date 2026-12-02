package service_test

import (
	"context"
	"errors"
	"fmt"
	"sync"
	"testing"

	"github.com/JohnMalugu/tsk-mgr-api/internal/db"
	"github.com/JohnMalugu/tsk-mgr-api/internal/model"
	"github.com/JohnMalugu/tsk-mgr-api/internal/repository"
	"github.com/JohnMalugu/tsk-mgr-api/internal/service"
)

func setupStrategyTestService(t *testing.T) service.StrategyService {
	t.Helper()
	sqliteDB, err := db.InitDB(":memory:")
	if err != nil {
		t.Fatalf("failed to init test db: %v", err)
	}
	sqliteDB.SetMaxOpenConns(1)
	t.Cleanup(func() {
		_ = sqliteDB.Close()
	})
	repo := repository.NewStrategyRepository(sqliteDB)
	return service.NewStrategyService(repo)
}

func TestStrategy_PillarAndObjectiveLifecycle(t *testing.T) {
	svc := setupStrategyTestService(t)
	ctx := context.Background()
	ws := "ws_strat_1"

	// Validation failure on empty name
	_, err := svc.CreatePillar(ctx, ws, model.CreateStrategicPillarRequest{
		Code: "STR-001",
	})
	if err == nil {
		t.Fatalf("expected validation error for empty pillar name")
	}

	// Create pillar
	pil, err := svc.CreatePillar(ctx, ws, model.CreateStrategicPillarRequest{
		Code:             "STR-CLOUD-2026",
		Name:             "Cloud-Native Modernization",
		Category:         model.StrategyCategoryDigitalTransformation,
		Horizon:          "3_year",
		ExecutiveSponsor: "CTO",
		BudgetAllocated:  5000000,
		Status:           model.StrategyPillarActive,
	})
	if err != nil {
		t.Fatalf("CreatePillar failed: %v", err)
	}

	// Duplicate pillar code conflict
	_, err = svc.CreatePillar(ctx, ws, model.CreateStrategicPillarRequest{
		Code: "STR-CLOUD-2026",
		Name: "Dup Pillar",
	})
	if !errors.Is(err, service.ErrStrategyPillarCodeConflict) {
		t.Fatalf("expected ErrStrategyPillarCodeConflict, got %v", err)
	}

	// Create objective linked to pillar
	obj, err := svc.CreateObjective(ctx, ws, model.CreateStrategicObjectiveRequest{
		PillarID:    pil.ID,
		Code:        "OBJ-MIG-01",
		Title:       "Migrate 90% of Tier-1 workloads to Kubernetes",
		Priority:    model.StrategyPriorityCritical,
		ProgressPct: 40,
		Status:      model.StrategyObjOnTrack,
		Timeframe:   "Q4-2026",
	})
	if err != nil {
		t.Fatalf("CreateObjective failed: %v", err)
	}
	if obj.CompletedAt != nil || obj.Status != model.StrategyObjOnTrack {
		t.Fatalf("unexpected initial objective: %+v", obj)
	}

	// Update progress to 100% -> should auto-complete and stamp CompletedAt
	prog := 100.0
	completedObj, err := svc.UpdateObjective(ctx, obj.ID, model.UpdateStrategicObjectiveRequest{
		ProgressPct: &prog,
	})
	if err != nil {
		t.Fatalf("UpdateObjective failed: %v", err)
	}
	if completedObj.Status != model.StrategyObjCompleted || completedObj.CompletedAt == nil || completedObj.ProgressPct != 100 {
		t.Fatalf("expected objective auto-completed at 100%%, got %+v", completedObj)
	}

	// Delete objective & pillar
	if err := svc.DeleteObjective(ctx, obj.ID); err != nil {
		t.Fatalf("DeleteObjective failed: %v", err)
	}
	if err := svc.DeletePillar(ctx, pil.ID); err != nil {
		t.Fatalf("DeletePillar failed: %v", err)
	}
}

func TestStrategy_InitiativesAndAnalytics(t *testing.T) {
	svc := setupStrategyTestService(t)
	ctx := context.Background()
	ws := "ws_strat_2"

	p1, err := svc.CreatePillar(ctx, ws, model.CreateStrategicPillarRequest{
		Name:            "AI-Driven Operations",
		Category:        model.StrategyCategoryOperationalExcellence,
		BudgetAllocated: 3000000,
		Status:          model.StrategyPillarActive,
	})
	if err != nil {
		t.Fatalf("CreatePillar 1 failed: %v", err)
	}
	_, err = svc.CreatePillar(ctx, ws, model.CreateStrategicPillarRequest{
		Name:            "Zero-Trust Resilience",
		Category:        model.StrategyCategorySecurityResilience,
		BudgetAllocated: 2000000,
		Status:          model.StrategyPillarDraft,
	})
	if err != nil {
		t.Fatalf("CreatePillar 2 failed: %v", err)
	}

	obj1, err := svc.CreateObjective(ctx, ws, model.CreateStrategicObjectiveRequest{
		PillarID:    p1.ID,
		Title:       "Automate L1 Incident Triage",
		Priority:    model.StrategyPriorityHigh,
		ProgressPct: 100,
		Status:      model.StrategyObjCompleted,
	})
	if err != nil {
		t.Fatalf("CreateObjective 1 failed: %v", err)
	}
	_, err = svc.CreateObjective(ctx, ws, model.CreateStrategicObjectiveRequest{
		PillarID:    p1.ID,
		Title:       "Cut Cloud Waste by 30%",
		Priority:    model.StrategyPriorityHigh,
		ProgressPct: 50,
		Status:      model.StrategyObjAtRisk,
	})
	if err != nil {
		t.Fatalf("CreateObjective 2 failed: %v", err)
	}

	// Initiatives
	_, err = svc.CreateInitiative(ctx, ws, model.CreateStrategicInitiativeRequest{
		ObjectiveID:      obj1.ID,
		Name:             "AIOps Runbook Engine",
		InvestmentAmount: 750000,
		ExpectedROIPct:   180,
		Status:           model.StrategyInitCompleted,
	})
	if err != nil {
		t.Fatalf("CreateInitiative 1 failed: %v", err)
	}
	_, err = svc.CreateInitiative(ctx, ws, model.CreateStrategicInitiativeRequest{
		ObjectiveID:      obj1.ID,
		Name:             "Predictive Alert Correlation",
		InvestmentAmount: 250000,
		ExpectedROIPct:   120,
		Status:           model.StrategyInitInProgress,
	})
	if err != nil {
		t.Fatalf("CreateInitiative 2 failed: %v", err)
	}

	// Analytics
	analytics, err := svc.GetStrategyAnalytics(ctx, ws)
	if err != nil {
		t.Fatalf("GetStrategyAnalytics failed: %v", err)
	}
	if analytics.TotalPillars != 2 || analytics.ActivePillars != 1 || analytics.TotalBudgetAllocated != 5000000 {
		t.Fatalf("unexpected pillar metrics: %+v", analytics)
	}
	if analytics.TotalObjectives != 2 || analytics.CompletedObjectives != 1 || analytics.AtRiskObjectives != 1 || analytics.AvgObjectiveProgress != 75.0 {
		t.Fatalf("unexpected objective metrics: %+v", analytics)
	}
	if analytics.TotalInitiatives != 2 || analytics.CompletedInitiatives != 1 || analytics.InProgressInitiatives != 1 || analytics.TotalInvestment != 1000000 || analytics.AvgExpectedROIPct != 150.0 {
		t.Fatalf("unexpected initiative metrics: %+v", analytics)
	}
	if analytics.CategoryDistribution[model.StrategyCategoryOperationalExcellence] != 1 || analytics.ObjectiveStatusDist[model.StrategyObjCompleted] != 1 {
		t.Fatalf("unexpected distributions: cat=%v status=%v", analytics.CategoryDistribution, analytics.ObjectiveStatusDist)
	}
	if analytics.StrategyExecutionIndex <= 0 || analytics.StrategyExecutionIndex > 100 {
		t.Fatalf("expected StrategyExecutionIndex in (0, 100], got %.2f", analytics.StrategyExecutionIndex)
	}
}

func TestStrategy_Concurrency(t *testing.T) {
	svc := setupStrategyTestService(t)
	ctx := context.Background()
	ws := "ws_strat_conc"

	pil, err := svc.CreatePillar(ctx, ws, model.CreateStrategicPillarRequest{
		Name:   "Concurrent Growth Pillar",
		Status: model.StrategyPillarActive,
	})
	if err != nil {
		t.Fatalf("CreatePillar failed: %v", err)
	}
	obj, err := svc.CreateObjective(ctx, ws, model.CreateStrategicObjectiveRequest{
		PillarID: pil.ID,
		Title:    "Concurrent Base Objective",
	})
	if err != nil {
		t.Fatalf("CreateObjective failed: %v", err)
	}

	const workers = 10
	var wg sync.WaitGroup
	errCh := make(chan error, workers*2)

	for i := 0; i < workers; i++ {
		wg.Add(2)
		idx := i
		go func() {
			defer wg.Done()
			_, err := svc.CreateObjective(ctx, ws, model.CreateStrategicObjectiveRequest{
				PillarID: pil.ID,
				Title:    fmt.Sprintf("Concurrent Objective %d", idx),
				Priority: model.StrategyPriorityMedium,
			})
			if err != nil {
				errCh <- err
			}
		}()
		go func() {
			defer wg.Done()
			_, err := svc.CreateInitiative(ctx, ws, model.CreateStrategicInitiativeRequest{
				ObjectiveID:      obj.ID,
				Name:             fmt.Sprintf("Concurrent Initiative %d", idx),
				InvestmentAmount: 50000,
				ExpectedROIPct:   110,
			})
			if err != nil {
				errCh <- err
			}
		}()
	}

	wg.Wait()
	close(errCh)

	for err := range errCh {
		t.Fatalf("concurrent strategy operation failed: %v", err)
	}

	_, objTotal, err := svc.ListObjectives(ctx, model.StrategicObjectiveFilter{WorkspaceID: ws, PillarID: pil.ID})
	if err != nil || objTotal != workers+1 {
		t.Fatalf("expected %d objectives, got %d (err=%v)", workers+1, objTotal, err)
	}
	_, initTotal, err := svc.ListInitiatives(ctx, model.StrategicInitiativeFilter{WorkspaceID: ws, ObjectiveID: obj.ID})
	if err != nil || initTotal != workers {
		t.Fatalf("expected %d initiatives, got %d (err=%v)", workers, initTotal, err)
	}
}
