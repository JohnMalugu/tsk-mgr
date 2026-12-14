package service

import (
	"math"
	"strings"
	"time"

	"github.com/JohnMalugu/tsk-mgr-api/internal/model"
	"github.com/JohnMalugu/tsk-mgr-api/internal/repository"
	"github.com/google/uuid"
)

// ObservabilityService defines business logic for SLOs, telemetry pipelines, alert rules, probes, and trace anomalies
type ObservabilityService interface {
	CreateSLO(req model.CreateSLORequest) (*model.SLO, error)
	GetSLO(id string) (*model.SLO, error)
	ListSLOs(filter model.SLOFilter) ([]model.SLO, int, error)
	DeleteSLO(id string) error
}

type observabilityService struct {
	repo repository.ObservabilityRepository
}

// NewObservabilityService creates a new ObservabilityService
func NewObservabilityService(repo repository.ObservabilityRepository) ObservabilityService {
	return &observabilityService{repo: repo}
}

func computeErrorBudgetMinutes(targetPct float64, windowDays int) float64 {
	totalMinutes := float64(windowDays) * 24.0 * 60.0
	budget := totalMinutes * (1.0 - (targetPct / 100.0))
	return math.Round(budget*100) / 100
}

func (s *observabilityService) CreateSLO(req model.CreateSLORequest) (*model.SLO, error) {
	if err := req.Validate(); err != nil {
		return nil, err
	}
	now := time.Now().UTC()
	ws := req.WorkspaceID
	if ws == "" {
		ws = "ws_1"
	}
	sli := req.SLIType
	if sli == "" {
		sli = model.SLIAvailability
	}
	win := req.WindowDays
	if win <= 0 {
		win = 30
	}

	slo := &model.SLO{
		ID:                      "slo_" + uuid.New().String(),
		WorkspaceID:             ws,
		Code:                    "SLO-" + strings.ToUpper(uuid.New().String()[:6]),
		Name:                    strings.TrimSpace(req.Name),
		ServiceName:             strings.TrimSpace(req.ServiceName),
		SLIType:                 sli,
		TargetPct:               req.TargetPct,
		WindowDays:              win,
		ErrorBudgetTotalMinutes: computeErrorBudgetMinutes(req.TargetPct, win),
		ErrorBudgetRemainingPct: 100.0,
		BurnRate:                0,
		Status:                  model.SLOStatusHealthy,
		Owner:                   req.Owner,
		CreatedAt:               now,
		UpdatedAt:               now,
	}

	if err := s.repo.CreateSLO(slo); err != nil {
		return nil, err
	}
	return slo, nil
}

func (s *observabilityService) GetSLO(id string) (*model.SLO, error) {
	return s.repo.GetSLOByID(id)
}

func (s *observabilityService) ListSLOs(filter model.SLOFilter) ([]model.SLO, int, error) {
	return s.repo.ListSLOs(filter)
}

func (s *observabilityService) DeleteSLO(id string) error {
	return s.repo.DeleteSLO(id)
}
