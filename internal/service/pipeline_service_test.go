package service

import (
	"sync"
	"testing"

	"github.com/JohnMalugu/tsk-mgr-api/internal/db"
	"github.com/JohnMalugu/tsk-mgr-api/internal/model"
	"github.com/JohnMalugu/tsk-mgr-api/internal/repository"
)

func setupPipelineTestService(t *testing.T) DataPipelineService {
	t.Helper()
	sqliteDB, err := db.InitDB(":memory:")
	if err != nil {
		t.Fatalf("failed to init db: %v", err)
	}
	sqliteDB.SetMaxOpenConns(1)
	t.Cleanup(func() { _ = sqliteDB.Close() })
	repo := repository.NewDataPipelineRepository(sqliteDB)
	return NewDataPipelineService(repo)
}

func TestDataPipeline_CRUDAndRunLifecycle(t *testing.T) {
	svc := setupPipelineTestService(t)

	// 1. Create pipeline
	p, err := svc.CreatePipeline(model.CreateDataPipelineRequest{
		WorkspaceID:   "ws_dp",
		Name:          "Orders Daily Warehouse Sync",
		Engine:        model.PipelineEngineDBT,
		SourceSystem:  "postgres_orders",
		TargetSystem:  "bigquery_analytics",
		ScheduleCron:  "0 3 * * *",
		Owner:         "data-eng",
		SLACommitMins: 45,
	})
	if err != nil {
		t.Fatalf("CreatePipeline failed: %v", err)
	}
	if p.Code == "" || p.Status != model.DataPipelineStatusActive {
		t.Fatalf("unexpected pipeline defaults: %+v", p)
	}

	// 2. Update pipeline
	newName := "Orders Hourly Warehouse Sync"
	updated, err := svc.UpdatePipeline(p.ID, model.UpdateDataPipelineRequest{Name: &newName})
	if err != nil || updated.Name != newName {
		t.Fatalf("UpdatePipeline failed: %v, got %+v", err, updated)
	}

	// 3. List pipelines
	items, total, err := svc.ListPipelines(model.DataPipelineFilter{WorkspaceID: "ws_dp", Engine: "dbt"})
	if err != nil || total != 1 || len(items) != 1 {
		t.Fatalf("ListPipelines unexpected: total=%d len=%d err=%v", total, len(items), err)
	}

	// 4. Trigger & complete run
	run, err := svc.TriggerRun(model.TriggerPipelineRunRequest{
		PipelineID:  p.ID,
		TriggeredBy: "airflow-worker",
		TriggerType: "scheduled",
	})
	if err != nil || run.Status != model.DataPipelineRunRunning {
		t.Fatalf("TriggerRun failed: %v, run=%+v", err, run)
	}

	done, err := svc.CompleteRun(run.ID, model.CompletePipelineRunRequest{
		Status:          model.DataPipelineRunSucceeded,
		RowsProcessed:   250000,
		BytesProcessed:  104857600,
		DurationSeconds: 180,
	})
	if err != nil || done.Status != model.DataPipelineRunSucceeded || done.RowsProcessed != 250000 || done.CompletedAt == nil {
		t.Fatalf("CompleteRun failed: %v, done=%+v", err, done)
	}

	// Verify run_count incremented
	fetched, err := svc.GetPipeline(p.ID)
	if err != nil || fetched.RunCount != 1 {
		t.Fatalf("expected run_count=1, got %+v (err=%v)", fetched, err)
	}

	// List runs
	runs, runTotal, err := svc.ListRuns(model.DataPipelineRunFilter{WorkspaceID: "ws_dp", PipelineID: p.ID})
	if err != nil || runTotal != 1 || len(runs) != 1 {
		t.Fatalf("ListRuns unexpected: total=%d len=%d err=%v", runTotal, len(runs), err)
	}
}

func TestDataPipeline_QualityContractsAnalyticsAndConcurrency(t *testing.T) {
	svc := setupPipelineTestService(t)

	p1, err := svc.CreatePipeline(model.CreateDataPipelineRequest{
		WorkspaceID:  "ws_data",
		Name:         "Clickstream Event Ingestion",
		Engine:       model.PipelineEngineFlink,
		SourceSystem: "kafka_events",
		TargetSystem: "iceberg_lakehouse",
	})
	if err != nil {
		t.Fatalf("CreatePipeline p1 failed: %v", err)
	}
	p2, err := svc.CreatePipeline(model.CreateDataPipelineRequest{
		WorkspaceID:  "ws_data",
		Name:         "Finance Ledger Rollup",
		Engine:       model.PipelineEngineSpark,
		SourceSystem: "erp_ledger",
		TargetSystem: "snowflake_fin",
	})
	if err != nil {
		t.Fatalf("CreatePipeline p2 failed: %v", err)
	}

	// Quality checks
	qc1, err := svc.RecordQualityCheck(model.RecordQualityCheckRequest{
		PipelineID: p1.ID,
		CheckName:  "not_null_event_id",
		Dimension:  "completeness",
		Status:     model.QualityCheckPassed,
		FailedRows: 0,
	})
	if err != nil || qc1.Status != model.QualityCheckPassed {
		t.Fatalf("RecordQualityCheck 1 failed: %v", err)
	}
	_, err = svc.RecordQualityCheck(model.RecordQualityCheckRequest{
		PipelineID: p1.ID,
		CheckName:  "freshness_under_5m",
		Dimension:  "timeliness",
		Status:     model.QualityCheckPassed,
		FailedRows: 0,
	})
	if err != nil {
		t.Fatalf("RecordQualityCheck 2 failed: %v", err)
	}
	qcs, qcTotal, err := svc.ListQualityChecks(model.QualityCheckFilter{WorkspaceID: "ws_data", Status: "passed"})
	if err != nil || qcTotal != 2 || len(qcs) != 2 {
		t.Fatalf("ListQualityChecks unexpected: total=%d len=%d err=%v", qcTotal, len(qcs), err)
	}

	// Schema contracts
	sc, err := svc.CreateSchemaContract(model.CreateSchemaContractRequest{
		PipelineID:       p1.ID,
		DatasetName:      "clickstream_v2",
		Version:          "2.1.0",
		Format:           "avro",
		Compatibility:    "backward",
		BreakingDetected: false,
		Owner:            "platform-data",
	})
	if err != nil || sc.BreakingDetected {
		t.Fatalf("CreateSchemaContract failed: %v, sc=%+v", err, sc)
	}
	contracts, scTotal, err := svc.ListSchemaContracts(model.SchemaContractFilter{WorkspaceID: "ws_data"})
	if err != nil || scTotal != 1 || len(contracts) != 1 {
		t.Fatalf("ListSchemaContracts unexpected: total=%d len=%d err=%v", scTotal, len(contracts), err)
	}

	// Concurrent runs on p2
	var wg sync.WaitGroup
	errCh := make(chan error, 5)
	for i := 0; i < 5; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			r, err := svc.TriggerRun(model.TriggerPipelineRunRequest{
				PipelineID:  p2.ID,
				TriggeredBy: "worker",
			})
			if err != nil {
				errCh <- err
				return
			}
			_, err = svc.CompleteRun(r.ID, model.CompletePipelineRunRequest{
				Status:          model.DataPipelineRunSucceeded,
				RowsProcessed:   10000,
				BytesProcessed:  4096000,
				DurationSeconds: 60,
			})
			if err != nil {
				errCh <- err
			}
		}()
	}
	wg.Wait()
	close(errCh)
	for err := range errCh {
		t.Fatalf("concurrent run error: %v", err)
	}

	// Analytics
	analytics, err := svc.GetAnalytics("ws_data")
	if err != nil {
		t.Fatalf("GetAnalytics failed: %v", err)
	}
	if analytics.TotalPipelines != 2 || analytics.TotalRuns != 5 || analytics.SucceededRuns != 5 || analytics.TotalRowsProcessed != 50000 {
		t.Fatalf("unexpected analytics: %+v", analytics)
	}
	if analytics.QualityPassRatePct != 100 || analytics.DataReliabilityScore != 100 {
		t.Fatalf("expected 100%% quality & reliability score, got %+v", analytics)
	}

	// Cleanup delete checks
	if err := svc.DeleteQualityCheck(qc1.ID); err != nil {
		t.Fatalf("DeleteQualityCheck failed: %v", err)
	}
	if err := svc.DeleteSchemaContract(sc.ID); err != nil {
		t.Fatalf("DeleteSchemaContract failed: %v", err)
	}
}
