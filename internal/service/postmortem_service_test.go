package service

import (
	"fmt"
	"sync"
	"testing"

	"github.com/JohnMalugu/tsk-mgr-api/internal/db"
	"github.com/JohnMalugu/tsk-mgr-api/internal/model"
	"github.com/JohnMalugu/tsk-mgr-api/internal/repository"
)

func setupPostmortemTestService(t *testing.T) PostmortemService {
	t.Helper()
	sqliteDB, err := db.InitDB(":memory:")
	if err != nil {
		t.Fatalf("InitDB failed: %v", err)
	}
	sqliteDB.SetMaxOpenConns(1)
	t.Cleanup(func() { _ = sqliteDB.Close() })

	repo := repository.NewPostmortemRepository(sqliteDB)
	return NewPostmortemService(repo)
}

func TestPostmortem_ReportsActionsAndAnalytics(t *testing.T) {
	svc := setupPostmortemTestService(t)

	// 1. Author and publish a SEV1 postmortem
	pm, err := svc.CreatePostmortem(model.CreatePostmortemRequest{
		WorkspaceID:           "ws_pm",
		IncidentRef:           "INC-2026-409",
		Title:                 "Redis Connection Pool Exhaustion",
		Severity:              "sev1",
		ImpactSummary:         "Elevated 503 errors on checkout for 14 minutes",
		RootCause:             "Unbounded retry loop after primary shard failover",
		DetectionMinutes:      3.5,
		MitigationMinutes:     14.0,
		CustomerImpactMinutes: 14.0,
		Author:                "sre-oncall",
	})
	if err != nil || pm.Status != model.PMStatusDraft {
		t.Fatalf("CreatePostmortem failed: err=%v pm=%+v", err, pm)
	}

	pm, err = svc.PublishPostmortem(pm.ID)
	if err != nil || pm.Status != model.PMStatusPublished || pm.PublishedAt == nil {
		t.Fatalf("PublishPostmortem failed: err=%v pm=%+v", err, pm)
	}

	// 2. Attach and complete a prevention action item
	act, err := svc.CreateActionItem(model.CreatePostmortemActionRequest{
		WorkspaceID:  "ws_pm",
		PostmortemID: pm.ID,
		Title:        "Add jittered exponential backoff and circuit breaker to Redis client",
		Category:     model.PMActionPrevention,
		Priority:     "p0",
		Owner:        "platform-team",
		DueInDays:    7,
	})
	if err != nil || act.Status != "open" || act.DueDate == nil {
		t.Fatalf("CreateActionItem failed: err=%v act=%+v", err, act)
	}

	act, err = svc.CompleteActionItem(act.ID)
	if err != nil || act.Status != "completed" || act.CompletedAt == nil {
		t.Fatalf("CompleteActionItem failed: err=%v act=%+v", err, act)
	}

	// 3. Verify analytics & LearningCultureScore
	analytics, err := svc.GetAnalytics("ws_pm")
	if err != nil {
		t.Fatalf("GetAnalytics failed: %v", err)
	}
	if analytics.TotalPostmortems != 1 || analytics.PublishedPostmortems != 1 || analytics.CompletedActionItems != 1 {
		t.Fatalf("unexpected postmortem analytics: %+v", analytics)
	}
	if analytics.LearningCultureScore != 100 {
		t.Fatalf("expected LearningCultureScore 100, got %.2f", analytics.LearningCultureScore)
	}
}

func TestPostmortem_Concurrency(t *testing.T) {
	svc := setupPostmortemTestService(t)

	pm, err := svc.CreatePostmortem(model.CreatePostmortemRequest{
		WorkspaceID: "ws_pm_conc",
		Title:       "Concurrent Postmortem",
		RootCause:   "Load spike",
	})
	if err != nil {
		t.Fatalf("CreatePostmortem failed: %v", err)
	}

	var wg sync.WaitGroup
	errs := make(chan error, 10)
	for i := 0; i < 10; i++ {
		wg.Add(1)
		go func(idx int) {
			defer wg.Done()
			_, err := svc.CreateActionItem(model.CreatePostmortemActionRequest{
				WorkspaceID:  "ws_pm_conc",
				PostmortemID: pm.ID,
				Title:        fmt.Sprintf("Follow-up Action %d", idx),
			})
			if err != nil {
				errs <- err
			}
		}(i)
	}
	wg.Wait()
	close(errs)
	for err := range errs {
		t.Fatalf("concurrent postmortem error: %v", err)
	}

	analytics, err := svc.GetAnalytics("ws_pm_conc")
	if err != nil {
		t.Fatalf("GetAnalytics failed: %v", err)
	}
	if analytics.TotalActionItems != 10 {
		t.Fatalf("expected 10 action items, got %d", analytics.TotalActionItems)
	}
}
