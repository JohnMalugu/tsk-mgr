package service

import (
	"strings"
	"time"

	"github.com/JohnMalugu/tsk-mgr-api/internal/model"
	"github.com/JohnMalugu/tsk-mgr-api/internal/repository"
	"github.com/google/uuid"
)

// SearchService defines business logic for distributed search indices, aliases, synonyms, reindex jobs, and query profiles
type SearchService interface {
	CreateIndex(req model.CreateSearchIndexRequest) (*model.SearchIndex, error)
	GetIndex(id string) (*model.SearchIndex, error)
	ListIndices(filter model.SearchIndexFilter) ([]model.SearchIndex, int, error)
	UpdateIndex(id string, req model.UpdateSearchIndexRequest) (*model.SearchIndex, error)
	DeleteIndex(id string) error

	CreateAlias(req model.CreateSearchAliasRequest) (*model.SearchAlias, error)
	ListAliases(workspaceID, indexID string) ([]model.SearchAlias, error)
	SwapAlias(id string, targetIndexID string) (*model.SearchAlias, error)
	DeleteAlias(id string) error

	AddSynonym(req model.CreateSearchSynonymRequest) (*model.SearchSynonym, error)
	ListSynonyms(indexID string) ([]model.SearchSynonym, error)
	DeleteSynonym(id string) error

	StartReindex(req model.StartReindexJobRequest) (*model.SearchReindexJob, error)
	GetReindexJob(id string) (*model.SearchReindexJob, error)
	ListReindexJobs(filter model.SearchReindexFilter) ([]model.SearchReindexJob, int, error)
	CompleteReindex(id string, req model.CompleteReindexJobRequest) (*model.SearchReindexJob, error)
	DeleteReindexJob(id string) error

	RecordQueryProfile(req model.RecordQueryProfileRequest) (*model.SearchQueryProfile, error)
	ListQueryProfiles(filter model.SearchQueryProfileFilter) ([]model.SearchQueryProfile, int, error)
	DeleteQueryProfile(id string) error

	GetAnalytics(workspaceID string) (*model.SearchAnalytics, error)
}

type searchService struct {
	repo repository.SearchRepository
}

// NewSearchService creates a new SearchService
func NewSearchService(repo repository.SearchRepository) SearchService {
	return &searchService{repo: repo}
}

func (s *searchService) CreateIndex(req model.CreateSearchIndexRequest) (*model.SearchIndex, error) {
	if err := req.Validate(); err != nil {
		return nil, err
	}
	now := time.Now().UTC()
	ws := req.WorkspaceID
	if ws == "" {
		ws = "ws_1"
	}
	engine := req.Engine
	if engine == "" {
		engine = model.SearchEngineOpenSearch
	}
	shards := req.PrimaryShards
	if shards <= 0 {
		shards = 5
	}
	replicas := req.Replicas
	if replicas < 0 {
		replicas = 1
	}
	status := req.Status
	if status == "" {
		status = model.SearchIndexGreen
	}

	idx := &model.SearchIndex{
		ID:            "srci_" + uuid.New().String(),
		WorkspaceID:   ws,
		Code:          "SRC-" + strings.ToUpper(uuid.New().String()[:6]),
		Name:          strings.TrimSpace(req.Name),
		Engine:        engine,
		PrimaryShards: shards,
		Replicas:      replicas,
		DocCount:      req.DocCount,
		SizeMB:        req.SizeMB,
		Status:        status,
		Owner:         strings.TrimSpace(req.Owner),
		CreatedAt:     now,
		UpdatedAt:     now,
	}
	if err := s.repo.CreateIndex(idx); err != nil {
		return nil, err
	}
	return idx, nil
}

func (s *searchService) GetIndex(id string) (*model.SearchIndex, error) {
	return s.repo.GetIndexByID(id)
}

func (s *searchService) ListIndices(filter model.SearchIndexFilter) ([]model.SearchIndex, int, error) {
	return s.repo.ListIndices(filter)
}

func (s *searchService) UpdateIndex(id string, req model.UpdateSearchIndexRequest) (*model.SearchIndex, error) {
	idx, err := s.repo.GetIndexByID(id)
	if err != nil {
		return nil, err
	}
	if req.Replicas != nil && *req.Replicas >= 0 {
		idx.Replicas = *req.Replicas
	}
	if req.DocCount != nil && *req.DocCount >= 0 {
		idx.DocCount = *req.DocCount
	}
	if req.SizeMB != nil && *req.SizeMB >= 0 {
		idx.SizeMB = *req.SizeMB
	}
	if req.Status != nil {
		idx.Status = *req.Status
	}
	if err := s.repo.UpdateIndex(idx); err != nil {
		return nil, err
	}
	return idx, nil
}

func (s *searchService) DeleteIndex(id string) error {
	return s.repo.DeleteIndex(id)
}

func (s *searchService) CreateAlias(req model.CreateSearchAliasRequest) (*model.SearchAlias, error) {
	if err := req.Validate(); err != nil {
		return nil, err
	}
	idx, err := s.repo.GetIndexByID(req.IndexID)
	if err != nil {
		return nil, err
	}
	ws := req.WorkspaceID
	if ws == "" {
		ws = idx.WorkspaceID
	}
	now := time.Now().UTC()

	a := &model.SearchAlias{
		ID:          "srca_" + uuid.New().String(),
		WorkspaceID: ws,
		IndexID:     idx.ID,
		AliasName:   strings.TrimSpace(req.AliasName),
		IsWriteIdx:  req.IsWriteIdx,
		FilterJSON:  strings.TrimSpace(req.FilterJSON),
		CreatedAt:   now,
		UpdatedAt:   now,
	}
	if err := s.repo.CreateAlias(a); err != nil {
		return nil, err
	}
	return a, nil
}

func (s *searchService) ListAliases(workspaceID, indexID string) ([]model.SearchAlias, error) {
	return s.repo.ListAliases(workspaceID, indexID)
}

func (s *searchService) SwapAlias(id string, targetIndexID string) (*model.SearchAlias, error) {
	if _, err := s.repo.GetIndexByID(targetIndexID); err != nil {
		return nil, err
	}
	if err := s.repo.SwapAliasTarget(id, targetIndexID); err != nil {
		return nil, err
	}
	return s.repo.GetAliasByID(id)
}

func (s *searchService) DeleteAlias(id string) error {
	return s.repo.DeleteAlias(id)
}

func (s *searchService) AddSynonym(req model.CreateSearchSynonymRequest) (*model.SearchSynonym, error) {
	if err := req.Validate(); err != nil {
		return nil, err
	}
	idx, err := s.repo.GetIndexByID(req.IndexID)
	if err != nil {
		return nil, err
	}
	ws := req.WorkspaceID
	if ws == "" {
		ws = idx.WorkspaceID
	}
	ruleType := strings.TrimSpace(req.RuleType)
	if ruleType == "" {
		ruleType = "equivalent"
	}

	syn := &model.SearchSynonym{
		ID:          "srcs_" + uuid.New().String(),
		WorkspaceID: ws,
		IndexID:     idx.ID,
		SourceTerm:  strings.TrimSpace(req.SourceTerm),
		Synonyms:    strings.TrimSpace(req.Synonyms),
		RuleType:    ruleType,
		Enabled:     true,
		CreatedAt:   time.Now().UTC(),
	}
	if err := s.repo.CreateSynonym(syn); err != nil {
		return nil, err
	}
	return syn, nil
}

func (s *searchService) ListSynonyms(indexID string) ([]model.SearchSynonym, error) {
	return s.repo.ListSynonymsByIndex(indexID)
}

func (s *searchService) DeleteSynonym(id string) error {
	return s.repo.DeleteSynonym(id)
}

func (s *searchService) StartReindex(req model.StartReindexJobRequest) (*model.SearchReindexJob, error) {
	if err := req.Validate(); err != nil {
		return nil, err
	}
	src, err := s.repo.GetIndexByID(req.SourceIndexID)
	if err != nil {
		return nil, err
	}
	dst, err := s.repo.GetIndexByID(req.TargetIndexID)
	if err != nil {
		return nil, err
	}
	ws := req.WorkspaceID
	if ws == "" {
		ws = src.WorkspaceID
	}
	reqBy := strings.TrimSpace(req.RequestedBy)
	if reqBy == "" {
		reqBy = "search-ops"
	}

	j := &model.SearchReindexJob{
		ID:            "srcr_" + uuid.New().String(),
		WorkspaceID:   ws,
		SourceIndexID: src.ID,
		TargetIndexID: dst.ID,
		Status:        model.ReindexStatusRunning,
		RequestedBy:   reqBy,
		StartedAt:     time.Now().UTC(),
	}
	if err := s.repo.CreateReindexJob(j); err != nil {
		return nil, err
	}
	return j, nil
}

func (s *searchService) GetReindexJob(id string) (*model.SearchReindexJob, error) {
	return s.repo.GetReindexJobByID(id)
}

func (s *searchService) ListReindexJobs(filter model.SearchReindexFilter) ([]model.SearchReindexJob, int, error) {
	return s.repo.ListReindexJobs(filter)
}

func (s *searchService) CompleteReindex(id string, req model.CompleteReindexJobRequest) (*model.SearchReindexJob, error) {
	j, err := s.repo.GetReindexJobByID(id)
	if err != nil {
		return nil, err
	}
	now := time.Now().UTC()
	st := req.Status
	if st == "" {
		st = model.ReindexStatusCompleted
	}
	j.Status = st
	j.DocsMigrated = req.DocsMigrated
	j.DurationSeconds = req.DurationSeconds
	j.ErrorMessage = strings.TrimSpace(req.ErrorMessage)
	j.CompletedAt = &now
	if err := s.repo.UpdateReindexJob(j); err != nil {
		return nil, err
	}
	if st == model.ReindexStatusCompleted && req.DocsMigrated > 0 {
		if dst, err := s.repo.GetIndexByID(j.TargetIndexID); err == nil {
			dst.DocCount = req.DocsMigrated
			_ = s.repo.UpdateIndex(dst)
		}
	}
	return j, nil
}

func (s *searchService) DeleteReindexJob(id string) error {
	return s.repo.DeleteReindexJob(id)
}

func (s *searchService) RecordQueryProfile(req model.RecordQueryProfileRequest) (*model.SearchQueryProfile, error) {
	if err := req.Validate(); err != nil {
		return nil, err
	}
	idx, err := s.repo.GetIndexByID(req.IndexID)
	if err != nil {
		return nil, err
	}
	ws := req.WorkspaceID
	if ws == "" {
		ws = idx.WorkspaceID
	}

	p := &model.SearchQueryProfile{
		ID:             "srcp_" + uuid.New().String(),
		WorkspaceID:    ws,
		IndexID:        idx.ID,
		QueryPattern:   strings.TrimSpace(req.QueryPattern),
		AvgLatencyMs:   req.AvgLatencyMs,
		P95LatencyMs:   req.P95LatencyMs,
		ZeroResultRate: req.ZeroResultRate,
		ClickThruRate:  req.ClickThruRate,
		SampleCount:    req.SampleCount,
		RecordedAt:     time.Now().UTC(),
	}
	if err := s.repo.CreateQueryProfile(p); err != nil {
		return nil, err
	}
	return p, nil
}

func (s *searchService) ListQueryProfiles(filter model.SearchQueryProfileFilter) ([]model.SearchQueryProfile, int, error) {
	return s.repo.ListQueryProfiles(filter)
}

func (s *searchService) DeleteQueryProfile(id string) error {
	return s.repo.DeleteQueryProfile(id)
}

func (s *searchService) GetAnalytics(workspaceID string) (*model.SearchAnalytics, error) {
	if strings.TrimSpace(workspaceID) == "" {
		workspaceID = "ws_1"
	}
	return s.repo.GetSearchAnalytics(workspaceID)
}
