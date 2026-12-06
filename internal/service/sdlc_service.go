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
	ErrSDLCArtifactNotFound     = repository.ErrSDLCArtifactNotFound
	ErrSDLCArtifactCodeConflict = repository.ErrSDLCArtifactCodeConflict
)

// SDLCService defines business logic for ITIL 4 Software Development & Lifecycle Governance
type SDLCService interface {
	CreateArtifact(ctx context.Context, workspaceID string, req model.CreateSDLCArtifactRequest) (*model.SDLCArtifact, error)
	GetArtifactByID(ctx context.Context, id string) (*model.SDLCArtifact, error)
	UpdateArtifact(ctx context.Context, id string, req model.UpdateSDLCArtifactRequest) (*model.SDLCArtifact, error)
	DeleteArtifact(ctx context.Context, id string) error
	ListArtifacts(ctx context.Context, filter model.SDLCArtifactFilter) ([]model.SDLCArtifact, int, error)
	GetSDLCAnalytics(ctx context.Context, workspaceID string) (*model.SDLCAnalytics, error)
}

type sdlcService struct {
	repo repository.SDLCRepository
}

// NewSDLCService constructs an ITIL 4 SDLC Governance service
func NewSDLCService(repo repository.SDLCRepository) SDLCService {
	return &sdlcService{repo: repo}
}

func (s *sdlcService) CreateArtifact(ctx context.Context, workspaceID string, req model.CreateSDLCArtifactRequest) (*model.SDLCArtifact, error) {
	if req.WorkspaceID == "" {
		req.WorkspaceID = workspaceID
	}
	if err := req.Validate(); err != nil {
		return nil, err
	}

	code := strings.TrimSpace(req.Code)
	if code == "" {
		code = fmt.Sprintf("SVC-%s", strings.ToUpper(uuid.New().String()[:8]))
	}
	at := req.ArtifactType
	if at == "" {
		at = model.SDLCTypeMicroservice
	}
	lang := strings.TrimSpace(req.Language)
	if lang == "" {
		lang = "go"
	}
	mat := req.CICDMaturity
	if mat == "" {
		mat = model.CICDCIOnly
	}
	st := req.Status
	if st == "" {
		st = model.SDLCStatusActive
	}

	now := time.Now().UTC()
	a := &model.SDLCArtifact{
		ID:              "art_" + uuid.New().String(),
		WorkspaceID:     req.WorkspaceID,
		Code:            code,
		Name:            strings.TrimSpace(req.Name),
		ArtifactType:    at,
		Language:        lang,
		RepoURL:         strings.TrimSpace(req.RepoURL),
		CICDMaturity:    mat,
		TestCoveragePct: req.TestCoveragePct,
		TechDebtScore:   req.TechDebtScore,
		LeadTimeHours:   req.LeadTimeHours,
		OwnerID:         strings.TrimSpace(req.OwnerID),
		Status:          st,
		CreatedAt:       now,
		UpdatedAt:       now,
	}

	if err := s.repo.CreateArtifact(ctx, a); err != nil {
		return nil, err
	}
	return a, nil
}

func (s *sdlcService) GetArtifactByID(ctx context.Context, id string) (*model.SDLCArtifact, error) {
	return s.repo.GetArtifactByID(ctx, id)
}

func (s *sdlcService) UpdateArtifact(ctx context.Context, id string, req model.UpdateSDLCArtifactRequest) (*model.SDLCArtifact, error) {
	if err := req.Validate(); err != nil {
		return nil, err
	}
	a, err := s.repo.GetArtifactByID(ctx, id)
	if err != nil {
		return nil, err
	}
	if req.Name != nil {
		a.Name = strings.TrimSpace(*req.Name)
	}
	if req.CICDMaturity != nil {
		a.CICDMaturity = *req.CICDMaturity
	}
	if req.TestCoveragePct != nil {
		a.TestCoveragePct = *req.TestCoveragePct
	}
	if req.TechDebtScore != nil {
		a.TechDebtScore = *req.TechDebtScore
	}
	if req.LeadTimeHours != nil {
		a.LeadTimeHours = *req.LeadTimeHours
	}
	if req.OwnerID != nil {
		a.OwnerID = strings.TrimSpace(*req.OwnerID)
	}
	if req.Status != nil {
		a.Status = *req.Status
	}
	a.UpdatedAt = time.Now().UTC()

	if err := s.repo.UpdateArtifact(ctx, a); err != nil {
		return nil, err
	}
	return a, nil
}

func (s *sdlcService) DeleteArtifact(ctx context.Context, id string) error {
	return s.repo.DeleteArtifact(ctx, id)
}

func (s *sdlcService) ListArtifacts(ctx context.Context, filter model.SDLCArtifactFilter) ([]model.SDLCArtifact, int, error) {
	return s.repo.ListArtifacts(ctx, filter)
}

func (s *sdlcService) GetSDLCAnalytics(ctx context.Context, workspaceID string) (*model.SDLCAnalytics, error) {
	return s.repo.GetSDLCAnalytics(ctx, workspaceID)
}
