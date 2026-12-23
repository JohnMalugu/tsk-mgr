package service

import (
	"fmt"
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

	IssueCert(req model.IssueMTLSCertRequest) (*model.MeshMTLSCert, error)
	ListCerts(filter model.MeshCertFilter) ([]model.MeshMTLSCert, int, error)
	RotateCert(id string) (*model.MeshMTLSCert, error)
	DeleteCert(id string) error

	CreateCircuitBreaker(req model.CreateCircuitBreakerRequest) (*model.MeshCircuitBreaker, error)
	ListCircuitBreakers(workspaceID, nodeID string) ([]model.MeshCircuitBreaker, error)
	TripCircuitBreaker(id string) (*model.MeshCircuitBreaker, error)
	ResetCircuitBreaker(id string) (*model.MeshCircuitBreaker, error)
	DeleteCircuitBreaker(id string) error

	StartCanary(req model.CreateCanaryRolloutRequest) (*model.MeshCanaryRollout, error)
	GetCanary(id string) (*model.MeshCanaryRollout, error)
	ListCanaries(filter model.MeshCanaryFilter) ([]model.MeshCanaryRollout, int, error)
	AdvanceCanary(id string, req model.AdvanceCanaryRequest) (*model.MeshCanaryRollout, error)
	DeleteCanary(id string) error

	GetAnalytics(workspaceID string) (*model.MeshAnalytics, error)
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

func (s *meshService) IssueCert(req model.IssueMTLSCertRequest) (*model.MeshMTLSCert, error) {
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
	spiffe := strings.TrimSpace(req.SPIFFEID)
	if spiffe == "" {
		spiffe = fmt.Sprintf("spiffe://cluster.local/ns/%s/sa/%s", node.Namespace, node.ServiceName)
	}
	issuer := strings.TrimSpace(req.Issuer)
	if issuer == "" {
		issuer = "mesh-root-ca"
	}
	ttl := req.TTLHours
	if ttl <= 0 {
		ttl = 24
	}
	now := time.Now().UTC()

	cert := &model.MeshMTLSCert{
		ID:           "mshc_" + uuid.New().String(),
		WorkspaceID:  ws,
		NodeID:       node.ID,
		SPIFFEID:     spiffe,
		SerialNumber: strings.ToUpper(strings.ReplaceAll(uuid.New().String(), "-", "")[:16]),
		Issuer:       issuer,
		Status:       model.MeshCertActive,
		IssuedAt:     now,
		ExpiresAt:    now.Add(time.Duration(ttl) * time.Hour),
	}
	if err := s.repo.CreateCert(cert); err != nil {
		return nil, err
	}
	return cert, nil
}

func (s *meshService) ListCerts(filter model.MeshCertFilter) ([]model.MeshMTLSCert, int, error) {
	return s.repo.ListCerts(filter)
}

func (s *meshService) RotateCert(id string) (*model.MeshMTLSCert, error) {
	oldCert, err := s.repo.GetCertByID(id)
	if err != nil {
		return nil, err
	}
	now := time.Now().UTC()
	if err := s.repo.MarkCertRotated(oldCert.ID, now); err != nil {
		return nil, err
	}
	newCert := &model.MeshMTLSCert{
		ID:           "mshc_" + uuid.New().String(),
		WorkspaceID:  oldCert.WorkspaceID,
		NodeID:       oldCert.NodeID,
		SPIFFEID:     oldCert.SPIFFEID,
		SerialNumber: strings.ToUpper(strings.ReplaceAll(uuid.New().String(), "-", "")[:16]),
		Issuer:       oldCert.Issuer,
		Status:       model.MeshCertActive,
		IssuedAt:     now,
		ExpiresAt:    now.Add(24 * time.Hour),
	}
	if err := s.repo.CreateCert(newCert); err != nil {
		return nil, err
	}
	return newCert, nil
}

func (s *meshService) DeleteCert(id string) error {
	return s.repo.DeleteCert(id)
}

func (s *meshService) CreateCircuitBreaker(req model.CreateCircuitBreakerRequest) (*model.MeshCircuitBreaker, error) {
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
	maxConn := req.MaxConnections
	if maxConn <= 0 {
		maxConn = 100
	}
	maxPend := req.MaxPendingRequests
	if maxPend <= 0 {
		maxPend = 50
	}
	lim5xx := req.Consecutive5xxLimit
	if lim5xx <= 0 {
		lim5xx = 5
	}
	now := time.Now().UTC()

	cb := &model.MeshCircuitBreaker{
		ID:                  "mshb_" + uuid.New().String(),
		WorkspaceID:         ws,
		NodeID:              node.ID,
		MaxConnections:      maxConn,
		MaxPendingRequests:  maxPend,
		Consecutive5xxLimit: lim5xx,
		State:               model.CircuitClosed,
		TripCount:           0,
		CreatedAt:           now,
		UpdatedAt:           now,
	}
	if err := s.repo.CreateCircuitBreaker(cb); err != nil {
		return nil, err
	}
	return cb, nil
}

func (s *meshService) ListCircuitBreakers(workspaceID, nodeID string) ([]model.MeshCircuitBreaker, error) {
	return s.repo.ListCircuitBreakers(workspaceID, nodeID)
}

func (s *meshService) TripCircuitBreaker(id string) (*model.MeshCircuitBreaker, error) {
	now := time.Now().UTC()
	if err := s.repo.UpdateCircuitBreakerState(id, model.CircuitOpen, 1, &now); err != nil {
		return nil, err
	}
	return s.repo.GetCircuitBreakerByID(id)
}

func (s *meshService) ResetCircuitBreaker(id string) (*model.MeshCircuitBreaker, error) {
	if err := s.repo.UpdateCircuitBreakerState(id, model.CircuitClosed, 0, nil); err != nil {
		return nil, err
	}
	return s.repo.GetCircuitBreakerByID(id)
}

func (s *meshService) DeleteCircuitBreaker(id string) error {
	return s.repo.DeleteCircuitBreaker(id)
}

func (s *meshService) StartCanary(req model.CreateCanaryRolloutRequest) (*model.MeshCanaryRollout, error) {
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
	baseVer := strings.TrimSpace(req.BaselineVersion)
	if baseVer == "" {
		baseVer = "v1.0.0"
	}
	weight := req.CanaryWeightPct
	if weight <= 0 || weight > 100 {
		weight = 10
	}

	c := &model.MeshCanaryRollout{
		ID:              "mshk_" + uuid.New().String(),
		WorkspaceID:     ws,
		NodeID:          node.ID,
		BaselineVersion: baseVer,
		CanaryVersion:   strings.TrimSpace(req.CanaryVersion),
		CanaryWeightPct: weight,
		ErrorRatePct:    0,
		Status:          model.CanaryProgressing,
		StartedAt:       time.Now().UTC(),
	}
	if err := s.repo.CreateCanary(c); err != nil {
		return nil, err
	}
	return c, nil
}

func (s *meshService) GetCanary(id string) (*model.MeshCanaryRollout, error) {
	return s.repo.GetCanaryByID(id)
}

func (s *meshService) ListCanaries(filter model.MeshCanaryFilter) ([]model.MeshCanaryRollout, int, error) {
	return s.repo.ListCanaries(filter)
}

func (s *meshService) AdvanceCanary(id string, req model.AdvanceCanaryRequest) (*model.MeshCanaryRollout, error) {
	c, err := s.repo.GetCanaryByID(id)
	if err != nil {
		return nil, err
	}
	c.ErrorRatePct = req.ErrorRatePct
	if req.CanaryWeightPct >= 0 && req.CanaryWeightPct <= 100 {
		c.CanaryWeightPct = req.CanaryWeightPct
	}
	if req.Status != "" {
		c.Status = req.Status
	} else if c.CanaryWeightPct >= 100 {
		c.Status = model.CanaryPromoted
	}
	if c.Status == model.CanaryPromoted || c.Status == model.CanaryRolledBack {
		now := time.Now().UTC()
		c.CompletedAt = &now
	}
	if err := s.repo.UpdateCanary(c); err != nil {
		return nil, err
	}
	return c, nil
}

func (s *meshService) DeleteCanary(id string) error {
	return s.repo.DeleteCanary(id)
}

func (s *meshService) GetAnalytics(workspaceID string) (*model.MeshAnalytics, error) {
	if strings.TrimSpace(workspaceID) == "" {
		workspaceID = "ws_1"
	}
	return s.repo.GetMeshAnalytics(workspaceID)
}
