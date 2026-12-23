package service

import (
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
