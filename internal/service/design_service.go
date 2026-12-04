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
	ErrDesignPackageNotFound     = repository.ErrDesignPackageNotFound
	ErrDesignPackageCodeConflict = repository.ErrDesignPackageCodeConflict
	ErrDesignRequirementNotFound = repository.ErrDesignRequirementNotFound
	ErrORRCheckNotFound          = repository.ErrORRCheckNotFound
)

// DesignService defines business logic for ITIL 4 Service Design & Transition Packages
type DesignService interface {
	// Service Design Packages (SDPs)
	CreatePackage(ctx context.Context, workspaceID string, req model.CreateDesignPackageRequest) (*model.ServiceDesignPackage, error)
	GetPackageByID(ctx context.Context, id string) (*model.ServiceDesignPackage, error)
	GetPackageByCode(ctx context.Context, workspaceID, code string) (*model.ServiceDesignPackage, error)
	UpdatePackage(ctx context.Context, id string, req model.UpdateDesignPackageRequest) (*model.ServiceDesignPackage, error)
	DeletePackage(ctx context.Context, id string) error
	ListPackages(ctx context.Context, filter model.DesignPackageFilter) ([]model.ServiceDesignPackage, int, error)

	// Non-Functional Requirements (NFRs)
	CreateRequirement(ctx context.Context, workspaceID string, req model.CreateDesignRequirementRequest) (*model.DesignRequirement, error)
	GetRequirementByID(ctx context.Context, id string) (*model.DesignRequirement, error)
	UpdateRequirement(ctx context.Context, id string, req model.UpdateDesignRequirementRequest) (*model.DesignRequirement, error)
	DeleteRequirement(ctx context.Context, id string) error
	ListRequirements(ctx context.Context, filter model.DesignRequirementFilter) ([]model.DesignRequirement, int, error)

	// Operational Readiness Checks (ORRs)
	CreateORRCheck(ctx context.Context, workspaceID string, req model.CreateORRCheckRequest) (*model.OperationalReadinessCheck, error)
	GetORRCheckByID(ctx context.Context, id string) (*model.OperationalReadinessCheck, error)
	UpdateORRCheck(ctx context.Context, id string, req model.UpdateORRCheckRequest) (*model.OperationalReadinessCheck, error)
	DeleteORRCheck(ctx context.Context, id string) error
	ListORRChecks(ctx context.Context, filter model.ORRCheckFilter) ([]model.OperationalReadinessCheck, int, error)

	// Analytics
	GetDesignAnalytics(ctx context.Context, workspaceID string) (*model.DesignAnalytics, error)
}

type designService struct {
	repo repository.DesignRepository
}

// NewDesignService constructs an ITIL 4 Service Design service
func NewDesignService(repo repository.DesignRepository) DesignService {
	return &designService{repo: repo}
}

// CreatePackage validates and registers a new Service Design Package (SDP)
func (s *designService) CreatePackage(ctx context.Context, workspaceID string, req model.CreateDesignPackageRequest) (*model.ServiceDesignPackage, error) {
	if req.WorkspaceID == "" {
		req.WorkspaceID = workspaceID
	}
	if err := req.Validate(); err != nil {
		return nil, err
	}

	code := strings.TrimSpace(req.Code)
	if code == "" {
		code = fmt.Sprintf("SDP-%s", strings.ToUpper(uuid.New().String()[:8]))
	}
	pt := req.PackageType
	if pt == "" {
		pt = model.DesignTypeNewService
	}
	tier := req.ServiceTier
	if tier == "" {
		tier = model.DesignTier2Important
	}
	status := req.Status
	if status == "" {
		status = model.DesignStatusDraft
	}

	now := time.Now().UTC()
	pkg := &model.ServiceDesignPackage{
		ID:           "sdp_" + uuid.New().String(),
		WorkspaceID:  req.WorkspaceID,
		Code:         code,
		Name:         strings.TrimSpace(req.Name),
		Description:  strings.TrimSpace(req.Description),
		PackageType:  pt,
		ServiceTier:  tier,
		OwnerID:      strings.TrimSpace(req.OwnerID),
		Status:       status,
		TargetGoLive: req.TargetGoLive,
		CreatedAt:    now,
		UpdatedAt:    now,
	}

	if err := s.repo.CreatePackage(ctx, pkg); err != nil {
		return nil, err
	}
	return pkg, nil
}

func (s *designService) GetPackageByID(ctx context.Context, id string) (*model.ServiceDesignPackage, error) {
	return s.repo.GetPackageByID(ctx, id)
}

func (s *designService) GetPackageByCode(ctx context.Context, workspaceID, code string) (*model.ServiceDesignPackage, error) {
	return s.repo.GetPackageByCode(ctx, workspaceID, code)
}

func (s *designService) UpdatePackage(ctx context.Context, id string, req model.UpdateDesignPackageRequest) (*model.ServiceDesignPackage, error) {
	if err := req.Validate(); err != nil {
		return nil, err
	}
	pkg, err := s.repo.GetPackageByID(ctx, id)
	if err != nil {
		return nil, err
	}
	if req.Name != nil {
		pkg.Name = strings.TrimSpace(*req.Name)
	}
	if req.Description != nil {
		pkg.Description = strings.TrimSpace(*req.Description)
	}
	if req.ServiceTier != nil {
		pkg.ServiceTier = *req.ServiceTier
	}
	if req.OwnerID != nil {
		pkg.OwnerID = strings.TrimSpace(*req.OwnerID)
	}
	if req.Status != nil {
		pkg.Status = *req.Status
	}
	if req.TargetGoLive != nil {
		pkg.TargetGoLive = req.TargetGoLive
	}
	pkg.UpdatedAt = time.Now().UTC()

	if err := s.repo.UpdatePackage(ctx, pkg); err != nil {
		return nil, err
	}
	return pkg, nil
}

func (s *designService) DeletePackage(ctx context.Context, id string) error {
	return s.repo.DeletePackage(ctx, id)
}

func (s *designService) ListPackages(ctx context.Context, filter model.DesignPackageFilter) ([]model.ServiceDesignPackage, int, error) {
	return s.repo.ListPackages(ctx, filter)
}

// CreateRequirement validates and attaches a new NFR to an SDP
func (s *designService) CreateRequirement(ctx context.Context, workspaceID string, req model.CreateDesignRequirementRequest) (*model.DesignRequirement, error) {
	if req.WorkspaceID == "" {
		req.WorkspaceID = workspaceID
	}
	if err := req.Validate(); err != nil {
		return nil, err
	}
	if _, err := s.repo.GetPackageByID(ctx, req.PackageID); err != nil {
		return nil, err
	}

	cat := req.Category
	if cat == "" {
		cat = model.NFRCategoryAvailability
	}
	prio := req.Priority
	if prio == "" {
		prio = model.NFRPriorityMustHave
	}

	now := time.Now().UTC()
	nfr := &model.DesignRequirement{
		ID:                 "nfr_" + uuid.New().String(),
		WorkspaceID:        req.WorkspaceID,
		PackageID:          req.PackageID,
		Category:           cat,
		Title:              strings.TrimSpace(req.Title),
		AcceptanceCriteria: strings.TrimSpace(req.AcceptanceCriteria),
		Priority:           prio,
		Status:             model.NFRStatusDraft,
		CreatedAt:          now,
		UpdatedAt:          now,
	}

	if err := s.repo.CreateRequirement(ctx, nfr); err != nil {
		return nil, err
	}
	return nfr, nil
}

func (s *designService) GetRequirementByID(ctx context.Context, id string) (*model.DesignRequirement, error) {
	return s.repo.GetRequirementByID(ctx, id)
}

// UpdateRequirement updates an NFR and auto-stamps VerifiedAt when verified
func (s *designService) UpdateRequirement(ctx context.Context, id string, req model.UpdateDesignRequirementRequest) (*model.DesignRequirement, error) {
	if err := req.Validate(); err != nil {
		return nil, err
	}
	nfr, err := s.repo.GetRequirementByID(ctx, id)
	if err != nil {
		return nil, err
	}
	if req.Title != nil {
		nfr.Title = strings.TrimSpace(*req.Title)
	}
	if req.AcceptanceCriteria != nil {
		nfr.AcceptanceCriteria = strings.TrimSpace(*req.AcceptanceCriteria)
	}
	if req.Priority != nil {
		nfr.Priority = *req.Priority
	}
	if req.VerifiedBy != nil {
		nfr.VerifiedBy = strings.TrimSpace(*req.VerifiedBy)
	}
	now := time.Now().UTC()
	if req.Status != nil {
		nfr.Status = *req.Status
		if *req.Status == model.NFRStatusVerified && nfr.VerifiedAt == nil {
			nfr.VerifiedAt = &now
		}
	}
	nfr.UpdatedAt = now

	if err := s.repo.UpdateRequirement(ctx, nfr); err != nil {
		return nil, err
	}
	return nfr, nil
}

func (s *designService) DeleteRequirement(ctx context.Context, id string) error {
	return s.repo.DeleteRequirement(ctx, id)
}

func (s *designService) ListRequirements(ctx context.Context, filter model.DesignRequirementFilter) ([]model.DesignRequirement, int, error) {
	return s.repo.ListRequirements(ctx, filter)
}

// CreateORRCheck creates a new Operational Readiness Review check for an SDP
func (s *designService) CreateORRCheck(ctx context.Context, workspaceID string, req model.CreateORRCheckRequest) (*model.OperationalReadinessCheck, error) {
	if req.WorkspaceID == "" {
		req.WorkspaceID = workspaceID
	}
	if err := req.Validate(); err != nil {
		return nil, err
	}
	if _, err := s.repo.GetPackageByID(ctx, req.PackageID); err != nil {
		return nil, err
	}

	area := req.CheckArea
	if area == "" {
		area = model.ORRAreaMonitoringAlerting
	}

	now := time.Now().UTC()
	chk := &model.OperationalReadinessCheck{
		ID:          "orr_" + uuid.New().String(),
		WorkspaceID: req.WorkspaceID,
		PackageID:   req.PackageID,
		CheckArea:   area,
		Title:       strings.TrimSpace(req.Title),
		OwnerID:     strings.TrimSpace(req.OwnerID),
		Status:      model.ORRStatusPending,
		EvidenceURL: strings.TrimSpace(req.EvidenceURL),
		Notes:       strings.TrimSpace(req.Notes),
		CreatedAt:   now,
		UpdatedAt:   now,
	}

	if err := s.repo.CreateORRCheck(ctx, chk); err != nil {
		return nil, err
	}
	return chk, nil
}

func (s *designService) GetORRCheckByID(ctx context.Context, id string) (*model.OperationalReadinessCheck, error) {
	return s.repo.GetORRCheckByID(ctx, id)
}

// UpdateORRCheck updates an ORR check and auto-stamps CheckedAt when passed or failed
func (s *designService) UpdateORRCheck(ctx context.Context, id string, req model.UpdateORRCheckRequest) (*model.OperationalReadinessCheck, error) {
	if err := req.Validate(); err != nil {
		return nil, err
	}
	chk, err := s.repo.GetORRCheckByID(ctx, id)
	if err != nil {
		return nil, err
	}
	if req.OwnerID != nil {
		chk.OwnerID = strings.TrimSpace(*req.OwnerID)
	}
	if req.EvidenceURL != nil {
		chk.EvidenceURL = strings.TrimSpace(*req.EvidenceURL)
	}
	if req.Notes != nil {
		chk.Notes = strings.TrimSpace(*req.Notes)
	}
	now := time.Now().UTC()
	if req.Status != nil {
		chk.Status = *req.Status
		if (*req.Status == model.ORRStatusPassed || *req.Status == model.ORRStatusFailed) && chk.CheckedAt == nil {
			chk.CheckedAt = &now
		}
	}
	chk.UpdatedAt = now

	if err := s.repo.UpdateORRCheck(ctx, chk); err != nil {
		return nil, err
	}
	return chk, nil
}

func (s *designService) DeleteORRCheck(ctx context.Context, id string) error {
	return s.repo.DeleteORRCheck(ctx, id)
}

func (s *designService) ListORRChecks(ctx context.Context, filter model.ORRCheckFilter) ([]model.OperationalReadinessCheck, int, error) {
	return s.repo.ListORRChecks(ctx, filter)
}

func (s *designService) GetDesignAnalytics(ctx context.Context, workspaceID string) (*model.DesignAnalytics, error) {
	return s.repo.GetDesignAnalytics(ctx, workspaceID)
}
