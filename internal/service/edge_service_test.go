package service

import (
	"sync"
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

func TestEdge_GeoRoutingPurgesAnalyticsAndConcurrency(t *testing.T) {
	svc := setupEdgeTestService(t)

	d, err := svc.CreateDistribution(model.CreateEdgeDistributionRequest{
		WorkspaceID:   "ws_edge2",
		Domain:        "static.xmas-deals.io",
		OriginURL:     "https://s3.xmas-deals.io",
		MinTLS:        model.EdgeTLS13,
		CacheHitRatio: 100.0,
	})
	if err != nil {
		t.Fatalf("CreateDistribution failed: %v", err)
	}

	// Geo-routing rule
	geo, err := svc.CreateGeoRule(model.CreateEdgeGeoRuleRequest{
		DistributionID: d.ID,
		CountryCodes:   "DE,FR,NL",
		TargetOrigin:   "https://eu-origin.xmas-deals.io",
		Mode:           "route",
	})
	if err != nil || geo.Mode != "route" {
		t.Fatalf("CreateGeoRule failed: err=%v geo=%+v", err, geo)
	}

	// WAF policy + concurrent blocks
	waf, err := svc.CreateWAFPolicy(model.CreateEdgeWAFPolicyRequest{
		DistributionID: d.ID,
		Name:           "RateLimitCheckout",
		RuleExpr:       "rate > 1000/min",
		Action:         model.EdgeWAFRateLimit,
	})
	if err != nil {
		t.Fatalf("CreateWAFPolicy failed: %v", err)
	}

	// Concurrent purge jobs + completions
	var wg sync.WaitGroup
	errCh := make(chan error, 5)
	for i := 0; i < 5; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			job, err := svc.SubmitPurge(model.CreateEdgePurgeRequest{
				DistributionID: d.ID,
				PurgePaths:     "/catalog/*",
				RequestedBy:    "release-bot",
			})
			if err != nil {
				errCh <- err
				return
			}
			if _, err := svc.CompletePurgeJob(job.ID, model.EdgePurgeCompleted, 250); err != nil {
				errCh <- err
				return
			}
			if _, err := svc.RecordWAFBlock(waf.ID, 10); err != nil {
				errCh <- err
			}
		}()
	}
	wg.Wait()
	close(errCh)
	for err := range errCh {
		t.Fatalf("concurrent edge op error: %v", err)
	}

	// Analytics
	analytics, err := svc.GetAnalytics("ws_edge2")
	if err != nil {
		t.Fatalf("GetAnalytics failed: %v", err)
	}
	if analytics.TotalDistributions != 1 || analytics.TotalGeoRules != 1 || analytics.TotalPurgeJobs != 5 || analytics.CompletedPurges != 5 || analytics.TotalWAFBlocks != 50 {
		t.Fatalf("unexpected edge analytics: %+v", analytics)
	}
	if analytics.EdgePerformanceIdx != 100 {
		t.Fatalf("expected 100 EdgePerformanceIdx, got %v", analytics.EdgePerformanceIdx)
	}

	if err := svc.DeleteGeoRule(geo.ID); err != nil {
		t.Fatalf("DeleteGeoRule failed: %v", err)
	}
	if err := svc.DeleteWAFPolicy(waf.ID); err != nil {
		t.Fatalf("DeleteWAFPolicy failed: %v", err)
	}
}
