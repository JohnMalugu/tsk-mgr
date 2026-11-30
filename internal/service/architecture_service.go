package service

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"

	"github.com/JohnMalugu/tsk-mgr-api/internal/model"
	"github.com/JohnMalugu/tsk-mgr-api/internal/repository"
)

var (
	_ = uuid.New
	_ = fmt.Sprintf
	_ = strings.TrimSpace
	_ = time.Now
)

var (
	ErrArchBlueprintNotFound     = repository.ErrArchBlueprintNotFound
	ErrArchBlueprintCodeConflict = repository.ErrArchBlueprintCodeConflict
	ErrArchDecisionNotFound      = repository.ErrArchDecisionNotFound
	ErrArchDecisionCodeConflict  = repository.ErrArchDecisionCodeConflict
	ErrTechStandardNotFound      = repository.ErrTechStandardNotFound
	ErrTechStandardNameConflict  = repository.ErrTechStandardNameConflict
	ErrArchReviewNotFound        = repository.ErrArchReviewNotFound
)

// ArchitectureService defines business logic and governance orchestration for ITIL 4 Architecture Management
type ArchitectureService interface {
	// Blueprints
	CreateBlueprint(ctx context.Context, workspaceID string, req model.CreateArchBlueprintRequest) (*model.ArchitectureBlueprint, error)
	GetBlueprintByID(ctx context.Context, id string) (*model.ArchitectureBlueprint, error)
	GetBlueprintByCode(ctx context.Context, workspaceID, code string) (*model.ArchitectureBlueprint, error)
	UpdateBlueprint(ctx context.Context, id string, req model.UpdateArchBlueprintRequest) (*model.ArchitectureBlueprint, error)
	DeleteBlueprint(ctx context.Context, id string) error
	ListBlueprints(ctx context.Context, filter model.ArchBlueprintFilter) ([]model.ArchitectureBlueprint, int, error)

	// ADRs
	CreateDecision(ctx context.Context, workspaceID string, req model.CreateArchDecisionRequest) (*model.ArchitectureDecision, error)
	GetDecisionByID(ctx context.Context, id string) (*model.ArchitectureDecision, error)
	GetDecisionByCode(ctx context.Context, workspaceID, adrCode string) (*model.ArchitectureDecision, error)
	UpdateDecision(ctx context.Context, id string, req model.UpdateArchDecisionRequest) (*model.ArchitectureDecision, error)
	DeleteDecision(ctx context.Context, id string) error
	ListDecisions(ctx context.Context, filter model.ArchDecisionFilter) ([]model.ArchitectureDecision, int, error)

	// Technology Radar & Standards
	CreateStandard(ctx context.Context, workspaceID string, req model.CreateTechStandardRequest) (*model.TechnologyStandard, error)
	GetStandardByID(ctx context.Context, id string) (*model.TechnologyStandard, error)
	UpdateStandard(ctx context.Context, id string, req model.UpdateTechStandardRequest) (*model.TechnologyStandard, error)
	DeleteStandard(ctx context.Context, id string) error
	ListStandards(ctx context.Context, filter model.TechStandardFilter) ([]model.TechnologyStandard, int, error)

	// ARB Reviews
	CreateReview(ctx context.Context, workspaceID string, req model.CreateArchReviewRequest) (*model.ArchitectureReview, error)
	GetReviewByID(ctx context.Context, id string) (*model.ArchitectureReview, error)
	CompleteReview(ctx context.Context, id string, req model.CompleteArchReviewRequest) (*model.ArchitectureReview, error)
	DeleteReview(ctx context.Context, id string) error
	ListReviews(ctx context.Context, filter model.ArchReviewFilter) ([]model.ArchitectureReview, int, error)

	// Analytics
	GetArchitectureAnalytics(ctx context.Context, workspaceID string) (*model.ArchitectureAnalytics, error)
}

type architectureService struct {
	repo repository.ArchitectureRepository
}

// NewArchitectureService constructs an ITIL 4 Architecture Management service
func NewArchitectureService(repo repository.ArchitectureRepository) ArchitectureService {
	return &architectureService{repo: repo}
}

// CreateBlueprint validates and registers a new enterprise architecture blueprint
func (s *architectureService) CreateBlueprint(ctx context.Context, workspaceID string, req model.CreateArchBlueprintRequest) (*model.ArchitectureBlueprint, error) {
	if req.WorkspaceID == "" {
		req.WorkspaceID = workspaceID
	}
	if err := req.Validate(); err != nil {
		return nil, err
	}

	code := strings.TrimSpace(req.Code)
	if code == "" {
		code = fmt.Sprintf("ARCH-%s", strings.ToUpper(uuid.New().String()[:8]))
	}
	domain := req.Domain
	if domain == "" {
		domain = model.ArchDomainApplication
	}
	version := strings.TrimSpace(req.Version)
	if version == "" {
		version = "1.0.0"
	}
	status := req.Status
	if status == "" {
		status = model.ArchBlueprintDraft
	}

	now := time.Now().UTC()
	bp := &model.ArchitectureBlueprint{
		ID:           "bp_" + uuid.New().String(),
		WorkspaceID:  req.WorkspaceID,
		Code:         code,
		Name:         strings.TrimSpace(req.Name),
		Domain:       domain,
		Version:      version,
		Description:  strings.TrimSpace(req.Description),
		OwnerID:      strings.TrimSpace(req.OwnerID),
		Status:       status,
		NextReviewAt: req.NextReviewAt,
		CreatedAt:    now,
		UpdatedAt:    now,
	}

	if err := s.repo.CreateBlueprint(ctx, bp); err != nil {
		return nil, err
	}
	return bp, nil
}

func (s *architectureService) GetBlueprintByID(ctx context.Context, id string) (*model.ArchitectureBlueprint, error) {
	return s.repo.GetBlueprintByID(ctx, id)
}

func (s *architectureService) GetBlueprintByCode(ctx context.Context, workspaceID, code string) (*model.ArchitectureBlueprint, error) {
	return s.repo.GetBlueprintByCode(ctx, workspaceID, code)
}

func (s *architectureService) UpdateBlueprint(ctx context.Context, id string, req model.UpdateArchBlueprintRequest) (*model.ArchitectureBlueprint, error) {
	if err := req.Validate(); err != nil {
		return nil, err
	}
	bp, err := s.repo.GetBlueprintByID(ctx, id)
	if err != nil {
		return nil, err
	}
	if req.Name != nil {
		bp.Name = strings.TrimSpace(*req.Name)
	}
	if req.Version != nil {
		bp.Version = strings.TrimSpace(*req.Version)
	}
	if req.Description != nil {
		bp.Description = strings.TrimSpace(*req.Description)
	}
	if req.OwnerID != nil {
		bp.OwnerID = strings.TrimSpace(*req.OwnerID)
	}
	if req.Status != nil {
		bp.Status = *req.Status
	}
	if req.NextReviewAt != nil {
		bp.NextReviewAt = req.NextReviewAt
	}
	bp.UpdatedAt = time.Now().UTC()

	if err := s.repo.UpdateBlueprint(ctx, bp); err != nil {
		return nil, err
	}
	return bp, nil
}

func (s *architectureService) DeleteBlueprint(ctx context.Context, id string) error {
	return s.repo.DeleteBlueprint(ctx, id)
}

func (s *architectureService) ListBlueprints(ctx context.Context, filter model.ArchBlueprintFilter) ([]model.ArchitectureBlueprint, int, error) {
	return s.repo.ListBlueprints(ctx, filter)
}

// CreateDecision validates and records a new Architecture Decision Record (ADR)
func (s *architectureService) CreateDecision(ctx context.Context, workspaceID string, req model.CreateArchDecisionRequest) (*model.ArchitectureDecision, error) {
	if req.WorkspaceID == "" {
		req.WorkspaceID = workspaceID
	}
	if err := req.Validate(); err != nil {
		return nil, err
	}

	if req.BlueprintID != "" {
		if _, err := s.repo.GetBlueprintByID(ctx, req.BlueprintID); err != nil {
			return nil, err
		}
	}

	adrCode := strings.TrimSpace(req.ADRCode)
	if adrCode == "" {
		adrCode = fmt.Sprintf("ADR-%s", strings.ToUpper(uuid.New().String()[:8]))
	}
	status := req.Status
	if status == "" {
		status = model.ADRStatusProposed
	}
	impact := req.ImpactLevel
	if impact == "" {
		impact = model.ADRImpactMedium
	}

	now := time.Now().UTC()
	var approvedAt *time.Time
	if status == model.ADRStatusAccepted {
		t := now
		approvedAt = &t
	}

	adr := &model.ArchitectureDecision{
		ID:           "adr_" + uuid.New().String(),
		WorkspaceID:  req.WorkspaceID,
		BlueprintID:  req.BlueprintID,
		ADRCode:      adrCode,
		Title:        strings.TrimSpace(req.Title),
		Context:      strings.TrimSpace(req.Context),
		Decision:     strings.TrimSpace(req.Decision),
		Consequences: strings.TrimSpace(req.Consequences),
		Status:       status,
		ImpactLevel:  impact,
		AuthorID:     strings.TrimSpace(req.AuthorID),
		ApprovedAt:   approvedAt,
		CreatedAt:    now,
		UpdatedAt:    now,
	}

	if err := s.repo.CreateDecision(ctx, adr); err != nil {
		return nil, err
	}
	return adr, nil
}

func (s *architectureService) GetDecisionByID(ctx context.Context, id string) (*model.ArchitectureDecision, error) {
	return s.repo.GetDecisionByID(ctx, id)
}

func (s *architectureService) GetDecisionByCode(ctx context.Context, workspaceID, adrCode string) (*model.ArchitectureDecision, error) {
	return s.repo.GetDecisionByCode(ctx, workspaceID, adrCode)
}

// UpdateDecision advances an ADR's details or status, auto-stamping ApprovedAt when accepted
func (s *architectureService) UpdateDecision(ctx context.Context, id string, req model.UpdateArchDecisionRequest) (*model.ArchitectureDecision, error) {
	if err := req.Validate(); err != nil {
		return nil, err
	}
	adr, err := s.repo.GetDecisionByID(ctx, id)
	if err != nil {
		return nil, err
	}
	if req.Title != nil {
		adr.Title = strings.TrimSpace(*req.Title)
	}
	if req.Context != nil {
		adr.Context = strings.TrimSpace(*req.Context)
	}
	if req.Decision != nil {
		adr.Decision = strings.TrimSpace(*req.Decision)
	}
	if req.Consequences != nil {
		adr.Consequences = strings.TrimSpace(*req.Consequences)
	}
	if req.ImpactLevel != nil {
		adr.ImpactLevel = *req.ImpactLevel
	}
	if req.ApproverID != nil {
		adr.ApproverID = strings.TrimSpace(*req.ApproverID)
	}
	if req.Status != nil {
		adr.Status = *req.Status
		if *req.Status == model.ADRStatusAccepted && adr.ApprovedAt == nil {
			now := time.Now().UTC()
			adr.ApprovedAt = &now
		}
	}
	adr.UpdatedAt = time.Now().UTC()

	if err := s.repo.UpdateDecision(ctx, adr); err != nil {
		return nil, err
	}
	return adr, nil
}

func (s *architectureService) DeleteDecision(ctx context.Context, id string) error {
	return s.repo.DeleteDecision(ctx, id)
}

func (s *architectureService) ListDecisions(ctx context.Context, filter model.ArchDecisionFilter) ([]model.ArchitectureDecision, int, error) {
	return s.repo.ListDecisions(ctx, filter)
}

// Standards, Reviews & Analytics stubs
func (s *architectureService) CreateStandard(ctx context.Context, workspaceID string, req model.CreateTechStandardRequest) (*model.TechnologyStandard, error) {
	return nil, nil
}
func (s *architectureService) GetStandardByID(ctx context.Context, id string) (*model.TechnologyStandard, error) {
	return nil, ErrTechStandardNotFound
}
func (s *architectureService) UpdateStandard(ctx context.Context, id string, req model.UpdateTechStandardRequest) (*model.TechnologyStandard, error) {
	return nil, ErrTechStandardNotFound
}
func (s *architectureService) DeleteStandard(ctx context.Context, id string) error {
	return nil
}
func (s *architectureService) ListStandards(ctx context.Context, filter model.TechStandardFilter) ([]model.TechnologyStandard, int, error) {
	return nil, 0, nil
}
func (s *architectureService) CreateReview(ctx context.Context, workspaceID string, req model.CreateArchReviewRequest) (*model.ArchitectureReview, error) {
	return nil, nil
}
func (s *architectureService) GetReviewByID(ctx context.Context, id string) (*model.ArchitectureReview, error) {
	return nil, ErrArchReviewNotFound
}
func (s *architectureService) CompleteReview(ctx context.Context, id string, req model.CompleteArchReviewRequest) (*model.ArchitectureReview, error) {
	return nil, ErrArchReviewNotFound
}
func (s *architectureService) DeleteReview(ctx context.Context, id string) error {
	return nil
}
func (s *architectureService) ListReviews(ctx context.Context, filter model.ArchReviewFilter) ([]model.ArchitectureReview, int, error) {
	return nil, 0, nil
}
func (s *architectureService) GetArchitectureAnalytics(ctx context.Context, workspaceID string) (*model.ArchitectureAnalytics, error) {
	return &model.ArchitectureAnalytics{}, nil
}
