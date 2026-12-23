package service

import (
	"strings"
	"time"

	"github.com/JohnMalugu/tsk-mgr-api/internal/model"
	"github.com/JohnMalugu/tsk-mgr-api/internal/repository"
	"github.com/google/uuid"
)

// IAMService defines business logic for Zero-Trust IAM roles, policies, access grants, reviews, and break-glass sessions
type IAMService interface {
	CreateRole(req model.CreateIAMRoleRequest) (*model.IAMRole, error)
	GetRole(id string) (*model.IAMRole, error)
	ListRoles(filter model.IAMRoleFilter) ([]model.IAMRole, int, error)
	UpdateRole(id string, req model.UpdateIAMRoleRequest) (*model.IAMRole, error)
	DeleteRole(id string) error

	AddPolicy(req model.CreateIAMPolicyRequest) (*model.IAMPolicy, error)
	ListPolicies(roleID string) ([]model.IAMPolicy, error)
	DeletePolicy(id string) error

	GrantAccess(req model.GrantAccessRequest) (*model.IAMAccessGrant, error)
	GetGrant(id string) (*model.IAMAccessGrant, error)
	ListGrants(filter model.IAMAccessGrantFilter) ([]model.IAMAccessGrant, int, error)
	RevokeGrant(id string) (*model.IAMAccessGrant, error)
	DeleteGrant(id string) error
}

type iamService struct {
	repo repository.IAMRepository
}

// NewIAMService creates a new IAMService
func NewIAMService(repo repository.IAMRepository) IAMService {
	return &iamService{repo: repo}
}

func (s *iamService) CreateRole(req model.CreateIAMRoleRequest) (*model.IAMRole, error) {
	if err := req.Validate(); err != nil {
		return nil, err
	}
	now := time.Now().UTC()
	ws := req.WorkspaceID
	if ws == "" {
		ws = "ws_1"
	}
	tier := req.RiskTier
	if tier == "" {
		tier = model.IAMRiskMedium
	}
	mfa := true
	if req.RequiresMFA != nil {
		mfa = *req.RequiresMFA
	}
	maxHr := req.MaxSessionHr
	if maxHr <= 0 {
		maxHr = 8
	}

	role := &model.IAMRole{
		ID:           "iamr_" + uuid.New().String(),
		WorkspaceID:  ws,
		Code:         "IAM-" + strings.ToUpper(uuid.New().String()[:6]),
		Name:         strings.TrimSpace(req.Name),
		Description:  strings.TrimSpace(req.Description),
		RiskTier:     tier,
		RequiresMFA:  mfa,
		MaxSessionHr: maxHr,
		Owner:        strings.TrimSpace(req.Owner),
		GrantCount:   0,
		CreatedAt:    now,
		UpdatedAt:    now,
	}
	if err := s.repo.CreateRole(role); err != nil {
		return nil, err
	}
	return role, nil
}

func (s *iamService) GetRole(id string) (*model.IAMRole, error) {
	return s.repo.GetRoleByID(id)
}

func (s *iamService) ListRoles(filter model.IAMRoleFilter) ([]model.IAMRole, int, error) {
	return s.repo.ListRoles(filter)
}

func (s *iamService) UpdateRole(id string, req model.UpdateIAMRoleRequest) (*model.IAMRole, error) {
	role, err := s.repo.GetRoleByID(id)
	if err != nil {
		return nil, err
	}
	if req.Name != nil {
		role.Name = strings.TrimSpace(*req.Name)
	}
	if req.Description != nil {
		role.Description = strings.TrimSpace(*req.Description)
	}
	if req.RiskTier != nil {
		role.RiskTier = *req.RiskTier
	}
	if req.RequiresMFA != nil {
		role.RequiresMFA = *req.RequiresMFA
	}
	if req.MaxSessionHr != nil && *req.MaxSessionHr > 0 {
		role.MaxSessionHr = *req.MaxSessionHr
	}
	if err := s.repo.UpdateRole(role); err != nil {
		return nil, err
	}
	return role, nil
}

func (s *iamService) DeleteRole(id string) error {
	return s.repo.DeleteRole(id)
}

func (s *iamService) AddPolicy(req model.CreateIAMPolicyRequest) (*model.IAMPolicy, error) {
	if err := req.Validate(); err != nil {
		return nil, err
	}
	role, err := s.repo.GetRoleByID(req.RoleID)
	if err != nil {
		return nil, err
	}
	ws := req.WorkspaceID
	if ws == "" {
		ws = role.WorkspaceID
	}
	eff := req.Effect
	if eff == "" {
		eff = model.IAMPolicyAllow
	}

	pol := &model.IAMPolicy{
		ID:          "iamp_" + uuid.New().String(),
		WorkspaceID: ws,
		RoleID:      role.ID,
		Name:        strings.TrimSpace(req.Name),
		Effect:      eff,
		Resource:    strings.TrimSpace(req.Resource),
		Action:      strings.TrimSpace(req.Action),
		Condition:   strings.TrimSpace(req.Condition),
		CreatedAt:   time.Now().UTC(),
	}
	if err := s.repo.CreatePolicy(pol); err != nil {
		return nil, err
	}
	return pol, nil
}

func (s *iamService) ListPolicies(roleID string) ([]model.IAMPolicy, error) {
	return s.repo.ListPoliciesByRole(roleID)
}

func (s *iamService) DeletePolicy(id string) error {
	return s.repo.DeletePolicy(id)
}

func (s *iamService) GrantAccess(req model.GrantAccessRequest) (*model.IAMAccessGrant, error) {
	if err := req.Validate(); err != nil {
		return nil, err
	}
	role, err := s.repo.GetRoleByID(req.RoleID)
	if err != nil {
		return nil, err
	}
	ws := req.WorkspaceID
	if ws == "" {
		ws = role.WorkspaceID
	}
	grantedBy := strings.TrimSpace(req.GrantedBy)
	if grantedBy == "" {
		grantedBy = "iam-admin"
	}
	now := time.Now().UTC()
	var exp *time.Time
	if req.TTLHours > 0 {
		t := now.Add(time.Duration(req.TTLHours) * time.Hour)
		exp = &t
	}

	g := &model.IAMAccessGrant{
		ID:          "iamg_" + uuid.New().String(),
		WorkspaceID: ws,
		RoleID:      role.ID,
		Principal:   strings.TrimSpace(req.Principal),
		GrantedBy:   grantedBy,
		Reason:      strings.TrimSpace(req.Reason),
		Status:      model.IAMGrantActive,
		ExpiresAt:   exp,
		GrantedAt:   now,
	}
	if err := s.repo.CreateGrant(g); err != nil {
		return nil, err
	}
	_ = s.repo.IncrementRoleGrants(role.ID, 1)
	return g, nil
}

func (s *iamService) GetGrant(id string) (*model.IAMAccessGrant, error) {
	return s.repo.GetGrantByID(id)
}

func (s *iamService) ListGrants(filter model.IAMAccessGrantFilter) ([]model.IAMAccessGrant, int, error) {
	return s.repo.ListGrants(filter)
}

func (s *iamService) RevokeGrant(id string) (*model.IAMAccessGrant, error) {
	g, err := s.repo.GetGrantByID(id)
	if err != nil {
		return nil, err
	}
	now := time.Now().UTC()
	if err := s.repo.RevokeGrant(id, now); err != nil {
		return nil, err
	}
	if g.Status == model.IAMGrantActive {
		_ = s.repo.IncrementRoleGrants(g.RoleID, -1)
	}
	return s.repo.GetGrantByID(id)
}

func (s *iamService) DeleteGrant(id string) error {
	return s.repo.DeleteGrant(id)
}
