package service

import (
	"sync"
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

func TestRunbook_SchedulesApprovalsAnalyticsAndConcurrency(t *testing.T) {
	svc := setupRunbookTestService(t)

	rb1, err := svc.CreateRunbook(model.CreateOpsRunbookRequest{
		WorkspaceID:     "ws_ops",
		Title:           "Rotate TLS Certificates",
		Category:        model.RunbookCatSecurity,
		ServiceName:     "edge-gateway",
		AutomationLevel: model.RunbookAutoFullyAuto,
	})
	if err != nil {
		t.Fatalf("CreateRunbook rb1 failed: %v", err)
	}
	rb2, err := svc.CreateRunbook(model.CreateOpsRunbookRequest{
		WorkspaceID:     "ws_ops",
		Title:           "Manual Cache Flush",
		Category:        model.RunbookCatMaintenance,
		ServiceName:     "redis-cluster",
		AutomationLevel: model.RunbookAutoManual,
	})
	if err != nil {
		t.Fatalf("CreateRunbook rb2 failed: %v", err)
	}

	// Schedules
	enabled := true
	sc, err := svc.CreateSchedule(model.CreateOpsRunbookScheduleRequest{
		RunbookID:   rb1.ID,
		CronExpr:    "0 2 * * 0",
		Environment: "prod",
		Enabled:     &enabled,
		CreatedBy:   "secops",
	})
	if err != nil || !sc.Enabled {
		t.Fatalf("CreateSchedule failed: %v, sc=%+v", err, sc)
	}
	scheds, scTotal, err := svc.ListSchedules(model.OpsRunbookScheduleFilter{WorkspaceID: "ws_ops", Enabled: &enabled})
	if err != nil || scTotal != 1 || len(scheds) != 1 {
		t.Fatalf("ListSchedules unexpected: total=%d len=%d err=%v", scTotal, len(scheds), err)
	}

	// Execution + Peer Approval Gate
	ex, err := svc.TriggerExecution(model.TriggerRunbookRequest{
		RunbookID:   rb1.ID,
		TriggeredBy: "bob",
		Environment: "prod",
	})
	if err != nil {
		t.Fatalf("TriggerExecution failed: %v", err)
	}
	app, err := svc.RequestApproval(model.RequestRunbookApprovalRequest{
		ExecutionID: ex.ID,
		RequestedBy: "bob",
		Comment:     "Prod cert rotation requires peer sign-off",
	})
	if err != nil || app.Status != model.RunbookApprovalPending {
		t.Fatalf("RequestApproval failed: %v, app=%+v", err, app)
	}

	decided, err := svc.DecideApproval(app.ID, model.DecideRunbookApprovalRequest{
		Approver: "carol",
		Status:   model.RunbookApprovalApproved,
		Comment:  "LGTM",
	})
	if err != nil || decided.Status != model.RunbookApprovalApproved || decided.Approver != "carol" || decided.DecidedAt == nil {
		t.Fatalf("DecideApproval failed: %v, decided=%+v", err, decided)
	}

	apps, appTotal, err := svc.ListApprovals(model.OpsRunbookApprovalFilter{WorkspaceID: "ws_ops", Status: "approved"})
	if err != nil || appTotal != 1 || len(apps) != 1 {
		t.Fatalf("ListApprovals unexpected: total=%d len=%d err=%v", appTotal, len(apps), err)
	}

	_, err = svc.CompleteExecution(ex.ID, model.CompleteRunbookExecutionRequest{
		Status:          model.RunbookExecSucceeded,
		DurationSeconds: 120,
		OutputSummary:   "certs rotated",
	})
	if err != nil {
		t.Fatalf("CompleteExecution failed: %v", err)
	}

	// Concurrent execution triggers on rb2
	var wg sync.WaitGroup
	errCh := make(chan error, 5)
	for i := 0; i < 5; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			exec, err := svc.TriggerExecution(model.TriggerRunbookRequest{
				RunbookID:   rb2.ID,
				TriggeredBy: "worker",
			})
			if err != nil {
				errCh <- err
				return
			}
			_, err = svc.CompleteExecution(exec.ID, model.CompleteRunbookExecutionRequest{
				Status:          model.RunbookExecSucceeded,
				DurationSeconds: 30,
			})
			if err != nil {
				errCh <- err
			}
		}()
	}
	wg.Wait()
	close(errCh)
	for err := range errCh {
		t.Fatalf("concurrent execution error: %v", err)
	}

	// Analytics
	analytics, err := svc.GetAnalytics("ws_ops")
	if err != nil {
		t.Fatalf("GetAnalytics failed: %v", err)
	}
	if analytics.TotalRunbooks != 2 || analytics.AutomatedRunbooks != 1 || analytics.TotalExecutions != 6 || analytics.SucceededExecutions != 6 {
		t.Fatalf("unexpected analytics: %+v", analytics)
	}
	if analytics.ExecutionSuccessRatePct != 100 {
		t.Fatalf("expected 100%% success rate, got %v", analytics.ExecutionSuccessRatePct)
	}

	// Cleanup delete checks
	if err := svc.DeleteSchedule(sc.ID); err != nil {
		t.Fatalf("DeleteSchedule failed: %v", err)
	}
	if err := svc.DeleteApproval(app.ID); err != nil {
		t.Fatalf("DeleteApproval failed: %v", err)
	}
}
