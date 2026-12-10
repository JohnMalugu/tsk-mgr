package service

import (
	"fmt"
	"sync"
	"testing"

	"github.com/JohnMalugu/tsk-mgr-api/internal/db"
	"github.com/JohnMalugu/tsk-mgr-api/internal/model"
	"github.com/JohnMalugu/tsk-mgr-api/internal/repository"
)

func setupFeatureFlagTestService(t *testing.T) FeatureFlagService {
	t.Helper()
	sqliteDB, err := db.InitDB(":memory:")
	if err != nil {
		t.Fatalf("InitDB failed: %v", err)
	}
	sqliteDB.SetMaxOpenConns(1)
	t.Cleanup(func() { _ = sqliteDB.Close() })

	repo := repository.NewFeatureFlagRepository(sqliteDB)
	return NewFeatureFlagService(repo)
}

func TestFeatureFlag_LifecycleTargetingEvaluationAndExperiments(t *testing.T) {
	svc := setupFeatureFlagTestService(t)

	// 1. Create a feature flag (disabled initially)
	flag, err := svc.CreateFlag(model.CreateFeatureFlagRequest{
		WorkspaceID:       "ws_ff",
		Key:               "checkout_v2",
		Name:              "Checkout V2 Flow",
		FlagType:          model.FlagTypeBoolean,
		DefaultValue:      "false",
		Enabled:           false,
		Environment:       "prod",
		RolloutPercentage: 0,
		Owner:             "team-checkout",
	})
	if err != nil {
		t.Fatalf("CreateFlag failed: %v", err)
	}

	// Evaluating a disabled flag returns default value with EvalReasonDisabled
	evalDisabled, err := svc.EvaluateFlag(flag.ID, model.EvaluateFlagRequest{
		SubjectKey: "user_100",
	})
	if err != nil {
		t.Fatalf("EvaluateFlag (disabled) failed: %v", err)
	}
	if evalDisabled.ServedValue != "false" || evalDisabled.Reason != model.EvalReasonDisabled {
		t.Fatalf("expected false/disabled, got %s/%s", evalDisabled.ServedValue, evalDisabled.Reason)
	}

	// 2. Enable flag and attach a targeting rule for beta tier users
	en := true
	rollout := 100.0
	flag, err = svc.UpdateFlag(flag.ID, model.UpdateFeatureFlagRequest{
		Enabled:           &en,
		RolloutPercentage: &rollout,
	})
	if err != nil {
		t.Fatalf("UpdateFlag failed: %v", err)
	}

	rule, err := svc.CreateRule(model.CreateTargetingRuleRequest{
		WorkspaceID:       "ws_ff",
		FlagID:            flag.ID,
		Priority:          1,
		Attribute:         "tier",
		Operator:          model.FlagOpIn,
		TargetValues:      "beta,enterprise",
		ServeValue:        "true",
		RolloutPercentage: 100,
	})
	if err != nil {
		t.Fatalf("CreateRule failed: %v", err)
	}

	// Evaluating matching subject hits the targeting rule
	evalRule, err := svc.EvaluateFlag(flag.ID, model.EvaluateFlagRequest{
		SubjectKey: "user_beta_1",
		Attributes: map[string]string{"tier": "beta"},
	})
	if err != nil {
		t.Fatalf("EvaluateFlag (rule) failed: %v", err)
	}
	if evalRule.ServedValue != "true" || evalRule.Reason != model.EvalReasonRuleMatch || evalRule.MatchedRuleID != rule.ID {
		t.Fatalf("expected rule match %s, got val=%s reason=%s rule=%s", rule.ID, evalRule.ServedValue, evalRule.Reason, evalRule.MatchedRuleID)
	}

	// Evaluating non-matching subject hits 100% flag rollout
	evalRollout, err := svc.EvaluateFlag(flag.ID, model.EvaluateFlagRequest{
		SubjectKey: "user_free_1",
		Attributes: map[string]string{"tier": "free"},
	})
	if err != nil {
		t.Fatalf("EvaluateFlag (rollout) failed: %v", err)
	}
	if evalRollout.ServedValue != "true" || evalRollout.Reason != model.EvalReasonPercentageRollout {
		t.Fatalf("expected true/percentage_rollout, got %s/%s", evalRollout.ServedValue, evalRollout.Reason)
	}

	// 3. Experiment lifecycle: draft -> running -> concluded
	exp, err := svc.CreateExperiment(model.CreateFlagExperimentRequest{
		WorkspaceID:      "ws_ff",
		FlagID:           flag.ID,
		Name:             "Checkout Conversion Lift",
		Hypothesis:       "V2 checkout increases conversion by 5%",
		ControlVariant:   "false",
		TreatmentVariant: "true",
		MetricName:       "checkout_conversion_rate",
		SampleSize:       5000,
	})
	if err != nil {
		t.Fatalf("CreateExperiment failed: %v", err)
	}
	if exp.Status != model.ExperimentStatusDraft {
		t.Fatalf("expected draft status, got %s", exp.Status)
	}

	exp, err = svc.StartExperiment(exp.ID)
	if err != nil {
		t.Fatalf("StartExperiment failed: %v", err)
	}
	if exp.Status != model.ExperimentStatusRunning || exp.StartedAt == nil {
		t.Fatalf("expected running status with started_at, got %s", exp.Status)
	}

	exp, err = svc.ConcludeExperiment(exp.ID, model.ConcludeExperimentRequest{
		WinningVariant:  "true",
		ConfidenceLevel: 97.5,
		SampleSize:      6200,
	})
	if err != nil {
		t.Fatalf("ConcludeExperiment failed: %v", err)
	}
	if exp.Status != model.ExperimentStatusConcluded || exp.WinningVariant != "true" || exp.ConcludedAt == nil {
		t.Fatalf("expected concluded experiment with winning variant true, got %+v", exp)
	}

	// 4. Analytics summary check
	analytics, err := svc.GetAnalytics("ws_ff")
	if err != nil {
		t.Fatalf("GetAnalytics failed: %v", err)
	}
	if analytics.TotalFlags != 1 || analytics.EnabledFlags != 1 || analytics.ActiveTargetingRules != 1 {
		t.Fatalf("unexpected flag/rule counts: %+v", analytics)
	}
	if analytics.TotalEvaluations != 3 || analytics.ConcludedExperiments != 1 {
		t.Fatalf("unexpected evaluation/experiment counts: %+v", analytics)
	}
	if analytics.FlagHygieneScore != 100 {
		t.Fatalf("expected hygiene score 100, got %.2f", analytics.FlagHygieneScore)
	}
}

func TestFeatureFlag_Concurrency(t *testing.T) {
	svc := setupFeatureFlagTestService(t)

	flag, err := svc.CreateFlag(model.CreateFeatureFlagRequest{
		WorkspaceID:       "ws_conc",
		Key:               "concurrent_flag",
		Name:              "Concurrent Flag",
		Enabled:           true,
		RolloutPercentage: 50,
	})
	if err != nil {
		t.Fatalf("CreateFlag failed: %v", err)
	}

	var wg sync.WaitGroup
	errs := make(chan error, 30)

	for i := 0; i < 15; i++ {
		wg.Add(1)
		go func(idx int) {
			defer wg.Done()
			_, err := svc.EvaluateFlag(flag.ID, model.EvaluateFlagRequest{
				SubjectKey: fmt.Sprintf("subj_%d", idx),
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
			_, err := svc.CreateFlag(model.CreateFeatureFlagRequest{
				WorkspaceID: "ws_conc",
				Name:        fmt.Sprintf("Dynamic Flag %d", idx),
				Enabled:     true,
			})
			if err != nil {
				errs <- err
			}
		}(i)
	}

	wg.Wait()
	close(errs)
	for err := range errs {
		t.Fatalf("concurrent feature flag error: %v", err)
	}

	analytics, err := svc.GetAnalytics("ws_conc")
	if err != nil {
		t.Fatalf("GetAnalytics failed: %v", err)
	}
	if analytics.TotalFlags != 11 || analytics.TotalEvaluations != 15 {
		t.Fatalf("expected 11 flags and 15 evaluations, got %d flags and %d evaluations", analytics.TotalFlags, analytics.TotalEvaluations)
	}
}
