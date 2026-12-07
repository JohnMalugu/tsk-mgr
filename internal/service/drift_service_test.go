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

func setupDriftTestService(t *testing.T) service.DriftService {
	t.Helper()
	sqliteDB, err := db.InitDB(":memory:")
	if err != nil {
		t.Fatalf("failed to init test db: %v", err)
	}
	sqliteDB.SetMaxOpenConns(1)
	t.Cleanup(func() {
		_ = sqliteDB.Close()
	})
	repo := repository.NewDriftRepository(sqliteDB)
	return service.NewDriftService(repo)
}

func TestDrift_BaselineFindingAndRemediation(t *testing.T) {
	svc := setupDriftTestService(t)
	ctx := context.Background()
	ws := "ws_drf_1"

	// Validation failure on empty name
	_, err := svc.CreateBaseline(ctx, ws, model.CreateConfigBaselineRequest{
		Code: "BSL-001",
	})
	if err == nil {
		t.Fatalf("expected validation error for empty baseline name")
	}

	// Create baseline
	bsl, err := svc.CreateBaseline(ctx, ws, model.CreateConfigBaselineRequest{
		Code:         "BSL-IAM-PROD",
		Name:         "Production IAM Least-Privilege Baseline",
		BaselineType: model.BaselineTypeIAMPolicy,
		Environment:  "production",
		Version:      "3.2.0",
		Checksum:     "sha256:abc123",
	})
	if err != nil {
		t.Fatalf("CreateBaseline failed: %v", err)
	}

	// Duplicate code conflict
	_, err = svc.CreateBaseline(ctx, ws, model.CreateConfigBaselineRequest{
		Code: "BSL-IAM-PROD",
		Name: "Dup Baseline",
	})
	if !errors.Is(err, service.ErrDriftBaselineCodeConflict) {
		t.Fatalf("expected ErrDriftBaselineCodeConflict, got %v", err)
	}

	// Record drift finding -> updates baseline LastCheckedAt
	f1, err := svc.RecordFinding(ctx, ws, model.RecordDriftFindingRequest{
		BaselineID:  bsl.ID,
		ResourceID:  "arn:aws:iam::123:role/AdminRole",
		DriftType:   model.DriftTypePermissionEscalation,
		Severity:    model.DriftSeverityCritical,
		Summary:     "Wildcard AdministratorAccess attached manually",
		ExpectedVal: "ReadOnlyAccess",
		ActualVal:   "AdministratorAccess",
	})
	if err != nil {
		t.Fatalf("RecordFinding 1 failed: %v", err)
	}
	if f1.Status != model.DriftStatusOpen || f1.RemediatedAt != nil {
		t.Fatalf("expected open finding, got %+v", f1)
	}

	refreshedBsl, err := svc.GetBaselineByID(ctx, bsl.ID)
	if err != nil || refreshedBsl.LastCheckedAt == nil {
		t.Fatalf("expected baseline LastCheckedAt stamped, got %+v err=%v", refreshedBsl, err)
	}

	// Record second open finding
	_, err = svc.RecordFinding(ctx, ws, model.RecordDriftFindingRequest{
		BaselineID: bsl.ID,
		ResourceID: "s3://prod-audit-logs",
		DriftType:  model.DriftTypeUnencrypted,
		Severity:   model.DriftSeverityHigh,
		Summary:    "Bucket encryption disabled",
	})
	if err != nil {
		t.Fatalf("RecordFinding 2 failed: %v", err)
	}

	// Remediate f1
	rem, err := svc.RemediateFinding(ctx, f1.ID, model.RemediateDriftRequest{
		RemediatedBy: "secops_bot",
	})
	if err != nil {
		t.Fatalf("RemediateFinding failed: %v", err)
	}
	if rem.Status != model.DriftStatusRemediated || rem.RemediatedAt == nil || rem.RemediatedBy != "secops_bot" {
		t.Fatalf("expected remediated finding, got %+v", rem)
	}

	// Analytics: 1 remediated, 1 open (high) -> 50% remediation rate, 0 critical open
	analytics, err := svc.GetDriftAnalytics(ctx, ws)
	if err != nil {
		t.Fatalf("GetDriftAnalytics failed: %v", err)
	}
	if analytics.TotalBaselines != 1 || analytics.ActiveBaselines != 1 {
		t.Fatalf("unexpected baseline counts: %+v", analytics)
	}
	if analytics.TotalFindings != 2 || analytics.OpenFindings != 1 || analytics.RemediatedFindings != 1 || analytics.CriticalOpenFindings != 0 {
		t.Fatalf("unexpected finding counts: %+v", analytics)
	}
	if analytics.RemediationRatePct != 50.0 || analytics.ConfigIntegrityIndex != 50.0 {
		t.Fatalf("unexpected integrity/remediation metrics: %+v", analytics)
	}
}

func TestDrift_Concurrency(t *testing.T) {
	svc := setupDriftTestService(t)
	ctx := context.Background()
	ws := "ws_drf_conc"

	bsl, err := svc.CreateBaseline(ctx, ws, model.CreateConfigBaselineRequest{
		Name:         "Concurrent K8s Baseline",
		BaselineType: model.BaselineTypeK8sManifest,
	})
	if err != nil {
		t.Fatalf("CreateBaseline failed: %v", err)
	}

	const workers = 10
	var wg sync.WaitGroup
	errCh := make(chan error, workers)
	for i := 0; i < workers; i++ {
		wg.Add(1)
		idx := i
		go func() {
			defer wg.Done()
			_, err := svc.RecordFinding(ctx, ws, model.RecordDriftFindingRequest{
				BaselineID: bsl.ID,
				ResourceID: fmt.Sprintf("deploy/svc-%d", idx),
				DriftType:  model.DriftTypeModified,
				Severity:   model.DriftSeverityMedium,
				Summary:    fmt.Sprintf("Replica count drifted on svc-%d", idx),
			})
			if err != nil {
				errCh <- err
			}
		}()
	}
	wg.Wait()
	close(errCh)
	for err := range errCh {
		t.Fatalf("concurrent RecordFinding failed: %v", err)
	}

	_, total, err := svc.ListFindings(ctx, model.DriftFindingFilter{WorkspaceID: ws, BaselineID: bsl.ID})
	if err != nil || total != workers {
		t.Fatalf("expected %d findings, got %d (err=%v)", workers, total, err)
	}
}
