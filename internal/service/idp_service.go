package service

import (
	"strings"
	"time"

	"github.com/JohnMalugu/tsk-mgr-api/internal/model"
	"github.com/JohnMalugu/tsk-mgr-api/internal/repository"
	"github.com/google/uuid"
)

// IDPService defines business logic for the Internal Developer Portal
type IDPService interface {
	CreateComponent(req model.CreateSoftwareComponentRequest) (*model.SoftwareComponent, error)
	GetComponent(id string) (*model.SoftwareComponent, error)
	ListComponents(filter model.SoftwareComponentFilter) ([]model.SoftwareComponent, int, error)
	UpdateComponent(id string, req model.UpdateSoftwareComponentRequest) (*model.SoftwareComponent, error)
	DeleteComponent(id string) error

	CreateTemplate(req model.CreateGoldenTemplateRequest) (*model.GoldenTemplate, error)
	GetTemplate(id string) (*model.GoldenTemplate, error)
	ListTemplates(filter model.GoldenTemplateFilter) ([]model.GoldenTemplate, int, error)
	DeleteTemplate(id string) error

	CreateScaffoldRun(req model.CreateScaffoldRunRequest) (*model.ScaffoldRun, error)
	GetScaffoldRun(id string) (*model.ScaffoldRun, error)
	ListScaffoldRuns(filter model.ScaffoldRunFilter) ([]model.ScaffoldRun, int, error)
	CompleteScaffoldRun(id string, req model.CompleteScaffoldRunRequest) (*model.ScaffoldRun, error)
	DeleteScaffoldRun(id string) error

	CreateTechDoc(req model.CreateTechDocSiteRequest) (*model.TechDocSite, error)
	GetTechDoc(id string) (*model.TechDocSite, error)
	ListTechDocs(filter model.TechDocSiteFilter) ([]model.TechDocSite, int, error)
	PublishTechDoc(id string, req model.PublishTechDocRequest) (*model.TechDocSite, error)
	DeleteTechDoc(id string) error

	RecordScorecardCheck(req model.CreateScorecardCheckRequest) (*model.ScorecardCheck, error)
	ListScorecardChecks(filter model.ScorecardCheckFilter) ([]model.ScorecardCheck, int, error)
	DeleteScorecardCheck(id string) error

	GetAnalytics(workspaceID string) (*model.IDPAnalytics, error)
}

type idpService struct {
	repo repository.IDPRepository
}

// NewIDPService creates a new IDPService
func NewIDPService(repo repository.IDPRepository) IDPService {
	return &idpService{repo: repo}
}

func (s *idpService) CreateComponent(req model.CreateSoftwareComponentRequest) (*model.SoftwareComponent, error) {
	if err := req.Validate(); err != nil {
		return nil, err
	}
	now := time.Now().UTC()
	ws := req.WorkspaceID
	if ws == "" {
		ws = "ws_1"
	}
	ct := req.ComponentType
	if ct == "" {
		ct = model.IDPCompMicroservice
	}
	lc := req.Lifecycle
	if lc == "" {
		lc = model.IDPLifecycleProduction
	}
	tier := strings.TrimSpace(req.Tier)
	if tier == "" {
		tier = "tier_2"
	}

	c := &model.SoftwareComponent{
		ID:            "cmp_" + uuid.New().String(),
		WorkspaceID:   ws,
		Code:          "CMP-" + strings.ToUpper(uuid.New().String()[:6]),
		Name:          strings.TrimSpace(req.Name),
		Description:   req.Description,
		ComponentType: ct,
		Lifecycle:     lc,
		Tier:          tier,
		OwnerTeam:     strings.TrimSpace(req.OwnerTeam),
		RepoURL:       req.RepoURL,
		Language:      req.Language,
		MaturityScore: 0,
		CreatedAt:     now,
		UpdatedAt:     now,
	}

	if err := s.repo.CreateComponent(c); err != nil {
		return nil, err
	}
	return c, nil
}

func (s *idpService) GetComponent(id string) (*model.SoftwareComponent, error) {
	return s.repo.GetComponentByID(id)
}

func (s *idpService) ListComponents(filter model.SoftwareComponentFilter) ([]model.SoftwareComponent, int, error) {
	return s.repo.ListComponents(filter)
}

func (s *idpService) UpdateComponent(id string, req model.UpdateSoftwareComponentRequest) (*model.SoftwareComponent, error) {
	c, err := s.repo.GetComponentByID(id)
	if err != nil {
		return nil, err
	}
	if req.Description != nil {
		c.Description = *req.Description
	}
	if req.Lifecycle != nil {
		c.Lifecycle = *req.Lifecycle
	}
	if req.Tier != nil {
		c.Tier = strings.TrimSpace(*req.Tier)
	}
	if req.OwnerTeam != nil {
		c.OwnerTeam = strings.TrimSpace(*req.OwnerTeam)
	}
	if req.RepoURL != nil {
		c.RepoURL = *req.RepoURL
	}
	if err := s.repo.UpdateComponent(c); err != nil {
		return nil, err
	}
	return c, nil
}

func (s *idpService) DeleteComponent(id string) error {
	return s.repo.DeleteComponent(id)
}

func (s *idpService) CreateTemplate(req model.CreateGoldenTemplateRequest) (*model.GoldenTemplate, error) {
	if err := req.Validate(); err != nil {
		return nil, err
	}
	now := time.Now().UTC()
	ws := req.WorkspaceID
	if ws == "" {
		ws = "ws_1"
	}
	cat := strings.TrimSpace(req.Category)
	if cat == "" {
		cat = "backend_service"
	}
	ver := strings.TrimSpace(req.Version)
	if ver == "" {
		ver = "1.0.0"
	}
	st := req.Status
	if st == "" {
		st = model.TemplateStatusPublished
	}

	t := &model.GoldenTemplate{
		ID:             "tpl_" + uuid.New().String(),
		WorkspaceID:    ws,
		Code:           "TPL-" + strings.ToUpper(uuid.New().String()[:6]),
		Name:           strings.TrimSpace(req.Name),
		Category:       cat,
		TechStack:      strings.TrimSpace(req.TechStack),
		Version:        ver,
		UsageCount:     0,
		Status:         st,
		MaintainerTeam: req.MaintainerTeam,
		CreatedAt:      now,
		UpdatedAt:      now,
	}

	if err := s.repo.CreateTemplate(t); err != nil {
		return nil, err
	}
	return t, nil
}

func (s *idpService) GetTemplate(id string) (*model.GoldenTemplate, error) {
	return s.repo.GetTemplateByID(id)
}

func (s *idpService) ListTemplates(filter model.GoldenTemplateFilter) ([]model.GoldenTemplate, int, error) {
	return s.repo.ListTemplates(filter)
}

func (s *idpService) DeleteTemplate(id string) error {
	return s.repo.DeleteTemplate(id)
}

func (s *idpService) CreateScaffoldRun(req model.CreateScaffoldRunRequest) (*model.ScaffoldRun, error) {
	if err := req.Validate(); err != nil {
		return nil, err
	}
	tpl, err := s.repo.GetTemplateByID(req.TemplateID)
	if err != nil {
		return nil, err
	}
	now := time.Now().UTC()
	ws := req.WorkspaceID
	if ws == "" {
		ws = tpl.WorkspaceID
	}

	run := &model.ScaffoldRun{
		ID:            "run_" + uuid.New().String(),
		WorkspaceID:   ws,
		TemplateID:    tpl.ID,
		ComponentName: strings.TrimSpace(req.ComponentName),
		RequestedBy:   req.RequestedBy,
		TargetRepo:    req.TargetRepo,
		Status:        model.ScaffoldRunning,
		CreatedAt:     now,
		UpdatedAt:     now,
	}

	if err := s.repo.CreateScaffoldRun(run); err != nil {
		return nil, err
	}
	_ = s.repo.IncrementTemplateUsage(tpl.ID)
	return run, nil
}

func (s *idpService) GetScaffoldRun(id string) (*model.ScaffoldRun, error) {
	return s.repo.GetScaffoldRunByID(id)
}

func (s *idpService) ListScaffoldRuns(filter model.ScaffoldRunFilter) ([]model.ScaffoldRun, int, error) {
	return s.repo.ListScaffoldRuns(filter)
}

func (s *idpService) CompleteScaffoldRun(id string, req model.CompleteScaffoldRunRequest) (*model.ScaffoldRun, error) {
	run, err := s.repo.GetScaffoldRunByID(id)
	if err != nil {
		return nil, err
	}
	now := time.Now().UTC()
	st := req.Status
	if st == "" {
		st = model.ScaffoldSucceeded
	}
	run.Status = st
	run.DurationSeconds = req.DurationSeconds
	if strings.TrimSpace(req.TargetRepo) != "" {
		run.TargetRepo = strings.TrimSpace(req.TargetRepo)
	}
	run.CompletedAt = &now

	if err := s.repo.UpdateScaffoldRun(run); err != nil {
		return nil, err
	}
	return run, nil
}

func (s *idpService) DeleteScaffoldRun(id string) error {
	return s.repo.DeleteScaffoldRun(id)
}

func (s *idpService) CreateTechDoc(req model.CreateTechDocSiteRequest) (*model.TechDocSite, error) {
	if err := req.Validate(); err != nil {
		return nil, err
	}
	comp, err := s.repo.GetComponentByID(req.ComponentID)
	if err != nil {
		return nil, err
	}
	now := time.Now().UTC()
	ws := req.WorkspaceID
	if ws == "" {
		ws = comp.WorkspaceID
	}
	repoPath := strings.TrimSpace(req.RepoPath)
	if repoPath == "" {
		repoPath = "docs/"
	}

	doc := &model.TechDocSite{
		ID:              "doc_" + uuid.New().String(),
		WorkspaceID:     ws,
		ComponentID:     comp.ID,
		Title:           strings.TrimSpace(req.Title),
		RepoPath:        repoPath,
		CoveragePct:     req.CoveragePct,
		Status:          model.TechDocFresh,
		LastPublishedAt: &now,
		CreatedAt:       now,
		UpdatedAt:       now,
	}

	if err := s.repo.CreateTechDoc(doc); err != nil {
		return nil, err
	}
	return doc, nil
}

func (s *idpService) GetTechDoc(id string) (*model.TechDocSite, error) {
	return s.repo.GetTechDocByID(id)
}

func (s *idpService) ListTechDocs(filter model.TechDocSiteFilter) ([]model.TechDocSite, int, error) {
	return s.repo.ListTechDocs(filter)
}

func (s *idpService) PublishTechDoc(id string, req model.PublishTechDocRequest) (*model.TechDocSite, error) {
	doc, err := s.repo.GetTechDocByID(id)
	if err != nil {
		return nil, err
	}
	now := time.Now().UTC()
	if req.CoveragePct >= 0 && req.CoveragePct <= 100 {
		doc.CoveragePct = req.CoveragePct
	}
	doc.Status = model.TechDocFresh
	doc.LastPublishedAt = &now
	if err := s.repo.UpdateTechDoc(doc); err != nil {
		return nil, err
	}
	return doc, nil
}

func (s *idpService) DeleteTechDoc(id string) error {
	return s.repo.DeleteTechDoc(id)
}

func (s *idpService) recalculateComponentMaturity(componentID string) {
	avg, err := s.repo.GetComponentAvgScorecardScore(componentID)
	if err == nil {
		_ = s.repo.UpdateComponentMaturity(componentID, avg)
	}
}

func (s *idpService) RecordScorecardCheck(req model.CreateScorecardCheckRequest) (*model.ScorecardCheck, error) {
	if err := req.Validate(); err != nil {
		return nil, err
	}
	comp, err := s.repo.GetComponentByID(req.ComponentID)
	if err != nil {
		return nil, err
	}
	ws := req.WorkspaceID
	if ws == "" {
		ws = comp.WorkspaceID
	}
	cat := req.Category
	if cat == "" {
		cat = model.ScorecardReliability
	}

	status := model.ScorecardPass
	if req.Score < 50 {
		status = model.ScorecardFail
	} else if req.Score < 80 {
		status = model.ScorecardWarn
	}

	sc := &model.ScorecardCheck{
		ID:          "chk_" + uuid.New().String(),
		WorkspaceID: ws,
		ComponentID: comp.ID,
		Category:    cat,
		CheckName:   strings.TrimSpace(req.CheckName),
		Score:       req.Score,
		Status:      status,
		Details:     req.Details,
		EvaluatedAt: time.Now().UTC(),
	}

	if err := s.repo.CreateScorecardCheck(sc); err != nil {
		return nil, err
	}
	s.recalculateComponentMaturity(comp.ID)
	return sc, nil
}

func (s *idpService) ListScorecardChecks(filter model.ScorecardCheckFilter) ([]model.ScorecardCheck, int, error) {
	return s.repo.ListScorecardChecks(filter)
}

func (s *idpService) DeleteScorecardCheck(id string) error {
	return s.repo.DeleteScorecardCheck(id)
}

func (s *idpService) GetAnalytics(workspaceID string) (*model.IDPAnalytics, error) {
	if workspaceID == "" {
		workspaceID = "ws_1"
	}
	return s.repo.GetIDPAnalytics(workspaceID)
}
