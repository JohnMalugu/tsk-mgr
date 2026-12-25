package service

import (
	"strings"
	"time"

	"github.com/JohnMalugu/tsk-mgr-api/internal/model"
	"github.com/JohnMalugu/tsk-mgr-api/internal/repository"
	"github.com/google/uuid"
)

// EdgeService defines business logic for Edge CDN distributions, cache rules, WAF policies, geo rules, and purge jobs
type EdgeService interface {
	CreateDistribution(req model.CreateEdgeDistributionRequest) (*model.EdgeDistribution, error)
	GetDistribution(id string) (*model.EdgeDistribution, error)
	ListDistributions(filter model.EdgeDistFilter) ([]model.EdgeDistribution, int, error)
	UpdateDistribution(id string, req model.UpdateEdgeDistributionRequest) (*model.EdgeDistribution, error)
	DeleteDistribution(id string) error

	AddCacheRule(req model.CreateEdgeCacheRuleRequest) (*model.EdgeCacheRule, error)
	ListCacheRules(distID string) ([]model.EdgeCacheRule, error)
	DeleteCacheRule(id string) error

	CreateWAFPolicy(req model.CreateEdgeWAFPolicyRequest) (*model.EdgeWAFPolicy, error)
	ListWAFPolicies(workspaceID, distID string) ([]model.EdgeWAFPolicy, error)
	RecordWAFBlock(id string, count int64) (*model.EdgeWAFPolicy, error)
	DeleteWAFPolicy(id string) error

	CreateGeoRule(req model.CreateEdgeGeoRuleRequest) (*model.EdgeGeoRule, error)
	ListGeoRules(distID string) ([]model.EdgeGeoRule, error)
	DeleteGeoRule(id string) error

	SubmitPurge(req model.CreateEdgePurgeRequest) (*model.EdgePurgeJob, error)
	GetPurgeJob(id string) (*model.EdgePurgeJob, error)
	ListPurgeJobs(filter model.EdgePurgeFilter) ([]model.EdgePurgeJob, int, error)
	CompletePurgeJob(id string, status model.EdgePurgeStatus, pops int) (*model.EdgePurgeJob, error)
	DeletePurgeJob(id string) error

	GetAnalytics(workspaceID string) (*model.EdgeAnalytics, error)
}

type edgeService struct {
	repo repository.EdgeRepository
}

// NewEdgeService creates a new EdgeService
func NewEdgeService(repo repository.EdgeRepository) EdgeService {
	return &edgeService{repo: repo}
}

func (s *edgeService) CreateDistribution(req model.CreateEdgeDistributionRequest) (*model.EdgeDistribution, error) {
	if err := req.Validate(); err != nil {
		return nil, err
	}
	now := time.Now().UTC()
	ws := req.WorkspaceID
	if ws == "" {
		ws = "ws_1"
	}
	tls := req.MinTLS
	if tls == "" {
		tls = model.EdgeTLS13
	}
	http3 := true
	if req.HTTP3Enabled != nil {
		http3 = *req.HTTP3Enabled
	}

	d := &model.EdgeDistribution{
		ID:            "edgd_" + uuid.New().String(),
		WorkspaceID:   ws,
		Code:          "EDG-" + strings.ToUpper(uuid.New().String()[:6]),
		Domain:        strings.TrimSpace(req.Domain),
		OriginURL:     strings.TrimSpace(req.OriginURL),
		MinTLS:        tls,
		HTTP3Enabled:  http3,
		CacheHitRatio: req.CacheHitRatio,
		Status:        model.EdgeDistDeployed,
		Owner:         strings.TrimSpace(req.Owner),
		CreatedAt:     now,
		UpdatedAt:     now,
	}
	if err := s.repo.CreateDistribution(d); err != nil {
		return nil, err
	}
	return d, nil
}

func (s *edgeService) GetDistribution(id string) (*model.EdgeDistribution, error) {
	return s.repo.GetDistributionByID(id)
}

func (s *edgeService) ListDistributions(filter model.EdgeDistFilter) ([]model.EdgeDistribution, int, error) {
	return s.repo.ListDistributions(filter)
}

func (s *edgeService) UpdateDistribution(id string, req model.UpdateEdgeDistributionRequest) (*model.EdgeDistribution, error) {
	d, err := s.repo.GetDistributionByID(id)
	if err != nil {
		return nil, err
	}
	if req.MinTLS != nil {
		d.MinTLS = *req.MinTLS
	}
	if req.HTTP3Enabled != nil {
		d.HTTP3Enabled = *req.HTTP3Enabled
	}
	if req.CacheHitRatio != nil {
		d.CacheHitRatio = *req.CacheHitRatio
	}
	if req.Status != nil {
		d.Status = *req.Status
	}
	if err := s.repo.UpdateDistribution(d); err != nil {
		return nil, err
	}
	return d, nil
}

func (s *edgeService) DeleteDistribution(id string) error {
	return s.repo.DeleteDistribution(id)
}

func (s *edgeService) AddCacheRule(req model.CreateEdgeCacheRuleRequest) (*model.EdgeCacheRule, error) {
	if err := req.Validate(); err != nil {
		return nil, err
	}
	d, err := s.repo.GetDistributionByID(req.DistributionID)
	if err != nil {
		return nil, err
	}
	ws := req.WorkspaceID
	if ws == "" {
		ws = d.WorkspaceID
	}
	ttl := req.TTLSeconds
	if ttl <= 0 {
		ttl = 3600
	}
	swr := req.StaleWhileReval
	if swr < 0 {
		swr = 60
	}
	brotli := true
	if req.BrotliEnabled != nil {
		brotli = *req.BrotliEnabled
	}

	rule := &model.EdgeCacheRule{
		ID:              "edgc_" + uuid.New().String(),
		WorkspaceID:     ws,
		DistributionID:  d.ID,
		PathPattern:     strings.TrimSpace(req.PathPattern),
		TTLSeconds:      ttl,
		StaleWhileReval: swr,
		BrotliEnabled:   brotli,
		BypassOnCookie:  req.BypassOnCookie,
		CreatedAt:       time.Now().UTC(),
	}
	if err := s.repo.CreateCacheRule(rule); err != nil {
		return nil, err
	}
	return rule, nil
}

func (s *edgeService) ListCacheRules(distID string) ([]model.EdgeCacheRule, error) {
	return s.repo.ListCacheRulesByDist(distID)
}

func (s *edgeService) DeleteCacheRule(id string) error {
	return s.repo.DeleteCacheRule(id)
}

func (s *edgeService) CreateWAFPolicy(req model.CreateEdgeWAFPolicyRequest) (*model.EdgeWAFPolicy, error) {
	if err := req.Validate(); err != nil {
		return nil, err
	}
	d, err := s.repo.GetDistributionByID(req.DistributionID)
	if err != nil {
		return nil, err
	}
	ws := req.WorkspaceID
	if ws == "" {
		ws = d.WorkspaceID
	}
	act := req.Action
	if act == "" {
		act = model.EdgeWAFBlock
	}
	prio := req.Priority
	if prio <= 0 {
		prio = 100
	}

	p := &model.EdgeWAFPolicy{
		ID:             "edgw_" + uuid.New().String(),
		WorkspaceID:    ws,
		DistributionID: d.ID,
		Name:           strings.TrimSpace(req.Name),
		RuleExpr:       strings.TrimSpace(req.RuleExpr),
		Action:         act,
		Priority:       prio,
		Enabled:        true,
		BlockedCount:   0,
		CreatedAt:      time.Now().UTC(),
	}
	if err := s.repo.CreateWAFPolicy(p); err != nil {
		return nil, err
	}
	return p, nil
}

func (s *edgeService) ListWAFPolicies(workspaceID, distID string) ([]model.EdgeWAFPolicy, error) {
	return s.repo.ListWAFPolicies(workspaceID, distID)
}

func (s *edgeService) RecordWAFBlock(id string, count int64) (*model.EdgeWAFPolicy, error) {
	if count <= 0 {
		count = 1
	}
	if err := s.repo.IncrementWAFBlocks(id, count); err != nil {
		return nil, err
	}
	return s.repo.GetWAFPolicyByID(id)
}

func (s *edgeService) DeleteWAFPolicy(id string) error {
	return s.repo.DeleteWAFPolicy(id)
}

func (s *edgeService) CreateGeoRule(req model.CreateEdgeGeoRuleRequest) (*model.EdgeGeoRule, error) {
	if err := req.Validate(); err != nil {
		return nil, err
	}
	d, err := s.repo.GetDistributionByID(req.DistributionID)
	if err != nil {
		return nil, err
	}
	ws := req.WorkspaceID
	if ws == "" {
		ws = d.WorkspaceID
	}
	mode := strings.TrimSpace(req.Mode)
	if mode == "" {
		mode = "route"
	}

	g := &model.EdgeGeoRule{
		ID:             "edgg_" + uuid.New().String(),
		WorkspaceID:    ws,
		DistributionID: d.ID,
		CountryCodes:   strings.TrimSpace(req.CountryCodes),
		TargetOrigin:   strings.TrimSpace(req.TargetOrigin),
		Mode:           mode,
		CreatedAt:      time.Now().UTC(),
	}
	if err := s.repo.CreateGeoRule(g); err != nil {
		return nil, err
	}
	return g, nil
}

func (s *edgeService) ListGeoRules(distID string) ([]model.EdgeGeoRule, error) {
	return s.repo.ListGeoRulesByDist(distID)
}

func (s *edgeService) DeleteGeoRule(id string) error {
	return s.repo.DeleteGeoRule(id)
}

func (s *edgeService) SubmitPurge(req model.CreateEdgePurgeRequest) (*model.EdgePurgeJob, error) {
	if err := req.Validate(); err != nil {
		return nil, err
	}
	d, err := s.repo.GetDistributionByID(req.DistributionID)
	if err != nil {
		return nil, err
	}
	ws := req.WorkspaceID
	if ws == "" {
		ws = d.WorkspaceID
	}
	reqBy := strings.TrimSpace(req.RequestedBy)
	if reqBy == "" {
		reqBy = "edge-ops"
	}

	j := &model.EdgePurgeJob{
		ID:              "edgp_" + uuid.New().String(),
		WorkspaceID:     ws,
		DistributionID:  d.ID,
		PurgePaths:      strings.TrimSpace(req.PurgePaths),
		RequestedBy:     reqBy,
		Status:          model.EdgePurgePending,
		PoPsInvalidated: 0,
		CreatedAt:       time.Now().UTC(),
	}
	if err := s.repo.CreatePurgeJob(j); err != nil {
		return nil, err
	}
	return j, nil
}

func (s *edgeService) GetPurgeJob(id string) (*model.EdgePurgeJob, error) {
	return s.repo.GetPurgeJobByID(id)
}

func (s *edgeService) ListPurgeJobs(filter model.EdgePurgeFilter) ([]model.EdgePurgeJob, int, error) {
	return s.repo.ListPurgeJobs(filter)
}

func (s *edgeService) CompletePurgeJob(id string, status model.EdgePurgeStatus, pops int) (*model.EdgePurgeJob, error) {
	if status == "" {
		status = model.EdgePurgeCompleted
	}
	if pops <= 0 {
		pops = 120
	}
	if err := s.repo.CompletePurgeJob(id, status, pops, time.Now().UTC()); err != nil {
		return nil, err
	}
	return s.repo.GetPurgeJobByID(id)
}

func (s *edgeService) DeletePurgeJob(id string) error {
	return s.repo.DeletePurgeJob(id)
}

func (s *edgeService) GetAnalytics(workspaceID string) (*model.EdgeAnalytics, error) {
	if strings.TrimSpace(workspaceID) == "" {
		workspaceID = "ws_1"
	}
	return s.repo.GetEdgeAnalytics(workspaceID)
}
