package service

import (
	"fmt"
	"strings"
	"sync"
	"testing"

	"github.com/JohnMalugu/tsk-mgr-api/internal/db"
	"github.com/JohnMalugu/tsk-mgr-api/internal/model"
	"github.com/JohnMalugu/tsk-mgr-api/internal/repository"
)

func setupAPIGatewayTestService(t *testing.T) APIGatewayService {
	t.Helper()
	sqliteDB, err := db.InitDB(":memory:")
	if err != nil {
		t.Fatalf("InitDB failed: %v", err)
	}
	sqliteDB.SetMaxOpenConns(1)
	t.Cleanup(func() { _ = sqliteDB.Close() })

	repo := repository.NewAPIGatewayRepository(sqliteDB)
	return NewAPIGatewayService(repo)
}

func TestAPIGateway_RoutesKeysTrafficAndAnalytics(t *testing.T) {
	svc := setupAPIGatewayTestService(t)

	// 1. Register an API route
	route, err := svc.CreateRoute(model.CreateAPIRouteRequest{
		WorkspaceID:           "ws_gw",
		PathPattern:           "/api/v1/payments/*",
		UpstreamURL:           "https://payments.internal:8443",
		Methods:               "GET,POST",
		AuthMode:              model.GatewayAuthAPIKey,
		RateLimitRPM:          1200,
		TimeoutMS:             3000,
		CircuitBreakerEnabled: true,
		Owner:                 "payments-platform",
	})
	if err != nil {
		t.Fatalf("CreateRoute failed: %v", err)
	}
	if route.Status != model.APIRouteActive {
		t.Fatalf("expected active route status, got %s", route.Status)
	}

	// 2. Issue an API key (verify raw key returned once, hashed at rest)
	key, err := svc.IssueAPIKey(model.CreateAPIKeyRequest{
		WorkspaceID:  "ws_gw",
		Name:         "Partner Checkout Service",
		Owner:        "partner-team",
		Scopes:       "payments:read,payments:write",
		RateLimitRPM: 600,
		ExpiresInDay: 90,
	})
	if err != nil {
		t.Fatalf("IssueAPIKey failed: %v", err)
	}
	if !strings.HasPrefix(key.RawKey, "ak_live_") || key.KeyHash == "" || key.KeyHash == key.RawKey {
		t.Fatalf("expected ak_live_ raw key and distinct SHA-256 hash, got prefix=%s hash=%s", key.KeyPrefix, key.KeyHash)
	}

	// Stored key should not expose RawKey on subsequent reads
	storedKey, err := svc.GetAPIKey(key.ID)
	if err != nil {
		t.Fatalf("GetAPIKey failed: %v", err)
	}
	if storedKey.RawKey != "" {
		t.Fatalf("expected stored key RawKey to be empty, got %s", storedKey.RawKey)
	}

	// 3. Record traffic events (200 OK, 429 throttled, 502 server error)
	_, err = svc.RecordTraffic(model.RecordGatewayTrafficRequest{
		WorkspaceID: "ws_gw",
		RouteID:     route.ID,
		APIKeyID:    key.ID,
		StatusCode:  200,
		LatencyMS:   45.0,
		ClientIP:    "10.0.1.12",
	})
	if err != nil {
		t.Fatalf("RecordTraffic (200) failed: %v", err)
	}

	ev429, err := svc.RecordTraffic(model.RecordGatewayTrafficRequest{
		WorkspaceID: "ws_gw",
		RouteID:     route.ID,
		APIKeyID:    key.ID,
		StatusCode:  429,
		LatencyMS:   12.0,
		ClientIP:    "10.0.1.12",
	})
	if err != nil {
		t.Fatalf("RecordTraffic (429) failed: %v", err)
	}
	if !ev429.Throttled {
		t.Fatalf("expected HTTP 429 event to auto-mark throttled=true")
	}

	_, err = svc.RecordTraffic(model.RecordGatewayTrafficRequest{
		WorkspaceID: "ws_gw",
		RouteID:     route.ID,
		StatusCode:  502,
		LatencyMS:   180.0,
		ClientIP:    "10.0.1.15",
	})
	if err != nil {
		t.Fatalf("RecordTraffic (502) failed: %v", err)
	}

	// Confirm API key last_used_at was stamped
	usedKey, err := svc.GetAPIKey(key.ID)
	if err != nil {
		t.Fatalf("GetAPIKey failed: %v", err)
	}
	if usedKey.LastUsedAt == nil {
		t.Fatalf("expected last_used_at to be stamped after traffic event")
	}

	// 4. Revoke API key
	revoked, err := svc.RevokeAPIKey(key.ID)
	if err != nil {
		t.Fatalf("RevokeAPIKey failed: %v", err)
	}
	if revoked.Status != model.APIKeyRevoked {
		t.Fatalf("expected revoked status, got %s", revoked.Status)
	}

	// 5. Analytics summary
	analytics, err := svc.GetAnalytics("ws_gw")
	if err != nil {
		t.Fatalf("GetAnalytics failed: %v", err)
	}
	if analytics.TotalRoutes != 1 || analytics.ActiveRoutes != 1 || analytics.RevokedAPIKeys != 1 {
		t.Fatalf("unexpected route/key counts: %+v", analytics)
	}
	if analytics.TotalRequests != 3 || analytics.ThrottledRequests != 1 || analytics.ServerErrorRequests != 1 {
		t.Fatalf("unexpected traffic counts: %+v", analytics)
	}
	if analytics.GatewayReliabilityScore <= 0 || analytics.GatewayReliabilityScore >= 100 {
		t.Fatalf("expected reliability score reduced by 5xx error rate, got %.2f", analytics.GatewayReliabilityScore)
	}
}

func TestAPIGateway_Concurrency(t *testing.T) {
	svc := setupAPIGatewayTestService(t)

	route, err := svc.CreateRoute(model.CreateAPIRouteRequest{
		WorkspaceID: "ws_gw_conc",
		PathPattern: "/api/v1/orders/*",
		UpstreamURL: "https://orders.internal",
	})
	if err != nil {
		t.Fatalf("CreateRoute failed: %v", err)
	}

	var wg sync.WaitGroup
	errs := make(chan error, 25)

	for i := 0; i < 15; i++ {
		wg.Add(1)
		go func(idx int) {
			defer wg.Done()
			_, err := svc.RecordTraffic(model.RecordGatewayTrafficRequest{
				WorkspaceID: "ws_gw_conc",
				RouteID:     route.ID,
				StatusCode:  200,
				LatencyMS:   float64(20 + idx),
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
			_, err := svc.IssueAPIKey(model.CreateAPIKeyRequest{
				WorkspaceID: "ws_gw_conc",
				Name:        fmt.Sprintf("Concurrent Key %d", idx),
				Owner:       "ci-bot",
			})
			if err != nil {
				errs <- err
			}
		}(i)
	}

	wg.Wait()
	close(errs)
	for err := range errs {
		t.Fatalf("concurrent API gateway error: %v", err)
	}

	analytics, err := svc.GetAnalytics("ws_gw_conc")
	if err != nil {
		t.Fatalf("GetAnalytics failed: %v", err)
	}
	if analytics.ActiveAPIKeys != 10 || analytics.TotalRequests != 15 {
		t.Fatalf("expected 10 keys and 15 requests, got %d keys and %d requests", analytics.ActiveAPIKeys, analytics.TotalRequests)
	}
}
