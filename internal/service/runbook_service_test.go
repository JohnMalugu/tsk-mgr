package service

import (
	"testing"

	"github.com/JohnMalugu/tsk-mgr-api/internal/db"
	"github.com/JohnMalugu/tsk-mgr-api/internal/model"
	"github.com/JohnMalugu/tsk-mgr-api/internal/repository"
)

func setupRunbookTestService(t *testing.T) RunbookService {
	t.Helper()
	sqliteDB, err := db.InitDB(":memory:")
	if err != nil {
		t.Fatalf("failed to init db: %v", err)
	}
	sqliteDB.SetMaxOpenConns(1)
	t.Cleanup(func() { _ = sqliteDB.Close() })
	repo := repository.NewRunbookRepository(sqliteDB)
	return NewRunbookService(repo)
}

func TestRunbook_PlaybooksStepsAndExecutions(t *testing.T) {
	svc := setupRunbookTestService(t)

	// 1. Create a playbook
	rb, err := svc.CreateRunbook(model.CreateOpsRunbookRequest{
		WorkspaceID:      "ws_rb",
		Title:            "Primary DB Failover",
		Category:         model.RunbookCatIncidentResponse,
		ServiceName:      "postgres-primary",
		AutomationLevel:  model.RunbookAutoFullyAuto,
		EstimatedMinutes: 10,
		Owner:            "sre-oncall",
	})
	if err != nil {
		t.Fatalf("CreateRunbook failed: %v", err)
	}
	if rb.Code == "" || rb.Status != "active" {
		t.Fatalf("unexpected runbook defaults: %+v", rb)
	}

	// 2. Update playbook
	newTitle := "Primary DB Failover v2"
	updated, err := svc.UpdateRunbook(rb.ID, model.UpdateOpsRunbookRequest{Title: &newTitle})
	if err != nil || updated.Title != newTitle {
		t.Fatalf("UpdateRunbook failed: %v, got %+v", err, updated)
	}

	// 3. Add ordered steps and list
	step1, err := svc.AddStep(model.CreateOpsRunbookStepRequest{
		RunbookID:      rb.ID,
		StepOrder:      1,
		Title:          "Drain traffic",
		StepType:       model.RunbookStepK8sRollout,
		CommandOrURL:   "kubectl cordon node-1",
		TimeoutSeconds: 60,
	})
	if err != nil {
		t.Fatalf("AddStep 1 failed: %v", err)
	}
	_, err = svc.AddStep(model.CreateOpsRunbookStepRequest{
		RunbookID:    rb.ID,
		StepOrder:    2,
		Title:        "Promote standby",
		StepType:     model.RunbookStepShell,
		CommandOrURL: "pg_ctl promote",
	})
	if err != nil {
		t.Fatalf("AddStep 2 failed: %v", err)
	}

	steps, err := svc.ListSteps(rb.ID)
	if err != nil || len(steps) != 2 || steps[0].StepOrder != 1 || steps[1].StepOrder != 2 {
		t.Fatalf("ListSteps unexpected: err=%v steps=%+v", err, steps)
	}

	if err := svc.DeleteStep(step1.ID); err != nil {
		t.Fatalf("DeleteStep failed: %v", err)
	}

	// 4. Trigger & complete execution
	ex, err := svc.TriggerExecution(model.TriggerRunbookRequest{
		RunbookID:     rb.ID,
		TriggeredBy:   "alice",
		TriggerSource: "alertmanager",
		Environment:   "prod",
	})
	if err != nil || ex.Status != model.RunbookExecRunning {
		t.Fatalf("TriggerExecution failed: %v, ex=%+v", err, ex)
	}

	completed, err := svc.CompleteExecution(ex.ID, model.CompleteRunbookExecutionRequest{
		Status:          model.RunbookExecSucceeded,
		DurationSeconds: 45,
		OutputSummary:   "standby promoted cleanly",
	})
	if err != nil || completed.Status != model.RunbookExecSucceeded || completed.DurationSeconds != 45 || completed.CompletedAt == nil {
		t.Fatalf("CompleteExecution failed: %v, ex=%+v", err, completed)
	}

	// Verify execution count incremented on playbook
	fetched, err := svc.GetRunbook(rb.ID)
	if err != nil || fetched.ExecutionCount != 1 {
		t.Fatalf("expected execution_count=1, got %+v (err=%v)", fetched, err)
	}

	// List executions
	execs, total, err := svc.ListExecutions(model.RunbookExecutionFilter{WorkspaceID: "ws_rb", RunbookID: rb.ID})
	if err != nil || total != 1 || len(execs) != 1 {
		t.Fatalf("ListExecutions unexpected: total=%d len=%d err=%v", total, len(execs), err)
	}
}
