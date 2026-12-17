package service

import (
	"fmt"
	"sync"
	"testing"

	"github.com/JohnMalugu/tsk-mgr-api/internal/db"
	"github.com/JohnMalugu/tsk-mgr-api/internal/model"
	"github.com/JohnMalugu/tsk-mgr-api/internal/repository"
)

func setupDRTestService(t *testing.T) DRService {
	t.Helper()
	sqliteDB, err := db.InitDB(":memory:")
	if err != nil {
		t.Fatalf("InitDB failed: %v", err)
	}
	sqliteDB.SetMaxOpenConns(1)
	t.Cleanup(func() { _ = sqliteDB.Close() })

	repo := repository.NewDRRepository(sqliteDB)
	return NewDRService(repo)
}

func TestDR_PlansBackupsDrillsAlertsAndAnalytics(t *testing.T) {
	svc := setupDRTestService(t)

	// 1. Register a mission-critical failover plan (RPO=5m, RTO=30m)
	plan, err := svc.CreatePlan(model.CreateFailoverPlanRequest{
		WorkspaceID:     "ws_dr",
		Name:            "Core Ledger Multi-Region DR",
		ServiceName:     "ledger-db",
		Tier:            model.DRTierMissionCritical,
		PrimaryRegion:   "us-east-1",
		FailoverRegion:  "us-west-2",
		RPOMinutes:      5,
		RTOMinutes:      30,
		ReplicationMode: model.DRRepSynchronous,
		Owner:           "sre-storage",
	})
	if err != nil {
		t.Fatalf("CreatePlan failed: %v", err)
	}
	if plan.Status != model.DRPlanReady || plan.RPOMinutes != 5 || plan.RTOMinutes != 30 {
		t.Fatalf("unexpected plan: %+v", plan)
	}

	// 2. Register and verify an encrypted immutable backup snapshot
	bkp, err := svc.CreateBackup(model.CreateDRBackupRequest{
		WorkspaceID:  "ws_dr",
		PlanID:       plan.ID,
		StorageVault: "s3://dr-vault-us-west-2/ledger",
		BackupType:   model.DRBackupFull,
		SizeGB:       420.5,
		Encrypted:    true,
		Immutable:    true,
	})
	if err != nil || bkp.Status != model.DRBackupCompleted {
		t.Fatalf("CreateBackup failed: err=%v bkp=%+v", err, bkp)
	}

	bkp, err = svc.VerifyBackup(bkp.ID)
	if err != nil || bkp.Status != model.DRBackupVerified || bkp.VerifiedAt == nil {
		t.Fatalf("VerifyBackup failed: err=%v bkp=%+v", err, bkp)
	}

	// 3. Start and complete a failover drill meeting both RPO & RTO -> passed + stamps plan.last_tested_at
	drill, err := svc.StartDrill(model.CreateDRDrillRequest{
		WorkspaceID: "ws_dr",
		PlanID:      plan.ID,
		DrillType:   model.DRDrillFullRegionFailover,
	})
	if err != nil || drill.Status != model.DRDrillRunning {
		t.Fatalf("StartDrill failed: err=%v drill=%+v", err, drill)
	}

	drill, err = svc.CompleteDrill(drill.ID, model.CompleteDRDrillRequest{
		AchievedRPOMinutes: 2,
		AchievedRTOMinutes: 19,
		Findings:           "Traffic shifted via Route53 within 19m with 2m RPO",
	})
	if err != nil || drill.Status != model.DRDrillPassed || !drill.RPOMet || !drill.RTOMet {
		t.Fatalf("CompleteDrill failed: err=%v drill=%+v", err, drill)
	}

	reloadedPlan, err := svc.GetPlan(plan.ID)
	if err != nil || reloadedPlan.LastTestedAt == nil {
		t.Fatalf("expected plan.last_tested_at stamped after drill, got err=%v", err)
	}

	// 4. Create and resolve a replication lag alert
	alert, err := svc.CreateReplicationAlert(model.CreateDRReplicationAlertRequest{
		WorkspaceID:      "ws_dr",
		PlanID:           plan.ID,
		LagSeconds:       150,
		ThresholdSeconds: 60,
	})
	if err != nil || alert.Severity != "critical" || alert.Status != "open" {
		t.Fatalf("CreateReplicationAlert failed: err=%v alert=%+v", err, alert)
	}

	alert, err = svc.ResolveReplicationAlert(alert.ID, model.ResolveDRReplicationAlertRequest{
		Resolution: "Increased WAL sender bandwidth; lag back under 5s",
	})
	if err != nil || alert.Status != "resolved" || alert.ResolvedAt == nil {
		t.Fatalf("ResolveReplicationAlert failed: err=%v alert=%+v", err, alert)
	}

	// 5. Verify executive DR analytics & readiness index
	analytics, err := svc.GetAnalytics("ws_dr")
	if err != nil {
		t.Fatalf("GetAnalytics failed: %v", err)
	}
	if analytics.TotalPlans != 1 || analytics.ReadyPlans != 1 || analytics.VerifiedBackups != 1 || analytics.ImmutableBackups != 1 {
		t.Fatalf("unexpected plan/backup analytics: %+v", analytics)
	}
	if analytics.PassedDrills != 1 || analytics.DrillPassRatePct != 100 || analytics.OpenReplicationAlerts != 0 {
		t.Fatalf("unexpected drill/alert analytics: %+v", analytics)
	}
	if analytics.DRReadinessIndex != 100 {
		t.Fatalf("expected DRReadinessIndex 100, got %.2f", analytics.DRReadinessIndex)
	}
}

func TestDR_Concurrency(t *testing.T) {
	svc := setupDRTestService(t)

	plan, err := svc.CreatePlan(model.CreateFailoverPlanRequest{
		WorkspaceID:    "ws_dr_conc",
		Name:           "Orders Multi-Region DR",
		ServiceName:    "orders-db",
		PrimaryRegion:  "eu-west-1",
		FailoverRegion: "eu-central-1",
	})
	if err != nil {
		t.Fatalf("CreatePlan failed: %v", err)
	}

	var wg sync.WaitGroup
	errs := make(chan error, 20)

	for i := 0; i < 10; i++ {
		wg.Add(1)
		go func(idx int) {
			defer wg.Done()
			_, err := svc.CreateBackup(model.CreateDRBackupRequest{
				WorkspaceID:  "ws_dr_conc",
				PlanID:       plan.ID,
				StorageVault: fmt.Sprintf("s3://vault/snap-%d", idx),
				SizeGB:       50,
				Encrypted:    true,
			})
			if err != nil {
				errs <- err
			}
		}(i)
	}

	for i := 0; i < 10; i++ {
		wg.Add(1)
		go func(idx int) {
			defer wg.Done()
			_, err := svc.StartDrill(model.CreateDRDrillRequest{
				WorkspaceID: "ws_dr_conc",
				PlanID:      plan.ID,
				DrillType:   model.DRDrillRestoreValidation,
			})
			if err != nil {
				errs <- err
			}
		}(i)
	}

	wg.Wait()
	close(errs)
	for err := range errs {
		t.Fatalf("concurrent DR error: %v", err)
	}

	analytics, err := svc.GetAnalytics("ws_dr_conc")
	if err != nil {
		t.Fatalf("GetAnalytics failed: %v", err)
	}
	if analytics.TotalBackups != 10 || analytics.TotalDrills != 10 {
		t.Fatalf("expected 10 backups and 10 drills, got %d and %d", analytics.TotalBackups, analytics.TotalDrills)
	}
}
