package service

import (
	"errors"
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

	TriggerExecution(req model.TriggerRunbookRequest) (*model.OpsRunbookExecution, error)
	GetExecution(id string) (*model.OpsRunbookExecution, error)
	ListExecutions(filter model.RunbookExecutionFilter) ([]model.OpsRunbookExecution, int, error)
	CompleteExecution(id string, req model.CompleteRunbookExecutionRequest) (*model.OpsRunbookExecution, error)
	DeleteExecution(id string) error

	CreateSchedule(req model.CreateOpsRunbookScheduleRequest) (*model.OpsRunbookSchedule, error)
	ListSchedules(filter model.OpsRunbookScheduleFilter) ([]model.OpsRunbookSchedule, int, error)
	DeleteSchedule(id string) error

	RequestApproval(req model.RequestRunbookApprovalRequest) (*model.OpsRunbookApproval, error)
	ListApprovals(filter model.OpsRunbookApprovalFilter) ([]model.OpsRunbookApproval, int, error)
	DecideApproval(id string, req model.DecideRunbookApprovalRequest) (*model.OpsRunbookApproval, error)
	DeleteApproval(id string) error

	GetAnalytics(workspaceID string) (*model.RunbookAnalytics, error)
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

func (s *runbookService) TriggerExecution(req model.TriggerRunbookRequest) (*model.OpsRunbookExecution, error) {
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
	src := strings.TrimSpace(req.TriggerSource)
	if src == "" {
		src = "manual"
	}
	env := strings.TrimSpace(req.Environment)
	if env == "" {
		env = "prod"
	}
	trigBy := strings.TrimSpace(req.TriggeredBy)
	if trigBy == "" {
		trigBy = "system"
	}

	ex := &model.OpsRunbookExecution{
		ID:            "rbx_" + uuid.New().String(),
		WorkspaceID:   ws,
		RunbookID:     rb.ID,
		TriggeredBy:   trigBy,
		TriggerSource: src,
		Environment:   env,
		Status:        model.RunbookExecRunning,
		StartedAt:     time.Now().UTC(),
	}

	if err := s.repo.CreateExecution(ex); err != nil {
		return nil, err
	}
	_ = s.repo.IncrementRunbookExecutions(rb.ID)
	return ex, nil
}

func (s *runbookService) GetExecution(id string) (*model.OpsRunbookExecution, error) {
	return s.repo.GetExecutionByID(id)
}

func (s *runbookService) ListExecutions(filter model.RunbookExecutionFilter) ([]model.OpsRunbookExecution, int, error) {
	return s.repo.ListExecutions(filter)
}

func (s *runbookService) CompleteExecution(id string, req model.CompleteRunbookExecutionRequest) (*model.OpsRunbookExecution, error) {
	ex, err := s.repo.GetExecutionByID(id)
	if err != nil {
		return nil, err
	}
	now := time.Now().UTC()
	st := req.Status
	if st == "" {
		st = model.RunbookExecSucceeded
	}
	ex.Status = st
	ex.DurationSeconds = req.DurationSeconds
	ex.OutputSummary = strings.TrimSpace(req.OutputSummary)
	ex.CompletedAt = &now
	if err := s.repo.UpdateExecution(ex); err != nil {
		return nil, err
	}
	return ex, nil
}

func (s *runbookService) DeleteExecution(id string) error {
	return s.repo.DeleteExecution(id)
}

func (s *runbookService) CreateSchedule(req model.CreateOpsRunbookScheduleRequest) (*model.OpsRunbookSchedule, error) {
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
	env := strings.TrimSpace(req.Environment)
	if env == "" {
		env = "prod"
	}
	enabled := true
	if req.Enabled != nil {
		enabled = *req.Enabled
	}
	now := time.Now().UTC()
	nextRun := now.Add(24 * time.Hour)

	sc := &model.OpsRunbookSchedule{
		ID:          "rbc_" + uuid.New().String(),
		WorkspaceID: ws,
		RunbookID:   rb.ID,
		CronExpr:    strings.TrimSpace(req.CronExpr),
		Environment: env,
		Enabled:     enabled,
		NextRunAt:   &nextRun,
		CreatedBy:   strings.TrimSpace(req.CreatedBy),
		CreatedAt:   now,
		UpdatedAt:   now,
	}
	if err := s.repo.CreateSchedule(sc); err != nil {
		return nil, err
	}
	return sc, nil
}

func (s *runbookService) ListSchedules(filter model.OpsRunbookScheduleFilter) ([]model.OpsRunbookSchedule, int, error) {
	return s.repo.ListSchedules(filter)
}

func (s *runbookService) DeleteSchedule(id string) error {
	return s.repo.DeleteSchedule(id)
}

func (s *runbookService) RequestApproval(req model.RequestRunbookApprovalRequest) (*model.OpsRunbookApproval, error) {
	if err := req.Validate(); err != nil {
		return nil, err
	}
	ex, err := s.repo.GetExecutionByID(req.ExecutionID)
	if err != nil {
		return nil, err
	}
	ws := req.WorkspaceID
	if ws == "" {
		ws = ex.WorkspaceID
	}
	reqBy := strings.TrimSpace(req.RequestedBy)
	if reqBy == "" {
		reqBy = "system"
	}

	app := &model.OpsRunbookApproval{
		ID:          "rba_" + uuid.New().String(),
		WorkspaceID: ws,
		ExecutionID: ex.ID,
		RequestedBy: reqBy,
		Status:      model.RunbookApprovalPending,
		Comment:     strings.TrimSpace(req.Comment),
		CreatedAt:   time.Now().UTC(),
	}
	if err := s.repo.CreateApproval(app); err != nil {
		return nil, err
	}
	return app, nil
}

func (s *runbookService) ListApprovals(filter model.OpsRunbookApprovalFilter) ([]model.OpsRunbookApproval, int, error) {
	return s.repo.ListApprovals(filter)
}

func (s *runbookService) DecideApproval(id string, req model.DecideRunbookApprovalRequest) (*model.OpsRunbookApproval, error) {
	if req.Status != model.RunbookApprovalApproved && req.Status != model.RunbookApprovalRejected {
		return nil, errors.New("status must be approved or rejected")
	}
	approver := strings.TrimSpace(req.Approver)
	if approver == "" {
		return nil, errors.New("approver is required")
	}
	now := time.Now().UTC()
	if err := s.repo.DecideApproval(id, approver, req.Status, strings.TrimSpace(req.Comment), now); err != nil {
		return nil, err
	}
	return s.repo.GetApprovalByID(id)
}

func (s *runbookService) DeleteApproval(id string) error {
	return s.repo.DeleteApproval(id)
}

func (s *runbookService) GetAnalytics(workspaceID string) (*model.RunbookAnalytics, error) {
	if strings.TrimSpace(workspaceID) == "" {
		workspaceID = "ws_1"
	}
	return s.repo.GetRunbookAnalytics(workspaceID)
}
