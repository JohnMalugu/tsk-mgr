package service

import (
	"fmt"
	"sync"
	"testing"

	"github.com/JohnMalugu/tsk-mgr-api/internal/db"
	"github.com/JohnMalugu/tsk-mgr-api/internal/model"
	"github.com/JohnMalugu/tsk-mgr-api/internal/repository"
)

func setupObservabilityTestService(t *testing.T) ObservabilityService {
	t.Helper()
	sqliteDB, err := db.InitDB(":memory:")
	if err != nil {
		t.Fatalf("InitDB failed: %v", err)
	}
	sqliteDB.SetMaxOpenConns(1)
	t.Cleanup(func() { _ = sqliteDB.Close() })

	repo := repository.NewObservabilityRepository(sqliteDB)
	return NewObservabilityService(repo)
}

func TestObservability_SLOsPipelinesAlertsProbesAnomaliesAndAnalytics(t *testing.T) {
	svc := setupObservabilityTestService(t)

	// 1. Create SLO (99.9% over 30d = 43.2m error budget) and record burn
	slo, err := svc.CreateSLO(model.CreateSLORequest{
		WorkspaceID: "ws_obs",
		Name:        "Checkout Availability SLO",
		ServiceName: "checkout-api",
		SLIType:     model.SLIAvailability,
		TargetPct:   99.9,
		WindowDays:  30,
		Owner:       "sre-checkout",
	})
	if err != nil {
		t.Fatalf("CreateSLO failed: %v", err)
	}
	if slo.ErrorBudgetTotalMinutes != 43.2 || slo.Status != model.SLOStatusHealthy {
		t.Fatalf("expected 43.2m budget & healthy status, got %.2fm / %s", slo.ErrorBudgetTotalMinutes, slo.Status)
	}

	// Burn 35m (>75% consumed -> warning)
	slo, err = svc.RecordSLOBurn(slo.ID, model.RecordSLOBurnRequest{
		BurnedMinutes: 35.0,
		BurnRate:      2.5,
	})
	if err != nil {
		t.Fatalf("RecordSLOBurn failed: %v", err)
	}
	if slo.Status != model.SLOStatusWarning {
		t.Fatalf("expected warning status after 35m burn, got %s (rem=%.2f%%)", slo.Status, slo.ErrorBudgetRemainingPct)
	}

	// 2. Register telemetry pipeline and update ingest
	pipe, err := svc.CreatePipeline(model.CreateTelemetryPipelineRequest{
		WorkspaceID:     "ws_obs",
		Name:            "OTel Traces Prod",
		SignalType:      model.SignalTraces,
		Source:          "otel-collector-prod",
		Destination:     "tempo-cluster",
		SamplingRatePct: 25,
		RetentionDays:   14,
		IngestGBPerDay:  180.5,
		Owner:           "observability-eng",
	})
	if err != nil {
		t.Fatalf("CreatePipeline failed: %v", err)
	}
	newIngest := 210.0
	pipe, err = svc.UpdatePipeline(pipe.ID, model.UpdateTelemetryPipelineRequest{
		IngestGBPerDay: &newIngest,
	})
	if err != nil || pipe.IngestGBPerDay != 210.0 {
		t.Fatalf("UpdatePipeline failed: err=%v ingest=%.2f", err, pipe.IngestGBPerDay)
	}

	// 3. Create alert rule and trigger it
	rule, err := svc.CreateAlertRule(model.CreateObsAlertRuleRequest{
		WorkspaceID:        "ws_obs",
		SLOID:              slo.ID,
		Name:               "Fast Burn Alert",
		Severity:           model.ObsSeverityPage,
		ConditionExpr:      "burn_rate_1h > 14.4",
		ForDurationSeconds: 120,
		BurnRateThreshold:  14.4,
		RoutingChannel:     "pagerduty-sre",
	})
	if err != nil {
		t.Fatalf("CreateAlertRule failed: %v", err)
	}
	rule, err = svc.TriggerAlertRule(rule.ID)
	if err != nil || rule.FiringCount != 1 || rule.LastFiredAt == nil {
		t.Fatalf("TriggerAlertRule failed: err=%v count=%d", err, rule.FiringCount)
	}

	// 4. Create synthetic probe and record check result
	probe, err := svc.CreateProbe(model.CreateSyntheticProbeRequest{
		WorkspaceID: "ws_obs",
		Name:        "Global Checkout Health",
		ProbeType:   model.ProbeTypeHTTP,
		TargetURL:   "https://api.example.com/health",
		Regions:     "us-east-1,eu-central-1,ap-southeast-1",
	})
	if err != nil {
		t.Fatalf("CreateProbe failed: %v", err)
	}
	probe, err = svc.RecordProbeCheck(probe.ID, model.RecordProbeCheckRequest{
		LatencyMS: 82.4,
		UptimePct: 99.95,
		Status:    model.ProbeStatusPassing,
	})
	if err != nil || probe.LastCheckedAt == nil || probe.UptimePct != 99.95 {
		t.Fatalf("RecordProbeCheck failed: %v", err)
	}

	// 5. Record trace anomaly and resolve it
	anom, err := svc.CreateAnomaly(model.CreateTraceAnomalyRequest{
		WorkspaceID:   "ws_obs",
		ServiceName:   "checkout-api",
		OperationName: "POST /v1/orders",
		AnomalyType:   model.AnomalyNPlusOneQuery,
		P99MS:         1450,
		BaselineP99MS: 180,
		TraceID:       "4bf92f3577b34da6a3ce929d0e0e4736",
	})
	if err != nil {
		t.Fatalf("CreateAnomaly failed: %v", err)
	}
	anom, err = svc.ResolveAnomaly(anom.ID, model.ResolveTraceAnomalyRequest{
		Resolution: "Added eager batch loading for order line items",
	})
	if err != nil || anom.Status != model.TraceAnomalyResolved || anom.ResolvedAt == nil {
		t.Fatalf("ResolveAnomaly failed: %v", err)
	}

	// 6. Verify executive analytics
	analytics, err := svc.GetAnalytics("ws_obs")
	if err != nil {
		t.Fatalf("GetAnalytics failed: %v", err)
	}
	if analytics.TotalSLOs != 1 || analytics.ActivePipelines != 1 || analytics.TotalIngestGBPerDay != 210.0 {
		t.Fatalf("unexpected SLO/pipeline analytics: %+v", analytics)
	}
	if analytics.EnabledAlertRules != 1 || analytics.TotalAlertFirings != 1 || analytics.PassingSyntheticProbes != 1 {
		t.Fatalf("unexpected alert/probe analytics: %+v", analytics)
	}
	if analytics.ResolvedTraceAnomalies != 1 || analytics.OpenTraceAnomalies != 0 || analytics.ObservabilityHealthIndex != 100 {
		t.Fatalf("unexpected anomaly/health analytics: %+v", analytics)
	}
}

func TestObservability_Concurrency(t *testing.T) {
	svc := setupObservabilityTestService(t)

	var wg sync.WaitGroup
	errs := make(chan error, 20)

	for i := 0; i < 10; i++ {
		wg.Add(1)
		go func(idx int) {
			defer wg.Done()
			_, err := svc.CreateSLO(model.CreateSLORequest{
				WorkspaceID: "ws_obs_conc",
				Name:        fmt.Sprintf("Service SLO %d", idx),
				ServiceName: fmt.Sprintf("svc-%d", idx),
				TargetPct:   99.9,
				WindowDays:  30,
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
			_, err := svc.CreateAnomaly(model.CreateTraceAnomalyRequest{
				WorkspaceID:   "ws_obs_conc",
				ServiceName:   fmt.Sprintf("svc-%d", idx),
				OperationName: "GET /items",
				AnomalyType:   model.AnomalyLatencySpike,
				P99MS:         800,
				BaselineP99MS: 120,
			})
			if err != nil {
				errs <- err
			}
		}(i)
	}

	wg.Wait()
	close(errs)
	for err := range errs {
		t.Fatalf("concurrent observability error: %v", err)
	}

	analytics, err := svc.GetAnalytics("ws_obs_conc")
	if err != nil {
		t.Fatalf("GetAnalytics failed: %v", err)
	}
	if analytics.TotalSLOs != 10 || analytics.OpenTraceAnomalies != 10 {
		t.Fatalf("expected 10 SLOs and 10 open anomalies, got %d and %d", analytics.TotalSLOs, analytics.OpenTraceAnomalies)
	}
}
