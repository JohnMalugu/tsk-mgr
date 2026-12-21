package service

import (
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
