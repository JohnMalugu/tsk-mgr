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

func setupOCMTestService(t *testing.T) service.OCMService {
	t.Helper()
	sqliteDB, err := db.InitDB(":memory:")
	if err != nil {
		t.Fatalf("failed to init test db: %v", err)
	}
	sqliteDB.SetMaxOpenConns(1)
	t.Cleanup(func() {
		_ = sqliteDB.Close()
	})
	repo := repository.NewOCMRepository(sqliteDB)
	return service.NewOCMService(repo)
}

func TestOCM_ProgramAndADKARAssessment(t *testing.T) {
	svc := setupOCMTestService(t)
	ctx := context.Background()
	ws := "ws_ocm_1"

	// Validation failure on empty name
	_, err := svc.CreateProgram(ctx, ws, model.CreateOCMProgramRequest{
		Code: "OCM-001",
	})
	if err == nil {
		t.Fatalf("expected validation error for empty program name")
	}

	// Create program
	prog, err := svc.CreateProgram(ctx, ws, model.CreateOCMProgramRequest{
		Code:              "OCM-ERP-2026",
		Name:              "Global ERP Cloud Migration",
		ProgramType:       model.OCMTypeERPRollout,
		Sponsor:           "COO",
		ImpactedHeadcount: 1500,
		Status:            model.OCMStatusActive,
	})
	if err != nil {
		t.Fatalf("CreateProgram failed: %v", err)
	}

	// Duplicate code conflict
	_, err = svc.CreateProgram(ctx, ws, model.CreateOCMProgramRequest{
		Code: "OCM-ERP-2026",
		Name: "Dup Program",
	})
	if !errors.Is(err, service.ErrOCMProgramCodeConflict) {
		t.Fatalf("expected ErrOCMProgramCodeConflict, got %v", err)
	}

	// Invalid ADKAR score (0 or 6)
	_, err = svc.RecordAssessment(ctx, ws, model.RecordOCMAssessmentRequest{
		ProgramID:     prog.ID,
		AudienceGroup: "Finance",
		Awareness:     6,
		Desire:        4,
		Knowledge:     4,
		Ability:       4,
		Reinforcement: 4,
	})
	if err == nil {
		t.Fatalf("expected validation error for ADKAR score > 5")
	}

	// Record valid ADKAR assessment (4+4+4+4+4 = 20/25 = 80.0%)
	assess, err := svc.RecordAssessment(ctx, ws, model.RecordOCMAssessmentRequest{
		ProgramID:     prog.ID,
		AudienceGroup: "Finance Ops",
		Awareness:     4,
		Desire:        4,
		Knowledge:     4,
		Ability:       4,
		Reinforcement: 4,
		AssessedBy:    "ocm_lead",
	})
	if err != nil {
		t.Fatalf("RecordAssessment failed: %v", err)
	}
	if assess.OverallScore != 80.0 {
		t.Fatalf("expected OverallScore 80.0, got %.2f", assess.OverallScore)
	}

	// Verify parent program's ReadinessScore auto-refreshed to 80.0
	refreshed, err := svc.GetProgramByID(ctx, prog.ID)
	if err != nil {
		t.Fatalf("GetProgramByID failed: %v", err)
	}
	if refreshed.ReadinessScore != 80.0 {
		t.Fatalf("expected parent ReadinessScore 80.0, got %.2f", refreshed.ReadinessScore)
	}
}

func TestOCM_CommunicationsAndAnalytics(t *testing.T) {
	svc := setupOCMTestService(t)
	ctx := context.Background()
	ws := "ws_ocm_2"

	prog, err := svc.CreateProgram(ctx, ws, model.CreateOCMProgramRequest{
		Name:              "Zero-Trust Security Culture",
		ProgramType:       model.OCMTypeSecurityCulture,
		ImpactedHeadcount: 800,
		Status:            model.OCMStatusActive,
	})
	if err != nil {
		t.Fatalf("CreateProgram failed: %v", err)
	}

	// Two ADKAR assessments: 25/25 (100%) and 15/25 (60%) -> avg 80%
	if _, err := svc.RecordAssessment(ctx, ws, model.RecordOCMAssessmentRequest{
		ProgramID:     prog.ID,
		AudienceGroup: "Engineering",
		Awareness:     5, Desire: 5, Knowledge: 5, Ability: 5, Reinforcement: 5,
	}); err != nil {
		t.Fatalf("RecordAssessment 1 failed: %v", err)
	}
	if _, err := svc.RecordAssessment(ctx, ws, model.RecordOCMAssessmentRequest{
		ProgramID:     prog.ID,
		AudienceGroup: "Sales",
		Awareness:     3, Desire: 3, Knowledge: 3, Ability: 3, Reinforcement: 3,
	}); err != nil {
		t.Fatalf("RecordAssessment 2 failed: %v", err)
	}

	// Communications
	c1, err := svc.CreateCommunication(ctx, ws, model.CreateOCMCommunicationRequest{
		ProgramID:     prog.ID,
		Channel:       model.OCMChannelTownHall,
		Title:         "All-Hands Kickoff",
		AudienceGroup: "All Staff",
	})
	if err != nil {
		t.Fatalf("CreateCommunication 1 failed: %v", err)
	}
	if c1.Status != model.OCMCommDraft || c1.SentAt != nil {
		t.Fatalf("expected draft communication, got %+v", c1)
	}

	sentC1, err := svc.SendCommunication(ctx, c1.ID)
	if err != nil {
		t.Fatalf("SendCommunication failed: %v", err)
	}
	if sentC1.Status != model.OCMCommSent || sentC1.SentAt == nil {
		t.Fatalf("expected sent communication with SentAt, got %+v", sentC1)
	}

	if _, err := svc.CreateCommunication(ctx, ws, model.CreateOCMCommunicationRequest{
		ProgramID:     prog.ID,
		Channel:       model.OCMChannelTrainingWorkshop,
		Title:         "Phishing Simulation Workshop",
		AudienceGroup: "Sales",
		Status:        model.OCMCommScheduled,
	}); err != nil {
		t.Fatalf("CreateCommunication 2 failed: %v", err)
	}

	// Analytics
	analytics, err := svc.GetOCMAnalytics(ctx, ws)
	if err != nil {
		t.Fatalf("GetOCMAnalytics failed: %v", err)
	}
	if analytics.TotalPrograms != 1 || analytics.ActivePrograms != 1 || analytics.TotalImpactedPeople != 800 {
		t.Fatalf("unexpected program metrics: %+v", analytics)
	}
	if analytics.AvgReadinessScore != 80.0 || analytics.TotalAssessments != 2 || analytics.AvgAwareness != 4.0 {
		t.Fatalf("unexpected ADKAR analytics: %+v", analytics)
	}
	if analytics.TotalCommunications != 2 || analytics.SentCommunications != 1 {
		t.Fatalf("unexpected communication metrics: %+v", analytics)
	}
	if analytics.OCMReadinessIndex <= 0 || analytics.OCMReadinessIndex > 100 {
		t.Fatalf("expected OCMReadinessIndex in (0, 100], got %.2f", analytics.OCMReadinessIndex)
	}
}

func TestOCM_Concurrency(t *testing.T) {
	svc := setupOCMTestService(t)
	ctx := context.Background()
	ws := "ws_ocm_conc"

	prog, err := svc.CreateProgram(ctx, ws, model.CreateOCMProgramRequest{
		Name:   "Concurrent OCM Rollout",
		Status: model.OCMStatusActive,
	})
	if err != nil {
		t.Fatalf("CreateProgram failed: %v", err)
	}

	const workers = 10
	var wg sync.WaitGroup
	errCh := make(chan error, workers*2)

	for i := 0; i < workers; i++ {
		wg.Add(2)
		idx := i
		go func() {
			defer wg.Done()
			_, err := svc.RecordAssessment(ctx, ws, model.RecordOCMAssessmentRequest{
				ProgramID:     prog.ID,
				AudienceGroup: fmt.Sprintf("Team-%d", idx),
				Awareness:     4, Desire: 4, Knowledge: 3, Ability: 3, Reinforcement: 4,
			})
			if err != nil {
				errCh <- err
			}
		}()
		go func() {
			defer wg.Done()
			_, err := svc.CreateCommunication(ctx, ws, model.CreateOCMCommunicationRequest{
				ProgramID:     prog.ID,
				Channel:       model.OCMChannelEmailDigest,
				Title:         fmt.Sprintf("Update %d", idx),
				AudienceGroup: fmt.Sprintf("Team-%d", idx),
			})
			if err != nil {
				errCh <- err
			}
		}()
	}

	wg.Wait()
	close(errCh)

	for err := range errCh {
		t.Fatalf("concurrent OCM operation failed: %v", err)
	}

	_, aTotal, err := svc.ListAssessments(ctx, model.OCMAssessmentFilter{WorkspaceID: ws, ProgramID: prog.ID})
	if err != nil || aTotal != workers {
		t.Fatalf("expected %d assessments, got %d (err=%v)", workers, aTotal, err)
	}
	_, cTotal, err := svc.ListCommunications(ctx, model.OCMCommunicationFilter{WorkspaceID: ws, ProgramID: prog.ID})
	if err != nil || cTotal != workers {
		t.Fatalf("expected %d communications, got %d (err=%v)", workers, cTotal, err)
	}
}
