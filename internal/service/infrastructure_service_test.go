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

func setupInfraTestService(t *testing.T) service.InfraService {
	t.Helper()
	sqliteDB, err := db.InitDB(":memory:")
	if err != nil {
		t.Fatalf("failed to init test db: %v", err)
	}
	sqliteDB.SetMaxOpenConns(1)
	t.Cleanup(func() {
		_ = sqliteDB.Close()
	})
	repo := repository.NewInfraRepository(sqliteDB)
	return service.NewInfraService(repo)
}

func TestInfra_ClusterAndMaintenanceCompletion(t *testing.T) {
	svc := setupInfraTestService(t)
	ctx := context.Background()
	ws := "ws_inf_1"

	// Validation error on empty name
	_, err := svc.CreateCluster(ctx, ws, model.CreateInfraClusterRequest{
		Code: "INF-001",
	})
	if err == nil {
		t.Fatalf("expected validation error for empty cluster name")
	}

	// Create cluster in maintenance status
	cls, err := svc.CreateCluster(ctx, ws, model.CreateInfraClusterRequest{
		Code:           "INF-EKS-PROD-01",
		Name:           "Primary Production EKS",
		ClusterType:    model.InfraTypeKubernetes,
		Provider:       model.InfraProviderAWS,
		Environment:    model.InfraEnvProduction,
		Region:         "us-east-1",
		NodeCount:      24,
		UtilizationPct: 68.5,
		HealthStatus:   model.InfraHealthMaintenance,
	})
	if err != nil {
		t.Fatalf("CreateCluster failed: %v", err)
	}

	// Duplicate code conflict
	_, err = svc.CreateCluster(ctx, ws, model.CreateInfraClusterRequest{
		Code: "INF-EKS-PROD-01",
		Name: "Dup EKS",
	})
	if !errors.Is(err, service.ErrInfraClusterCodeConflict) {
		t.Fatalf("expected ErrInfraClusterCodeConflict, got %v", err)
	}

	// Schedule maintenance window
	mw, err := svc.ScheduleMaintenance(ctx, ws, model.CreateMaintenanceWindowRequest{
		ClusterID: cls.ID,
		MaintType: model.MaintTypeKernelUpgrade,
		Title:     "EKS Node AMI Kernel Patch",
	})
	if err != nil {
		t.Fatalf("ScheduleMaintenance failed: %v", err)
	}
	if mw.Status != model.MaintStatusScheduled || mw.CompletedAt != nil {
		t.Fatalf("expected scheduled maintenance window, got %+v", mw)
	}

	// Complete maintenance -> stamps CompletedAt and restores cluster to healthy
	done, err := svc.CompleteMaintenance(ctx, mw.ID)
	if err != nil {
		t.Fatalf("CompleteMaintenance failed: %v", err)
	}
	if done.Status != model.MaintStatusCompleted || done.CompletedAt == nil {
		t.Fatalf("expected completed maintenance window, got %+v", done)
	}

	refreshed, err := svc.GetClusterByID(ctx, cls.ID)
	if err != nil {
		t.Fatalf("GetClusterByID failed: %v", err)
	}
	if refreshed.HealthStatus != model.InfraHealthHealthy {
		t.Fatalf("expected cluster health restored to %s, got %s", model.InfraHealthHealthy, refreshed.HealthStatus)
	}
}

func TestInfra_AnalyticsAndConcurrency(t *testing.T) {
	svc := setupInfraTestService(t)
	ctx := context.Background()
	ws := "ws_inf_2"

	c1, err := svc.CreateCluster(ctx, ws, model.CreateInfraClusterRequest{
		Name:           "GCP GKE Core",
		Provider:       model.InfraProviderGCP,
		Environment:    model.InfraEnvProduction,
		NodeCount:      30,
		UtilizationPct: 60,
		HealthStatus:   model.InfraHealthHealthy,
	})
	if err != nil {
		t.Fatalf("CreateCluster 1 failed: %v", err)
	}
	_, err = svc.CreateCluster(ctx, ws, model.CreateInfraClusterRequest{
		Name:           "On-Prem DB Cluster",
		ClusterType:    model.InfraTypeDatabaseCluster,
		Provider:       model.InfraProviderOnPrem,
		Environment:    model.InfraEnvDR,
		NodeCount:      10,
		UtilizationPct: 80,
		HealthStatus:   model.InfraHealthDegraded,
	})
	if err != nil {
		t.Fatalf("CreateCluster 2 failed: %v", err)
	}

	const workers = 10
	var wg sync.WaitGroup
	errCh := make(chan error, workers)
	for i := 0; i < workers; i++ {
		wg.Add(1)
		idx := i
		go func() {
			defer wg.Done()
			_, err := svc.ScheduleMaintenance(ctx, ws, model.CreateMaintenanceWindowRequest{
				ClusterID: c1.ID,
				MaintType: model.MaintTypePatching,
				Title:     fmt.Sprintf("Concurrent Patch %d", idx),
			})
			if err != nil {
				errCh <- err
			}
		}()
	}
	wg.Wait()
	close(errCh)
	for err := range errCh {
		t.Fatalf("concurrent ScheduleMaintenance failed: %v", err)
	}

	analytics, err := svc.GetInfraAnalytics(ctx, ws)
	if err != nil {
		t.Fatalf("GetInfraAnalytics failed: %v", err)
	}
	if analytics.TotalClusters != 2 || analytics.ProductionClusters != 1 || analytics.HealthyClusters != 1 || analytics.DegradedClusters != 1 {
		t.Fatalf("unexpected cluster counts: %+v", analytics)
	}
	if analytics.TotalNodes != 40 || analytics.AvgUtilizationPct != 70.0 || analytics.ScheduledMaintenance != workers {
		t.Fatalf("unexpected node/utilization/maintenance metrics: %+v", analytics)
	}
	if analytics.ProviderDistribution[model.InfraProviderGCP] != 1 || analytics.HealthDistribution[model.InfraHealthHealthy] != 1 {
		t.Fatalf("unexpected distributions: prov=%v health=%v", analytics.ProviderDistribution, analytics.HealthDistribution)
	}
	if analytics.InfraHealthIndex <= 0 || analytics.InfraHealthIndex > 100 {
		t.Fatalf("expected InfraHealthIndex in (0, 100], got %.2f", analytics.InfraHealthIndex)
	}
}
