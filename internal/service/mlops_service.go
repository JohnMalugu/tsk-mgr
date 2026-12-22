package service

import (
	"errors"
	"strings"
	"time"

	"github.com/JohnMalugu/tsk-mgr-api/internal/model"
	"github.com/JohnMalugu/tsk-mgr-api/internal/repository"
	"github.com/google/uuid"
)

// MLOpsService defines business logic for AI/ML model registry, versions, inference endpoints, and eval benchmarks
type MLOpsService interface {
	CreateModel(req model.CreateMLModelRequest) (*model.MLModel, error)
	GetModel(id string) (*model.MLModel, error)
	ListModels(filter model.MLModelFilter) ([]model.MLModel, int, error)
	DeleteModel(id string) error

	RegisterVersion(req model.CreateMLModelVersionRequest) (*model.MLModelVersion, error)
	ListVersions(modelID string) ([]model.MLModelVersion, error)
	PromoteVersion(id string, stage model.MLModelStage) error
	DeleteVersion(id string) error

	DeployEndpoint(req model.DeployEndpointRequest) (*model.InferenceEndpoint, error)
	GetEndpoint(id string) (*model.InferenceEndpoint, error)
	ListEndpoints(filter model.InferenceEndpointFilter) ([]model.InferenceEndpoint, int, error)
	UpdateEndpoint(id string, req model.UpdateEndpointRequest) (*model.InferenceEndpoint, error)
	DeleteEndpoint(id string) error

	RecordBenchmark(req model.RecordBenchmarkRequest) (*model.EvalBenchmark, error)
	ListBenchmarks(filter model.EvalBenchmarkFilter) ([]model.EvalBenchmark, int, error)
	DeleteBenchmark(id string) error

	GetAnalytics(workspaceID string) (*model.MLOpsAnalytics, error)
}

type mlopsService struct {
	repo repository.MLOpsRepository
}

// NewMLOpsService creates a new MLOpsService
func NewMLOpsService(repo repository.MLOpsRepository) MLOpsService {
	return &mlopsService{repo: repo}
}

func (s *mlopsService) CreateModel(req model.CreateMLModelRequest) (*model.MLModel, error) {
	if err := req.Validate(); err != nil {
		return nil, err
	}
	now := time.Now().UTC()
	ws := req.WorkspaceID
	if ws == "" {
		ws = "ws_1"
	}
	fw := req.Framework
	if fw == "" {
		fw = model.MLFrameworkPyTorch
	}

	m := &model.MLModel{
		ID:          "mlm_" + uuid.New().String(),
		WorkspaceID: ws,
		Code:        "MLM-" + strings.ToUpper(uuid.New().String()[:6]),
		Name:        strings.TrimSpace(req.Name),
		Framework:   fw,
		TaskType:    strings.TrimSpace(req.TaskType),
		Owner:       strings.TrimSpace(req.Owner),
		Description: strings.TrimSpace(req.Description),
		CreatedAt:   now,
		UpdatedAt:   now,
	}
	if err := s.repo.CreateModel(m); err != nil {
		return nil, err
	}
	return m, nil
}

func (s *mlopsService) GetModel(id string) (*model.MLModel, error) {
	return s.repo.GetModelByID(id)
}

func (s *mlopsService) ListModels(filter model.MLModelFilter) ([]model.MLModel, int, error) {
	return s.repo.ListModels(filter)
}

func (s *mlopsService) DeleteModel(id string) error {
	return s.repo.DeleteModel(id)
}

func (s *mlopsService) RegisterVersion(req model.CreateMLModelVersionRequest) (*model.MLModelVersion, error) {
	if err := req.Validate(); err != nil {
		return nil, err
	}
	m, err := s.repo.GetModelByID(req.ModelID)
	if err != nil {
		return nil, err
	}
	ws := req.WorkspaceID
	if ws == "" {
		ws = m.WorkspaceID
	}
	stage := req.Stage
	if stage == "" {
		stage = model.MLModelStageDev
	}

	v := &model.MLModelVersion{
		ID:          "mlv_" + uuid.New().String(),
		WorkspaceID: ws,
		ModelID:     m.ID,
		Version:     strings.TrimSpace(req.Version),
		Stage:       stage,
		ArtifactURI: strings.TrimSpace(req.ArtifactURI),
		ParamCountM: req.ParamCountM,
		CreatedBy:   strings.TrimSpace(req.CreatedBy),
		CreatedAt:   time.Now().UTC(),
	}
	if err := s.repo.CreateVersion(v); err != nil {
		return nil, err
	}
	_ = s.repo.UpdateModelLatestVersion(m.ID, v.Version)
	return v, nil
}

func (s *mlopsService) ListVersions(modelID string) ([]model.MLModelVersion, error) {
	return s.repo.ListVersionsByModel(modelID)
}

func (s *mlopsService) PromoteVersion(id string, stage model.MLModelStage) error {
	if stage != model.MLModelStageDev && stage != model.MLModelStageStaging &&
		stage != model.MLModelStageProduction && stage != model.MLModelStageArchived {
		return errors.New("invalid model stage")
	}
	return s.repo.PromoteVersion(id, stage)
}

func (s *mlopsService) DeleteVersion(id string) error {
	return s.repo.DeleteVersion(id)
}

func (s *mlopsService) DeployEndpoint(req model.DeployEndpointRequest) (*model.InferenceEndpoint, error) {
	if err := req.Validate(); err != nil {
		return nil, err
	}
	m, err := s.repo.GetModelByID(req.ModelID)
	if err != nil {
		return nil, err
	}
	ws := req.WorkspaceID
	if ws == "" {
		ws = m.WorkspaceID
	}
	ver := strings.TrimSpace(req.Version)
	if ver == "" {
		ver = m.LatestVersion
		if ver == "" {
			ver = "v1.0.0"
		}
	}
	env := strings.TrimSpace(req.Environment)
	if env == "" {
		env = "prod"
	}
	acc := strings.TrimSpace(req.Accelerator)
	if acc == "" {
		acc = "gpu-t4"
	}
	replicas := req.Replicas
	if replicas <= 0 {
		replicas = 1
	}
	now := time.Now().UTC()

	ep := &model.InferenceEndpoint{
		ID:           "mle_" + uuid.New().String(),
		WorkspaceID:  ws,
		ModelID:      m.ID,
		Version:      ver,
		Name:         strings.TrimSpace(req.Name),
		Environment:  env,
		Accelerator:  acc,
		Replicas:     replicas,
		P95LatencyMs: req.P95LatencyMs,
		Status:       model.EndpointStatusHealthy,
		CreatedAt:    now,
		UpdatedAt:    now,
	}
	if err := s.repo.CreateEndpoint(ep); err != nil {
		return nil, err
	}
	return ep, nil
}

func (s *mlopsService) GetEndpoint(id string) (*model.InferenceEndpoint, error) {
	return s.repo.GetEndpointByID(id)
}

func (s *mlopsService) ListEndpoints(filter model.InferenceEndpointFilter) ([]model.InferenceEndpoint, int, error) {
	return s.repo.ListEndpoints(filter)
}

func (s *mlopsService) UpdateEndpoint(id string, req model.UpdateEndpointRequest) (*model.InferenceEndpoint, error) {
	ep, err := s.repo.GetEndpointByID(id)
	if err != nil {
		return nil, err
	}
	if req.Replicas != nil && *req.Replicas > 0 {
		ep.Replicas = *req.Replicas
	}
	if req.P95LatencyMs != nil && *req.P95LatencyMs >= 0 {
		ep.P95LatencyMs = *req.P95LatencyMs
	}
	if req.Status != nil {
		ep.Status = *req.Status
	}
	if err := s.repo.UpdateEndpoint(ep); err != nil {
		return nil, err
	}
	return ep, nil
}

func (s *mlopsService) DeleteEndpoint(id string) error {
	return s.repo.DeleteEndpoint(id)
}

func (s *mlopsService) RecordBenchmark(req model.RecordBenchmarkRequest) (*model.EvalBenchmark, error) {
	if err := req.Validate(); err != nil {
		return nil, err
	}
	m, err := s.repo.GetModelByID(req.ModelID)
	if err != nil {
		return nil, err
	}
	ws := req.WorkspaceID
	if ws == "" {
		ws = m.WorkspaceID
	}
	ver := strings.TrimSpace(req.Version)
	if ver == "" {
		ver = m.LatestVersion
		if ver == "" {
			ver = "v1.0.0"
		}
	}

	b := &model.EvalBenchmark{
		ID:          "mlb_" + uuid.New().String(),
		WorkspaceID: ws,
		ModelID:     m.ID,
		Version:     ver,
		SuiteName:   strings.TrimSpace(req.SuiteName),
		MetricName:  strings.TrimSpace(req.MetricName),
		Score:       req.Score,
		Threshold:   req.Threshold,
		Passed:      req.Score >= req.Threshold,
		EvaluatedAt: time.Now().UTC(),
	}
	if err := s.repo.CreateBenchmark(b); err != nil {
		return nil, err
	}
	return b, nil
}

func (s *mlopsService) ListBenchmarks(filter model.EvalBenchmarkFilter) ([]model.EvalBenchmark, int, error) {
	return s.repo.ListBenchmarks(filter)
}

func (s *mlopsService) DeleteBenchmark(id string) error {
	return s.repo.DeleteBenchmark(id)
}

func (s *mlopsService) GetAnalytics(workspaceID string) (*model.MLOpsAnalytics, error) {
	if strings.TrimSpace(workspaceID) == "" {
		workspaceID = "ws_1"
	}
	return s.repo.GetMLOpsAnalytics(workspaceID)
}
