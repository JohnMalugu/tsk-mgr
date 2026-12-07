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

func setupValueStreamTestService(t *testing.T) service.ValueStreamService {
	t.Helper()
	sqliteDB, err := db.InitDB(":memory:")
	if err != nil {
		t.Fatalf("failed to init test db: %v", err)
	}
	sqliteDB.SetMaxOpenConns(1)
	t.Cleanup(func() {
		_ = sqliteDB.Close()
	})
	repo := repository.NewValueStreamRepository(sqliteDB)
	return service.NewValueStreamService(repo)
}

func TestValueStream_StagesAndFlowEfficiency(t *testing.T) {
	svc := setupValueStreamTestService(t)
	ctx := context.Background()
	ws := "ws_vs_1"

	// Validation error on empty stream name
	_, err := svc.CreateStage(ctx, ws, model.CreateVSStageRequest{
		Name: "Missing Stream",
	})
	if err == nil {
		t.Fatalf("expected validation error for empty stream_name")
	}

	// Stage 1: Process=4h, Wait=6h, %C&A=90
	s1, err := svc.CreateStage(ctx, ws, model.CreateVSStageRequest{
		StreamName:    "Incident-to-Resolution",
		Code:          "VS-INC-01",
		Name:          "Triage & Classification",
		StageType:     model.VSStageSupport,
		SequenceOrder: 1,
		ProcessHours:  4,
		WaitHours:     6,
		PercentCA:     90,
		IsBottleneck:  false,
	})
	if err != nil {
		t.Fatalf("CreateStage 1 failed: %v", err)
	}

	// Duplicate code conflict
	_, err = svc.CreateStage(ctx, ws, model.CreateVSStageRequest{
		StreamName: "Incident-to-Resolution",
		Code:       "VS-INC-01",
		Name:       "Dup Stage",
	})
	if !errors.Is(err, service.ErrVSStageCodeConflict) {
		t.Fatalf("expected ErrVSStageCodeConflict, got %v", err)
	}

	// Stage 2: Process=6h, Wait=4h, %C&A=70, Bottleneck=true -> Total Process=10h, Total Wait=10h, FlowEfficiency=50%
	_, err = svc.CreateStage(ctx, ws, model.CreateVSStageRequest{
		StreamName:    "Incident-to-Resolution",
		Name:          "Root Cause Fix & Verification",
		StageType:     model.VSStageVerify,
		SequenceOrder: 2,
		ProcessHours:  6,
		WaitHours:     4,
		PercentCA:     70,
		IsBottleneck:  true,
	})
	if err != nil {
		t.Fatalf("CreateStage 2 failed: %v", err)
	}

	analytics, err := svc.GetValueStreamAnalytics(ctx, ws)
	if err != nil {
		t.Fatalf("GetValueStreamAnalytics failed: %v", err)
	}
	if analytics.TotalStages != 2 || analytics.ActiveStages != 2 || analytics.BottleneckStages != 1 {
		t.Fatalf("unexpected stage counts: %+v", analytics)
	}
	if analytics.TotalProcessHours != 10.0 || analytics.TotalWaitHours != 10.0 || analytics.TotalLeadTimeHours != 20.0 {
		t.Fatalf("unexpected lead time metrics: %+v", analytics)
	}
	if analytics.FlowEfficiencyPct != 50.0 || analytics.AvgPercentCA != 80.0 {
		t.Fatalf("unexpected flow efficiency or %%C&A: %+v", analytics)
	}
	if analytics.ValueStreamEfficiencyIndex <= 0 || analytics.ValueStreamEfficiencyIndex > 100 {
		t.Fatalf("expected ValueStreamEfficiencyIndex in (0, 100], got %.2f", analytics.ValueStreamEfficiencyIndex)
	}

	// Update & Delete
	newWait := 2.0
	updated, err := svc.UpdateStage(ctx, s1.ID, model.UpdateVSStageRequest{WaitHours: &newWait})
	if err != nil || updated.WaitHours != 2.0 {
		t.Fatalf("UpdateStage failed: %+v err=%v", updated, err)
	}
	if err := svc.DeleteStage(ctx, s1.ID); err != nil {
		t.Fatalf("DeleteStage failed: %v", err)
	}
}

func TestValueStream_Concurrency(t *testing.T) {
	svc := setupValueStreamTestService(t)
	ctx := context.Background()
	ws := "ws_vs_conc"

	const workers = 10
	var wg sync.WaitGroup
	errCh := make(chan error, workers)
	for i := 0; i < workers; i++ {
		wg.Add(1)
		idx := i
		go func() {
			defer wg.Done()
			_, err := svc.CreateStage(ctx, ws, model.CreateVSStageRequest{
				StreamName:    "Feature-to-Production",
				Name:          fmt.Sprintf("Stage %d", idx),
				StageType:     model.VSStageBuild,
				SequenceOrder: idx + 1,
				ProcessHours:  2,
				WaitHours:     1,
				PercentCA:     95,
			})
			if err != nil {
				errCh <- err
			}
		}()
	}
	wg.Wait()
	close(errCh)
	for err := range errCh {
		t.Fatalf("concurrent CreateStage failed: %v", err)
	}

	_, total, err := svc.ListStages(ctx, model.ValueStreamStageFilter{WorkspaceID: ws})
	if err != nil || total != workers {
		t.Fatalf("expected %d stages, got %d (err=%v)", workers, total, err)
	}
}
