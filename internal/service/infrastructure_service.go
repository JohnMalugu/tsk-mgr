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
	ErrInfraClusterNotFound     = repository.ErrInfraClusterNotFound
	ErrInfraClusterCodeConflict = repository.ErrInfraClusterCodeConflict
	ErrMaintWindowNotFound      = repository.ErrMaintWindowNotFound
)

// InfraService defines business logic for ITIL 4 Infrastructure & Platform Management
type InfraService interface {
	// Clusters
	CreateCluster(ctx context.Context, workspaceID string, req model.CreateInfraClusterRequest) (*model.InfraCluster, error)
	GetClusterByID(ctx context.Context, id string) (*model.InfraCluster, error)
	UpdateCluster(ctx context.Context, id string, req model.UpdateInfraClusterRequest) (*model.InfraCluster, error)
	DeleteCluster(ctx context.Context, id string) error
	ListClusters(ctx context.Context, filter model.InfraClusterFilter) ([]model.InfraCluster, int, error)

	// Maintenance Windows
	ScheduleMaintenance(ctx context.Context, workspaceID string, req model.CreateMaintenanceWindowRequest) (*model.MaintenanceWindow, error)
	GetMaintenanceByID(ctx context.Context, id string) (*model.MaintenanceWindow, error)
	CompleteMaintenance(ctx context.Context, id string) (*model.MaintenanceWindow, error)
	DeleteMaintenance(ctx context.Context, id string) error
	ListMaintenance(ctx context.Context, filter model.MaintenanceWindowFilter) ([]model.MaintenanceWindow, int, error)

	// Analytics
	GetInfraAnalytics(ctx context.Context, workspaceID string) (*model.InfraAnalytics, error)
}

type infraService struct {
	repo repository.InfraRepository
}

// NewInfraService constructs an ITIL 4 Infrastructure & Platform Management service
func NewInfraService(repo repository.InfraRepository) InfraService {
	return &infraService{repo: repo}
}

func (s *infraService) CreateCluster(ctx context.Context, workspaceID string, req model.CreateInfraClusterRequest) (*model.InfraCluster, error) {
	if req.WorkspaceID == "" {
		req.WorkspaceID = workspaceID
	}
	if err := req.Validate(); err != nil {
		return nil, err
	}

	code := strings.TrimSpace(req.Code)
	if code == "" {
		code = fmt.Sprintf("INF-%s", strings.ToUpper(uuid.New().String()[:8]))
	}
	ct := req.ClusterType
	if ct == "" {
		ct = model.InfraTypeKubernetes
	}
	prov := req.Provider
	if prov == "" {
		prov = model.InfraProviderAWS
	}
	env := req.Environment
	if env == "" {
		env = model.InfraEnvProduction
	}
	region := strings.TrimSpace(req.Region)
	if region == "" {
		region = "us-east-1"
	}
	health := req.HealthStatus
	if health == "" {
		health = model.InfraHealthHealthy
	}

	now := time.Now().UTC()
	c := &model.InfraCluster{
		ID:             "cls_" + uuid.New().String(),
		WorkspaceID:    req.WorkspaceID,
		Code:           code,
		Name:           strings.TrimSpace(req.Name),
		ClusterType:    ct,
		Provider:       prov,
		Environment:    env,
		Region:         region,
		NodeCount:      req.NodeCount,
		UtilizationPct: req.UtilizationPct,
		HealthStatus:   health,
		OwnerID:        strings.TrimSpace(req.OwnerID),
		CreatedAt:      now,
		UpdatedAt:      now,
	}

	if err := s.repo.CreateCluster(ctx, c); err != nil {
		return nil, err
	}
	return c, nil
}

func (s *infraService) GetClusterByID(ctx context.Context, id string) (*model.InfraCluster, error) {
	return s.repo.GetClusterByID(ctx, id)
}

func (s *infraService) UpdateCluster(ctx context.Context, id string, req model.UpdateInfraClusterRequest) (*model.InfraCluster, error) {
	if err := req.Validate(); err != nil {
		return nil, err
	}
	c, err := s.repo.GetClusterByID(ctx, id)
	if err != nil {
		return nil, err
	}
	if req.Name != nil {
		c.Name = strings.TrimSpace(*req.Name)
	}
	if req.NodeCount != nil {
		c.NodeCount = *req.NodeCount
	}
	if req.UtilizationPct != nil {
		c.UtilizationPct = *req.UtilizationPct
	}
	if req.HealthStatus != nil {
		c.HealthStatus = *req.HealthStatus
	}
	if req.OwnerID != nil {
		c.OwnerID = strings.TrimSpace(*req.OwnerID)
	}
	c.UpdatedAt = time.Now().UTC()

	if err := s.repo.UpdateCluster(ctx, c); err != nil {
		return nil, err
	}
	return c, nil
}

func (s *infraService) DeleteCluster(ctx context.Context, id string) error {
	return s.repo.DeleteCluster(ctx, id)
}

func (s *infraService) ListClusters(ctx context.Context, filter model.InfraClusterFilter) ([]model.InfraCluster, int, error) {
	return s.repo.ListClusters(ctx, filter)
}

func (s *infraService) ScheduleMaintenance(ctx context.Context, workspaceID string, req model.CreateMaintenanceWindowRequest) (*model.MaintenanceWindow, error) {
	if req.WorkspaceID == "" {
		req.WorkspaceID = workspaceID
	}
	if err := req.Validate(); err != nil {
		return nil, err
	}
	if _, err := s.repo.GetClusterByID(ctx, req.ClusterID); err != nil {
		return nil, err
	}

	mt := req.MaintType
	if mt == "" {
		mt = model.MaintTypePatching
	}

	now := time.Now().UTC()
	start := now.Add(1 * time.Hour)
	if req.StartTime != nil {
		start = req.StartTime.UTC()
	}
	end := start.Add(2 * time.Hour)
	if req.EndTime != nil {
		end = req.EndTime.UTC()
	}

	m := &model.MaintenanceWindow{
		ID:          "mnt_" + uuid.New().String(),
		WorkspaceID: req.WorkspaceID,
		ClusterID:   req.ClusterID,
		MaintType:   mt,
		Title:       strings.TrimSpace(req.Title),
		Description: strings.TrimSpace(req.Description),
		OwnerID:     strings.TrimSpace(req.OwnerID),
		Status:      model.MaintStatusScheduled,
		StartTime:   start,
		EndTime:     end,
		CreatedAt:   now,
		UpdatedAt:   now,
	}

	if err := s.repo.CreateMaintenance(ctx, m); err != nil {
		return nil, err
	}
	return m, nil
}

func (s *infraService) GetMaintenanceByID(ctx context.Context, id string) (*model.MaintenanceWindow, error) {
	return s.repo.GetMaintenanceByID(ctx, id)
}

// CompleteMaintenance marks a maintenance window completed and restores a cluster from maintenance to healthy
func (s *infraService) CompleteMaintenance(ctx context.Context, id string) (*model.MaintenanceWindow, error) {
	m, err := s.repo.GetMaintenanceByID(ctx, id)
	if err != nil {
		return nil, err
	}
	now := time.Now().UTC()
	m.Status = model.MaintStatusCompleted
	m.CompletedAt = &now
	m.UpdatedAt = now

	if err := s.repo.UpdateMaintenance(ctx, m); err != nil {
		return nil, err
	}

	if cls, clsErr := s.repo.GetClusterByID(ctx, m.ClusterID); clsErr == nil {
		if cls.HealthStatus == model.InfraHealthMaintenance {
			cls.HealthStatus = model.InfraHealthHealthy
			cls.UpdatedAt = now
			_ = s.repo.UpdateCluster(ctx, cls)
		}
	}

	return m, nil
}

func (s *infraService) DeleteMaintenance(ctx context.Context, id string) error {
	return s.repo.DeleteMaintenance(ctx, id)
}

func (s *infraService) ListMaintenance(ctx context.Context, filter model.MaintenanceWindowFilter) ([]model.MaintenanceWindow, int, error) {
	return s.repo.ListMaintenance(ctx, filter)
}

func (s *infraService) GetInfraAnalytics(ctx context.Context, workspaceID string) (*model.InfraAnalytics, error) {
	return s.repo.GetInfraAnalytics(ctx, workspaceID)
}
