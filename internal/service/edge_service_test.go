package service

import (
	"testing"

	"github.com/JohnMalugu/tsk-mgr-api/internal/db"
	"github.com/JohnMalugu/tsk-mgr-api/internal/model"
	"github.com/JohnMalugu/tsk-mgr-api/internal/repository"
)

func setupEdgeTestService(t *testing.T) EdgeService {
	t.Helper()
	sqliteDB, err := db.InitDB(":memory:")
	if err != nil {
		t.Fatalf("failed to init db: %v", err)
	}
	sqliteDB.SetMaxOpenConns(1)
	t.Cleanup(func() { _ = sqliteDB.Close() })
	repo := repository.NewEdgeRepository(sqliteDB)
	return NewEdgeService(repo)
}

func TestEdge_DistributionsCacheRulesAndWAFPolicies(t *testing.T) {
	svc := setupEdgeTestService(t)

	// 1. Provision distribution
	d, err := svc.CreateDistribution(model.CreateEdgeDistributionRequest{
		WorkspaceID:   "ws_edge",
		Domain:        "cdn.holiday-shop.io",
		OriginURL:     "https://origin.holiday-shop.io",
		MinTLS:        model.EdgeTLS13,
		CacheHitRatio: 96.5,
		Owner:         "edge-team",
	})
	if err != nil || d.Code == "" || !d.HTTP3Enabled {
		t.Fatalf("CreateDistribution failed: err=%v d=%+v", err, d)
	}

	// 2. Update hit ratio
	newHit := 98.2
	updated, err := svc.UpdateDistribution(d.ID, model.UpdateEdgeDistributionRequest{CacheHitRatio: &newHit})
	if err != nil || updated.CacheHitRatio != newHit {
		t.Fatalf("UpdateDistribution failed: err=%v d=%+v", err, updated)
	}

	// 3. Add cache rule
	rule, err := svc.AddCacheRule(model.CreateEdgeCacheRuleRequest{
		DistributionID:  d.ID,
		PathPattern:     "/assets/*",
		TTLSeconds:      86400,
		StaleWhileReval: 300,
	})
	if err != nil || !rule.BrotliEnabled {
		t.Fatalf("AddCacheRule failed: err=%v rule=%+v", err, rule)
	}
	rules, err := svc.ListCacheRules(d.ID)
	if err != nil || len(rules) != 1 {
		t.Fatalf("ListCacheRules unexpected: len=%d err=%v", len(rules), err)
	}

	// 4. Create WAF policy & record blocked attacks
	waf, err := svc.CreateWAFPolicy(model.CreateEdgeWAFPolicyRequest{
		DistributionID: d.ID,
		Name:           "BlockSQLi",
		RuleExpr:       "http.request.uri.query contains 'UNION SELECT'",
		Action:         model.EdgeWAFBlock,
		Priority:       10,
	})
	if err != nil || waf.Action != model.EdgeWAFBlock {
		t.Fatalf("CreateWAFPolicy failed: err=%v waf=%+v", err, waf)
	}
	blocked, err := svc.RecordWAFBlock(waf.ID, 42)
	if err != nil || blocked.BlockedCount != 42 {
		t.Fatalf("RecordWAFBlock failed: err=%v waf=%+v", err, blocked)
	}

	if err := svc.DeleteCacheRule(rule.ID); err != nil {
		t.Fatalf("DeleteCacheRule failed: %v", err)
	}
}
