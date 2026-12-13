package service

import (
	"fmt"
	"sync"
	"testing"

	"github.com/JohnMalugu/tsk-mgr-api/internal/db"
	"github.com/JohnMalugu/tsk-mgr-api/internal/model"
	"github.com/JohnMalugu/tsk-mgr-api/internal/repository"
)

func setupChaosTestService(t *testing.T) ChaosService {
	t.Helper()
	sqliteDB, err := db.InitDB(":memory:")
	if err != nil {
		t.Fatalf("InitDB failed: %v", err)
	}
	sqliteDB.SetMaxOpenConns(1)
	t.Cleanup(func() { _ = sqliteDB.Close() })

	repo := repository.NewChaosRepository(sqliteDB)
	return NewChaosService(repo)
}

func TestChaos_ExperimentsGameDaysAndAnalytics(t *testing.T) {
	svc := setupChaosTestService(t)

	// 1. Create, start, and pass a latency injection chaos experiment
	exp, err := svc.CreateExperiment(model.CreateChaosExperimentRequest{
		WorkspaceID:           "ws_chaos",
		Name:                  "Checkout DB Latency Spike",
		TargetService:         "checkout-api",
		Environment:           "staging",
		FaultType:             model.FaultLatencyInjection,
		BlastRadiusPct:        25,
		SteadyStateHypothesis: "p99 latency stays below 400ms and error rate < 0.5%",
		AbortCondition:        "5xx rate > 2% for 30s",
		DurationSeconds:       600,
		Owner:                 "sre-core",
	})
	if err != nil {
		t.Fatalf("CreateExperiment failed: %v", err)
	}
	if exp.Status != model.ChaosExpDraft {
		t.Fatalf("expected draft status, got %s", exp.Status)
	}

	exp, err = svc.StartExperiment(exp.ID)
	if err != nil {
		t.Fatalf("StartExperiment failed: %v", err)
	}
	if exp.Status != model.ChaosExpRunning || exp.StartedAt == nil {
		t.Fatalf("expected running status with started_at, got %s", exp.Status)
	}

	exp, err = svc.CompleteExperiment(exp.ID, model.CompleteChaosExperimentRequest{
		Status:          model.ChaosExpPassed,
		ResilienceScore: 95,
		Findings:        "Circuit breaker degraded gracefully within 1.2s",
	})
	if err != nil {
		t.Fatalf("CompleteExperiment failed: %v", err)
	}
	if exp.Status != model.ChaosExpPassed || exp.CompletedAt == nil {
		t.Fatalf("expected passed status with completed_at, got %+v", exp)
	}

	// 2. Schedule and complete a GameDay
	gd, err := svc.CreateGameDay(model.CreateChaosGameDayRequest{
		WorkspaceID: "ws_chaos",
		Title:       "Q4 Multi-Region Failover GameDay",
		Scenario:    "Simulate full us-east-1 outage and fail over traffic to us-west-2",
		Lead:        "sre-lead",
	})
	if err != nil {
		t.Fatalf("CreateGameDay failed: %v", err)
	}
	if gd.Status != model.GameDayPlanned {
		t.Fatalf("expected planned status, got %s", gd.Status)
	}

	gd, err = svc.CompleteGameDay(gd.ID, model.CompleteChaosGameDayRequest{
		MTTRMinutes:     18.5,
		FindingsSummary: "DNS failover completed in 18.5m; updated runbook for read replica promotion",
	})
	if err != nil {
		t.Fatalf("CompleteGameDay failed: %v", err)
	}
	if gd.Status != model.GameDayCompleted || gd.CompletedAt == nil {
		t.Fatalf("expected completed gameday, got %+v", gd)
	}

	// 3. Verify analytics & ResilienceMaturityIndex
	analytics, err := svc.GetAnalytics("ws_chaos")
	if err != nil {
		t.Fatalf("GetAnalytics failed: %v", err)
	}
	if analytics.TotalExperiments != 1 || analytics.PassedExperiments != 1 || analytics.PassRatePct != 100 {
		t.Fatalf("unexpected experiment analytics: %+v", analytics)
	}
	if analytics.CompletedGameDays != 1 || analytics.AvgGameDayMTTRMinutes != 18.5 {
		t.Fatalf("unexpected gameday analytics: %+v", analytics)
	}
	if analytics.ResilienceMaturityIndex != 100 {
		t.Fatalf("expected resilience maturity index 100, got %.2f", analytics.ResilienceMaturityIndex)
	}
}

func TestChaos_Concurrency(t *testing.T) {
	svc := setupChaosTestService(t)

	var wg sync.WaitGroup
	errs := make(chan error, 20)

	for i := 0; i < 10; i++ {
		wg.Add(1)
		go func(idx int) {
			defer wg.Done()
			_, err := svc.CreateExperiment(model.CreateChaosExperimentRequest{
				WorkspaceID:   "ws_chaos_conc",
				Name:          fmt.Sprintf("Pod Kill Test %d", idx),
				TargetService: fmt.Sprintf("svc-%d", idx),
				FaultType:     model.FaultPodKill,
			})
			if err != nil {
				errs <- err
			}
		}(i)
	}

	for i := 0; i < 10; i++ {
		wg.Add(1)
		go func(idx int) {
			defer wg.Done()
			_, err := svc.CreateGameDay(model.CreateChaosGameDayRequest{
				WorkspaceID: "ws_chaos_conc",
				Title:       fmt.Sprintf("GameDay %d", idx),
				Scenario:    "Region failover drill",
			})
			if err != nil {
				errs <- err
			}
		}(i)
	}

	wg.Wait()
	close(errs)
	for err := range errs {
		t.Fatalf("concurrent chaos error: %v", err)
	}

	analytics, err := svc.GetAnalytics("ws_chaos_conc")
	if err != nil {
		t.Fatalf("GetAnalytics failed: %v", err)
	}
	if analytics.TotalExperiments != 10 || analytics.TotalGameDays != 10 {
		t.Fatalf("expected 10 experiments and 10 gamedays, got %d and %d", analytics.TotalExperiments, analytics.TotalGameDays)
	}
}
