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
	ErrStrategyPillarNotFound     = repository.ErrStrategyPillarNotFound
	ErrStrategyPillarCodeConflict = repository.ErrStrategyPillarCodeConflict
	ErrStrategyObjectiveNotFound  = repository.ErrStrategyObjectiveNotFound
	ErrStrategyObjCodeConflict    = repository.ErrStrategyObjCodeConflict
	ErrStrategyInitiativeNotFound = repository.ErrStrategyInitiativeNotFound
)

// StrategyService defines business logic and orchestration for ITIL 4 Strategy Management
type StrategyService interface {
	// Pillars
	CreatePillar(ctx context.Context, workspaceID string, req model.CreateStrategicPillarRequest) (*model.StrategicPillar, error)
	GetPillarByID(ctx context.Context, id string) (*model.StrategicPillar, error)
	GetPillarByCode(ctx context.Context, workspaceID, code string) (*model.StrategicPillar, error)
	UpdatePillar(ctx context.Context, id string, req model.UpdateStrategicPillarRequest) (*model.StrategicPillar, error)
	DeletePillar(ctx context.Context, id string) error
	ListPillars(ctx context.Context, filter model.StrategicPillarFilter) ([]model.StrategicPillar, int, error)

	// Objectives
	CreateObjective(ctx context.Context, workspaceID string, req model.CreateStrategicObjectiveRequest) (*model.StrategicObjective, error)
	GetObjectiveByID(ctx context.Context, id string) (*model.StrategicObjective, error)
	UpdateObjective(ctx context.Context, id string, req model.UpdateStrategicObjectiveRequest) (*model.StrategicObjective, error)
	DeleteObjective(ctx context.Context, id string) error
	ListObjectives(ctx context.Context, filter model.StrategicObjectiveFilter) ([]model.StrategicObjective, int, error)

	// Initiatives
	CreateInitiative(ctx context.Context, workspaceID string, req model.CreateStrategicInitiativeRequest) (*model.StrategicInitiative, error)
	GetInitiativeByID(ctx context.Context, id string) (*model.StrategicInitiative, error)
	UpdateInitiative(ctx context.Context, id string, req model.UpdateStrategicInitiativeRequest) (*model.StrategicInitiative, error)
	DeleteInitiative(ctx context.Context, id string) error
	ListInitiatives(ctx context.Context, filter model.StrategicInitiativeFilter) ([]model.StrategicInitiative, int, error)

	// Analytics
	GetStrategyAnalytics(ctx context.Context, workspaceID string) (*model.StrategyAnalytics, error)
}

type strategyService struct {
	repo repository.StrategyRepository
}

// NewStrategyService constructs an ITIL 4 Strategy Management service
func NewStrategyService(repo repository.StrategyRepository) StrategyService {
	return &strategyService{repo: repo}
}

// CreatePillar validates and registers a new strategic pillar
func (s *strategyService) CreatePillar(ctx context.Context, workspaceID string, req model.CreateStrategicPillarRequest) (*model.StrategicPillar, error) {
	if req.WorkspaceID == "" {
		req.WorkspaceID = workspaceID
	}
	if err := req.Validate(); err != nil {
		return nil, err
	}

	code := strings.TrimSpace(req.Code)
	if code == "" {
		code = fmt.Sprintf("STR-%s", strings.ToUpper(uuid.New().String()[:8]))
	}
	cat := req.Category
	if cat == "" {
		cat = model.StrategyCategoryGrowth
	}
	horizon := strings.TrimSpace(req.Horizon)
	if horizon == "" {
		horizon = "3_year"
	}
	status := req.Status
	if status == "" {
		status = model.StrategyPillarDraft
	}

	now := time.Now().UTC()
	p := &model.StrategicPillar{
		ID:               "pil_" + uuid.New().String(),
		WorkspaceID:      req.WorkspaceID,
		Code:             code,
		Name:             strings.TrimSpace(req.Name),
		Description:      strings.TrimSpace(req.Description),
		Category:         cat,
		Horizon:          horizon,
		ExecutiveSponsor: strings.TrimSpace(req.ExecutiveSponsor),
		OwnerID:          strings.TrimSpace(req.OwnerID),
		BudgetAllocated:  req.BudgetAllocated,
		Status:           status,
		CreatedAt:        now,
		UpdatedAt:        now,
	}

	if err := s.repo.CreatePillar(ctx, p); err != nil {
		return nil, err
	}
	return p, nil
}

func (s *strategyService) GetPillarByID(ctx context.Context, id string) (*model.StrategicPillar, error) {
	return s.repo.GetPillarByID(ctx, id)
}

func (s *strategyService) GetPillarByCode(ctx context.Context, workspaceID, code string) (*model.StrategicPillar, error) {
	return s.repo.GetPillarByCode(ctx, workspaceID, code)
}

func (s *strategyService) UpdatePillar(ctx context.Context, id string, req model.UpdateStrategicPillarRequest) (*model.StrategicPillar, error) {
	if err := req.Validate(); err != nil {
		return nil, err
	}
	p, err := s.repo.GetPillarByID(ctx, id)
	if err != nil {
		return nil, err
	}
	if req.Name != nil {
		p.Name = strings.TrimSpace(*req.Name)
	}
	if req.Description != nil {
		p.Description = strings.TrimSpace(*req.Description)
	}
	if req.Horizon != nil {
		p.Horizon = strings.TrimSpace(*req.Horizon)
	}
	if req.ExecutiveSponsor != nil {
		p.ExecutiveSponsor = strings.TrimSpace(*req.ExecutiveSponsor)
	}
	if req.OwnerID != nil {
		p.OwnerID = strings.TrimSpace(*req.OwnerID)
	}
	if req.BudgetAllocated != nil {
		p.BudgetAllocated = *req.BudgetAllocated
	}
	if req.Status != nil {
		p.Status = *req.Status
	}
	p.UpdatedAt = time.Now().UTC()

	if err := s.repo.UpdatePillar(ctx, p); err != nil {
		return nil, err
	}
	return p, nil
}

func (s *strategyService) DeletePillar(ctx context.Context, id string) error {
	return s.repo.DeletePillar(ctx, id)
}

func (s *strategyService) ListPillars(ctx context.Context, filter model.StrategicPillarFilter) ([]model.StrategicPillar, int, error) {
	return s.repo.ListPillars(ctx, filter)
}

// CreateObjective validates and creates a strategic objective linked to a pillar
func (s *strategyService) CreateObjective(ctx context.Context, workspaceID string, req model.CreateStrategicObjectiveRequest) (*model.StrategicObjective, error) {
	if req.WorkspaceID == "" {
		req.WorkspaceID = workspaceID
	}
	if err := req.Validate(); err != nil {
		return nil, err
	}

	if _, err := s.repo.GetPillarByID(ctx, req.PillarID); err != nil {
		return nil, err
	}

	code := strings.TrimSpace(req.Code)
	if code == "" {
		code = fmt.Sprintf("OBJ-%s", strings.ToUpper(uuid.New().String()[:8]))
	}
	priority := req.Priority
	if priority == "" {
		priority = model.StrategyPriorityMedium
	}
	status := req.Status
	if status == "" {
		status = model.StrategyObjNotStarted
	}

	now := time.Now().UTC()
	var completedAt *time.Time
	if req.ProgressPct >= 100 || status == model.StrategyObjCompleted {
		status = model.StrategyObjCompleted
		req.ProgressPct = 100
		t := now
		completedAt = &t
	}

	o := &model.StrategicObjective{
		ID:          "obj_" + uuid.New().String(),
		WorkspaceID: req.WorkspaceID,
		PillarID:    req.PillarID,
		Code:        code,
		Title:       strings.TrimSpace(req.Title),
		Description: strings.TrimSpace(req.Description),
		OwnerID:     strings.TrimSpace(req.OwnerID),
		Timeframe:   strings.TrimSpace(req.Timeframe),
		Priority:    priority,
		ProgressPct: req.ProgressPct,
		Status:      status,
		TargetDate:  req.TargetDate,
		CompletedAt: completedAt,
		CreatedAt:   now,
		UpdatedAt:   now,
	}

	if err := s.repo.CreateObjective(ctx, o); err != nil {
		return nil, err
	}
	return o, nil
}

func (s *strategyService) GetObjectiveByID(ctx context.Context, id string) (*model.StrategicObjective, error) {
	return s.repo.GetObjectiveByID(ctx, id)
}

// UpdateObjective updates objective progress/status and auto-completes at 100% progress
func (s *strategyService) UpdateObjective(ctx context.Context, id string, req model.UpdateStrategicObjectiveRequest) (*model.StrategicObjective, error) {
	if err := req.Validate(); err != nil {
		return nil, err
	}
	o, err := s.repo.GetObjectiveByID(ctx, id)
	if err != nil {
		return nil, err
	}
	if req.Title != nil {
		o.Title = strings.TrimSpace(*req.Title)
	}
	if req.Description != nil {
		o.Description = strings.TrimSpace(*req.Description)
	}
	if req.OwnerID != nil {
		o.OwnerID = strings.TrimSpace(*req.OwnerID)
	}
	if req.Timeframe != nil {
		o.Timeframe = strings.TrimSpace(*req.Timeframe)
	}
	if req.Priority != nil {
		o.Priority = *req.Priority
	}
	if req.TargetDate != nil {
		o.TargetDate = req.TargetDate
	}
	if req.ProgressPct != nil {
		o.ProgressPct = *req.ProgressPct
	}
	if req.Status != nil {
		o.Status = *req.Status
	}

	now := time.Now().UTC()
	if o.ProgressPct >= 100 || o.Status == model.StrategyObjCompleted {
		o.ProgressPct = 100
		o.Status = model.StrategyObjCompleted
		if o.CompletedAt == nil {
			o.CompletedAt = &now
		}
	}
	o.UpdatedAt = now

	if err := s.repo.UpdateObjective(ctx, o); err != nil {
		return nil, err
	}
	return o, nil
}

func (s *strategyService) DeleteObjective(ctx context.Context, id string) error {
	return s.repo.DeleteObjective(ctx, id)
}

func (s *strategyService) ListObjectives(ctx context.Context, filter model.StrategicObjectiveFilter) ([]model.StrategicObjective, int, error) {
	return s.repo.ListObjectives(ctx, filter)
}

// CreateInitiative validates and creates a strategic initiative linked to an objective
func (s *strategyService) CreateInitiative(ctx context.Context, workspaceID string, req model.CreateStrategicInitiativeRequest) (*model.StrategicInitiative, error) {
	if req.WorkspaceID == "" {
		req.WorkspaceID = workspaceID
	}
	if err := req.Validate(); err != nil {
		return nil, err
	}

	if _, err := s.repo.GetObjectiveByID(ctx, req.ObjectiveID); err != nil {
		return nil, err
	}

	status := req.Status
	if status == "" {
		status = model.StrategyInitProposed
	}

	now := time.Now().UTC()
	init := &model.StrategicInitiative{
		ID:               "ini_" + uuid.New().String(),
		WorkspaceID:      req.WorkspaceID,
		ObjectiveID:      req.ObjectiveID,
		Name:             strings.TrimSpace(req.Name),
		Description:      strings.TrimSpace(req.Description),
		LeadID:           strings.TrimSpace(req.LeadID),
		InvestmentAmount: req.InvestmentAmount,
		ExpectedROIPct:   req.ExpectedROIPct,
		Status:           status,
		StartDate:        req.StartDate,
		TargetDate:       req.TargetDate,
		CreatedAt:        now,
		UpdatedAt:        now,
	}

	if err := s.repo.CreateInitiative(ctx, init); err != nil {
		return nil, err
	}
	return init, nil
}

func (s *strategyService) GetInitiativeByID(ctx context.Context, id string) (*model.StrategicInitiative, error) {
	return s.repo.GetInitiativeByID(ctx, id)
}

func (s *strategyService) UpdateInitiative(ctx context.Context, id string, req model.UpdateStrategicInitiativeRequest) (*model.StrategicInitiative, error) {
	if err := req.Validate(); err != nil {
		return nil, err
	}
	init, err := s.repo.GetInitiativeByID(ctx, id)
	if err != nil {
		return nil, err
	}
	if req.Name != nil {
		init.Name = strings.TrimSpace(*req.Name)
	}
	if req.Description != nil {
		init.Description = strings.TrimSpace(*req.Description)
	}
	if req.LeadID != nil {
		init.LeadID = strings.TrimSpace(*req.LeadID)
	}
	if req.InvestmentAmount != nil {
		init.InvestmentAmount = *req.InvestmentAmount
	}
	if req.ExpectedROIPct != nil {
		init.ExpectedROIPct = *req.ExpectedROIPct
	}
	if req.Status != nil {
		init.Status = *req.Status
	}
	if req.TargetDate != nil {
		init.TargetDate = req.TargetDate
	}
	init.UpdatedAt = time.Now().UTC()

	if err := s.repo.UpdateInitiative(ctx, init); err != nil {
		return nil, err
	}
	return init, nil
}

func (s *strategyService) DeleteInitiative(ctx context.Context, id string) error {
	return s.repo.DeleteInitiative(ctx, id)
}

func (s *strategyService) ListInitiatives(ctx context.Context, filter model.StrategicInitiativeFilter) ([]model.StrategicInitiative, int, error) {
	return s.repo.ListInitiatives(ctx, filter)
}

func (s *strategyService) GetStrategyAnalytics(ctx context.Context, workspaceID string) (*model.StrategyAnalytics, error) {
	return s.repo.GetStrategyAnalytics(ctx, workspaceID)
}
