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
	ErrDataAssetNotFound      = repository.ErrDataAssetNotFound
	ErrDataAssetCodeConflict  = repository.ErrDataAssetCodeConflict
	ErrDataPolicyNotFound     = repository.ErrDataPolicyNotFound
	ErrDataPolicyCodeConflict = repository.ErrDataPolicyCodeConflict
	ErrDSARNotFound           = repository.ErrDSARNotFound
	ErrAIModelNotFound        = repository.ErrAIModelNotFound
	ErrAIModelCodeConflict    = repository.ErrAIModelCodeConflict
	ErrDQIncidentNotFound     = repository.ErrDQIncidentNotFound
)

// DataGovService defines business logic for Enterprise Data Governance, Privacy & AI Compliance
type DataGovService interface {
	// Data Assets
	CreateAsset(ctx context.Context, workspaceID string, req model.CreateDataAssetRequest) (*model.DataAsset, error)
	GetAssetByID(ctx context.Context, id string) (*model.DataAsset, error)
	UpdateAsset(ctx context.Context, id string, req model.UpdateDataAssetRequest) (*model.DataAsset, error)
	DeleteAsset(ctx context.Context, id string) error
	ListAssets(ctx context.Context, filter model.DataAssetFilter) ([]model.DataAsset, int, error)

	// Data Policies
	CreatePolicy(ctx context.Context, workspaceID string, req model.CreateDataPolicyRequest) (*model.DataPolicy, error)
	GetPolicyByID(ctx context.Context, id string) (*model.DataPolicy, error)
	UpdatePolicy(ctx context.Context, id string, req model.UpdateDataPolicyRequest) (*model.DataPolicy, error)
	DeletePolicy(ctx context.Context, id string) error
	ListPolicies(ctx context.Context, filter model.DataPolicyFilter) ([]model.DataPolicy, int, error)

	// DSARs
	CreateDSAR(ctx context.Context, workspaceID string, req model.CreateDSARRequest) (*model.DataSubjectRequest, error)
	GetDSARByID(ctx context.Context, id string) (*model.DataSubjectRequest, error)
	CompleteDSAR(ctx context.Context, id string) (*model.DataSubjectRequest, error)
	DeleteDSAR(ctx context.Context, id string) error
	ListDSARs(ctx context.Context, filter model.DSARFilter) ([]model.DataSubjectRequest, int, error)

	// AI Models
	CreateAIModel(ctx context.Context, workspaceID string, req model.CreateAIModelRequest) (*model.AIModelRecord, error)
	GetAIModelByID(ctx context.Context, id string) (*model.AIModelRecord, error)
	UpdateAIModel(ctx context.Context, id string, req model.UpdateAIModelRequest) (*model.AIModelRecord, error)
	DeleteAIModel(ctx context.Context, id string) error
	ListAIModels(ctx context.Context, filter model.AIModelFilter) ([]model.AIModelRecord, int, error)

	// DQ Incidents
	CreateDQIncident(ctx context.Context, workspaceID string, req model.CreateDQIncidentRequest) (*model.DataQualityIncident, error)
	GetDQIncidentByID(ctx context.Context, id string) (*model.DataQualityIncident, error)
	ResolveDQIncident(ctx context.Context, id string, req model.ResolveDQIncidentRequest) (*model.DataQualityIncident, error)
	DeleteDQIncident(ctx context.Context, id string) error
	ListDQIncidents(ctx context.Context, filter model.DQIncidentFilter) ([]model.DataQualityIncident, int, error)

	// Analytics
	GetDataGovAnalytics(ctx context.Context, workspaceID string) (*model.DataGovAnalytics, error)
}

type dataGovService struct {
	repo repository.DataGovRepository
}

// NewDataGovService constructs an Enterprise Data & AI Governance service
func NewDataGovService(repo repository.DataGovRepository) DataGovService {
	return &dataGovService{repo: repo}
}

func (s *dataGovService) CreateAsset(ctx context.Context, workspaceID string, req model.CreateDataAssetRequest) (*model.DataAsset, error) {
	if req.WorkspaceID == "" {
		req.WorkspaceID = workspaceID
	}
	if err := req.Validate(); err != nil {
		return nil, err
	}

	code := strings.TrimSpace(req.Code)
	if code == "" {
		code = fmt.Sprintf("DAT-%s", strings.ToUpper(uuid.New().String()[:8]))
	}
	at := req.AssetType
	if at == "" {
		at = model.DataAssetDatabaseTable
	}
	cls := req.Classification
	if cls == "" {
		cls = model.DataClassInternal
	}
	ret := req.RetentionDays
	if ret == 0 {
		ret = 365
	}
	st := req.Status
	if st == "" {
		st = model.DataAssetActive
	}

	now := time.Now().UTC()
	a := &model.DataAsset{
		ID:                "das_" + uuid.New().String(),
		WorkspaceID:       req.WorkspaceID,
		Code:              code,
		Name:              strings.TrimSpace(req.Name),
		Description:       strings.TrimSpace(req.Description),
		AssetType:         at,
		Classification:    cls,
		StewardID:         strings.TrimSpace(req.StewardID),
		RetentionDays:     ret,
		EncryptionEnabled: req.EncryptionEnabled,
		Status:            st,
		CreatedAt:         now,
		UpdatedAt:         now,
	}

	if err := s.repo.CreateAsset(ctx, a); err != nil {
		return nil, err
	}
	return a, nil
}

func (s *dataGovService) GetAssetByID(ctx context.Context, id string) (*model.DataAsset, error) {
	return s.repo.GetAssetByID(ctx, id)
}

func (s *dataGovService) UpdateAsset(ctx context.Context, id string, req model.UpdateDataAssetRequest) (*model.DataAsset, error) {
	if err := req.Validate(); err != nil {
		return nil, err
	}
	a, err := s.repo.GetAssetByID(ctx, id)
	if err != nil {
		return nil, err
	}
	if req.Name != nil {
		a.Name = strings.TrimSpace(*req.Name)
	}
	if req.Description != nil {
		a.Description = strings.TrimSpace(*req.Description)
	}
	if req.Classification != nil {
		a.Classification = *req.Classification
	}
	if req.StewardID != nil {
		a.StewardID = strings.TrimSpace(*req.StewardID)
	}
	if req.RetentionDays != nil {
		a.RetentionDays = *req.RetentionDays
	}
	if req.EncryptionEnabled != nil {
		a.EncryptionEnabled = *req.EncryptionEnabled
	}
	if req.Status != nil {
		a.Status = *req.Status
	}
	a.UpdatedAt = time.Now().UTC()

	if err := s.repo.UpdateAsset(ctx, a); err != nil {
		return nil, err
	}
	return a, nil
}

func (s *dataGovService) DeleteAsset(ctx context.Context, id string) error {
	return s.repo.DeleteAsset(ctx, id)
}

func (s *dataGovService) ListAssets(ctx context.Context, filter model.DataAssetFilter) ([]model.DataAsset, int, error) {
	return s.repo.ListAssets(ctx, filter)
}

func (s *dataGovService) CreatePolicy(ctx context.Context, workspaceID string, req model.CreateDataPolicyRequest) (*model.DataPolicy, error) {
	if req.WorkspaceID == "" {
		req.WorkspaceID = workspaceID
	}
	if err := req.Validate(); err != nil {
		return nil, err
	}

	code := strings.TrimSpace(req.Code)
	if code == "" {
		code = fmt.Sprintf("POL-%s", strings.ToUpper(uuid.New().String()[:8]))
	}
	pt := req.PolicyType
	if pt == "" {
		pt = model.DataPolicyRetention
	}
	reg := req.Regulation
	if reg == "" {
		reg = model.DataRegGDPR
	}
	enf := req.EnforcementMode
	if enf == "" {
		enf = model.PolicyEnforceAuditLog
	}
	st := req.Status
	if st == "" {
		st = model.DataPolicyActive
	}

	now := time.Now().UTC()
	p := &model.DataPolicy{
		ID:              "dpl_" + uuid.New().String(),
		WorkspaceID:     req.WorkspaceID,
		Code:            code,
		Name:            strings.TrimSpace(req.Name),
		Description:     strings.TrimSpace(req.Description),
		PolicyType:      pt,
		Regulation:      reg,
		RetentionDays:   req.RetentionDays,
		EnforcementMode: enf,
		OwnerID:         strings.TrimSpace(req.OwnerID),
		Status:          st,
		CreatedAt:       now,
		UpdatedAt:       now,
	}

	if err := s.repo.CreatePolicy(ctx, p); err != nil {
		return nil, err
	}
	return p, nil
}

func (s *dataGovService) GetPolicyByID(ctx context.Context, id string) (*model.DataPolicy, error) {
	return s.repo.GetPolicyByID(ctx, id)
}

func (s *dataGovService) UpdatePolicy(ctx context.Context, id string, req model.UpdateDataPolicyRequest) (*model.DataPolicy, error) {
	if err := req.Validate(); err != nil {
		return nil, err
	}
	p, err := s.repo.GetPolicyByID(ctx, id)
	if err != nil {
		return nil, err
	}
	if req.Name != nil {
		p.Name = strings.TrimSpace(*req.Name)
	}
	if req.Description != nil {
		p.Description = strings.TrimSpace(*req.Description)
	}
	if req.RetentionDays != nil {
		p.RetentionDays = *req.RetentionDays
	}
	if req.EnforcementMode != nil {
		p.EnforcementMode = *req.EnforcementMode
	}
	if req.Status != nil {
		p.Status = *req.Status
	}
	p.UpdatedAt = time.Now().UTC()

	if err := s.repo.UpdatePolicy(ctx, p); err != nil {
		return nil, err
	}
	return p, nil
}

func (s *dataGovService) DeletePolicy(ctx context.Context, id string) error {
	return s.repo.DeletePolicy(ctx, id)
}

func (s *dataGovService) ListPolicies(ctx context.Context, filter model.DataPolicyFilter) ([]model.DataPolicy, int, error) {
	return s.repo.ListPolicies(ctx, filter)
}

func (s *dataGovService) CreateDSAR(ctx context.Context, workspaceID string, req model.CreateDSARRequest) (*model.DataSubjectRequest, error) {
	if req.WorkspaceID == "" {
		req.WorkspaceID = workspaceID
	}
	if err := req.Validate(); err != nil {
		return nil, err
	}

	rt := req.RequestType
	if rt == "" {
		rt = model.DSARTypeAccess
	}
	reg := req.Regulation
	if reg == "" {
		reg = model.DataRegGDPR
	}

	now := time.Now().UTC()
	due := now.Add(30 * 24 * time.Hour)
	if req.DueDate != nil {
		due = req.DueDate.UTC()
	}

	d := &model.DataSubjectRequest{
		ID:             "dsar_" + uuid.New().String(),
		WorkspaceID:    req.WorkspaceID,
		RequestType:    rt,
		RequesterEmail: strings.TrimSpace(req.RequesterEmail),
		Regulation:     reg,
		Status:         model.DSARStatusReceived,
		AssignedTo:     strings.TrimSpace(req.AssignedTo),
		Notes:          strings.TrimSpace(req.Notes),
		DueDate:        due,
		CreatedAt:      now,
		UpdatedAt:      now,
	}

	if err := s.repo.CreateDSAR(ctx, d); err != nil {
		return nil, err
	}
	return d, nil
}

func (s *dataGovService) GetDSARByID(ctx context.Context, id string) (*model.DataSubjectRequest, error) {
	return s.repo.GetDSARByID(ctx, id)
}

func (s *dataGovService) CompleteDSAR(ctx context.Context, id string) (*model.DataSubjectRequest, error) {
	d, err := s.repo.GetDSARByID(ctx, id)
	if err != nil {
		return nil, err
	}
	now := time.Now().UTC()
	d.Status = model.DSARStatusCompleted
	d.CompletedAt = &now
	d.UpdatedAt = now
	if err := s.repo.UpdateDSAR(ctx, d); err != nil {
		return nil, err
	}
	return d, nil
}

func (s *dataGovService) DeleteDSAR(ctx context.Context, id string) error {
	return s.repo.DeleteDSAR(ctx, id)
}

func (s *dataGovService) ListDSARs(ctx context.Context, filter model.DSARFilter) ([]model.DataSubjectRequest, int, error) {
	return s.repo.ListDSARs(ctx, filter)
}

func (s *dataGovService) CreateAIModel(ctx context.Context, workspaceID string, req model.CreateAIModelRequest) (*model.AIModelRecord, error) {
	if req.WorkspaceID == "" {
		req.WorkspaceID = workspaceID
	}
	if err := req.Validate(); err != nil {
		return nil, err
	}
	if req.TrainingAssetID != "" {
		if _, err := s.repo.GetAssetByID(ctx, req.TrainingAssetID); err != nil {
			return nil, err
		}
	}

	code := strings.TrimSpace(req.Code)
	if code == "" {
		code = fmt.Sprintf("AIM-%s", strings.ToUpper(uuid.New().String()[:8]))
	}
	mt := req.ModelType
	if mt == "" {
		mt = model.AIModelPredictiveML
	}
	ver := strings.TrimSpace(req.Version)
	if ver == "" {
		ver = "1.0.0"
	}
	rt := req.RiskTier
	if rt == "" {
		rt = model.AIRiskLimited
	}
	bias := req.BiasAuditStatus
	if bias == "" {
		bias = model.AIBiasNotAudited
	}
	st := req.Status
	if st == "" {
		st = model.AIModelDevelopment
	}

	now := time.Now().UTC()
	var lastAudit *time.Time
	if bias != model.AIBiasNotAudited {
		t := now
		lastAudit = &t
	}

	m := &model.AIModelRecord{
		ID:              "aim_" + uuid.New().String(),
		WorkspaceID:     req.WorkspaceID,
		Code:            code,
		Name:            strings.TrimSpace(req.Name),
		ModelType:       mt,
		Version:         ver,
		RiskTier:        rt,
		TrainingAssetID: req.TrainingAssetID,
		BiasAuditStatus: bias,
		OwnerID:         strings.TrimSpace(req.OwnerID),
		Status:          st,
		LastAuditedAt:   lastAudit,
		CreatedAt:       now,
		UpdatedAt:       now,
	}

	if err := s.repo.CreateAIModel(ctx, m); err != nil {
		return nil, err
	}
	return m, nil
}

func (s *dataGovService) GetAIModelByID(ctx context.Context, id string) (*model.AIModelRecord, error) {
	return s.repo.GetAIModelByID(ctx, id)
}

func (s *dataGovService) UpdateAIModel(ctx context.Context, id string, req model.UpdateAIModelRequest) (*model.AIModelRecord, error) {
	if err := req.Validate(); err != nil {
		return nil, err
	}
	m, err := s.repo.GetAIModelByID(ctx, id)
	if err != nil {
		return nil, err
	}
	if req.Version != nil {
		m.Version = strings.TrimSpace(*req.Version)
	}
	if req.RiskTier != nil {
		m.RiskTier = *req.RiskTier
	}
	now := time.Now().UTC()
	if req.BiasAuditStatus != nil {
		m.BiasAuditStatus = *req.BiasAuditStatus
		if *req.BiasAuditStatus != model.AIBiasNotAudited {
			m.LastAuditedAt = &now
		}
	}
	if req.Status != nil {
		m.Status = *req.Status
	}
	m.UpdatedAt = now

	if err := s.repo.UpdateAIModel(ctx, m); err != nil {
		return nil, err
	}
	return m, nil
}

func (s *dataGovService) DeleteAIModel(ctx context.Context, id string) error {
	return s.repo.DeleteAIModel(ctx, id)
}

func (s *dataGovService) ListAIModels(ctx context.Context, filter model.AIModelFilter) ([]model.AIModelRecord, int, error) {
	return s.repo.ListAIModels(ctx, filter)
}

func (s *dataGovService) CreateDQIncident(ctx context.Context, workspaceID string, req model.CreateDQIncidentRequest) (*model.DataQualityIncident, error) {
	if req.WorkspaceID == "" {
		req.WorkspaceID = workspaceID
	}
	if err := req.Validate(); err != nil {
		return nil, err
	}
	if _, err := s.repo.GetAssetByID(ctx, req.AssetID); err != nil {
		return nil, err
	}

	it := req.IncidentType
	if it == "" {
		it = model.DQIncidentSchemaBreak
	}
	sev := req.Severity
	if sev == "" {
		sev = model.DQSeverityMedium
	}

	now := time.Now().UTC()
	inc := &model.DataQualityIncident{
		ID:           "dqi_" + uuid.New().String(),
		WorkspaceID:  req.WorkspaceID,
		AssetID:      req.AssetID,
		IncidentType: it,
		Severity:     sev,
		Title:        strings.TrimSpace(req.Title),
		Description:  strings.TrimSpace(req.Description),
		Status:       model.DQStatusOpen,
		ReportedBy:   strings.TrimSpace(req.ReportedBy),
		CreatedAt:    now,
		UpdatedAt:    now,
	}

	if err := s.repo.CreateDQIncident(ctx, inc); err != nil {
		return nil, err
	}
	return inc, nil
}

func (s *dataGovService) GetDQIncidentByID(ctx context.Context, id string) (*model.DataQualityIncident, error) {
	return s.repo.GetDQIncidentByID(ctx, id)
}

func (s *dataGovService) ResolveDQIncident(ctx context.Context, id string, req model.ResolveDQIncidentRequest) (*model.DataQualityIncident, error) {
	inc, err := s.repo.GetDQIncidentByID(ctx, id)
	if err != nil {
		return nil, err
	}
	now := time.Now().UTC()
	inc.Status = model.DQStatusResolved
	inc.ResolvedBy = strings.TrimSpace(req.ResolvedBy)
	inc.ResolvedAt = &now
	inc.UpdatedAt = now
	if err := s.repo.UpdateDQIncident(ctx, inc); err != nil {
		return nil, err
	}
	return inc, nil
}

func (s *dataGovService) DeleteDQIncident(ctx context.Context, id string) error {
	return s.repo.DeleteDQIncident(ctx, id)
}

func (s *dataGovService) ListDQIncidents(ctx context.Context, filter model.DQIncidentFilter) ([]model.DataQualityIncident, int, error) {
	return s.repo.ListDQIncidents(ctx, filter)
}

func (s *dataGovService) GetDataGovAnalytics(ctx context.Context, workspaceID string) (*model.DataGovAnalytics, error) {
	return s.repo.GetDataGovAnalytics(ctx, workspaceID)
}
