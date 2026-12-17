package service

import (
	"strings"
	"time"

	"github.com/JohnMalugu/tsk-mgr-api/internal/model"
	"github.com/JohnMalugu/tsk-mgr-api/internal/repository"
	"github.com/google/uuid"
)

// DRService defines business logic for multi-region disaster recovery, backups, and failover drills
type DRService interface {
	CreatePlan(req model.CreateFailoverPlanRequest) (*model.FailoverPlan, error)
	GetPlan(id string) (*model.FailoverPlan, error)
	ListPlans(filter model.FailoverPlanFilter) ([]model.FailoverPlan, int, error)
	UpdatePlan(id string, req model.UpdateFailoverPlanRequest) (*model.FailoverPlan, error)
	DeletePlan(id string) error

	CreateBackup(req model.CreateDRBackupRequest) (*model.DRBackupSnapshot, error)
	ListBackups(filter model.DRBackupFilter) ([]model.DRBackupSnapshot, int, error)
	VerifyBackup(id string) (*model.DRBackupSnapshot, error)
	DeleteBackup(id string) error
}

type drService struct {
	repo repository.DRRepository
}

// NewDRService creates a new DRService
func NewDRService(repo repository.DRRepository) DRService {
	return &drService{repo: repo}
}

func (s *drService) CreatePlan(req model.CreateFailoverPlanRequest) (*model.FailoverPlan, error) {
	if err := req.Validate(); err != nil {
		return nil, err
	}
	now := time.Now().UTC()
	ws := req.WorkspaceID
	if ws == "" {
		ws = "ws_1"
	}
	tier := req.Tier
	if tier == "" {
		tier = model.DRTierBusinessCritical
	}
	rpo := req.RPOMinutes
	if rpo == 0 {
		rpo = 15
	}
	rto := req.RTOMinutes
	if rto == 0 {
		rto = 60
	}
	mode := req.ReplicationMode
	if mode == "" {
		mode = model.DRRepAsynchronous
	}

	p := &model.FailoverPlan{
		ID:              "drp_" + uuid.New().String(),
		WorkspaceID:     ws,
		Code:            "DRP-" + strings.ToUpper(uuid.New().String()[:6]),
		Name:            strings.TrimSpace(req.Name),
		ServiceName:     strings.TrimSpace(req.ServiceName),
		Tier:            tier,
		PrimaryRegion:   strings.TrimSpace(req.PrimaryRegion),
		FailoverRegion:  strings.TrimSpace(req.FailoverRegion),
		RPOMinutes:      rpo,
		RTOMinutes:      rto,
		ReplicationMode: mode,
		Status:          model.DRPlanReady,
		Owner:           req.Owner,
		CreatedAt:       now,
		UpdatedAt:       now,
	}

	if err := s.repo.CreatePlan(p); err != nil {
		return nil, err
	}
	return p, nil
}

func (s *drService) GetPlan(id string) (*model.FailoverPlan, error) {
	return s.repo.GetPlanByID(id)
}

func (s *drService) ListPlans(filter model.FailoverPlanFilter) ([]model.FailoverPlan, int, error) {
	return s.repo.ListPlans(filter)
}

func (s *drService) UpdatePlan(id string, req model.UpdateFailoverPlanRequest) (*model.FailoverPlan, error) {
	p, err := s.repo.GetPlanByID(id)
	if err != nil {
		return nil, err
	}
	if req.RPOMinutes != nil && *req.RPOMinutes >= 0 {
		p.RPOMinutes = *req.RPOMinutes
	}
	if req.RTOMinutes != nil && *req.RTOMinutes >= 0 {
		p.RTOMinutes = *req.RTOMinutes
	}
	if req.ReplicationMode != nil {
		p.ReplicationMode = *req.ReplicationMode
	}
	if req.Status != nil {
		p.Status = *req.Status
	}
	if err := s.repo.UpdatePlan(p); err != nil {
		return nil, err
	}
	return p, nil
}

func (s *drService) DeletePlan(id string) error {
	return s.repo.DeletePlan(id)
}

func (s *drService) CreateBackup(req model.CreateDRBackupRequest) (*model.DRBackupSnapshot, error) {
	if err := req.Validate(); err != nil {
		return nil, err
	}
	plan, err := s.repo.GetPlanByID(req.PlanID)
	if err != nil {
		return nil, err
	}
	ws := req.WorkspaceID
	if ws == "" {
		ws = plan.WorkspaceID
	}
	bt := req.BackupType
	if bt == "" {
		bt = model.DRBackupFull
	}
	cs := strings.TrimSpace(req.ChecksumSHA256)
	if cs == "" {
		cs = sha256Hex(plan.ID + ":" + req.StorageVault + ":" + uuid.New().String())
	}

	b := &model.DRBackupSnapshot{
		ID:             "drb_" + uuid.New().String(),
		WorkspaceID:    ws,
		PlanID:         plan.ID,
		StorageVault:   strings.TrimSpace(req.StorageVault),
		BackupType:     bt,
		SizeGB:         req.SizeGB,
		Encrypted:      req.Encrypted,
		Immutable:      req.Immutable,
		ChecksumSHA256: cs,
		Status:         model.DRBackupCompleted,
		CreatedAt:      time.Now().UTC(),
	}

	if err := s.repo.CreateBackup(b); err != nil {
		return nil, err
	}
	return b, nil
}

func (s *drService) ListBackups(filter model.DRBackupFilter) ([]model.DRBackupSnapshot, int, error) {
	return s.repo.ListBackups(filter)
}

func (s *drService) VerifyBackup(id string) (*model.DRBackupSnapshot, error) {
	if err := s.repo.MarkBackupVerified(id, time.Now().UTC()); err != nil {
		return nil, err
	}
	return s.repo.GetBackupByID(id)
}

func (s *drService) DeleteBackup(id string) error {
	return s.repo.DeleteBackup(id)
}
