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

func setupSDLCTestService(t *testing.T) service.SDLCService {
	t.Helper()
	sqliteDB, err := db.InitDB(":memory:")
	if err != nil {
		t.Fatalf("failed to init test db: %v", err)
	}
	sqliteDB.SetMaxOpenConns(1)
	t.Cleanup(func() {
		_ = sqliteDB.Close()
	})
	repo := repository.NewSDLCRepository(sqliteDB)
	return service.NewSDLCService(repo)
}

func TestSDLC_ArtifactLifecycleAndAnalytics(t *testing.T) {
	svc := setupSDLCTestService(t)
	ctx := context.Background()
	ws := "ws_sdlc_1"

	// Validation error on empty name
	_, err := svc.CreateArtifact(ctx, ws, model.CreateSDLCArtifactRequest{
		Code: "SVC-001",
	})
	if err == nil {
		t.Fatalf("expected validation error for empty artifact name")
	}

	// Create artifact 1
	a1, err := svc.CreateArtifact(ctx, ws, model.CreateSDLCArtifactRequest{
		Code:            "SVC-AUTH-01",
		Name:            "Identity & Auth Service",
		ArtifactType:    model.SDLCTypeMicroservice,
		Language:        "go",
		CICDMaturity:    model.CICDCdProduction,
		TestCoveragePct: 90,
		TechDebtScore:   10,
		LeadTimeHours:   4,
		Status:          model.SDLCStatusActive,
	})
	if err != nil {
		t.Fatalf("CreateArtifact 1 failed: %v", err)
	}

	// Duplicate code conflict
	_, err = svc.CreateArtifact(ctx, ws, model.CreateSDLCArtifactRequest{
		Code: "SVC-AUTH-01",
		Name: "Dup Auth",
	})
	if !errors.Is(err, service.ErrSDLCArtifactCodeConflict) {
		t.Fatalf("expected ErrSDLCArtifactCodeConflict, got %v", err)
	}

	// Create artifact 2
	_, err = svc.CreateArtifact(ctx, ws, model.CreateSDLCArtifactRequest{
		Name:            "Web Admin Console",
		ArtifactType:    model.SDLCTypeFrontendApp,
		Language:        "typescript",
		CICDMaturity:    model.CICDCIOnly,
		TestCoveragePct: 70,
		TechDebtScore:   30,
		LeadTimeHours:   20,
		Status:          model.SDLCStatusActive,
	})
	if err != nil {
		t.Fatalf("CreateArtifact 2 failed: %v", err)
	}

	// Analytics
	analytics, err := svc.GetSDLCAnalytics(ctx, ws)
	if err != nil {
		t.Fatalf("GetSDLCAnalytics failed: %v", err)
	}
	if analytics.TotalArtifacts != 2 || analytics.ActiveArtifacts != 2 || analytics.ProdCDArtifacts != 1 {
		t.Fatalf("unexpected artifact counts: %+v", analytics)
	}
	if analytics.AvgTestCoveragePct != 80.0 || analytics.AvgTechDebtScore != 20.0 || analytics.AvgLeadTimeHours != 12.0 {
		t.Fatalf("unexpected DORA/quality averages: %+v", analytics)
	}
	if analytics.MaturityDistribution[model.CICDCdProduction] != 1 || analytics.LanguageDistribution["go"] != 1 {
		t.Fatalf("unexpected distributions: mat=%v lang=%v", analytics.MaturityDistribution, analytics.LanguageDistribution)
	}
	if analytics.SDLCMaturityIndex <= 0 || analytics.SDLCMaturityIndex > 100 {
		t.Fatalf("expected SDLCMaturityIndex in (0, 100], got %.2f", analytics.SDLCMaturityIndex)
	}

	// Update & Delete
	newCov := 95.0
	updated, err := svc.UpdateArtifact(ctx, a1.ID, model.UpdateSDLCArtifactRequest{TestCoveragePct: &newCov})
	if err != nil || updated.TestCoveragePct != 95.0 {
		t.Fatalf("UpdateArtifact failed: %+v err=%v", updated, err)
	}
	if err := svc.DeleteArtifact(ctx, a1.ID); err != nil {
		t.Fatalf("DeleteArtifact failed: %v", err)
	}
}

func TestSDLC_Concurrency(t *testing.T) {
	svc := setupSDLCTestService(t)
	ctx := context.Background()
	ws := "ws_sdlc_conc"

	const workers = 10
	var wg sync.WaitGroup
	errCh := make(chan error, workers)
	for i := 0; i < workers; i++ {
		wg.Add(1)
		idx := i
		go func() {
			defer wg.Done()
			_, err := svc.CreateArtifact(ctx, ws, model.CreateSDLCArtifactRequest{
				Name:            fmt.Sprintf("Concurrent Service %d", idx),
				Language:        "go",
				CICDMaturity:    model.CICDCdProduction,
				TestCoveragePct: 85,
				TechDebtScore:   15,
			})
			if err != nil {
				errCh <- err
			}
		}()
	}
	wg.Wait()
	close(errCh)
	for err := range errCh {
		t.Fatalf("concurrent CreateArtifact failed: %v", err)
	}

	_, total, err := svc.ListArtifacts(ctx, model.SDLCArtifactFilter{WorkspaceID: ws})
	if err != nil || total != workers {
		t.Fatalf("expected %d artifacts, got %d (err=%v)", workers, total, err)
	}
}
