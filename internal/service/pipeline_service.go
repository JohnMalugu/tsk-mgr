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
