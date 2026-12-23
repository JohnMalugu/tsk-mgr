package service

import (
	"sync"
	"testing"

	"github.com/JohnMalugu/tsk-mgr-api/internal/db"
	"github.com/JohnMalugu/tsk-mgr-api/internal/model"
	"github.com/JohnMalugu/tsk-mgr-api/internal/repository"
)

func setupMeshTestService(t *testing.T) MeshService {
	t.Helper()
	sqliteDB, err := db.InitDB(":memory:")
	if err != nil {
		t.Fatalf("failed to init db: %v", err)
	}
	sqliteDB.SetMaxOpenConns(1)
	t.Cleanup(func() { _ = sqliteDB.Close() })
	repo := repository.NewMeshRepository(sqliteDB)
	return NewMeshService(repo)
}

func TestMesh_NodesTrafficRulesAndMTLSRotation(t *testing.T) {
	svc := setupMeshTestService(t)

	// 1. Register mesh node
	node, err := svc.RegisterNode(model.RegisterMeshNodeRequest{
		WorkspaceID: "ws_mesh",
		ServiceName: "checkout-api",
		Namespace:   "payments",
		Region:      "us-east-1",
		Protocol:    model.MeshProtocolGRPC,
		MTLSMode:    model.MeshMTLSStrict,
		Owner:       "checkout-team",
	})
	if err != nil || node.Code == "" || !node.Healthy {
		t.Fatalf("RegisterNode failed: err=%v node=%+v", err, node)
	}

	// 2. Update sidecar version
	newVer := "1.23.1"
	updated, err := svc.UpdateNode(node.ID, model.UpdateMeshNodeRequest{SidecarVer: &newVer})
	if err != nil || updated.SidecarVer != newVer {
		t.Fatalf("UpdateNode failed: err=%v node=%+v", err, updated)
	}

	// 3. Add traffic rule
	rule, err := svc.AddTrafficRule(model.CreateTrafficRuleRequest{
		NodeID:        node.ID,
		Name:          "RouteV2Header",
		MatchPrefix:   "/v2/checkout",
		TargetSubset:  "v2",
		WeightPct:     80,
		TimeoutMs:     2500,
		RetryAttempts: 2,
	})
	if err != nil || rule.WeightPct != 80 {
		t.Fatalf("AddTrafficRule failed: err=%v rule=%+v", err, rule)
	}
	rules, err := svc.ListTrafficRules(node.ID)
	if err != nil || len(rules) != 1 {
		t.Fatalf("ListTrafficRules unexpected: len=%d err=%v", len(rules), err)
	}

	// 4. Issue & rotate mTLS cert
	cert, err := svc.IssueCert(model.IssueMTLSCertRequest{
		NodeID:   node.ID,
		TTLHours: 12,
	})
	if err != nil || cert.Status != model.MeshCertActive || cert.SPIFFEID == "" {
		t.Fatalf("IssueCert failed: err=%v cert=%+v", err, cert)
	}

	rotated, err := svc.RotateCert(cert.ID)
	if err != nil || rotated.ID == cert.ID || rotated.Status != model.MeshCertActive {
		t.Fatalf("RotateCert failed: err=%v rotated=%+v", err, rotated)
	}

	activeCerts, activeTotal, err := svc.ListCerts(model.MeshCertFilter{WorkspaceID: "ws_mesh", Status: "active"})
	if err != nil || activeTotal != 1 || len(activeCerts) != 1 {
		t.Fatalf("expected 1 active cert after rotation, got total=%d err=%v", activeTotal, err)
	}

	if err := svc.DeleteTrafficRule(rule.ID); err != nil {
		t.Fatalf("DeleteTrafficRule failed: %v", err)
	}
}

func TestMesh_CircuitBreakersCanariesAnalyticsAndConcurrency(t *testing.T) {
	svc := setupMeshTestService(t)

	n1, err := svc.RegisterNode(model.RegisterMeshNodeRequest{
		WorkspaceID: "ws_mesh2",
		ServiceName: "ledger-svc",
		Region:      "eu-west-1",
		MTLSMode:    model.MeshMTLSStrict,
	})
	if err != nil {
		t.Fatalf("RegisterNode n1 failed: %v", err)
	}

	// Circuit breaker trip & reset
	cb, err := svc.CreateCircuitBreaker(model.CreateCircuitBreakerRequest{
		NodeID:              n1.ID,
		MaxConnections:      200,
		MaxPendingRequests:  100,
		Consecutive5xxLimit: 3,
	})
	if err != nil || cb.State != model.CircuitClosed {
		t.Fatalf("CreateCircuitBreaker failed: err=%v cb=%+v", err, cb)
	}
	tripped, err := svc.TripCircuitBreaker(cb.ID)
	if err != nil || tripped.State != model.CircuitOpen || tripped.TripCount != 1 {
		t.Fatalf("TripCircuitBreaker failed: err=%v cb=%+v", err, tripped)
	}
	reset, err := svc.ResetCircuitBreaker(cb.ID)
	if err != nil || reset.State != model.CircuitClosed {
		t.Fatalf("ResetCircuitBreaker failed: err=%v cb=%+v", err, reset)
	}

	// Canary rollout promotion
	canary, err := svc.StartCanary(model.CreateCanaryRolloutRequest{
		NodeID:          n1.ID,
		BaselineVersion: "v2.0.0",
		CanaryVersion:   "v2.1.0",
		CanaryWeightPct: 20,
	})
	if err != nil || canary.Status != model.CanaryProgressing {
		t.Fatalf("StartCanary failed: err=%v canary=%+v", err, canary)
	}
	promoted, err := svc.AdvanceCanary(canary.ID, model.AdvanceCanaryRequest{
		CanaryWeightPct: 100,
		ErrorRatePct:    0.02,
	})
	if err != nil || promoted.Status != model.CanaryPromoted || promoted.CompletedAt == nil {
		t.Fatalf("AdvanceCanary failed: err=%v canary=%+v", err, promoted)
	}

	// Concurrent traffic rules creation
	var wg sync.WaitGroup
	errCh := make(chan error, 5)
	for i := 0; i < 5; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			_, err := svc.AddTrafficRule(model.CreateTrafficRuleRequest{
				NodeID:       n1.ID,
				Name:         "ConcurrentRule",
				TargetSubset: "v2",
				WeightPct:    50,
			})
			if err != nil {
				errCh <- err
			}
		}()
	}
	wg.Wait()
	close(errCh)
	for err := range errCh {
		t.Fatalf("concurrent AddTrafficRule error: %v", err)
	}

	// Analytics
	analytics, err := svc.GetAnalytics("ws_mesh2")
	if err != nil {
		t.Fatalf("GetAnalytics failed: %v", err)
	}
	if analytics.TotalNodes != 1 || analytics.MTLSCoveragePct != 100 || analytics.TotalTrafficRules != 5 || analytics.OpenCircuitBreakers != 0 || analytics.PromotedCanaries != 1 {
		t.Fatalf("unexpected mesh analytics: %+v", analytics)
	}
	if analytics.MeshResilienceScore != 100 {
		t.Fatalf("expected 100 MeshResilienceScore, got %v", analytics.MeshResilienceScore)
	}

	if err := svc.DeleteCircuitBreaker(cb.ID); err != nil {
		t.Fatalf("DeleteCircuitBreaker failed: %v", err)
	}
	if err := svc.DeleteCanary(canary.ID); err != nil {
		t.Fatalf("DeleteCanary failed: %v", err)
	}
}
