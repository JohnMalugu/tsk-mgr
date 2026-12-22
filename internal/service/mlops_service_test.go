package service

import (
	"sync"
	"testing"

	"github.com/JohnMalugu/tsk-mgr-api/internal/db"
	"github.com/JohnMalugu/tsk-mgr-api/internal/model"
	"github.com/JohnMalugu/tsk-mgr-api/internal/repository"
)

func setupMLOpsTestService(t *testing.T) MLOpsService {
	t.Helper()
	sqliteDB, err := db.InitDB(":memory:")
	if err != nil {
		t.Fatalf("failed to init db: %v", err)
	}
	sqliteDB.SetMaxOpenConns(1)
	t.Cleanup(func() { _ = sqliteDB.Close() })
	repo := repository.NewMLOpsRepository(sqliteDB)
	return NewMLOpsService(repo)
}

func TestMLOps_RegistryEndpointsBenchmarksAnalyticsAndConcurrency(t *testing.T) {
	svc := setupMLOpsTestService(t)

	// 1. Register ML model
	m, err := svc.CreateModel(model.CreateMLModelRequest{
		WorkspaceID: "ws_ml",
		Name:        "Fraud Detection Transformer",
		Framework:   model.MLFrameworkPyTorch,
		TaskType:    "classification",
		Owner:       "ml-platform",
		Description: "Real-time card transaction fraud scoring",
	})
	if err != nil || m.Code == "" {
		t.Fatalf("CreateModel failed: err=%v m=%+v", err, m)
	}

	// 2. Register version & promote to production
	v1, err := svc.RegisterVersion(model.CreateMLModelVersionRequest{
		ModelID:     m.ID,
		Version:     "v1.2.0",
		ArtifactURI: "gs://ml-artifacts/fraud/v1.2.0/model.pt",
		ParamCountM: 125.5,
		CreatedBy:   "alice",
	})
	if err != nil || v1.Stage != model.MLModelStageDev {
		t.Fatalf("RegisterVersion failed: err=%v v=%+v", err, v1)
	}
	if err := svc.PromoteVersion(v1.ID, model.MLModelStageProduction); err != nil {
		t.Fatalf("PromoteVersion failed: %v", err)
	}

	fetched, err := svc.GetModel(m.ID)
	if err != nil || fetched.LatestVersion != "v1.2.0" || fetched.VersionCount != 1 {
		t.Fatalf("expected latest_version=v1.2.0 count=1, got %+v (err=%v)", fetched, err)
	}

	// 3. Deploy & scale inference endpoint
	ep, err := svc.DeployEndpoint(model.DeployEndpointRequest{
		ModelID:      m.ID,
		Name:         "fraud-prod-us-east",
		Environment:  "prod",
		Accelerator:  "gpu-a100",
		Replicas:     2,
		P95LatencyMs: 18.5,
	})
	if err != nil || ep.Status != model.EndpointStatusHealthy || ep.Version != "v1.2.0" {
		t.Fatalf("DeployEndpoint failed: err=%v ep=%+v", err, ep)
	}
	newReplicas := 4
	scaled, err := svc.UpdateEndpoint(ep.ID, model.UpdateEndpointRequest{Replicas: &newReplicas})
	if err != nil || scaled.Replicas != 4 {
		t.Fatalf("UpdateEndpoint failed: err=%v ep=%+v", err, scaled)
	}

	// 4. Concurrent benchmark recording
	var wg sync.WaitGroup
	errCh := make(chan error, 5)
	for i := 0; i < 5; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			_, err := svc.RecordBenchmark(model.RecordBenchmarkRequest{
				ModelID:    m.ID,
				SuiteName:  "fraud-golden-eval",
				MetricName: "auroc",
				Score:      0.97,
				Threshold:  0.95,
			})
			if err != nil {
				errCh <- err
			}
		}()
	}
	wg.Wait()
	close(errCh)
	for err := range errCh {
		t.Fatalf("concurrent RecordBenchmark error: %v", err)
	}

	// 5. Analytics
	analytics, err := svc.GetAnalytics("ws_ml")
	if err != nil {
		t.Fatalf("GetAnalytics failed: %v", err)
	}
	if analytics.TotalModels != 1 || analytics.ProductionVersions != 1 || analytics.HealthyEndpoints != 1 || analytics.PassedBenchmarks != 5 {
		t.Fatalf("unexpected MLOps analytics: %+v", analytics)
	}
	if analytics.BenchmarkPassRatePct != 100 || analytics.MLOpsReadinessScore != 100 {
		t.Fatalf("expected 100%% readiness score, got %+v", analytics)
	}

	// 6. Cleanup delete check
	if err := svc.DeleteEndpoint(ep.ID); err != nil {
		t.Fatalf("DeleteEndpoint failed: %v", err)
	}
	if err := svc.DeleteVersion(v1.ID); err != nil {
		t.Fatalf("DeleteVersion failed: %v", err)
	}
}
