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
	ErrVSStageNotFound     = repository.ErrVSStageNotFound
	ErrVSStageCodeConflict = repository.ErrVSStageCodeConflict
)

// ValueStreamService defines business logic for ITIL 4 Value Stream Mapping
type ValueStreamService interface {
	CreateStage(ctx context.Context, workspaceID string, req model.CreateVSStageRequest) (*model.ValueStreamStage, error)
	GetStageByID(ctx context.Context, id string) (*model.ValueStreamStage, error)
	UpdateStage(ctx context.Context, id string, req model.UpdateVSStageRequest) (*model.ValueStreamStage, error)
	DeleteStage(ctx context.Context, id string) error
	ListStages(ctx context.Context, filter model.ValueStreamStageFilter) ([]model.ValueStreamStage, int, error)
	GetValueStreamAnalytics(ctx context.Context, workspaceID string) (*model.ValueStreamAnalytics, error)
}

type valueStreamService struct {
	repo repository.ValueStreamRepository
}

// NewValueStreamService constructs an ITIL 4 Value Stream Mapping service
func NewValueStreamService(repo repository.ValueStreamRepository) ValueStreamService {
	return &valueStreamService{repo: repo}
}

func (s *valueStreamService) CreateStage(ctx context.Context, workspaceID string, req model.CreateVSStageRequest) (*model.ValueStreamStage, error) {
	if req.WorkspaceID == "" {
		req.WorkspaceID = workspaceID
	}
	if err := req.Validate(); err != nil {
		return nil, err
	}

	code := strings.TrimSpace(req.Code)
	if code == "" {
		code = fmt.Sprintf("VS-%s", strings.ToUpper(uuid.New().String()[:8]))
	}
	stType := req.StageType
	if stType == "" {
		stType = model.VSStageBuild
	}
	seq := req.SequenceOrder
	if seq <= 0 {
		seq = 1
	}
	ca := req.PercentCA
	if ca == 0 {
		ca = 100
	}
	status := req.Status
	if status == "" {
		status = model.VSStatusActive
	}

	now := time.Now().UTC()
	st := &model.ValueStreamStage{
		ID:            "vs_" + uuid.New().String(),
		WorkspaceID:   req.WorkspaceID,
		StreamName:    strings.TrimSpace(req.StreamName),
		Code:          code,
		Name:          strings.TrimSpace(req.Name),
		StageType:     stType,
		SequenceOrder: seq,
		ProcessHours:  req.ProcessHours,
		WaitHours:     req.WaitHours,
		PercentCA:     ca,
		IsBottleneck:  req.IsBottleneck,
		OwnerID:       strings.TrimSpace(req.OwnerID),
		Status:        status,
		CreatedAt:     now,
		UpdatedAt:     now,
	}

	if err := s.repo.CreateStage(ctx, st); err != nil {
		return nil, err
	}
	return st, nil
}

func (s *valueStreamService) GetStageByID(ctx context.Context, id string) (*model.ValueStreamStage, error) {
	return s.repo.GetStageByID(ctx, id)
}

func (s *valueStreamService) UpdateStage(ctx context.Context, id string, req model.UpdateVSStageRequest) (*model.ValueStreamStage, error) {
	if err := req.Validate(); err != nil {
		return nil, err
	}
	st, err := s.repo.GetStageByID(ctx, id)
	if err != nil {
		return nil, err
	}
	if req.Name != nil {
		st.Name = strings.TrimSpace(*req.Name)
	}
	if req.SequenceOrder != nil {
		st.SequenceOrder = *req.SequenceOrder
	}
	if req.ProcessHours != nil {
		st.ProcessHours = *req.ProcessHours
	}
	if req.WaitHours != nil {
		st.WaitHours = *req.WaitHours
	}
	if req.PercentCA != nil {
		st.PercentCA = *req.PercentCA
	}
	if req.IsBottleneck != nil {
		st.IsBottleneck = *req.IsBottleneck
	}
	if req.OwnerID != nil {
		st.OwnerID = strings.TrimSpace(*req.OwnerID)
	}
	if req.Status != nil {
		st.Status = *req.Status
	}
	st.UpdatedAt = time.Now().UTC()

	if err := s.repo.UpdateStage(ctx, st); err != nil {
		return nil, err
	}
	return st, nil
}

func (s *valueStreamService) DeleteStage(ctx context.Context, id string) error {
	return s.repo.DeleteStage(ctx, id)
}

func (s *valueStreamService) ListStages(ctx context.Context, filter model.ValueStreamStageFilter) ([]model.ValueStreamStage, int, error) {
	return s.repo.ListStages(ctx, filter)
}

func (s *valueStreamService) GetValueStreamAnalytics(ctx context.Context, workspaceID string) (*model.ValueStreamAnalytics, error) {
	return s.repo.GetValueStreamAnalytics(ctx, workspaceID)
}
