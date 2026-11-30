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

func setupArchitectureTestService(t *testing.T) service.ArchitectureService {
	t.Helper()
	sqliteDB, err := db.InitDB(":memory:")
	if err != nil {
		t.Fatalf("failed to init test db: %v", err)
	}
	sqliteDB.SetMaxOpenConns(1)
	t.Cleanup(func() {
		_ = sqliteDB.Close()
	})
	repo := repository.NewArchitectureRepository(sqliteDB)
	return service.NewArchitectureService(repo)
}

func TestArchitecture_BlueprintAndADRLifecycle(t *testing.T) {
	svc := setupArchitectureTestService(t)
	ctx := context.Background()
	ws := "ws_arch_1"

	// Validation error on empty name
	_, err := svc.CreateBlueprint(ctx, ws, model.CreateArchBlueprintRequest{
		Code: "ARCH-001",
	})
	if err == nil {
		t.Fatalf("expected validation error for empty blueprint name")
	}

	// Create blueprint
	bp, err := svc.CreateBlueprint(ctx, ws, model.CreateArchBlueprintRequest{
		Code:        "ARCH-CLOUD-01",
		Name:        "Multi-Region Cloud Reference Architecture",
		Domain:      model.ArchDomainTechnology,
		Version:     "2.1.0",
		Description: "Active-active multi-region blueprint",
		OwnerID:     "chief_architect",
		Status:      model.ArchBlueprintDraft,
	})
	if err != nil {
		t.Fatalf("CreateBlueprint failed: %v", err)
	}
	if bp.Code != "ARCH-CLOUD-01" || bp.Domain != model.ArchDomainTechnology || bp.Status != model.ArchBlueprintDraft {
		t.Fatalf("unexpected blueprint: %+v", bp)
	}

	// Duplicate blueprint code conflict
	_, err = svc.CreateBlueprint(ctx, ws, model.CreateArchBlueprintRequest{
		Code: "ARCH-CLOUD-01",
		Name: "Duplicate Cloud Blueprint",
	})
	if !errors.Is(err, service.ErrArchBlueprintCodeConflict) {
		t.Fatalf("expected ErrArchBlueprintCodeConflict, got %v", err)
	}

	// Create ADR linked to blueprint
	adr, err := svc.CreateDecision(ctx, ws, model.CreateArchDecisionRequest{
		BlueprintID: bp.ID,
		ADRCode:     "ADR-0001",
		Title:       "Adopt Event-Driven Outbox Pattern",
		Context:     "Microservices require reliable cross-service event delivery",
		Decision:    "Use transactional outbox tables with CDC relay",
		ImpactLevel: model.ADRImpactStrategic,
		AuthorID:    "principal_eng",
	})
	if err != nil {
		t.Fatalf("CreateDecision failed: %v", err)
	}
	if adr.Status != model.ADRStatusProposed || adr.ApprovedAt != nil {
		t.Fatalf("expected proposed ADR with nil ApprovedAt, got %+v", adr)
	}

	// Duplicate ADR code conflict
	_, err = svc.CreateDecision(ctx, ws, model.CreateArchDecisionRequest{
		ADRCode:  "ADR-0001",
		Title:    "Dup ADR",
		Context:  "ctx",
		Decision: "dec",
	})
	if !errors.Is(err, service.ErrArchDecisionCodeConflict) {
		t.Fatalf("expected ErrArchDecisionCodeConflict, got %v", err)
	}

	// Accept ADR -> should auto-stamp ApprovedAt
	accepted := model.ADRStatusAccepted
	approver := "cto_1"
	updatedADR, err := svc.UpdateDecision(ctx, adr.ID, model.UpdateArchDecisionRequest{
		Status:     &accepted,
		ApproverID: &approver,
	})
	if err != nil {
		t.Fatalf("UpdateDecision failed: %v", err)
	}
	if updatedADR.Status != model.ADRStatusAccepted || updatedADR.ApprovedAt == nil || updatedADR.ApproverID != approver {
		t.Fatalf("expected accepted ADR with ApprovedAt stamped, got %+v", updatedADR)
	}

	// Delete ADR & Blueprint
	if err := svc.DeleteDecision(ctx, adr.ID); err != nil {
		t.Fatalf("DeleteDecision failed: %v", err)
	}
	if err := svc.DeleteBlueprint(ctx, bp.ID); err != nil {
		t.Fatalf("DeleteBlueprint failed: %v", err)
	}
}

func TestArchitecture_ARBReviewPromotesBlueprint(t *testing.T) {
	svc := setupArchitectureTestService(t)
	ctx := context.Background()
	ws := "ws_arch_2"

	bp, err := svc.CreateBlueprint(ctx, ws, model.CreateArchBlueprintRequest{
		Name:   "Zero-Trust Security Mesh",
		Domain: model.ArchDomainSecurity,
		Status: model.ArchBlueprintInReview,
	})
	if err != nil {
		t.Fatalf("CreateBlueprint failed: %v", err)
	}

	rev, err := svc.CreateReview(ctx, ws, model.CreateArchReviewRequest{
		BlueprintID: bp.ID,
		ReviewType:  model.ArchReviewSecurity,
		Title:       "ARB Security Gate Review",
		ReviewerID:  "sec_arch_1",
		RiskScore:   25,
	})
	if err != nil {
		t.Fatalf("CreateReview failed: %v", err)
	}
	if rev.Outcome != model.ArchOutcomePending || rev.ReviewedAt != nil {
		t.Fatalf("expected pending review, got %+v", rev)
	}

	// Complete ARB review as approved -> should auto-promote blueprint to approved
	finalRisk := 15
	completed, err := svc.CompleteReview(ctx, rev.ID, model.CompleteArchReviewRequest{
		Outcome:    model.ArchOutcomeApproved,
		RiskScore:  &finalRisk,
		ReviewerID: "arb_chair",
		Conditions: "None - ready for production",
	})
	if err != nil {
		t.Fatalf("CompleteReview failed: %v", err)
	}
	if completed.Outcome != model.ArchOutcomeApproved || completed.ReviewedAt == nil || completed.RiskScore != 15 {
		t.Fatalf("unexpected completed review: %+v", completed)
	}

	// Verify blueprint auto-promoted
	refreshedBP, err := svc.GetBlueprintByID(ctx, bp.ID)
	if err != nil {
		t.Fatalf("GetBlueprintByID failed: %v", err)
	}
	if refreshedBP.Status != model.ArchBlueprintApproved {
		t.Fatalf("expected blueprint status to auto-promote to %s, got %s", model.ArchBlueprintApproved, refreshedBP.Status)
	}
}

func TestArchitecture_TechRadarAndAnalytics(t *testing.T) {
	svc := setupArchitectureTestService(t)
	ctx := context.Background()
	ws := "ws_arch_3"

	bp1, err := svc.CreateBlueprint(ctx, ws, model.CreateArchBlueprintRequest{
		Name:   "Core Data Lakehouse",
		Domain: model.ArchDomainData,
		Status: model.ArchBlueprintApproved,
	})
	if err != nil {
		t.Fatalf("CreateBlueprint 1 failed: %v", err)
	}
	_, err = svc.CreateBlueprint(ctx, ws, model.CreateArchBlueprintRequest{
		Name:   "Legacy Monolith Blueprint",
		Domain: model.ArchDomainApplication,
		Status: model.ArchBlueprintDeprecated,
	})
	if err != nil {
		t.Fatalf("CreateBlueprint 2 failed: %v", err)
	}

	_, err = svc.CreateDecision(ctx, ws, model.CreateArchDecisionRequest{
		BlueprintID: bp1.ID,
		Title:       "Standardize on Apache Iceberg",
		Context:     "Need ACID table format",
		Decision:    "Adopt Iceberg v2",
		Status:      model.ADRStatusAccepted,
		ImpactLevel: model.ADRImpactHigh,
	})
	if err != nil {
		t.Fatalf("CreateDecision 1 failed: %v", err)
	}
	_, err = svc.CreateDecision(ctx, ws, model.CreateArchDecisionRequest{
		Title:    "Evaluate Service Mesh",
		Context:  "East-west mTLS needed",
		Decision: "Pilot Cilium",
		Status:   model.ADRStatusProposed,
	})
	if err != nil {
		t.Fatalf("CreateDecision 2 failed: %v", err)
	}

	// Tech Radar standards
	std1, err := svc.CreateStandard(ctx, ws, model.CreateTechStandardRequest{
		Name:     "Go 1.24",
		Quadrant: model.TechQuadrantLanguagesFrameworks,
		Ring:     model.TechRingAdopt,
		Version:  "1.24",
	})
	if err != nil {
		t.Fatalf("CreateStandard 1 failed: %v", err)
	}
	_, err = svc.CreateStandard(ctx, ws, model.CreateTechStandardRequest{
		Name:     "Legacy SOAP Gateway",
		Quadrant: model.TechQuadrantPlatforms,
		Ring:     model.TechRingHold,
	})
	if err != nil {
		t.Fatalf("CreateStandard 2 failed: %v", err)
	}

	// Duplicate standard name conflict
	_, err = svc.CreateStandard(ctx, ws, model.CreateTechStandardRequest{
		Name:     std1.Name,
		Quadrant: model.TechQuadrantLanguagesFrameworks,
		Ring:     model.TechRingAdopt,
	})
	if !errors.Is(err, service.ErrTechStandardNameConflict) {
		t.Fatalf("expected ErrTechStandardNameConflict, got %v", err)
	}

	// ARB reviews
	rev1, err := svc.CreateReview(ctx, ws, model.CreateArchReviewRequest{
		BlueprintID: bp1.ID,
		ReviewType:  model.ArchReviewCloudReadiness,
		Title:       "Lakehouse Cloud Readiness",
		RiskScore:   20,
	})
	if err != nil {
		t.Fatalf("CreateReview 1 failed: %v", err)
	}
	_, err = svc.CompleteReview(ctx, rev1.ID, model.CompleteArchReviewRequest{
		Outcome: model.ArchOutcomeApproved,
	})
	if err != nil {
		t.Fatalf("CompleteReview 1 failed: %v", err)
	}

	_, err = svc.CreateReview(ctx, ws, model.CreateArchReviewRequest{
		ReviewType: model.ArchReviewExceptionReview,
		Title:      "Legacy Exception Review",
		RiskScore:  60,
	})
	if err != nil {
		t.Fatalf("CreateReview 2 failed: %v", err)
	}

	// Analytics
	analytics, err := svc.GetArchitectureAnalytics(ctx, ws)
	if err != nil {
		t.Fatalf("GetArchitectureAnalytics failed: %v", err)
	}
	if analytics.TotalBlueprints != 2 || analytics.ApprovedBlueprints != 1 || analytics.DeprecatedBlueprints != 1 {
		t.Fatalf("unexpected blueprint counts: %+v", analytics)
	}
	if analytics.TotalDecisions != 2 || analytics.AcceptedDecisions != 1 || analytics.ProposedDecisions != 1 {
		t.Fatalf("unexpected ADR counts: %+v", analytics)
	}
	if analytics.TotalStandards != 2 || analytics.AdoptStandards != 1 || analytics.HoldStandards != 1 {
		t.Fatalf("unexpected standard counts: %+v", analytics)
	}
	if analytics.TotalReviews != 2 || analytics.PendingReviews != 1 || analytics.ApprovedReviews != 1 || analytics.ReviewApprovalRate != 100.0 {
		t.Fatalf("unexpected review metrics: %+v", analytics)
	}
	if analytics.AvgReviewRiskScore != 40.0 {
		t.Fatalf("expected avg risk score 40.0, got %.2f", analytics.AvgReviewRiskScore)
	}
	if analytics.DomainDistribution[model.ArchDomainData] != 1 || analytics.RingDistribution[model.TechRingAdopt] != 1 {
		t.Fatalf("unexpected distributions: domain=%v ring=%v", analytics.DomainDistribution, analytics.RingDistribution)
	}
	if analytics.ArchitectureHealthIndex <= 0 || analytics.ArchitectureHealthIndex > 100 {
		t.Fatalf("expected ArchitectureHealthIndex in (0, 100], got %.2f", analytics.ArchitectureHealthIndex)
	}
}

func TestArchitecture_Concurrency(t *testing.T) {
	svc := setupArchitectureTestService(t)
	ctx := context.Background()
	ws := "ws_arch_conc"

	bp, err := svc.CreateBlueprint(ctx, ws, model.CreateArchBlueprintRequest{
		Name:   "Concurrent Platform Blueprint",
		Domain: model.ArchDomainTechnology,
	})
	if err != nil {
		t.Fatalf("CreateBlueprint failed: %v", err)
	}

	const workers = 10
	var wg sync.WaitGroup
	errCh := make(chan error, workers*2)

	for i := 0; i < workers; i++ {
		wg.Add(2)
		idx := i
		go func() {
			defer wg.Done()
			_, err := svc.CreateDecision(ctx, ws, model.CreateArchDecisionRequest{
				BlueprintID: bp.ID,
				Title:       fmt.Sprintf("Concurrent ADR %d", idx),
				Context:     "High concurrency context",
				Decision:    "Use UUID codes",
			})
			if err != nil {
				errCh <- err
			}
		}()
		go func() {
			defer wg.Done()
			_, err := svc.CreateReview(ctx, ws, model.CreateArchReviewRequest{
				BlueprintID: bp.ID,
				ReviewType:  model.ArchReviewDesign,
				Title:       fmt.Sprintf("Concurrent ARB Review %d", idx),
				RiskScore:   10,
			})
			if err != nil {
				errCh <- err
			}
		}()
	}

	wg.Wait()
	close(errCh)

	for err := range errCh {
		t.Fatalf("concurrent architecture operation failed: %v", err)
	}

	_, adrTotal, err := svc.ListDecisions(ctx, model.ArchDecisionFilter{WorkspaceID: ws, BlueprintID: bp.ID})
	if err != nil || adrTotal != workers {
		t.Fatalf("expected %d ADRs, got %d (err=%v)", workers, adrTotal, err)
	}
	_, revTotal, err := svc.ListReviews(ctx, model.ArchReviewFilter{WorkspaceID: ws, BlueprintID: bp.ID})
	if err != nil || revTotal != workers {
		t.Fatalf("expected %d reviews, got %d (err=%v)", workers, revTotal, err)
	}
}
