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

func setupDesignTestService(t *testing.T) service.DesignService {
	t.Helper()
	sqliteDB, err := db.InitDB(":memory:")
	if err != nil {
		t.Fatalf("failed to init test db: %v", err)
	}
	sqliteDB.SetMaxOpenConns(1)
	t.Cleanup(func() {
		_ = sqliteDB.Close()
	})
	repo := repository.NewDesignRepository(sqliteDB)
	return service.NewDesignService(repo)
}

func TestDesign_PackageAndNFRLifecycle(t *testing.T) {
	svc := setupDesignTestService(t)
	ctx := context.Background()
	ws := "ws_des_1"

	// Validation failure on empty name
	_, err := svc.CreatePackage(ctx, ws, model.CreateDesignPackageRequest{
		Code: "SDP-001",
	})
	if err == nil {
		t.Fatalf("expected validation error for empty package name")
	}

	// Create SDP
	pkg, err := svc.CreatePackage(ctx, ws, model.CreateDesignPackageRequest{
		Code:        "SDP-PAY-2026",
		Name:        "Real-Time Payments Gateway v2",
		PackageType: model.DesignTypeNewService,
		ServiceTier: model.DesignTier0MissionCritical,
		OwnerID:     "service_architect",
		Status:      model.DesignStatusInDesign,
	})
	if err != nil {
		t.Fatalf("CreatePackage failed: %v", err)
	}

	// Duplicate code conflict
	_, err = svc.CreatePackage(ctx, ws, model.CreateDesignPackageRequest{
		Code: "SDP-PAY-2026",
		Name: "Dup Package",
	})
	if !errors.Is(err, service.ErrDesignPackageCodeConflict) {
		t.Fatalf("expected ErrDesignPackageCodeConflict, got %v", err)
	}

	// Create NFR
	nfr, err := svc.CreateRequirement(ctx, ws, model.CreateDesignRequirementRequest{
		PackageID:          pkg.ID,
		Category:           model.NFRCategoryAvailability,
		Title:              "99.99% Active-Active Uptime",
		AcceptanceCriteria: "Multi-region failover under 30 seconds verified via chaos test",
		Priority:           model.NFRPriorityMustHave,
	})
	if err != nil {
		t.Fatalf("CreateRequirement failed: %v", err)
	}
	if nfr.Status != model.NFRStatusDraft || nfr.VerifiedAt != nil {
		t.Fatalf("expected draft NFR with nil VerifiedAt, got %+v", nfr)
	}

	// Verify NFR -> auto-stamps VerifiedAt
	verified := model.NFRStatusVerified
	verifier := "qa_lead"
	updatedNFR, err := svc.UpdateRequirement(ctx, nfr.ID, model.UpdateDesignRequirementRequest{
		Status:     &verified,
		VerifiedBy: &verifier,
	})
	if err != nil {
		t.Fatalf("UpdateRequirement failed: %v", err)
	}
	if updatedNFR.Status != model.NFRStatusVerified || updatedNFR.VerifiedAt == nil || updatedNFR.VerifiedBy != verifier {
		t.Fatalf("expected verified NFR with VerifiedAt stamped, got %+v", updatedNFR)
	}

	// Delete NFR & SDP
	if err := svc.DeleteRequirement(ctx, nfr.ID); err != nil {
		t.Fatalf("DeleteRequirement failed: %v", err)
	}
	if err := svc.DeletePackage(ctx, pkg.ID); err != nil {
		t.Fatalf("DeletePackage failed: %v", err)
	}
}

func TestDesign_ORRChecksAndAnalytics(t *testing.T) {
	svc := setupDesignTestService(t)
	ctx := context.Background()
	ws := "ws_des_2"

	pkg1, err := svc.CreatePackage(ctx, ws, model.CreateDesignPackageRequest{
		Name:        "Core Billing Engine",
		ServiceTier: model.DesignTier0MissionCritical,
		Status:      model.DesignStatusApproved,
	})
	if err != nil {
		t.Fatalf("CreatePackage 1 failed: %v", err)
	}
	_, err = svc.CreatePackage(ctx, ws, model.CreateDesignPackageRequest{
		Name:        "Internal Reporting Portal",
		ServiceTier: model.DesignTier3Standard,
		Status:      model.DesignStatusHandedOver,
	})
	if err != nil {
		t.Fatalf("CreatePackage 2 failed: %v", err)
	}

	// NFRs: 1 verified, 1 failed -> 50% verification rate
	n1, err := svc.CreateRequirement(ctx, ws, model.CreateDesignRequirementRequest{
		PackageID:          pkg1.ID,
		Category:           model.NFRCategorySecurity,
		Title:              "TLS 1.3 & mTLS Everywhere",
		AcceptanceCriteria: "Zero plaintext internal traffic",
	})
	if err != nil {
		t.Fatalf("CreateRequirement 1 failed: %v", err)
	}
	ver := model.NFRStatusVerified
	if _, err := svc.UpdateRequirement(ctx, n1.ID, model.UpdateDesignRequirementRequest{Status: &ver}); err != nil {
		t.Fatalf("UpdateRequirement 1 failed: %v", err)
	}
	n2, err := svc.CreateRequirement(ctx, ws, model.CreateDesignRequirementRequest{
		PackageID:          pkg1.ID,
		Category:           model.NFRCategoryPerformance,
		Title:              "P99 Latency < 50ms",
		AcceptanceCriteria: "Load test at 10k RPS",
	})
	if err != nil {
		t.Fatalf("CreateRequirement 2 failed: %v", err)
	}
	failNFR := model.NFRStatusFailed
	if _, err := svc.UpdateRequirement(ctx, n2.ID, model.UpdateDesignRequirementRequest{Status: &failNFR}); err != nil {
		t.Fatalf("UpdateRequirement 2 failed: %v", err)
	}

	// ORR Checks: 1 passed, 1 failed -> 50% pass rate
	c1, err := svc.CreateORRCheck(ctx, ws, model.CreateORRCheckRequest{
		PackageID: pkg1.ID,
		CheckArea: model.ORRAreaMonitoringAlerting,
		Title:     "SLO Burn-Rate Alerts Configured",
	})
	if err != nil {
		t.Fatalf("CreateORRCheck 1 failed: %v", err)
	}
	passed := model.ORRStatusPassed
	updatedC1, err := svc.UpdateORRCheck(ctx, c1.ID, model.UpdateORRCheckRequest{Status: &passed})
	if err != nil || updatedC1.CheckedAt == nil {
		t.Fatalf("expected ORR check passed with CheckedAt stamped, got %+v err=%v", updatedC1, err)
	}

	c2, err := svc.CreateORRCheck(ctx, ws, model.CreateORRCheckRequest{
		PackageID: pkg1.ID,
		CheckArea: model.ORRAreaBackupDR,
		Title:     "DR Restore Drill Passed",
	})
	if err != nil {
		t.Fatalf("CreateORRCheck 2 failed: %v", err)
	}
	failedORR := model.ORRStatusFailed
	if _, err := svc.UpdateORRCheck(ctx, c2.ID, model.UpdateORRCheckRequest{Status: &failedORR}); err != nil {
		t.Fatalf("UpdateORRCheck 2 failed: %v", err)
	}

	// Analytics
	analytics, err := svc.GetDesignAnalytics(ctx, ws)
	if err != nil {
		t.Fatalf("GetDesignAnalytics failed: %v", err)
	}
	if analytics.TotalPackages != 2 || analytics.ApprovedPackages != 1 || analytics.HandedOverPackages != 1 {
		t.Fatalf("unexpected package counts: %+v", analytics)
	}
	if analytics.TotalRequirements != 2 || analytics.VerifiedRequirements != 1 || analytics.FailedRequirements != 1 || analytics.NFRVerificationRate != 50.0 {
		t.Fatalf("unexpected NFR metrics: %+v", analytics)
	}
	if analytics.TotalORRChecks != 2 || analytics.PassedORRChecks != 1 || analytics.FailedORRChecks != 1 || analytics.ORRPassRate != 50.0 {
		t.Fatalf("unexpected ORR metrics: %+v", analytics)
	}
	if analytics.TierDistribution[model.DesignTier0MissionCritical] != 1 || analytics.NFRCategoryDistribution[model.NFRCategorySecurity] != 1 {
		t.Fatalf("unexpected distributions: tier=%v cat=%v", analytics.TierDistribution, analytics.NFRCategoryDistribution)
	}
	if analytics.ServiceDesignReadinessIndex <= 0 || analytics.ServiceDesignReadinessIndex > 100 {
		t.Fatalf("expected ServiceDesignReadinessIndex in (0, 100], got %.2f", analytics.ServiceDesignReadinessIndex)
	}
}

func TestDesign_Concurrency(t *testing.T) {
	svc := setupDesignTestService(t)
	ctx := context.Background()
	ws := "ws_des_conc"

	pkg, err := svc.CreatePackage(ctx, ws, model.CreateDesignPackageRequest{
		Name:        "Concurrent Service Design",
		ServiceTier: model.DesignTier1BusinessCritical,
	})
	if err != nil {
		t.Fatalf("CreatePackage failed: %v", err)
	}

	const workers = 10
	var wg sync.WaitGroup
	errCh := make(chan error, workers*2)

	for i := 0; i < workers; i++ {
		wg.Add(2)
		idx := i
		go func() {
			defer wg.Done()
			_, err := svc.CreateRequirement(ctx, ws, model.CreateDesignRequirementRequest{
				PackageID:          pkg.ID,
				Category:           model.NFRCategoryScalability,
				Title:              fmt.Sprintf("Concurrent NFR %d", idx),
				AcceptanceCriteria: "Auto-scales to 5x load",
			})
			if err != nil {
				errCh <- err
			}
		}()
		go func() {
			defer wg.Done()
			_, err := svc.CreateORRCheck(ctx, ws, model.CreateORRCheckRequest{
				PackageID: pkg.ID,
				CheckArea: model.ORRAreaRunbooksKB,
				Title:     fmt.Sprintf("Concurrent ORR Check %d", idx),
			})
			if err != nil {
				errCh <- err
			}
		}()
	}

	wg.Wait()
	close(errCh)

	for err := range errCh {
		t.Fatalf("concurrent design operation failed: %v", err)
	}

	_, reqTotal, err := svc.ListRequirements(ctx, model.DesignRequirementFilter{WorkspaceID: ws, PackageID: pkg.ID})
	if err != nil || reqTotal != workers {
		t.Fatalf("expected %d requirements, got %d (err=%v)", workers, reqTotal, err)
	}
	_, orrTotal, err := svc.ListORRChecks(ctx, model.ORRCheckFilter{WorkspaceID: ws, PackageID: pkg.ID})
	if err != nil || orrTotal != workers {
		t.Fatalf("expected %d ORR checks, got %d (err=%v)", workers, orrTotal, err)
	}
}
