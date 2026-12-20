package service

import (
	"strings"
	"time"

	"github.com/JohnMalugu/tsk-mgr-api/internal/model"
	"github.com/JohnMalugu/tsk-mgr-api/internal/repository"
	"github.com/google/uuid"
)

// RunbookService defines business logic for operational runbooks, steps, executions, schedules, and approvals
type RunbookService interface {
	CreateRunbook(req model.CreateOpsRunbookRequest) (*model.OpsRunbook, error)
	GetRunbook(id string) (*model.OpsRunbook, error)
	ListRunbooks(filter model.RunbookFilter) ([]model.OpsRunbook, int, error)
	UpdateRunbook(id string, req model.UpdateOpsRunbookRequest) (*model.OpsRunbook, error)
	DeleteRunbook(id string) error

	AddStep(req model.CreateOpsRunbookStepRequest) (*model.OpsRunbookStep, error)
	ListSteps(runbookID string) ([]model.OpsRunbookStep, error)
	DeleteStep(id string) error
}

type runbookService struct {
	repo repository.RunbookRepository
}

// NewRunbookService creates a new RunbookService
func NewRunbookService(repo repository.RunbookRepository) RunbookService {
	return &runbookService{repo: repo}
}

func (s *runbookService) CreateRunbook(req model.CreateOpsRunbookRequest) (*model.OpsRunbook, error) {
	if err := req.Validate(); err != nil {
		return nil, err
	}
	now := time.Now().UTC()
	ws := req.WorkspaceID
	if ws == "" {
		ws = "ws_1"
	}
	cat := req.Category
	if cat == "" {
		cat = model.RunbookCatIncidentResponse
	}
	auto := req.AutomationLevel
	if auto == "" {
		auto = model.RunbookAutoSemiAutomated
	}
	est := req.EstimatedMinutes
	if est <= 0 {
		est = 15
	}

	rb := &model.OpsRunbook{
		ID:               "rbk_" + uuid.New().String(),
		WorkspaceID:      ws,
		Code:             "RBK-" + strings.ToUpper(uuid.New().String()[:6]),
		Title:            strings.TrimSpace(req.Title),
		Category:         cat,
		ServiceName:      strings.TrimSpace(req.ServiceName),
		AutomationLevel:  auto,
		EstimatedMinutes: est,
		StepsMarkdown:    req.StepsMarkdown,
		Status:           "active",
		Owner:            req.Owner,
		ExecutionCount:   0,
		CreatedAt:        now,
		UpdatedAt:        now,
	}

	if err := s.repo.CreateRunbook(rb); err != nil {
		return nil, err
	}
	return rb, nil
}

func (s *runbookService) GetRunbook(id string) (*model.OpsRunbook, error) {
	return s.repo.GetRunbookByID(id)
}

func (s *runbookService) ListRunbooks(filter model.RunbookFilter) ([]model.OpsRunbook, int, error) {
	return s.repo.ListRunbooks(filter)
}

func (s *runbookService) UpdateRunbook(id string, req model.UpdateOpsRunbookRequest) (*model.OpsRunbook, error) {
	rb, err := s.repo.GetRunbookByID(id)
	if err != nil {
		return nil, err
	}
	if req.Title != nil {
		rb.Title = strings.TrimSpace(*req.Title)
	}
	if req.AutomationLevel != nil {
		rb.AutomationLevel = *req.AutomationLevel
	}
	if req.EstimatedMinutes != nil && *req.EstimatedMinutes > 0 {
		rb.EstimatedMinutes = *req.EstimatedMinutes
	}
	if req.StepsMarkdown != nil {
		rb.StepsMarkdown = *req.StepsMarkdown
	}
	if req.Status != nil {
		rb.Status = strings.TrimSpace(*req.Status)
	}
	if err := s.repo.UpdateRunbook(rb); err != nil {
		return nil, err
	}
	return rb, nil
}

func (s *runbookService) DeleteRunbook(id string) error {
	return s.repo.DeleteRunbook(id)
}

func (s *runbookService) AddStep(req model.CreateOpsRunbookStepRequest) (*model.OpsRunbookStep, error) {
	if err := req.Validate(); err != nil {
		return nil, err
	}
	rb, err := s.repo.GetRunbookByID(req.RunbookID)
	if err != nil {
		return nil, err
	}
	ws := req.WorkspaceID
	if ws == "" {
		ws = rb.WorkspaceID
	}
	order := req.StepOrder
	if order <= 0 {
		order = 1
	}
	st := req.StepType
	if st == "" {
		st = model.RunbookStepShell
	}
	timeout := req.TimeoutSeconds
	if timeout <= 0 {
		timeout = 120
	}

	step := &model.OpsRunbookStep{
		ID:              "rbs_" + uuid.New().String(),
		WorkspaceID:     ws,
		RunbookID:       rb.ID,
		StepOrder:       order,
		Title:           strings.TrimSpace(req.Title),
		StepType:        st,
		CommandOrURL:    req.CommandOrURL,
		TimeoutSeconds:  timeout,
		ContinueOnError: req.ContinueOnError,
		CreatedAt:       time.Now().UTC(),
	}

	if err := s.repo.CreateStep(step); err != nil {
		return nil, err
	}
	return step, nil
}

func (s *runbookService) ListSteps(runbookID string) ([]model.OpsRunbookStep, error) {
	return s.repo.ListStepsByRunbook(runbookID)
}

func (s *runbookService) DeleteStep(id string) error {
	return s.repo.DeleteStep(id)
}
