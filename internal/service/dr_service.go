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

	StartDrill(req model.CreateDRDrillRequest) (*model.DRFailoverDrill, error)
	GetDrill(id string) (*model.DRFailoverDrill, error)
	ListDrills(filter model.DRDrillFilter) ([]model.DRFailoverDrill, int, error)
	CompleteDrill(id string, req model.CompleteDRDrillRequest) (*model.DRFailoverDrill, error)
	DeleteDrill(id string) error

	CreateReplicationAlert(req model.CreateDRReplicationAlertRequest) (*model.DRReplicationAlert, error)
	ListReplicationAlerts(filter model.DRReplicationAlertFilter) ([]model.DRReplicationAlert, int, error)
	ResolveReplicationAlert(id string, req model.ResolveDRReplicationAlertRequest) (*model.DRReplicationAlert, error)
	DeleteReplicationAlert(id string) error

	GetAnalytics(workspaceID string) (*model.DRAnalytics, error)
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

func (s *drService) StartDrill(req model.CreateDRDrillRequest) (*model.DRFailoverDrill, error) {
	if err := req.Validate(); err != nil {
		return nil, err
	}
	plan, err := s.repo.GetPlanByID(req.PlanID)
	if err != nil {
		return nil, err
	}
	now := time.Now().UTC()
	ws := req.WorkspaceID
	if ws == "" {
		ws = plan.WorkspaceID
	}
	dt := req.DrillType
	if dt == "" {
		dt = model.DRDrillPartialFailover
	}

	d := &model.DRFailoverDrill{
		ID:          "drd_" + uuid.New().String(),
		WorkspaceID: ws,
		PlanID:      plan.ID,
		DrillType:   dt,
		Status:      model.DRDrillRunning,
		StartedAt:   now,
		CreatedAt:   now,
	}

	if err := s.repo.CreateDrill(d); err != nil {
		return nil, err
	}
	return d, nil
}

func (s *drService) GetDrill(id string) (*model.DRFailoverDrill, error) {
	return s.repo.GetDrillByID(id)
}

func (s *drService) ListDrills(filter model.DRDrillFilter) ([]model.DRFailoverDrill, int, error) {
	return s.repo.ListDrills(filter)
}

func (s *drService) CompleteDrill(id string, req model.CompleteDRDrillRequest) (*model.DRFailoverDrill, error) {
	d, err := s.repo.GetDrillByID(id)
	if err != nil {
		return nil, err
	}
	plan, err := s.repo.GetPlanByID(d.PlanID)
	if err != nil {
		return nil, err
	}

	now := time.Now().UTC()
	d.AchievedRPOMinutes = req.AchievedRPOMinutes
	d.AchievedRTOMinutes = req.AchievedRTOMinutes
	d.RPOMet = req.AchievedRPOMinutes <= plan.RPOMinutes
	d.RTOMet = req.AchievedRTOMinutes <= plan.RTOMinutes
	if d.RPOMet && d.RTOMet {
		d.Status = model.DRDrillPassed
	} else {
		d.Status = model.DRDrillFailed
	}
	d.Findings = strings.TrimSpace(req.Findings)
	d.CompletedAt = &now

	if err := s.repo.UpdateDrill(d); err != nil {
		return nil, err
	}
	_ = s.repo.TouchPlanLastTested(plan.ID, now)
	return d, nil
}

func (s *drService) DeleteDrill(id string) error {
	return s.repo.DeleteDrill(id)
}

func (s *drService) CreateReplicationAlert(req model.CreateDRReplicationAlertRequest) (*model.DRReplicationAlert, error) {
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
	thresh := req.ThresholdSeconds
	if thresh <= 0 {
		thresh = 60
	}
	sev := strings.TrimSpace(req.Severity)
	if sev == "" {
		if req.LagSeconds >= thresh*2 {
			sev = "critical"
		} else {
			sev = "warning"
		}
	}

	a := &model.DRReplicationAlert{
		ID:               "dra_" + uuid.New().String(),
		WorkspaceID:      ws,
		PlanID:           plan.ID,
		LagSeconds:       req.LagSeconds,
		ThresholdSeconds: thresh,
		Severity:         sev,
		Status:           "open",
		DetectedAt:       time.Now().UTC(),
	}

	if err := s.repo.CreateReplicationAlert(a); err != nil {
		return nil, err
	}
	return a, nil
}

func (s *drService) ListReplicationAlerts(filter model.DRReplicationAlertFilter) ([]model.DRReplicationAlert, int, error) {
	return s.repo.ListReplicationAlerts(filter)
}

func (s *drService) ResolveReplicationAlert(id string, req model.ResolveDRReplicationAlertRequest) (*model.DRReplicationAlert, error) {
	if err := s.repo.ResolveReplicationAlert(id, strings.TrimSpace(req.Resolution), time.Now().UTC()); err != nil {
		return nil, err
	}
	return s.repo.GetReplicationAlertByID(id)
}

func (s *drService) DeleteReplicationAlert(id string) error {
	return s.repo.DeleteReplicationAlert(id)
}

func (s *drService) GetAnalytics(workspaceID string) (*model.DRAnalytics, error) {
	if workspaceID == "" {
		workspaceID = "ws_1"
	}
	return s.repo.GetDRAnalytics(workspaceID)
}
