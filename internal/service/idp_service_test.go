package service

import (
	"testing"

	"github.com/JohnMalugu/tsk-mgr-api/internal/db"
	"github.com/JohnMalugu/tsk-mgr-api/internal/model"
	"github.com/JohnMalugu/tsk-mgr-api/internal/repository"
)

func setupIDPTestService(t *testing.T) IDPService {
	t.Helper()
	sqliteDB, err := db.InitDB(":memory:")
	if err != nil {
		t.Fatalf("InitDB failed: %v", err)
	}
	sqliteDB.SetMaxOpenConns(1)
	t.Cleanup(func() { _ = sqliteDB.Close() })

	repo := repository.NewIDPRepository(sqliteDB)
	return NewIDPService(repo)
}

func TestIDP_ComponentsTemplatesScaffoldsAndTechDocs(t *testing.T) {
	svc := setupIDPTestService(t)

	// 1. Register a software component
	comp, err := svc.CreateComponent(model.CreateSoftwareComponentRequest{
		WorkspaceID:   "ws_idp",
		Name:          "billing-service",
		ComponentType: model.IDPCompMicroservice,
		Lifecycle:     model.IDPLifecycleProduction,
		Tier:          "tier_1",
		OwnerTeam:     "team-billing",
		RepoURL:       "https://github.com/org/billing-service",
		Language:      "Go",
	})
	if err != nil {
		t.Fatalf("CreateComponent failed: %v", err)
	}
	if comp.Code == "" || comp.Tier != "tier_1" {
		t.Fatalf("unexpected component: %+v", comp)
	}

	// 2. Publish a Golden Path template and run a scaffold job
	tpl, err := svc.CreateTemplate(model.CreateGoldenTemplateRequest{
		WorkspaceID:    "ws_idp",
		Name:           "Go gRPC Microservice Golden Path",
		Category:       "backend_service",
		TechStack:      "Go, gRPC, OpenTelemetry, Helm",
		Version:        "2.1.0",
		MaintainerTeam: "platform-eng",
	})
	if err != nil {
		t.Fatalf("CreateTemplate failed: %v", err)
	}

	run, err := svc.CreateScaffoldRun(model.CreateScaffoldRunRequest{
		WorkspaceID:   "ws_idp",
		TemplateID:    tpl.ID,
		ComponentName: "invoicing-service",
		RequestedBy:   "alice",
		TargetRepo:    "https://github.com/org/invoicing-service",
	})
	if err != nil {
		t.Fatalf("CreateScaffoldRun failed: %v", err)
	}
	if run.Status != model.ScaffoldRunning {
		t.Fatalf("expected running scaffold status, got %s", run.Status)
	}

	// Verify template usage counter incremented
	tplUpdated, err := svc.GetTemplate(tpl.ID)
	if err != nil || tplUpdated.UsageCount != 1 {
		t.Fatalf("expected template usage_count=1, got %d (err=%v)", tplUpdated.UsageCount, err)
	}

	run, err = svc.CompleteScaffoldRun(run.ID, model.CompleteScaffoldRunRequest{
		Status:          model.ScaffoldSucceeded,
		DurationSeconds: 42,
	})
	if err != nil || run.Status != model.ScaffoldSucceeded || run.CompletedAt == nil {
		t.Fatalf("CompleteScaffoldRun failed: err=%v run=%+v", err, run)
	}

	// 3. Register and publish TechDocs
	doc, err := svc.CreateTechDoc(model.CreateTechDocSiteRequest{
		WorkspaceID: "ws_idp",
		ComponentID: comp.ID,
		Title:       "Billing Service Architecture & Runbooks",
		CoveragePct: 75,
	})
	if err != nil {
		t.Fatalf("CreateTechDoc failed: %v", err)
	}
	doc, err = svc.PublishTechDoc(doc.ID, model.PublishTechDocRequest{CoveragePct: 92})
	if err != nil || doc.CoveragePct != 92 || doc.Status != model.TechDocFresh {
		t.Fatalf("PublishTechDoc failed: err=%v doc=%+v", err, doc)
	}
}
