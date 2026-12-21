package service

import (
	"strings"
	"time"

	"github.com/JohnMalugu/tsk-mgr-api/internal/model"
	"github.com/JohnMalugu/tsk-mgr-api/internal/repository"
	"github.com/google/uuid"
)

// DataPipelineService defines business logic for enterprise data pipelines, ETL runs, quality checks, and schema contracts
type DataPipelineService interface {
	CreatePipeline(req model.CreateDataPipelineRequest) (*model.DataPipeline, error)
	GetPipeline(id string) (*model.DataPipeline, error)
	ListPipelines(filter model.DataPipelineFilter) ([]model.DataPipeline, int, error)
	UpdatePipeline(id string, req model.UpdateDataPipelineRequest) (*model.DataPipeline, error)
	DeletePipeline(id string) error

	TriggerRun(req model.TriggerPipelineRunRequest) (*model.DataPipelineRun, error)
	GetRun(id string) (*model.DataPipelineRun, error)
	ListRuns(filter model.DataPipelineRunFilter) ([]model.DataPipelineRun, int, error)
	CompleteRun(id string, req model.CompletePipelineRunRequest) (*model.DataPipelineRun, error)
	DeleteRun(id string) error

	RecordQualityCheck(req model.RecordQualityCheckRequest) (*model.PipelineQualityCheck, error)
	ListQualityChecks(filter model.QualityCheckFilter) ([]model.PipelineQualityCheck, int, error)
	DeleteQualityCheck(id string) error

	CreateSchemaContract(req model.CreateSchemaContractRequest) (*model.SchemaContract, error)
	ListSchemaContracts(filter model.SchemaContractFilter) ([]model.SchemaContract, int, error)
	DeleteSchemaContract(id string) error

	GetAnalytics(workspaceID string) (*model.DataPipelineAnalytics, error)
}

type dataPipelineService struct {
	repo repository.DataPipelineRepository
}

// NewDataPipelineService creates a new DataPipelineService
func NewDataPipelineService(repo repository.DataPipelineRepository) DataPipelineService {
	return &dataPipelineService{repo: repo}
}

func (s *dataPipelineService) CreatePipeline(req model.CreateDataPipelineRequest) (*model.DataPipeline, error) {
	if err := req.Validate(); err != nil {
		return nil, err
	}
	now := time.Now().UTC()
	ws := req.WorkspaceID
	if ws == "" {
		ws = "ws_1"
	}
	eng := req.Engine
	if eng == "" {
		eng = model.PipelineEngineSpark
	}
	sla := req.SLACommitMins
	if sla <= 0 {
		sla = 60
	}

	p := &model.DataPipeline{
		ID:            "dpl_" + uuid.New().String(),
		WorkspaceID:   ws,
		Code:          "DPL-" + strings.ToUpper(uuid.New().String()[:6]),
		Name:          strings.TrimSpace(req.Name),
		Engine:        eng,
		SourceSystem:  strings.TrimSpace(req.SourceSystem),
		TargetSystem:  strings.TrimSpace(req.TargetSystem),
		ScheduleCron:  strings.TrimSpace(req.ScheduleCron),
		Owner:         strings.TrimSpace(req.Owner),
		SLACommitMins: sla,
		Status:        model.DataPipelineStatusActive,
		RunCount:      0,
		CreatedAt:     now,
		UpdatedAt:     now,
	}

	if err := s.repo.CreatePipeline(p); err != nil {
		return nil, err
	}
	return p, nil
}

func (s *dataPipelineService) GetPipeline(id string) (*model.DataPipeline, error) {
	return s.repo.GetPipelineByID(id)
}

func (s *dataPipelineService) ListPipelines(filter model.DataPipelineFilter) ([]model.DataPipeline, int, error) {
	return s.repo.ListPipelines(filter)
}

func (s *dataPipelineService) UpdatePipeline(id string, req model.UpdateDataPipelineRequest) (*model.DataPipeline, error) {
	p, err := s.repo.GetPipelineByID(id)
	if err != nil {
		return nil, err
	}
	if req.Name != nil {
		p.Name = strings.TrimSpace(*req.Name)
	}
	if req.ScheduleCron != nil {
		p.ScheduleCron = strings.TrimSpace(*req.ScheduleCron)
	}
	if req.Owner != nil {
		p.Owner = strings.TrimSpace(*req.Owner)
	}
	if req.SLACommitMins != nil && *req.SLACommitMins > 0 {
		p.SLACommitMins = *req.SLACommitMins
	}
	if req.Status != nil {
		p.Status = *req.Status
	}
	if err := s.repo.UpdatePipeline(p); err != nil {
		return nil, err
	}
	return p, nil
}

func (s *dataPipelineService) DeletePipeline(id string) error {
	return s.repo.DeletePipeline(id)
}

func (s *dataPipelineService) TriggerRun(req model.TriggerPipelineRunRequest) (*model.DataPipelineRun, error) {
	if err := req.Validate(); err != nil {
		return nil, err
	}
	p, err := s.repo.GetPipelineByID(req.PipelineID)
	if err != nil {
		return nil, err
	}
	ws := req.WorkspaceID
	if ws == "" {
		ws = p.WorkspaceID
	}
	trigBy := strings.TrimSpace(req.TriggeredBy)
	if trigBy == "" {
		trigBy = "scheduler"
	}
	trigType := strings.TrimSpace(req.TriggerType)
	if trigType == "" {
		trigType = "scheduled"
	}

	run := &model.DataPipelineRun{
		ID:          "dpr_" + uuid.New().String(),
		WorkspaceID: ws,
		PipelineID:  p.ID,
		TriggeredBy: trigBy,
		TriggerType: trigType,
		Status:      model.DataPipelineRunRunning,
		StartedAt:   time.Now().UTC(),
	}
	if err := s.repo.CreateRun(run); err != nil {
		return nil, err
	}
	_ = s.repo.IncrementPipelineRuns(p.ID)
	return run, nil
}

func (s *dataPipelineService) GetRun(id string) (*model.DataPipelineRun, error) {
	return s.repo.GetRunByID(id)
}

func (s *dataPipelineService) ListRuns(filter model.DataPipelineRunFilter) ([]model.DataPipelineRun, int, error) {
	return s.repo.ListRuns(filter)
}

func (s *dataPipelineService) CompleteRun(id string, req model.CompletePipelineRunRequest) (*model.DataPipelineRun, error) {
	run, err := s.repo.GetRunByID(id)
	if err != nil {
		return nil, err
	}
	now := time.Now().UTC()
	st := req.Status
	if st == "" {
		st = model.DataPipelineRunSucceeded
	}
	run.Status = st
	run.RowsProcessed = req.RowsProcessed
	run.BytesProcessed = req.BytesProcessed
	run.DurationSeconds = req.DurationSeconds
	run.ErrorMessage = strings.TrimSpace(req.ErrorMessage)
	run.CompletedAt = &now
	if err := s.repo.UpdateRun(run); err != nil {
		return nil, err
	}
	return run, nil
}

func (s *dataPipelineService) DeleteRun(id string) error {
	return s.repo.DeleteRun(id)
}

func (s *dataPipelineService) RecordQualityCheck(req model.RecordQualityCheckRequest) (*model.PipelineQualityCheck, error) {
	if err := req.Validate(); err != nil {
		return nil, err
	}
	p, err := s.repo.GetPipelineByID(req.PipelineID)
	if err != nil {
		return nil, err
	}
	ws := req.WorkspaceID
	if ws == "" {
		ws = p.WorkspaceID
	}
	dim := strings.TrimSpace(req.Dimension)
	if dim == "" {
		dim = "completeness"
	}
	st := req.Status
	if st == "" {
		st = model.QualityCheckPassed
	}

	qc := &model.PipelineQualityCheck{
		ID:          "dqc_" + uuid.New().String(),
		WorkspaceID: ws,
		PipelineID:  p.ID,
		RunID:       strings.TrimSpace(req.RunID),
		CheckName:   strings.TrimSpace(req.CheckName),
		Dimension:   dim,
		Status:      st,
		FailedRows:  req.FailedRows,
		Details:     strings.TrimSpace(req.Details),
		EvaluatedAt: time.Now().UTC(),
	}
	if err := s.repo.CreateQualityCheck(qc); err != nil {
		return nil, err
	}
	return qc, nil
}

func (s *dataPipelineService) ListQualityChecks(filter model.QualityCheckFilter) ([]model.PipelineQualityCheck, int, error) {
	return s.repo.ListQualityChecks(filter)
}

func (s *dataPipelineService) DeleteQualityCheck(id string) error {
	return s.repo.DeleteQualityCheck(id)
}

func (s *dataPipelineService) CreateSchemaContract(req model.CreateSchemaContractRequest) (*model.SchemaContract, error) {
	if err := req.Validate(); err != nil {
		return nil, err
	}
	p, err := s.repo.GetPipelineByID(req.PipelineID)
	if err != nil {
		return nil, err
	}
	ws := req.WorkspaceID
	if ws == "" {
		ws = p.WorkspaceID
	}
	format := strings.TrimSpace(req.Format)
	if format == "" {
		format = "avro"
	}
	compat := strings.TrimSpace(req.Compatibility)
	if compat == "" {
		compat = "backward"
	}
	now := time.Now().UTC()

	sc := &model.SchemaContract{
		ID:               "dsc_" + uuid.New().String(),
		WorkspaceID:      ws,
		PipelineID:       p.ID,
		DatasetName:      strings.TrimSpace(req.DatasetName),
		Version:          strings.TrimSpace(req.Version),
		Format:           format,
		Compatibility:    compat,
		BreakingDetected: req.BreakingDetected,
		Owner:            strings.TrimSpace(req.Owner),
		CreatedAt:        now,
		UpdatedAt:        now,
	}
	if err := s.repo.CreateSchemaContract(sc); err != nil {
		return nil, err
	}
	return sc, nil
}

func (s *dataPipelineService) ListSchemaContracts(filter model.SchemaContractFilter) ([]model.SchemaContract, int, error) {
	return s.repo.ListSchemaContracts(filter)
}

func (s *dataPipelineService) DeleteSchemaContract(id string) error {
	return s.repo.DeleteSchemaContract(id)
}

func (s *dataPipelineService) GetAnalytics(workspaceID string) (*model.DataPipelineAnalytics, error) {
	if strings.TrimSpace(workspaceID) == "" {
		workspaceID = "ws_1"
	}
	return s.repo.GetPipelineAnalytics(workspaceID)
}
