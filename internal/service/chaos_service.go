package service

import (
	"fmt"
	"strings"
	"time"

	"github.com/JohnMalugu/tsk-mgr-api/internal/model"
	"github.com/JohnMalugu/tsk-mgr-api/internal/repository"
	"github.com/google/uuid"
)

// ChaosService defines business logic for chaos experiments and resilience GameDays
type ChaosService interface {
	CreateExperiment(req model.CreateChaosExperimentRequest) (*model.ChaosExperiment, error)
	GetExperiment(id string) (*model.ChaosExperiment, error)
	ListExperiments(filter model.ChaosExperimentFilter) ([]model.ChaosExperiment, int, error)
	StartExperiment(id string) (*model.ChaosExperiment, error)
	CompleteExperiment(id string, req model.CompleteChaosExperimentRequest) (*model.ChaosExperiment, error)
	DeleteExperiment(id string) error

	CreateGameDay(req model.CreateChaosGameDayRequest) (*model.ChaosGameDay, error)
	GetGameDay(id string) (*model.ChaosGameDay, error)
	ListGameDays(filter model.ChaosGameDayFilter) ([]model.ChaosGameDay, int, error)
	CompleteGameDay(id string, req model.CompleteChaosGameDayRequest) (*model.ChaosGameDay, error)
	DeleteGameDay(id string) error

	GetAnalytics(workspaceID string) (*model.ChaosAnalytics, error)
}

type chaosService struct {
	repo repository.ChaosRepository
}

// NewChaosService creates a new ChaosService
func NewChaosService(repo repository.ChaosRepository) ChaosService {
	return &chaosService{repo: repo}
}

func (s *chaosService) CreateExperiment(req model.CreateChaosExperimentRequest) (*model.ChaosExperiment, error) {
	if err := req.Validate(); err != nil {
		return nil, err
	}
	now := time.Now().UTC()
	ws := req.WorkspaceID
	if ws == "" {
		ws = "ws_1"
	}
	env := strings.TrimSpace(req.Environment)
	if env == "" {
		env = "staging"
	}
	ft := req.FaultType
	if ft == "" {
		ft = model.FaultLatencyInjection
	}
	blast := req.BlastRadiusPct
	if blast == 0 {
		blast = 10
	}
	dur := req.DurationSeconds
	if dur <= 0 {
		dur = 300
	}

	exp := &model.ChaosExperiment{
		ID:                    "cexp_" + uuid.New().String(),
		WorkspaceID:           ws,
		Name:                  strings.TrimSpace(req.Name),
		TargetService:         strings.TrimSpace(req.TargetService),
		Environment:           env,
		FaultType:             ft,
		BlastRadiusPct:        blast,
		SteadyStateHypothesis: req.SteadyStateHypothesis,
		AbortCondition:        req.AbortCondition,
		DurationSeconds:       dur,
		Status:                model.ChaosExpDraft,
		Owner:                 req.Owner,
		CreatedAt:             now,
		UpdatedAt:             now,
	}

	if err := s.repo.CreateExperiment(exp); err != nil {
		return nil, err
	}
	return exp, nil
}

func (s *chaosService) GetExperiment(id string) (*model.ChaosExperiment, error) {
	return s.repo.GetExperimentByID(id)
}

func (s *chaosService) ListExperiments(filter model.ChaosExperimentFilter) ([]model.ChaosExperiment, int, error) {
	return s.repo.ListExperiments(filter)
}

func (s *chaosService) StartExperiment(id string) (*model.ChaosExperiment, error) {
	exp, err := s.repo.GetExperimentByID(id)
	if err != nil {
		return nil, err
	}
	now := time.Now().UTC()
	exp.Status = model.ChaosExpRunning
	exp.StartedAt = &now
	if err := s.repo.UpdateExperiment(exp); err != nil {
		return nil, err
	}
	return exp, nil
}

func (s *chaosService) CompleteExperiment(id string, req model.CompleteChaosExperimentRequest) (*model.ChaosExperiment, error) {
	exp, err := s.repo.GetExperimentByID(id)
	if err != nil {
		return nil, err
	}
	if req.ResilienceScore < 0 || req.ResilienceScore > 100 {
		return nil, fmt.Errorf("resilience_score must be between 0 and 100")
	}
	status := req.Status
	if status == "" {
		status = model.ChaosExpPassed
	}
	now := time.Now().UTC()
	exp.Status = status
	exp.ResilienceScore = req.ResilienceScore
	exp.Findings = req.Findings
	exp.CompletedAt = &now
	if err := s.repo.UpdateExperiment(exp); err != nil {
		return nil, err
	}
	return exp, nil
}

func (s *chaosService) DeleteExperiment(id string) error {
	return s.repo.DeleteExperiment(id)
}

func (s *chaosService) CreateGameDay(req model.CreateChaosGameDayRequest) (*model.ChaosGameDay, error) {
	if err := req.Validate(); err != nil {
		return nil, err
	}
	now := time.Now().UTC()
	ws := req.WorkspaceID
	if ws == "" {
		ws = "ws_1"
	}
	sched := now.AddDate(0, 0, 7)
	if req.ScheduledFor != nil {
		sched = *req.ScheduledFor
	}

	gd := &model.ChaosGameDay{
		ID:           "cgd_" + uuid.New().String(),
		WorkspaceID:  ws,
		Title:        strings.TrimSpace(req.Title),
		Scenario:     strings.TrimSpace(req.Scenario),
		Lead:         req.Lead,
		ScheduledFor: sched,
		Status:       model.GameDayPlanned,
		CreatedAt:    now,
		UpdatedAt:    now,
	}

	if err := s.repo.CreateGameDay(gd); err != nil {
		return nil, err
	}
	return gd, nil
}

func (s *chaosService) GetGameDay(id string) (*model.ChaosGameDay, error) {
	return s.repo.GetGameDayByID(id)
}

func (s *chaosService) ListGameDays(filter model.ChaosGameDayFilter) ([]model.ChaosGameDay, int, error) {
	return s.repo.ListGameDays(filter)
}

func (s *chaosService) CompleteGameDay(id string, req model.CompleteChaosGameDayRequest) (*model.ChaosGameDay, error) {
	gd, err := s.repo.GetGameDayByID(id)
	if err != nil {
		return nil, err
	}
	if req.MTTRMinutes < 0 {
		return nil, fmt.Errorf("mttr_minutes cannot be negative")
	}
	now := time.Now().UTC()
	gd.Status = model.GameDayCompleted
	gd.MTTRMinutes = req.MTTRMinutes
	gd.FindingsSummary = req.FindingsSummary
	gd.CompletedAt = &now
	if err := s.repo.UpdateGameDay(gd); err != nil {
		return nil, err
	}
	return gd, nil
}

func (s *chaosService) DeleteGameDay(id string) error {
	return s.repo.DeleteGameDay(id)
}

func (s *chaosService) GetAnalytics(workspaceID string) (*model.ChaosAnalytics, error) {
	if workspaceID == "" {
		workspaceID = "ws_1"
	}
	return s.repo.GetChaosAnalytics(workspaceID)
}
