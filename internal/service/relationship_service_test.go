package service_test

import (
	"context"
	"errors"
	"fmt"
	"sync"
	"testing"
	"time"

	"github.com/JohnMalugu/tsk-mgr-api/internal/db"
	"github.com/JohnMalugu/tsk-mgr-api/internal/model"
	"github.com/JohnMalugu/tsk-mgr-api/internal/repository"
	"github.com/JohnMalugu/tsk-mgr-api/internal/service"
)

func setupRelationshipTestService(t *testing.T) service.RelationshipService {
	t.Helper()
	sqliteDB, err := db.InitDB(":memory:")
	if err != nil {
		t.Fatalf("failed to init test db: %v", err)
	}
	sqliteDB.SetMaxOpenConns(1)
	t.Cleanup(func() {
		_ = sqliteDB.Close()
	})
	repo := repository.NewRelationshipRepository(sqliteDB)
	return service.NewRelationshipService(repo)
}

func TestRelationship_AccountAndStakeholderLifecycle(t *testing.T) {
	svc := setupRelationshipTestService(t)
	ctx := context.Background()
	ws := "ws_brm_1"

	// Validation failure on empty name
	_, err := svc.CreateAccount(ctx, ws, model.CreateBRMAccountRequest{
		AccountCode: "ACC-001",
	})
	if err == nil {
		t.Fatalf("expected validation error for empty account name")
	}

	// Create strategic account
	acc, err := svc.CreateAccount(ctx, ws, model.CreateBRMAccountRequest{
		AccountCode:      "ACC-FIN-01",
		Name:             "Global Finance Division",
		AccountType:      model.BRMAccountTypeInternalBU,
		Tier:             model.BRMTierStrategic,
		ExecutiveSponsor: "CFO Jane Doe",
		BRMOwnerID:       "brm_lead_1",
		HealthStatus:     model.BRMHealthHealthy,
		AnnualValue:      2500000,
	})
	if err != nil {
		t.Fatalf("CreateAccount failed: %v", err)
	}
	if acc.AccountCode != "ACC-FIN-01" || acc.Tier != model.BRMTierStrategic || acc.HealthStatus != model.BRMHealthHealthy {
		t.Fatalf("unexpected account fields: %+v", acc)
	}

	// Duplicate account code conflict
	_, err = svc.CreateAccount(ctx, ws, model.CreateBRMAccountRequest{
		AccountCode: "ACC-FIN-01",
		Name:        "Duplicate Finance",
	})
	if !errors.Is(err, service.ErrBRMAccountCodeConflict) {
		t.Fatalf("expected ErrBRMAccountCodeConflict, got %v", err)
	}

	// Update account tier & health
	newTier := model.BRMTierKey
	updatedAcc, err := svc.UpdateAccount(ctx, acc.ID, model.UpdateBRMAccountRequest{
		Tier: &newTier,
	})
	if err != nil {
		t.Fatalf("UpdateAccount failed: %v", err)
	}
	if updatedAcc.Tier != model.BRMTierKey {
		t.Fatalf("expected tier %s, got %s", model.BRMTierKey, updatedAcc.Tier)
	}

	// Create stakeholder
	st, err := svc.CreateStakeholder(ctx, ws, model.CreateBRMStakeholderRequest{
		AccountID:      acc.ID,
		FullName:       "Jane Doe",
		Email:          "jane.doe@corp.local",
		RoleTitle:      "Chief Financial Officer",
		InfluenceLevel: model.BRMInfluenceExecutive,
		Sentiment:      model.BRMSentimentPromoter,
	})
	if err != nil {
		t.Fatalf("CreateStakeholder failed: %v", err)
	}
	if st.InfluenceLevel != model.BRMInfluenceExecutive || st.Sentiment != model.BRMSentimentPromoter {
		t.Fatalf("unexpected stakeholder fields: %+v", st)
	}

	// Update stakeholder sentiment
	newSent := model.BRMSentimentNeutral
	updatedSt, err := svc.UpdateStakeholder(ctx, st.ID, model.UpdateBRMStakeholderRequest{
		Sentiment: &newSent,
	})
	if err != nil {
		t.Fatalf("UpdateStakeholder failed: %v", err)
	}
	if updatedSt.Sentiment != model.BRMSentimentNeutral {
		t.Fatalf("expected sentiment %s, got %s", model.BRMSentimentNeutral, updatedSt.Sentiment)
	}

	// List & Delete
	list, total, err := svc.ListStakeholders(ctx, model.BRMStakeholderFilter{
		WorkspaceID: ws,
		AccountID:   acc.ID,
	})
	if err != nil || total != 1 || len(list) != 1 {
		t.Fatalf("expected 1 stakeholder, got total=%d len=%d err=%v", total, len(list), err)
	}

	if err := svc.DeleteStakeholder(ctx, st.ID); err != nil {
		t.Fatalf("DeleteStakeholder failed: %v", err)
	}
	if err := svc.DeleteAccount(ctx, acc.ID); err != nil {
		t.Fatalf("DeleteAccount failed: %v", err)
	}
}

func TestRelationship_EngagementLowRatingFlagsAtRisk(t *testing.T) {
	svc := setupRelationshipTestService(t)
	ctx := context.Background()
	ws := "ws_brm_2"

	acc, err := svc.CreateAccount(ctx, ws, model.CreateBRMAccountRequest{
		Name:         "Retail Banking",
		AccountType:  model.BRMAccountTypeEnterpriseClient,
		Tier:         model.BRMTierStrategic,
		HealthStatus: model.BRMHealthHealthy,
	})
	if err != nil {
		t.Fatalf("CreateAccount failed: %v", err)
	}

	// Invalid rating (0 or 6) should fail
	_, err = svc.LogEngagement(ctx, ws, model.LogBRMEngagementRequest{
		AccountID:          acc.ID,
		EngagementType:     model.BRMEngagementQBR,
		Title:              "Q1 Review",
		SatisfactionRating: 6,
	})
	if err == nil {
		t.Fatalf("expected error for satisfaction_rating > 5")
	}

	// Low satisfaction rating (2) should automatically flag healthy account as at_risk
	eng, err := svc.LogEngagement(ctx, ws, model.LogBRMEngagementRequest{
		AccountID:          acc.ID,
		EngagementType:     model.BRMEngagementEscalationReview,
		Title:              "Incident Escalation Review",
		Summary:            "Customer dissatisfied with recent outage communication",
		ConductedBy:        "brm_1",
		SatisfactionRating: 2,
		ActionItems:        "Establish automated status page updates",
	})
	if err != nil {
		t.Fatalf("LogEngagement failed: %v", err)
	}
	if eng.SatisfactionRating != 2 {
		t.Fatalf("expected rating 2, got %d", eng.SatisfactionRating)
	}

	// Verify account health transitioned to at_risk
	refreshed, err := svc.GetAccountByID(ctx, acc.ID)
	if err != nil {
		t.Fatalf("GetAccountByID failed: %v", err)
	}
	if refreshed.HealthStatus != model.BRMHealthAtRisk {
		t.Fatalf("expected account health to auto-flag to %s, got %s", model.BRMHealthAtRisk, refreshed.HealthStatus)
	}
}

func TestRelationship_CommitmentFulfillmentAndAnalytics(t *testing.T) {
	svc := setupRelationshipTestService(t)
	ctx := context.Background()
	ws := "ws_brm_3"

	acc1, err := svc.CreateAccount(ctx, ws, model.CreateBRMAccountRequest{
		Name:         "Cloud Infrastructure BU",
		Tier:         model.BRMTierStrategic,
		HealthStatus: model.BRMHealthHealthy,
		AnnualValue:  4000000,
	})
	if err != nil {
		t.Fatalf("CreateAccount 1 failed: %v", err)
	}
	acc2, err := svc.CreateAccount(ctx, ws, model.CreateBRMAccountRequest{
		Name:         "Logistics Partner",
		AccountType:  model.BRMAccountTypeStrategicPartner,
		Tier:         model.BRMTierKey,
		HealthStatus: model.BRMHealthCritical,
		AnnualValue:  1200000,
	})
	if err != nil {
		t.Fatalf("CreateAccount 2 failed: %v", err)
	}

	// Stakeholders
	_, err = svc.CreateStakeholder(ctx, ws, model.CreateBRMStakeholderRequest{
		AccountID:      acc1.ID,
		FullName:       "Alice VP",
		Email:          "alice@corp.local",
		InfluenceLevel: model.BRMInfluenceExecutive,
		Sentiment:      model.BRMSentimentPromoter,
	})
	if err != nil {
		t.Fatalf("CreateStakeholder 1 failed: %v", err)
	}
	_, err = svc.CreateStakeholder(ctx, ws, model.CreateBRMStakeholderRequest{
		AccountID:      acc2.ID,
		FullName:       "Bob Director",
		Email:          "bob@partner.local",
		InfluenceLevel: model.BRMInfluenceDecisionMaker,
		Sentiment:      model.BRMSentimentDetractor,
	})
	if err != nil {
		t.Fatalf("CreateStakeholder 2 failed: %v", err)
	}

	// Engagements
	eng, err := svc.LogEngagement(ctx, ws, model.LogBRMEngagementRequest{
		AccountID:          acc1.ID,
		EngagementType:     model.BRMEngagementQBR,
		Title:              "Q3 Strategic Alignment",
		ConductedBy:        "brm_1",
		SatisfactionRating: 5,
	})
	if err != nil {
		t.Fatalf("LogEngagement 1 failed: %v", err)
	}
	_, err = svc.LogEngagement(ctx, ws, model.LogBRMEngagementRequest{
		AccountID:          acc2.ID,
		EngagementType:     model.BRMEngagementSteeringCommittee,
		Title:              "Recovery Steering",
		ConductedBy:        "brm_1",
		SatisfactionRating: 3,
	})
	if err != nil {
		t.Fatalf("LogEngagement 2 failed: %v", err)
	}

	// Commitments
	due := time.Now().UTC().Add(7 * 24 * time.Hour)
	cm1, err := svc.CreateCommitment(ctx, ws, model.CreateBRMCommitmentRequest{
		AccountID:    acc1.ID,
		EngagementID: eng.ID,
		Title:        "Deliver multi-region failover SLA report",
		OwnerID:      "sre_lead",
		Priority:     model.BRMPriorityHigh,
		DueDate:      &due,
	})
	if err != nil {
		t.Fatalf("CreateCommitment 1 failed: %v", err)
	}
	_, err = svc.CreateCommitment(ctx, ws, model.CreateBRMCommitmentRequest{
		AccountID: acc2.ID,
		Title:     "Dedicated escalation hotline",
		OwnerID:   "support_lead",
		Priority:  model.BRMPriorityCritical,
	})
	if err != nil {
		t.Fatalf("CreateCommitment 2 failed: %v", err)
	}

	// Fulfill cm1 and verify auto-stamping of FulfilledAt
	fulfilled := model.BRMCommitmentFulfilled
	updatedCm1, err := svc.UpdateCommitment(ctx, cm1.ID, model.UpdateBRMCommitmentRequest{
		Status: &fulfilled,
	})
	if err != nil {
		t.Fatalf("UpdateCommitment failed: %v", err)
	}
	if updatedCm1.Status != model.BRMCommitmentFulfilled || updatedCm1.FulfilledAt == nil {
		t.Fatalf("expected commitment fulfilled with non-nil FulfilledAt, got %+v", updatedCm1)
	}

	// Analytics
	analytics, err := svc.GetRelationshipAnalytics(ctx, ws)
	if err != nil {
		t.Fatalf("GetRelationshipAnalytics failed: %v", err)
	}
	if analytics.TotalAccounts != 2 {
		t.Fatalf("expected 2 total accounts, got %d", analytics.TotalAccounts)
	}
	if analytics.StrategicAccounts != 1 || analytics.CriticalAccounts != 1 {
		t.Fatalf("unexpected account breakdown: %+v", analytics)
	}
	if analytics.TotalStakeholders != 2 || analytics.PromoterStakeholders != 1 || analytics.DetractorStakeholders != 1 {
		t.Fatalf("unexpected stakeholder breakdown: %+v", analytics)
	}
	if analytics.TotalEngagements != 2 || analytics.AvgEngagementRating != 4.0 {
		t.Fatalf("expected 2 engagements with avg rating 4.0, got total=%d avg=%.2f", analytics.TotalEngagements, analytics.AvgEngagementRating)
	}
	if analytics.FulfilledCommitments != 1 || analytics.OpenCommitments != 1 || analytics.CommitmentFulfillmentRate != 50.0 {
		t.Fatalf("unexpected commitment metrics: %+v", analytics)
	}
	if analytics.TierDistribution[model.BRMTierStrategic] != 1 || analytics.HealthDistribution[model.BRMHealthCritical] != 1 {
		t.Fatalf("unexpected distributions: tier=%v health=%v", analytics.TierDistribution, analytics.HealthDistribution)
	}
	if analytics.BRMHealthIndex <= 0 || analytics.BRMHealthIndex > 100 {
		t.Fatalf("expected BRMHealthIndex in (0, 100], got %.2f", analytics.BRMHealthIndex)
	}
}

func TestRelationship_Concurrency(t *testing.T) {
	svc := setupRelationshipTestService(t)
	ctx := context.Background()
	ws := "ws_brm_conc"

	acc, err := svc.CreateAccount(ctx, ws, model.CreateBRMAccountRequest{
		Name: "Concurrent Enterprise Account",
		Tier: model.BRMTierStrategic,
	})
	if err != nil {
		t.Fatalf("CreateAccount failed: %v", err)
	}

	const workers = 10
	var wg sync.WaitGroup
	errCh := make(chan error, workers*2)

	for i := 0; i < workers; i++ {
		wg.Add(2)
		idx := i
		go func() {
			defer wg.Done()
			_, err := svc.CreateStakeholder(ctx, ws, model.CreateBRMStakeholderRequest{
				AccountID: acc.ID,
				FullName:  fmt.Sprintf("Stakeholder %d", idx),
				Email:     fmt.Sprintf("stakeholder%d@corp.local", idx),
				Sentiment: model.BRMSentimentPromoter,
			})
			if err != nil {
				errCh <- err
			}
		}()
		go func() {
			defer wg.Done()
			_, err := svc.CreateCommitment(ctx, ws, model.CreateBRMCommitmentRequest{
				AccountID: acc.ID,
				Title:     fmt.Sprintf("Commitment %d", idx),
				Priority:  model.BRMPriorityMedium,
			})
			if err != nil {
				errCh <- err
			}
		}()
	}

	wg.Wait()
	close(errCh)

	for err := range errCh {
		t.Fatalf("concurrent BRM operation failed: %v", err)
	}

	_, stTotal, err := svc.ListStakeholders(ctx, model.BRMStakeholderFilter{WorkspaceID: ws, AccountID: acc.ID})
	if err != nil || stTotal != workers {
		t.Fatalf("expected %d stakeholders, got %d (err=%v)", workers, stTotal, err)
	}
	_, cmTotal, err := svc.ListCommitments(ctx, model.BRMCommitmentFilter{WorkspaceID: ws, AccountID: acc.ID})
	if err != nil || cmTotal != workers {
		t.Fatalf("expected %d commitments, got %d (err=%v)", workers, cmTotal, err)
	}
}
