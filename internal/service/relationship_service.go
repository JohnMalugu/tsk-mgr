package service

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"

	"github.com/JohnMalugu/tsk-mgr-api/internal/model"
	"github.com/JohnMalugu/tsk-mgr-api/internal/repository"
)

var (
	_ = uuid.New
	_ = fmt.Sprintf
	_ = strings.TrimSpace
	_ = time.Now
	_ = errors.New
)

var (
	ErrBRMAccountNotFound     = repository.ErrBRMAccountNotFound
	ErrBRMAccountCodeConflict = repository.ErrBRMAccountCodeConflict
	ErrBRMStakeholderNotFound = repository.ErrBRMStakeholderNotFound
	ErrBRMEngagementNotFound  = repository.ErrBRMEngagementNotFound
	ErrBRMCommitmentNotFound  = repository.ErrBRMCommitmentNotFound
)

// RelationshipService defines business logic and orchestration for ITIL Business Relationship Management (BRM)
type RelationshipService interface {
	// Accounts
	CreateAccount(ctx context.Context, workspaceID string, req model.CreateBRMAccountRequest) (*model.RelationshipAccount, error)
	GetAccountByID(ctx context.Context, id string) (*model.RelationshipAccount, error)
	GetAccountByCode(ctx context.Context, workspaceID, code string) (*model.RelationshipAccount, error)
	UpdateAccount(ctx context.Context, id string, req model.UpdateBRMAccountRequest) (*model.RelationshipAccount, error)
	DeleteAccount(ctx context.Context, id string) error
	ListAccounts(ctx context.Context, filter model.BRMAccountFilter) ([]model.RelationshipAccount, int, error)

	// Stakeholders
	CreateStakeholder(ctx context.Context, workspaceID string, req model.CreateBRMStakeholderRequest) (*model.RelationshipStakeholder, error)
	GetStakeholderByID(ctx context.Context, id string) (*model.RelationshipStakeholder, error)
	UpdateStakeholder(ctx context.Context, id string, req model.UpdateBRMStakeholderRequest) (*model.RelationshipStakeholder, error)
	DeleteStakeholder(ctx context.Context, id string) error
	ListStakeholders(ctx context.Context, filter model.BRMStakeholderFilter) ([]model.RelationshipStakeholder, int, error)

	// Engagements
	LogEngagement(ctx context.Context, workspaceID string, req model.LogBRMEngagementRequest) (*model.RelationshipEngagement, error)
	GetEngagementByID(ctx context.Context, id string) (*model.RelationshipEngagement, error)
	DeleteEngagement(ctx context.Context, id string) error
	ListEngagements(ctx context.Context, filter model.BRMEngagementFilter) ([]model.RelationshipEngagement, int, error)

	// Commitments
	CreateCommitment(ctx context.Context, workspaceID string, req model.CreateBRMCommitmentRequest) (*model.RelationshipCommitment, error)
	GetCommitmentByID(ctx context.Context, id string) (*model.RelationshipCommitment, error)
	UpdateCommitment(ctx context.Context, id string, req model.UpdateBRMCommitmentRequest) (*model.RelationshipCommitment, error)
	DeleteCommitment(ctx context.Context, id string) error
	ListCommitments(ctx context.Context, filter model.BRMCommitmentFilter) ([]model.RelationshipCommitment, int, error)

	// Analytics
	GetRelationshipAnalytics(ctx context.Context, workspaceID string) (*model.RelationshipAnalytics, error)
}

type relationshipService struct {
	repo repository.RelationshipRepository
}

// NewRelationshipService constructs an ITIL Business Relationship Management service
func NewRelationshipService(repo repository.RelationshipRepository) RelationshipService {
	return &relationshipService{repo: repo}
}

// CreateAccount validates and registers a new BRM business account
func (s *relationshipService) CreateAccount(ctx context.Context, workspaceID string, req model.CreateBRMAccountRequest) (*model.RelationshipAccount, error) {
	if req.WorkspaceID == "" {
		req.WorkspaceID = workspaceID
	}
	if err := req.Validate(); err != nil {
		return nil, err
	}

	code := strings.TrimSpace(req.AccountCode)
	if code == "" {
		code = fmt.Sprintf("ACC-%s", strings.ToUpper(uuid.New().String()[:8]))
	}
	accType := req.AccountType
	if accType == "" {
		accType = model.BRMAccountTypeInternalBU
	}
	tier := req.Tier
	if tier == "" {
		tier = model.BRMTierStandard
	}
	health := req.HealthStatus
	if health == "" {
		health = model.BRMHealthHealthy
	}

	acc := &model.RelationshipAccount{
		WorkspaceID:      req.WorkspaceID,
		AccountCode:      code,
		Name:             req.Name,
		AccountType:      accType,
		Tier:             tier,
		ExecutiveSponsor: req.ExecutiveSponsor,
		BRMOwnerID:       req.BRMOwnerID,
		HealthStatus:     health,
		AnnualValue:      req.AnnualValue,
	}

	if err := s.repo.CreateAccount(ctx, acc); err != nil {
		return nil, err
	}
	return acc, nil
}

// GetAccountByID retrieves a business account by ID
func (s *relationshipService) GetAccountByID(ctx context.Context, id string) (*model.RelationshipAccount, error) {
	if strings.TrimSpace(id) == "" {
		return nil, ErrBRMAccountNotFound
	}
	return s.repo.GetAccountByID(ctx, id)
}

// GetAccountByCode retrieves a business account by code within a workspace
func (s *relationshipService) GetAccountByCode(ctx context.Context, workspaceID, code string) (*model.RelationshipAccount, error) {
	if strings.TrimSpace(code) == "" {
		return nil, ErrBRMAccountNotFound
	}
	return s.repo.GetAccountByCode(ctx, workspaceID, code)
}

// UpdateAccount updates an existing business account
func (s *relationshipService) UpdateAccount(ctx context.Context, id string, req model.UpdateBRMAccountRequest) (*model.RelationshipAccount, error) {
	if strings.TrimSpace(id) == "" {
		return nil, ErrBRMAccountNotFound
	}
	if err := req.Validate(); err != nil {
		return nil, err
	}

	acc, err := s.repo.GetAccountByID(ctx, id)
	if err != nil {
		return nil, err
	}

	if req.Name != nil {
		acc.Name = *req.Name
	}
	if req.Tier != nil {
		acc.Tier = *req.Tier
	}
	if req.ExecutiveSponsor != nil {
		acc.ExecutiveSponsor = *req.ExecutiveSponsor
	}
	if req.BRMOwnerID != nil {
		acc.BRMOwnerID = *req.BRMOwnerID
	}
	if req.HealthStatus != nil {
		acc.HealthStatus = *req.HealthStatus
	}
	if req.AnnualValue != nil {
		acc.AnnualValue = *req.AnnualValue
	}

	if err := s.repo.UpdateAccount(ctx, acc); err != nil {
		return nil, err
	}
	return acc, nil
}

// DeleteAccount deletes a business account by ID
func (s *relationshipService) DeleteAccount(ctx context.Context, id string) error {
	if strings.TrimSpace(id) == "" {
		return ErrBRMAccountNotFound
	}
	return s.repo.DeleteAccount(ctx, id)
}

// ListAccounts queries business accounts matching filter criteria
func (s *relationshipService) ListAccounts(ctx context.Context, filter model.BRMAccountFilter) ([]model.RelationshipAccount, int, error) {
	return s.repo.ListAccounts(ctx, filter)
}

// CreateStakeholder registers a key stakeholder contact under a business account
func (s *relationshipService) CreateStakeholder(ctx context.Context, workspaceID string, req model.CreateBRMStakeholderRequest) (*model.RelationshipStakeholder, error) {
	if req.WorkspaceID == "" {
		req.WorkspaceID = workspaceID
	}
	if err := req.Validate(); err != nil {
		return nil, err
	}

	if _, err := s.repo.GetAccountByID(ctx, req.AccountID); err != nil {
		return nil, err
	}

	influence := req.InfluenceLevel
	if influence == "" {
		influence = model.BRMInfluenceInfluencer
	}
	sentiment := req.Sentiment
	if sentiment == "" {
		sentiment = model.BRMSentimentNeutral
	}

	st := &model.RelationshipStakeholder{
		WorkspaceID:    req.WorkspaceID,
		AccountID:      req.AccountID,
		FullName:       req.FullName,
		Email:          req.Email,
		RoleTitle:      req.RoleTitle,
		InfluenceLevel: influence,
		Sentiment:      sentiment,
	}

	if err := s.repo.CreateStakeholder(ctx, st); err != nil {
		return nil, err
	}
	return st, nil
}

// GetStakeholderByID retrieves a stakeholder contact by ID
func (s *relationshipService) GetStakeholderByID(ctx context.Context, id string) (*model.RelationshipStakeholder, error) {
	if strings.TrimSpace(id) == "" {
		return nil, ErrBRMStakeholderNotFound
	}
	return s.repo.GetStakeholderByID(ctx, id)
}

// UpdateStakeholder updates stakeholder role, influence, or sentiment
func (s *relationshipService) UpdateStakeholder(ctx context.Context, id string, req model.UpdateBRMStakeholderRequest) (*model.RelationshipStakeholder, error) {
	if strings.TrimSpace(id) == "" {
		return nil, ErrBRMStakeholderNotFound
	}
	if err := req.Validate(); err != nil {
		return nil, err
	}

	st, err := s.repo.GetStakeholderByID(ctx, id)
	if err != nil {
		return nil, err
	}

	if req.RoleTitle != nil {
		st.RoleTitle = *req.RoleTitle
	}
	if req.InfluenceLevel != nil {
		st.InfluenceLevel = *req.InfluenceLevel
	}
	if req.Sentiment != nil {
		st.Sentiment = *req.Sentiment
	}

	if err := s.repo.UpdateStakeholder(ctx, st); err != nil {
		return nil, err
	}
	return st, nil
}

// DeleteStakeholder deletes a stakeholder contact by ID
func (s *relationshipService) DeleteStakeholder(ctx context.Context, id string) error {
	if strings.TrimSpace(id) == "" {
		return ErrBRMStakeholderNotFound
	}
	return s.repo.DeleteStakeholder(ctx, id)
}

// ListStakeholders queries stakeholder contacts matching filter criteria
func (s *relationshipService) ListStakeholders(ctx context.Context, filter model.BRMStakeholderFilter) ([]model.RelationshipStakeholder, int, error) {
	return s.repo.ListStakeholders(ctx, filter)
}

// Engagements stubs
func (s *relationshipService) LogEngagement(ctx context.Context, workspaceID string, req model.LogBRMEngagementRequest) (*model.RelationshipEngagement, error) {
	return nil, errors.New("not implemented")
}
func (s *relationshipService) GetEngagementByID(ctx context.Context, id string) (*model.RelationshipEngagement, error) {
	return nil, errors.New("not implemented")
}
func (s *relationshipService) DeleteEngagement(ctx context.Context, id string) error {
	return errors.New("not implemented")
}
func (s *relationshipService) ListEngagements(ctx context.Context, filter model.BRMEngagementFilter) ([]model.RelationshipEngagement, int, error) {
	return nil, 0, errors.New("not implemented")
}

// Commitments stubs
func (s *relationshipService) CreateCommitment(ctx context.Context, workspaceID string, req model.CreateBRMCommitmentRequest) (*model.RelationshipCommitment, error) {
	return nil, errors.New("not implemented")
}
func (s *relationshipService) GetCommitmentByID(ctx context.Context, id string) (*model.RelationshipCommitment, error) {
	return nil, errors.New("not implemented")
}
func (s *relationshipService) UpdateCommitment(ctx context.Context, id string, req model.UpdateBRMCommitmentRequest) (*model.RelationshipCommitment, error) {
	return nil, errors.New("not implemented")
}
func (s *relationshipService) DeleteCommitment(ctx context.Context, id string) error {
	return errors.New("not implemented")
}
func (s *relationshipService) ListCommitments(ctx context.Context, filter model.BRMCommitmentFilter) ([]model.RelationshipCommitment, int, error) {
	return nil, 0, errors.New("not implemented")
}

// Analytics stub
func (s *relationshipService) GetRelationshipAnalytics(ctx context.Context, workspaceID string) (*model.RelationshipAnalytics, error) {
	return nil, errors.New("not implemented")
}
