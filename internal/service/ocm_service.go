package service

import (
	"context"
	"fmt"
	"math"
	"strings"
	"time"

	"github.com/google/uuid"

	"github.com/JohnMalugu/tsk-mgr-api/internal/model"
	"github.com/JohnMalugu/tsk-mgr-api/internal/repository"
)

var (
	ErrOCMProgramNotFound     = repository.ErrOCMProgramNotFound
	ErrOCMProgramCodeConflict = repository.ErrOCMProgramCodeConflict
	ErrOCMAssessmentNotFound  = repository.ErrOCMAssessmentNotFound
	ErrOCMCommNotFound        = repository.ErrOCMCommNotFound
)

// OCMService defines business logic for ITIL 4 Organizational Change Management (OCM)
type OCMService interface {
	// Programs
	CreateProgram(ctx context.Context, workspaceID string, req model.CreateOCMProgramRequest) (*model.OCMProgram, error)
	GetProgramByID(ctx context.Context, id string) (*model.OCMProgram, error)
	UpdateProgram(ctx context.Context, id string, req model.UpdateOCMProgramRequest) (*model.OCMProgram, error)
	DeleteProgram(ctx context.Context, id string) error
	ListPrograms(ctx context.Context, filter model.OCMProgramFilter) ([]model.OCMProgram, int, error)

	// ADKAR Assessments
	RecordAssessment(ctx context.Context, workspaceID string, req model.RecordOCMAssessmentRequest) (*model.OCMAssessment, error)
	GetAssessmentByID(ctx context.Context, id string) (*model.OCMAssessment, error)
	DeleteAssessment(ctx context.Context, id string) error
	ListAssessments(ctx context.Context, filter model.OCMAssessmentFilter) ([]model.OCMAssessment, int, error)

	// Communications
	CreateCommunication(ctx context.Context, workspaceID string, req model.CreateOCMCommunicationRequest) (*model.OCMCommunication, error)
	GetCommunicationByID(ctx context.Context, id string) (*model.OCMCommunication, error)
	SendCommunication(ctx context.Context, id string) (*model.OCMCommunication, error)
	DeleteCommunication(ctx context.Context, id string) error
	ListCommunications(ctx context.Context, filter model.OCMCommunicationFilter) ([]model.OCMCommunication, int, error)

	// Analytics
	GetOCMAnalytics(ctx context.Context, workspaceID string) (*model.OCMAnalytics, error)
}

type ocmService struct {
	repo repository.OCMRepository
}

// NewOCMService constructs an ITIL 4 Organizational Change Management service
func NewOCMService(repo repository.OCMRepository) OCMService {
	return &ocmService{repo: repo}
}

func (s *ocmService) CreateProgram(ctx context.Context, workspaceID string, req model.CreateOCMProgramRequest) (*model.OCMProgram, error) {
	if req.WorkspaceID == "" {
		req.WorkspaceID = workspaceID
	}
	if err := req.Validate(); err != nil {
		return nil, err
	}

	code := strings.TrimSpace(req.Code)
	if code == "" {
		code = fmt.Sprintf("OCM-%s", strings.ToUpper(uuid.New().String()[:8]))
	}
	pt := req.ProgramType
	if pt == "" {
		pt = model.OCMTypeProcessTransformation
	}
	status := req.Status
	if status == "" {
		status = model.OCMStatusPlanning
	}

	now := time.Now().UTC()
	p := &model.OCMProgram{
		ID:                "ocm_" + uuid.New().String(),
		WorkspaceID:       req.WorkspaceID,
		Code:              code,
		Name:              strings.TrimSpace(req.Name),
		Description:       strings.TrimSpace(req.Description),
		ProgramType:       pt,
		Sponsor:           strings.TrimSpace(req.Sponsor),
		ChangeLeadID:      strings.TrimSpace(req.ChangeLeadID),
		ImpactedHeadcount: req.ImpactedHeadcount,
		ReadinessScore:    0,
		Status:            status,
		CreatedAt:         now,
		UpdatedAt:         now,
	}

	if err := s.repo.CreateProgram(ctx, p); err != nil {
		return nil, err
	}
	return p, nil
}

func (s *ocmService) GetProgramByID(ctx context.Context, id string) (*model.OCMProgram, error) {
	return s.repo.GetProgramByID(ctx, id)
}

func (s *ocmService) UpdateProgram(ctx context.Context, id string, req model.UpdateOCMProgramRequest) (*model.OCMProgram, error) {
	if err := req.Validate(); err != nil {
		return nil, err
	}
	p, err := s.repo.GetProgramByID(ctx, id)
	if err != nil {
		return nil, err
	}
	if req.Name != nil {
		p.Name = strings.TrimSpace(*req.Name)
	}
	if req.Description != nil {
		p.Description = strings.TrimSpace(*req.Description)
	}
	if req.Sponsor != nil {
		p.Sponsor = strings.TrimSpace(*req.Sponsor)
	}
	if req.ChangeLeadID != nil {
		p.ChangeLeadID = strings.TrimSpace(*req.ChangeLeadID)
	}
	if req.ImpactedHeadcount != nil {
		p.ImpactedHeadcount = *req.ImpactedHeadcount
	}
	if req.Status != nil {
		p.Status = *req.Status
	}
	p.UpdatedAt = time.Now().UTC()

	if err := s.repo.UpdateProgram(ctx, p); err != nil {
		return nil, err
	}
	return p, nil
}

func (s *ocmService) DeleteProgram(ctx context.Context, id string) error {
	return s.repo.DeleteProgram(ctx, id)
}

func (s *ocmService) ListPrograms(ctx context.Context, filter model.OCMProgramFilter) ([]model.OCMProgram, int, error) {
	return s.repo.ListPrograms(ctx, filter)
}

// RecordAssessment logs an ADKAR pulse and automatically refreshes the parent program's readiness score
func (s *ocmService) RecordAssessment(ctx context.Context, workspaceID string, req model.RecordOCMAssessmentRequest) (*model.OCMAssessment, error) {
	if req.WorkspaceID == "" {
		req.WorkspaceID = workspaceID
	}
	if err := req.Validate(); err != nil {
		return nil, err
	}
	if _, err := s.repo.GetProgramByID(ctx, req.ProgramID); err != nil {
		return nil, err
	}

	overall := math.Round((float64(req.Awareness+req.Desire+req.Knowledge+req.Ability+req.Reinforcement)/25.0)*10000) / 100
	now := time.Now().UTC()
	a := &model.OCMAssessment{
		ID:            "adkar_" + uuid.New().String(),
		WorkspaceID:   req.WorkspaceID,
		ProgramID:     req.ProgramID,
		AudienceGroup: strings.TrimSpace(req.AudienceGroup),
		Awareness:     req.Awareness,
		Desire:        req.Desire,
		Knowledge:     req.Knowledge,
		Ability:       req.Ability,
		Reinforcement: req.Reinforcement,
		OverallScore:  overall,
		Notes:         strings.TrimSpace(req.Notes),
		AssessedBy:    strings.TrimSpace(req.AssessedBy),
		AssessedAt:    now,
		CreatedAt:     now,
	}

	if err := s.repo.CreateAssessment(ctx, a); err != nil {
		return nil, err
	}
	_, _ = s.repo.RefreshProgramReadiness(ctx, req.ProgramID)
	return a, nil
}

func (s *ocmService) GetAssessmentByID(ctx context.Context, id string) (*model.OCMAssessment, error) {
	return s.repo.GetAssessmentByID(ctx, id)
}

func (s *ocmService) DeleteAssessment(ctx context.Context, id string) error {
	a, err := s.repo.GetAssessmentByID(ctx, id)
	if err != nil {
		return err
	}
	if err := s.repo.DeleteAssessment(ctx, id); err != nil {
		return err
	}
	_, _ = s.repo.RefreshProgramReadiness(ctx, a.ProgramID)
	return nil
}

func (s *ocmService) ListAssessments(ctx context.Context, filter model.OCMAssessmentFilter) ([]model.OCMAssessment, int, error) {
	return s.repo.ListAssessments(ctx, filter)
}

func (s *ocmService) CreateCommunication(ctx context.Context, workspaceID string, req model.CreateOCMCommunicationRequest) (*model.OCMCommunication, error) {
	if req.WorkspaceID == "" {
		req.WorkspaceID = workspaceID
	}
	if err := req.Validate(); err != nil {
		return nil, err
	}
	if _, err := s.repo.GetProgramByID(ctx, req.ProgramID); err != nil {
		return nil, err
	}

	ch := req.Channel
	if ch == "" {
		ch = model.OCMChannelEmailDigest
	}
	status := req.Status
	if status == "" {
		status = model.OCMCommDraft
	}

	now := time.Now().UTC()
	var sentAt *time.Time
	if status == model.OCMCommSent {
		t := now
		sentAt = &t
	}

	c := &model.OCMCommunication{
		ID:            "comm_" + uuid.New().String(),
		WorkspaceID:   req.WorkspaceID,
		ProgramID:     req.ProgramID,
		Channel:       ch,
		Title:         strings.TrimSpace(req.Title),
		AudienceGroup: strings.TrimSpace(req.AudienceGroup),
		Message:       strings.TrimSpace(req.Message),
		OwnerID:       strings.TrimSpace(req.OwnerID),
		Status:        status,
		ScheduledAt:   req.ScheduledAt,
		SentAt:        sentAt,
		CreatedAt:     now,
		UpdatedAt:     now,
	}

	if err := s.repo.CreateCommunication(ctx, c); err != nil {
		return nil, err
	}
	return c, nil
}

func (s *ocmService) GetCommunicationByID(ctx context.Context, id string) (*model.OCMCommunication, error) {
	return s.repo.GetCommunicationByID(ctx, id)
}

// SendCommunication marks a communication as sent and stamps SentAt
func (s *ocmService) SendCommunication(ctx context.Context, id string) (*model.OCMCommunication, error) {
	c, err := s.repo.GetCommunicationByID(ctx, id)
	if err != nil {
		return nil, err
	}
	now := time.Now().UTC()
	c.Status = model.OCMCommSent
	c.SentAt = &now
	c.UpdatedAt = now
	if err := s.repo.UpdateCommunication(ctx, c); err != nil {
		return nil, err
	}
	return c, nil
}

func (s *ocmService) DeleteCommunication(ctx context.Context, id string) error {
	return s.repo.DeleteCommunication(ctx, id)
}

func (s *ocmService) ListCommunications(ctx context.Context, filter model.OCMCommunicationFilter) ([]model.OCMCommunication, int, error) {
	return s.repo.ListCommunications(ctx, filter)
}

func (s *ocmService) GetOCMAnalytics(ctx context.Context, workspaceID string) (*model.OCMAnalytics, error) {
	return s.repo.GetOCMAnalytics(ctx, workspaceID)
}
