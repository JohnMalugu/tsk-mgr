package service

import (
	"strings"
	"time"

	"github.com/JohnMalugu/tsk-mgr-api/internal/model"
	"github.com/JohnMalugu/tsk-mgr-api/internal/repository"
	"github.com/google/uuid"
)

// MeshService defines business logic for multi-region service mesh nodes, traffic rules, mTLS certs, circuit breakers, and canaries
type MeshService interface {
	RegisterNode(req model.RegisterMeshNodeRequest) (*model.MeshNode, error)
	GetNode(id string) (*model.MeshNode, error)
	ListNodes(filter model.MeshNodeFilter) ([]model.MeshNode, int, error)
	UpdateNode(id string, req model.UpdateMeshNodeRequest) (*model.MeshNode, error)
	DeleteNode(id string) error

	AddTrafficRule(req model.CreateTrafficRuleRequest) (*model.MeshTrafficRule, error)
	ListTrafficRules(nodeID string) ([]model.MeshTrafficRule, error)
	DeleteTrafficRule(id string) error
}

type meshService struct {
	repo repository.MeshRepository
}

// NewMeshService creates a new MeshService
func NewMeshService(repo repository.MeshRepository) MeshService {
	return &meshService{repo: repo}
}

func (s *meshService) RegisterNode(req model.RegisterMeshNodeRequest) (*model.MeshNode, error) {
	if err := req.Validate(); err != nil {
		return nil, err
	}
	now := time.Now().UTC()
	ws := req.WorkspaceID
	if ws == "" {
		ws = "ws_1"
	}
	ns := strings.TrimSpace(req.Namespace)
	if ns == "" {
		ns = "default"
	}
	reg := strings.TrimSpace(req.Region)
	if reg == "" {
		reg = "us-east-1"
	}
	proto := req.Protocol
	if proto == "" {
		proto = model.MeshProtocolHTTP
	}
	mtls := req.MTLSMode
	if mtls == "" {
		mtls = model.MeshMTLSStrict
	}
	ver := strings.TrimSpace(req.SidecarVer)
	if ver == "" {
		ver = "1.22.0"
	}

	node := &model.MeshNode{
		ID:          "mshn_" + uuid.New().String(),
		WorkspaceID: ws,
		Code:        "MSH-" + strings.ToUpper(uuid.New().String()[:6]),
		ServiceName: strings.TrimSpace(req.ServiceName),
		Namespace:   ns,
		Region:      reg,
		Protocol:    proto,
		MTLSMode:    mtls,
		SidecarVer:  ver,
		Healthy:     true,
		Owner:       strings.TrimSpace(req.Owner),
		CreatedAt:   now,
		UpdatedAt:   now,
	}
	if err := s.repo.CreateNode(node); err != nil {
		return nil, err
	}
	return node, nil
}

func (s *meshService) GetNode(id string) (*model.MeshNode, error) {
	return s.repo.GetNodeByID(id)
}

func (s *meshService) ListNodes(filter model.MeshNodeFilter) ([]model.MeshNode, int, error) {
	return s.repo.ListNodes(filter)
}

func (s *meshService) UpdateNode(id string, req model.UpdateMeshNodeRequest) (*model.MeshNode, error) {
	node, err := s.repo.GetNodeByID(id)
	if err != nil {
		return nil, err
	}
	if req.MTLSMode != nil {
		node.MTLSMode = *req.MTLSMode
	}
	if req.SidecarVer != nil {
		node.SidecarVer = strings.TrimSpace(*req.SidecarVer)
	}
	if req.Healthy != nil {
		node.Healthy = *req.Healthy
	}
	if err := s.repo.UpdateNode(node); err != nil {
		return nil, err
	}
	return node, nil
}

func (s *meshService) DeleteNode(id string) error {
	return s.repo.DeleteNode(id)
}

func (s *meshService) AddTrafficRule(req model.CreateTrafficRuleRequest) (*model.MeshTrafficRule, error) {
	if err := req.Validate(); err != nil {
		return nil, err
	}
	node, err := s.repo.GetNodeByID(req.NodeID)
	if err != nil {
		return nil, err
	}
	ws := req.WorkspaceID
	if ws == "" {
		ws = node.WorkspaceID
	}
	prefix := strings.TrimSpace(req.MatchPrefix)
	if prefix == "" {
		prefix = "/"
	}
	weight := req.WeightPct
	if weight <= 0 || weight > 100 {
		weight = 100
	}
	timeout := req.TimeoutMs
	if timeout <= 0 {
		timeout = 5000
	}
	retries := req.RetryAttempts
	if retries < 0 {
		retries = 3
	}

	rule := &model.MeshTrafficRule{
		ID:            "mshr_" + uuid.New().String(),
		WorkspaceID:   ws,
		NodeID:        node.ID,
		Name:          strings.TrimSpace(req.Name),
		MatchPrefix:   prefix,
		TargetSubset:  strings.TrimSpace(req.TargetSubset),
		WeightPct:     weight,
		TimeoutMs:     timeout,
		RetryAttempts: retries,
		Enabled:       true,
		CreatedAt:     time.Now().UTC(),
	}
	if err := s.repo.CreateTrafficRule(rule); err != nil {
		return nil, err
	}
	return rule, nil
}

func (s *meshService) ListTrafficRules(nodeID string) ([]model.MeshTrafficRule, error) {
	return s.repo.ListTrafficRulesByNode(nodeID)
}

func (s *meshService) DeleteTrafficRule(id string) error {
	return s.repo.DeleteTrafficRule(id)
}
