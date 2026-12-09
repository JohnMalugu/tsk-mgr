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

func setupDataGovTestService(t *testing.T) service.DataGovService {
	t.Helper()
	sqliteDB, err := db.InitDB(":memory:")
	if err != nil {
		t.Fatalf("failed to init test db: %v", err)
	}
	sqliteDB.SetMaxOpenConns(1)
	t.Cleanup(func() {
		_ = sqliteDB.Close()
	})
	repo := repository.NewDataGovRepository(sqliteDB)
	return service.NewDataGovService(repo)
}

func TestDataGov_AssetsPoliciesAndDSARs(t *testing.T) {
	svc := setupDataGovTestService(t)
	ctx := context.Background()
	ws := "ws_dg_1"

	// Validation failure on empty name
	_, err := svc.CreateAsset(ctx, ws, model.CreateDataAssetRequest{Code: "DAT-001"})
	if err == nil {
		t.Fatalf("expected validation error for empty asset name")
	}

	// Create PII Data Asset
	asset, err := svc.CreateAsset(ctx, ws, model.CreateDataAssetRequest{
		Code:              "DAT-CUST-PII",
		Name:              "Customer Identity Warehouse",
		AssetType:         model.DataAssetDataLake,
		Classification:    model.DataClassRestrictedPII,
		RetentionDays:     730,
		EncryptionEnabled: true,
	})
	if err != nil {
		t.Fatalf("CreateAsset failed: %v", err)
	}

	// Duplicate code conflict
	_, err = svc.CreateAsset(ctx, ws, model.CreateDataAssetRequest{
		Code: "DAT-CUST-PII",
		Name: "Dup Warehouse",
	})
	if !errors.Is(err, service.ErrDataAssetCodeConflict) {
		t.Fatalf("expected ErrDataAssetCodeConflict, got %v", err)
	}

	// Policy
	_, err = svc.CreatePolicy(ctx, ws, model.CreateDataPolicyRequest{
		Code:            "POL-GDPR-RET",
		Name:            "GDPR 2-Year PII Retention",
		PolicyType:      model.DataPolicyRetention,
		Regulation:      model.DataRegGDPR,
		RetentionDays:   730,
		EnforcementMode: model.PolicyEnforceAutomatedBlock,
	})
	if err != nil {
		t.Fatalf("CreatePolicy failed: %v", err)
	}

	// DSAR creation & completion
	dsar, err := svc.CreateDSAR(ctx, ws, model.CreateDSARRequest{
		RequestType:    model.DSARTypeErasure,
		RequesterEmail: "citizen@example.eu",
		Regulation:     model.DataRegGDPR,
	})
	if err != nil {
		t.Fatalf("CreateDSAR failed: %v", err)
	}
	if dsar.Status != model.DSARStatusReceived || dsar.CompletedAt != nil {
		t.Fatalf("unexpected initial DSAR: %+v", dsar)
	}

	completed, err := svc.CompleteDSAR(ctx, dsar.ID)
	if err != nil {
		t.Fatalf("CompleteDSAR failed: %v", err)
	}
	if completed.Status != model.DSARStatusCompleted || completed.CompletedAt == nil {
		t.Fatalf("expected completed DSAR with CompletedAt stamped, got %+v", completed)
	}

	// AI Model linked to training asset & bias audit update
	aim, err := svc.CreateAIModel(ctx, ws, model.CreateAIModelRequest{
		Code:            "AIM-CREDIT-01",
		Name:            "Credit Risk Scoring Engine",
		ModelType:       model.AIModelPredictiveML,
		RiskTier:        model.AIRiskHighRisk,
		TrainingAssetID: asset.ID,
		BiasAuditStatus: model.AIBiasNotAudited,
		Status:          model.AIModelStaging,
	})
	if err != nil {
		t.Fatalf("CreateAIModel failed: %v", err)
	}
	if aim.LastAuditedAt != nil {
		t.Fatalf("expected nil LastAuditedAt for not_audited model")
	}

	passed := model.AIBiasPassed
	audited, err := svc.UpdateAIModel(ctx, aim.ID, model.UpdateAIModelRequest{BiasAuditStatus: &passed})
	if err != nil || audited.LastAuditedAt == nil {
		t.Fatalf("expected LastAuditedAt stamped after bias audit pass, got %+v err=%v", audited, err)
	}

	// Data Quality Incident & resolution
	inc, err := svc.CreateDQIncident(ctx, ws, model.CreateDQIncidentRequest{
		AssetID:      asset.ID,
		IncidentType: model.DQIncidentPIIExposure,
		Severity:     model.DQSeverityCritical,
		Title:        "Unmasked email column in staging view",
	})
	if err != nil {
		t.Fatalf("CreateDQIncident failed: %v", err)
	}
	resInc, err := svc.ResolveDQIncident(ctx, inc.ID, model.ResolveDQIncidentRequest{ResolvedBy: "dpo_1"})
	if err != nil || resInc.Status != model.DQStatusResolved || resInc.ResolvedAt == nil {
		t.Fatalf("expected resolved DQ incident, got %+v err=%v", resInc, err)
	}

	// Analytics
	analytics, err := svc.GetDataGovAnalytics(ctx, ws)
	if err != nil {
		t.Fatalf("GetDataGovAnalytics failed: %v", err)
	}
	if analytics.TotalAssets != 1 || analytics.SensitivePIIAssets != 1 || analytics.EncryptionCoveragePct != 100.0 {
		t.Fatalf("unexpected asset analytics: %+v", analytics)
	}
	if analytics.ActivePolicies != 1 || analytics.CompletedDSARs != 1 || analytics.HighRiskAIModels != 1 || analytics.AuditedAIModels != 1 || analytics.ResolvedDQIncidents != 1 {
		t.Fatalf("unexpected governance analytics: %+v", analytics)
	}
	if analytics.DataGovHealthIndex != 100.0 {
		t.Fatalf("expected DataGovHealthIndex 100.0, got %.2f", analytics.DataGovHealthIndex)
	}
}

func TestDataGov_Concurrency(t *testing.T) {
	svc := setupDataGovTestService(t)
	ctx := context.Background()
	ws := "ws_dg_conc"

	asset, err := svc.CreateAsset(ctx, ws, model.CreateDataAssetRequest{
		Name:              "Concurrent ML Feature Store",
		AssetType:         model.DataAssetMLDataset,
		EncryptionEnabled: true,
	})
	if err != nil {
		t.Fatalf("CreateAsset failed: %v", err)
	}

	const workers = 10
	var wg sync.WaitGroup
	errCh := make(chan error, workers*2)
	for i := 0; i < workers; i++ {
		wg.Add(2)
		idx := i
		go func() {
			defer wg.Done()
			_, err := svc.CreateDSAR(ctx, ws, model.CreateDSARRequest{
				RequestType:    model.DSARTypeAccess,
				RequesterEmail: fmt.Sprintf("user%d@example.com", idx),
			})
			if err != nil {
				errCh <- err
			}
		}()
		go func() {
			defer wg.Done()
			_, err := svc.CreateDQIncident(ctx, ws, model.CreateDQIncidentRequest{
				AssetID:      asset.ID,
				IncidentType: model.DQIncidentFreshnessMiss,
				Severity:     model.DQSeverityLow,
				Title:        fmt.Sprintf("Stale partition %d", idx),
			})
			if err != nil {
				errCh <- err
			}
		}()
	}
	wg.Wait()
	close(errCh)
	for err := range errCh {
		t.Fatalf("concurrent datagov operation failed: %v", err)
	}

	_, dsarTotal, err := svc.ListDSARs(ctx, model.DSARFilter{WorkspaceID: ws})
	if err != nil || dsarTotal != workers {
		t.Fatalf("expected %d DSARs, got %d (err=%v)", workers, dsarTotal, err)
	}
	_, incTotal, err := svc.ListDQIncidents(ctx, model.DQIncidentFilter{WorkspaceID: ws, AssetID: asset.ID})
	if err != nil || incTotal != workers {
		t.Fatalf("expected %d incidents, got %d (err=%v)", workers, incTotal, err)
	}
}
