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

func setupMeasurementTestService(t *testing.T) service.MeasurementService {
	t.Helper()
	sqliteDB, err := db.InitDB(":memory:")
	if err != nil {
		t.Fatalf("failed to init test db: %v", err)
	}
	sqliteDB.SetMaxOpenConns(1)
	t.Cleanup(func() {
		_ = sqliteDB.Close()
	})
	repo := repository.NewMeasurementRepository(sqliteDB)
	return service.NewMeasurementService(repo)
}

func TestMeasurement_MetricLifecycleAndThresholds(t *testing.T) {
	svc := setupMeasurementTestService(t)
	ctx := context.Background()
	ws := "ws_meas_1"

	// Validation failure on empty name
	_, err := svc.CreateMetric(ctx, ws, model.CreateMetricDefinitionRequest{
		Code: "KPI-001",
	})
	if err == nil {
		t.Fatalf("expected validation error for empty metric name")
	}

	// Create higher_is_better KPI (Service Availability %)
	avail, err := svc.CreateMetric(ctx, ws, model.CreateMetricDefinitionRequest{
		Code:              "KPI-AVAIL-01",
		Name:              "Core Platform Availability",
		MetricType:        model.MetricTypeSLI,
		Category:          model.MetricCategoryReliability,
		Unit:              "percent",
		Direction:         model.MetricDirectionHigherIsBetter,
		TargetValue:       99.95,
		WarningThreshold:  99.90,
		CriticalThreshold: 99.50,
		Cadence:           model.MetricCadenceDaily,
		OwnerID:           "sre_lead",
	})
	if err != nil {
		t.Fatalf("CreateMetric failed: %v", err)
	}

	// Duplicate code conflict
	_, err = svc.CreateMetric(ctx, ws, model.CreateMetricDefinitionRequest{
		Code: "KPI-AVAIL-01",
		Name: "Duplicate Availability",
	})
	if !errors.Is(err, service.ErrMetricDefCodeConflict) {
		t.Fatalf("expected ErrMetricDefCodeConflict, got %v", err)
	}

	// Record data points across all 3 threshold states (higher_is_better)
	dpOK, err := svc.RecordDataPoint(ctx, ws, model.RecordMetricDataPointRequest{
		MetricID: avail.ID,
		Value:    99.98,
		Source:   "prometheus",
	})
	if err != nil || dpOK.Status != model.MetricStatusOnTarget {
		t.Fatalf("expected on_target for 99.98, got %+v err=%v", dpOK, err)
	}

	dpWarn, err := svc.RecordDataPoint(ctx, ws, model.RecordMetricDataPointRequest{
		MetricID: avail.ID,
		Value:    99.85,
		Source:   "prometheus",
	})
	if err != nil || dpWarn.Status != model.MetricStatusWarning {
		t.Fatalf("expected warning for 99.85, got %+v err=%v", dpWarn, err)
	}

	dpBreach, err := svc.RecordDataPoint(ctx, ws, model.RecordMetricDataPointRequest{
		MetricID: avail.ID,
		Value:    99.20,
		Source:   "prometheus",
	})
	if err != nil || dpBreach.Status != model.MetricStatusBreached {
		t.Fatalf("expected breached for 99.20, got %+v err=%v", dpBreach, err)
	}

	// Create lower_is_better KPI (MTTR minutes)
	mttr, err := svc.CreateMetric(ctx, ws, model.CreateMetricDefinitionRequest{
		Code:              "KPI-MTTR-01",
		Name:              "Mean Time to Restore",
		MetricType:        model.MetricTypeKPI,
		Category:          model.MetricCategoryServiceDelivery,
		Unit:              "minutes",
		Direction:         model.MetricDirectionLowerIsBetter,
		TargetValue:       15,
		WarningThreshold:  30,
		CriticalThreshold: 60,
		Cadence:           model.MetricCadenceWeekly,
	})
	if err != nil {
		t.Fatalf("CreateMetric MTTR failed: %v", err)
	}

	dpFast, err := svc.RecordDataPoint(ctx, ws, model.RecordMetricDataPointRequest{
		MetricID: mttr.ID,
		Value:    12,
	})
	if err != nil || dpFast.Status != model.MetricStatusOnTarget {
		t.Fatalf("expected on_target for MTTR=12, got %+v err=%v", dpFast, err)
	}

	dpSlow, err := svc.RecordDataPoint(ctx, ws, model.RecordMetricDataPointRequest{
		MetricID: mttr.ID,
		Value:    75,
	})
	if err != nil || dpSlow.Status != model.MetricStatusBreached {
		t.Fatalf("expected breached for MTTR=75, got %+v err=%v", dpSlow, err)
	}
}

func TestMeasurement_DashboardsReportsAndAnalytics(t *testing.T) {
	svc := setupMeasurementTestService(t)
	ctx := context.Background()
	ws := "ws_meas_2"

	m1, err := svc.CreateMetric(ctx, ws, model.CreateMetricDefinitionRequest{
		Name:              "Change Success Rate",
		Category:          model.MetricCategoryServiceDelivery,
		Direction:         model.MetricDirectionHigherIsBetter,
		TargetValue:       98,
		WarningThreshold:  95,
		CriticalThreshold: 90,
	})
	if err != nil {
		t.Fatalf("CreateMetric failed: %v", err)
	}

	// 3 on_target, 1 warning -> 75% target achievement rate
	for _, val := range []float64{99.0, 98.5, 98.2, 94.0} {
		if _, err := svc.RecordDataPoint(ctx, ws, model.RecordMetricDataPointRequest{
			MetricID: m1.ID,
			Value:    val,
		}); err != nil {
			t.Fatalf("RecordDataPoint failed: %v", err)
		}
	}

	// Dashboard
	dash, err := svc.CreateDashboard(ctx, ws, model.CreateDashboardRequest{
		Name:          "Executive CIO Scorecard",
		DashboardType: model.DashboardTypeExecutive,
		Visibility:    model.DashboardVisibilityWorkspace,
		IsDefault:     true,
	})
	if err != nil {
		t.Fatalf("CreateDashboard failed: %v", err)
	}

	// Scheduled Report linked to dashboard
	rep, err := svc.CreateReport(ctx, ws, model.CreateScheduledReportRequest{
		DashboardID: dash.ID,
		Name:        "Weekly Board KPI Digest",
		Format:      model.ReportFormatPDF,
		Schedule:    model.ReportScheduleWeekly,
		Recipients:  "cio@corp.local,vp-eng@corp.local",
	})
	if err != nil {
		t.Fatalf("CreateReport failed: %v", err)
	}
	if rep.LastStatus != model.ReportStatusPending || rep.LastGeneratedAt != nil {
		t.Fatalf("expected pending report, got %+v", rep)
	}

	// Trigger on-demand report generation
	gen, err := svc.GenerateReport(ctx, rep.ID)
	if err != nil {
		t.Fatalf("GenerateReport failed: %v", err)
	}
	if gen.LastStatus != model.ReportStatusGenerated || gen.LastGeneratedAt == nil {
		t.Fatalf("expected generated report with LastGeneratedAt stamped, got %+v", gen)
	}

	// Analytics
	analytics, err := svc.GetMeasurementAnalytics(ctx, ws)
	if err != nil {
		t.Fatalf("GetMeasurementAnalytics failed: %v", err)
	}
	if analytics.TotalMetrics != 1 || analytics.ActiveMetrics != 1 {
		t.Fatalf("unexpected metric counts: %+v", analytics)
	}
	if analytics.TotalDataPoints != 4 || analytics.OnTargetPoints != 3 || analytics.WarningPoints != 1 || analytics.TargetAchievementRate != 75.0 {
		t.Fatalf("unexpected data point metrics: %+v", analytics)
	}
	if analytics.TotalDashboards != 1 || analytics.TotalScheduledReports != 1 || analytics.ActiveScheduledReports != 1 {
		t.Fatalf("unexpected dashboard/report counts: %+v", analytics)
	}
	if analytics.CategoryDistribution[model.MetricCategoryServiceDelivery] != 1 || analytics.StatusDistribution[model.MetricStatusOnTarget] != 3 {
		t.Fatalf("unexpected distributions: cat=%v status=%v", analytics.CategoryDistribution, analytics.StatusDistribution)
	}
	if analytics.MeasurementHealthIndex <= 0 || analytics.MeasurementHealthIndex > 100 {
		t.Fatalf("expected MeasurementHealthIndex in (0, 100], got %.2f", analytics.MeasurementHealthIndex)
	}
}

func TestMeasurement_Concurrency(t *testing.T) {
	svc := setupMeasurementTestService(t)
	ctx := context.Background()
	ws := "ws_meas_conc"

	m, err := svc.CreateMetric(ctx, ws, model.CreateMetricDefinitionRequest{
		Name:              "API Latency P95",
		Category:          model.MetricCategoryReliability,
		Direction:         model.MetricDirectionLowerIsBetter,
		TargetValue:       150,
		WarningThreshold:  250,
		CriticalThreshold: 500,
	})
	if err != nil {
		t.Fatalf("CreateMetric failed: %v", err)
	}

	const workers = 10
	var wg sync.WaitGroup
	errCh := make(chan error, workers*2)

	for i := 0; i < workers; i++ {
		wg.Add(2)
		idx := i
		go func() {
			defer wg.Done()
			_, err := svc.RecordDataPoint(ctx, ws, model.RecordMetricDataPointRequest{
				MetricID: m.ID,
				Value:    float64(100 + idx*10),
				Source:   "otel",
			})
			if err != nil {
				errCh <- err
			}
		}()
		go func() {
			defer wg.Done()
			_, err := svc.CreateMetric(ctx, ws, model.CreateMetricDefinitionRequest{
				Name:     fmt.Sprintf("Concurrent Metric %d", idx),
				Category: model.MetricCategoryVelocity,
			})
			if err != nil {
				errCh <- err
			}
		}()
	}

	wg.Wait()
	close(errCh)

	for err := range errCh {
		t.Fatalf("concurrent measurement operation failed: %v", err)
	}

	_, dpTotal, err := svc.ListDataPoints(ctx, model.MetricDataPointFilter{WorkspaceID: ws, MetricID: m.ID})
	if err != nil || dpTotal != workers {
		t.Fatalf("expected %d data points, got %d (err=%v)", workers, dpTotal, err)
	}
	_, mTotal, err := svc.ListMetrics(ctx, model.MetricDefinitionFilter{WorkspaceID: ws})
	if err != nil || mTotal != workers+1 {
		t.Fatalf("expected %d metrics, got %d (err=%v)", workers+1, mTotal, err)
	}
}
