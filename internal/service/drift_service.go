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
	ErrDriftBaselineNotFound     = repository.ErrDriftBaselineNotFound
	ErrDriftBaselineCodeConflict = repository.ErrDriftBaselineCodeConflict
	ErrDriftFindingNotFound      = repository.ErrDriftFindingNotFound
)

// DriftService defines business logic for ITIL 4 Configuration Drift Detection
type DriftService interface {
	// Baselines
	CreateBaseline(ctx context.Context, workspaceID string, req model.CreateConfigBaselineRequest) (*model.ConfigBaseline, error)
	GetBaselineByID(ctx context.Context, id string) (*model.ConfigBaseline, error)
	UpdateBaseline(ctx context.Context, id string, req model.UpdateConfigBaselineRequest) (*model.ConfigBaseline, error)
	DeleteBaseline(ctx context.Context, id string) error
	ListBaselines(ctx context.Context, filter model.ConfigBaselineFilter) ([]model.ConfigBaseline, int, error)

	// Findings
	RecordFinding(ctx context.Context, workspaceID string, req model.RecordDriftFindingRequest) (*model.DriftFinding, error)
	GetFindingByID(ctx context.Context, id string) (*model.DriftFinding, error)
	RemediateFinding(ctx context.Context, id string, req model.RemediateDriftRequest) (*model.DriftFinding, error)
	DeleteFinding(ctx context.Context, id string) error
	ListFindings(ctx context.Context, filter model.DriftFindingFilter) ([]model.DriftFinding, int, error)

	// Analytics
	GetDriftAnalytics(ctx context.Context, workspaceID string) (*model.DriftAnalytics, error)
}

type driftService struct {
	repo repository.DriftRepository
}

// NewDriftService constructs an ITIL 4 Configuration Drift Detection service
func NewDriftService(repo repository.DriftRepository) DriftService {
	return &driftService{repo: repo}
}

func (s *driftService) CreateBaseline(ctx context.Context, workspaceID string, req model.CreateConfigBaselineRequest) (*model.ConfigBaseline, error) {
	if req.WorkspaceID == "" {
		req.WorkspaceID = workspaceID
	}
	if err := req.Validate(); err != nil {
		return nil, err
	}

	code := strings.TrimSpace(req.Code)
	if code == "" {
		code = fmt.Sprintf("BSL-%s", strings.ToUpper(uuid.New().String()[:8]))
	}
	bt := req.BaselineType
	if bt == "" {
		bt = model.BaselineTypeTerraformState
	}
	env := strings.TrimSpace(req.Environment)
	if env == "" {
		env = "production"
	}
	ver := strings.TrimSpace(req.Version)
	if ver == "" {
		ver = "1.0.0"
	}
	st := req.Status
	if st == "" {
		st = model.BaselineStatusActive
	}

	now := time.Now().UTC()
	b := &model.ConfigBaseline{
		ID:           "bsl_" + uuid.New().String(),
		WorkspaceID:  req.WorkspaceID,
		Code:         code,
		Name:         strings.TrimSpace(req.Name),
		BaselineType: bt,
		Environment:  env,
		Version:      ver,
		Checksum:     strings.TrimSpace(req.Checksum),
		OwnerID:      strings.TrimSpace(req.OwnerID),
		Status:       st,
		CreatedAt:    now,
		UpdatedAt:    now,
	}

	if err := s.repo.CreateBaseline(ctx, b); err != nil {
		return nil, err
	}
	return b, nil
}

func (s *driftService) GetBaselineByID(ctx context.Context, id string) (*model.ConfigBaseline, error) {
	return s.repo.GetBaselineByID(ctx, id)
}

func (s *driftService) UpdateBaseline(ctx context.Context, id string, req model.UpdateConfigBaselineRequest) (*model.ConfigBaseline, error) {
	if err := req.Validate(); err != nil {
		return nil, err
	}
	b, err := s.repo.GetBaselineByID(ctx, id)
	if err != nil {
		return nil, err
	}
	if req.Name != nil {
		b.Name = strings.TrimSpace(*req.Name)
	}
	if req.Version != nil {
		b.Version = strings.TrimSpace(*req.Version)
	}
	if req.Checksum != nil {
		b.Checksum = strings.TrimSpace(*req.Checksum)
	}
	if req.OwnerID != nil {
		b.OwnerID = strings.TrimSpace(*req.OwnerID)
	}
	if req.Status != nil {
		b.Status = *req.Status
	}
	b.UpdatedAt = time.Now().UTC()

	if err := s.repo.UpdateBaseline(ctx, b); err != nil {
		return nil, err
	}
	return b, nil
}

func (s *driftService) DeleteBaseline(ctx context.Context, id string) error {
	return s.repo.DeleteBaseline(ctx, id)
}

func (s *driftService) ListBaselines(ctx context.Context, filter model.ConfigBaselineFilter) ([]model.ConfigBaseline, int, error) {
	return s.repo.ListBaselines(ctx, filter)
}

// RecordFinding logs a detected configuration drift finding and updates the parent baseline's LastCheckedAt
func (s *driftService) RecordFinding(ctx context.Context, workspaceID string, req model.RecordDriftFindingRequest) (*model.DriftFinding, error) {
	if req.WorkspaceID == "" {
		req.WorkspaceID = workspaceID
	}
	if err := req.Validate(); err != nil {
		return nil, err
	}
	b, err := s.repo.GetBaselineByID(ctx, req.BaselineID)
	if err != nil {
		return nil, err
	}

	dt := req.DriftType
	if dt == "" {
		dt = model.DriftTypeModified
	}
	sev := req.Severity
	if sev == "" {
		sev = model.DriftSeverityMedium
	}

	now := time.Now().UTC()
	f := &model.DriftFinding{
		ID:          "drf_" + uuid.New().String(),
		WorkspaceID: req.WorkspaceID,
		BaselineID:  req.BaselineID,
		ResourceID:  strings.TrimSpace(req.ResourceID),
		DriftType:   dt,
		Severity:    sev,
		Summary:     strings.TrimSpace(req.Summary),
		ExpectedVal: strings.TrimSpace(req.ExpectedVal),
		ActualVal:   strings.TrimSpace(req.ActualVal),
		Status:      model.DriftStatusOpen,
		DetectedAt:  now,
		CreatedAt:   now,
		UpdatedAt:   now,
	}

	if err := s.repo.CreateFinding(ctx, f); err != nil {
		return nil, err
	}

	b.LastCheckedAt = &now
	b.UpdatedAt = now
	_ = s.repo.UpdateBaseline(ctx, b)

	return f, nil
}

func (s *driftService) GetFindingByID(ctx context.Context, id string) (*model.DriftFinding, error) {
	return s.repo.GetFindingByID(ctx, id)
}

// RemediateFinding resolves a drift finding and stamps RemediatedAt
func (s *driftService) RemediateFinding(ctx context.Context, id string, req model.RemediateDriftRequest) (*model.DriftFinding, error) {
	f, err := s.repo.GetFindingByID(ctx, id)
	if err != nil {
		return nil, err
	}
	st := req.Status
	if st == "" {
		st = model.DriftStatusRemediated
	}
	if !model.IsValidDriftStatus(st) {
		return nil, fmt.Errorf("invalid status")
	}

	now := time.Now().UTC()
	f.Status = st
	f.RemediatedBy = strings.TrimSpace(req.RemediatedBy)
	f.RemediatedAt = &now
	f.UpdatedAt = now

	if err := s.repo.UpdateFinding(ctx, f); err != nil {
		return nil, err
	}
	return f, nil
}

func (s *driftService) DeleteFinding(ctx context.Context, id string) error {
	return s.repo.DeleteFinding(ctx, id)
}

func (s *driftService) ListFindings(ctx context.Context, filter model.DriftFindingFilter) ([]model.DriftFinding, int, error) {
	return s.repo.ListFindings(ctx, filter)
}

func (s *driftService) GetDriftAnalytics(ctx context.Context, workspaceID string) (*model.DriftAnalytics, error) {
	return s.repo.GetDriftAnalytics(ctx, workspaceID)
}
