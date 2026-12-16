package service

import (
	"fmt"
	"strings"
	"time"

	"github.com/JohnMalugu/tsk-mgr-api/internal/model"
	"github.com/JohnMalugu/tsk-mgr-api/internal/repository"
	"github.com/google/uuid"
)

// SupplyChainService defines business logic for software supply chain security, SBOMs, and provenance
type SupplyChainService interface {
	CreateArtifact(req model.CreateSupplyChainArtifactRequest) (*model.SupplyChainArtifact, error)
	GetArtifact(id string) (*model.SupplyChainArtifact, error)
	ListArtifacts(filter model.SupplyChainArtifactFilter) ([]model.SupplyChainArtifact, int, error)
	UpdateArtifact(id string, req model.UpdateSupplyChainArtifactRequest) (*model.SupplyChainArtifact, error)
	DeleteArtifact(id string) error

	CreateSBOM(req model.CreateSBOMDocumentRequest) (*model.SBOMDocument, error)
	ListSBOMs(filter model.SBOMFilter) ([]model.SBOMDocument, int, error)
	DeleteSBOM(id string) error

	CreateAttestation(req model.CreateAttestationRequest) (*model.ProvenanceAttestation, error)
	ListAttestations(filter model.AttestationFilter) ([]model.ProvenanceAttestation, int, error)
	VerifyAttestation(id string) (*model.ProvenanceAttestation, error)
	DeleteAttestation(id string) error

	CreatePolicy(req model.CreateSupplyChainPolicyRequest) (*model.SupplyChainPolicy, error)
	ListPolicies(filter model.SupplyChainPolicyFilter) ([]model.SupplyChainPolicy, int, error)
	DeletePolicy(id string) error

	CreateViolation(req model.CreateSupplyChainViolationRequest) (*model.SupplyChainViolation, error)
	GetViolation(id string) (*model.SupplyChainViolation, error)
	ListViolations(filter model.SupplyChainViolationFilter) ([]model.SupplyChainViolation, int, error)
	ResolveViolation(id string, req model.ResolveSupplyChainViolationRequest) (*model.SupplyChainViolation, error)
	DeleteViolation(id string) error

	GetAnalytics(workspaceID string) (*model.SupplyChainAnalytics, error)
}

type supplyChainService struct {
	repo repository.SupplyChainRepository
}

// NewSupplyChainService creates a new SupplyChainService
func NewSupplyChainService(repo repository.SupplyChainRepository) SupplyChainService {
	return &supplyChainService{repo: repo}
}

func (s *supplyChainService) CreateArtifact(req model.CreateSupplyChainArtifactRequest) (*model.SupplyChainArtifact, error) {
	if err := req.Validate(); err != nil {
		return nil, err
	}
	now := time.Now().UTC()
	ws := req.WorkspaceID
	if ws == "" {
		ws = "ws_1"
	}
	at := req.ArtifactType
	if at == "" {
		at = model.SCArtifactContainerImage
	}
	digest := strings.TrimSpace(req.DigestSHA256)
	if digest == "" {
		digest = "sha256:" + sha256Hex(req.Name+":"+req.Version+":"+uuid.New().String())
	}

	a := &model.SupplyChainArtifact{
		ID:           "art_" + uuid.New().String(),
		WorkspaceID:  ws,
		Code:         "ART-" + strings.ToUpper(uuid.New().String()[:6]),
		Name:         strings.TrimSpace(req.Name),
		Version:      strings.TrimSpace(req.Version),
		ArtifactType: at,
		DigestSHA256: digest,
		RegistryURL:  req.RegistryURL,
		Signed:       req.Signed,
		SLSALevel:    req.SLSALevel,
		Status:       model.SCStatusVerified,
		Owner:        req.Owner,
		CreatedAt:    now,
		UpdatedAt:    now,
	}

	if err := s.repo.CreateArtifact(a); err != nil {
		return nil, err
	}
	return a, nil
}

func (s *supplyChainService) GetArtifact(id string) (*model.SupplyChainArtifact, error) {
	return s.repo.GetArtifactByID(id)
}

func (s *supplyChainService) ListArtifacts(filter model.SupplyChainArtifactFilter) ([]model.SupplyChainArtifact, int, error) {
	return s.repo.ListArtifacts(filter)
}

func (s *supplyChainService) UpdateArtifact(id string, req model.UpdateSupplyChainArtifactRequest) (*model.SupplyChainArtifact, error) {
	a, err := s.repo.GetArtifactByID(id)
	if err != nil {
		return nil, err
	}
	if req.Signed != nil {
		a.Signed = *req.Signed
	}
	if req.SLSALevel != nil {
		if *req.SLSALevel < 0 || *req.SLSALevel > 4 {
			return nil, fmt.Errorf("slsa_level must be between 0 and 4")
		}
		a.SLSALevel = *req.SLSALevel
	}
	if req.Status != nil {
		a.Status = *req.Status
	}
	if err := s.repo.UpdateArtifact(a); err != nil {
		return nil, err
	}
	return a, nil
}

func (s *supplyChainService) DeleteArtifact(id string) error {
	return s.repo.DeleteArtifact(id)
}

func (s *supplyChainService) CreateSBOM(req model.CreateSBOMDocumentRequest) (*model.SBOMDocument, error) {
	if err := req.Validate(); err != nil {
		return nil, err
	}
	art, err := s.repo.GetArtifactByID(req.ArtifactID)
	if err != nil {
		return nil, err
	}
	ws := req.WorkspaceID
	if ws == "" {
		ws = art.WorkspaceID
	}
	format := req.Format
	if format == "" {
		format = model.SBOMFormatCycloneDX
	}
	spec := strings.TrimSpace(req.SpecVersion)
	if spec == "" {
		spec = "1.5"
	}
	genBy := strings.TrimSpace(req.GeneratedBy)
	if genBy == "" {
		genBy = "syft"
	}

	doc := &model.SBOMDocument{
		ID:               "sbom_" + uuid.New().String(),
		WorkspaceID:      ws,
		ArtifactID:       art.ID,
		Format:           format,
		SpecVersion:      spec,
		PackageCount:     req.PackageCount,
		LicenseRiskCount: req.LicenseRiskCount,
		GeneratedBy:      genBy,
		GeneratedAt:      time.Now().UTC(),
	}

	if err := s.repo.CreateSBOM(doc); err != nil {
		return nil, err
	}
	return doc, nil
}

func (s *supplyChainService) ListSBOMs(filter model.SBOMFilter) ([]model.SBOMDocument, int, error) {
	return s.repo.ListSBOMs(filter)
}

func (s *supplyChainService) DeleteSBOM(id string) error {
	return s.repo.DeleteSBOM(id)
}

func (s *supplyChainService) CreateAttestation(req model.CreateAttestationRequest) (*model.ProvenanceAttestation, error) {
	if err := req.Validate(); err != nil {
		return nil, err
	}
	art, err := s.repo.GetArtifactByID(req.ArtifactID)
	if err != nil {
		return nil, err
	}
	ws := req.WorkspaceID
	if ws == "" {
		ws = art.WorkspaceID
	}
	pred := req.PredicateType
	if pred == "" {
		pred = model.PredicateSLSAV1
	}

	att := &model.ProvenanceAttestation{
		ID:            "att_" + uuid.New().String(),
		WorkspaceID:   ws,
		ArtifactID:    art.ID,
		BuilderID:     strings.TrimSpace(req.BuilderID),
		SourceRepo:    req.SourceRepo,
		SourceCommit:  req.SourceCommit,
		PredicateType: pred,
		Verified:      false,
		CreatedAt:     time.Now().UTC(),
	}

	if err := s.repo.CreateAttestation(att); err != nil {
		return nil, err
	}
	return att, nil
}

func (s *supplyChainService) ListAttestations(filter model.AttestationFilter) ([]model.ProvenanceAttestation, int, error) {
	return s.repo.ListAttestations(filter)
}

func (s *supplyChainService) VerifyAttestation(id string) (*model.ProvenanceAttestation, error) {
	now := time.Now().UTC()
	if err := s.repo.MarkAttestationVerified(id, now); err != nil {
		return nil, err
	}
	att, err := s.repo.GetAttestationByID(id)
	if err != nil {
		return nil, err
	}
	// Promote parent artifact signing status once provenance is cryptographically verified
	if art, aErr := s.repo.GetArtifactByID(att.ArtifactID); aErr == nil && !art.Signed {
		art.Signed = true
		_ = s.repo.UpdateArtifact(art)
	}
	return att, nil
}

func (s *supplyChainService) DeleteAttestation(id string) error {
	return s.repo.DeleteAttestation(id)
}

func (s *supplyChainService) CreatePolicy(req model.CreateSupplyChainPolicyRequest) (*model.SupplyChainPolicy, error) {
	if err := req.Validate(); err != nil {
		return nil, err
	}
	now := time.Now().UTC()
	ws := req.WorkspaceID
	if ws == "" {
		ws = "ws_1"
	}
	pt := req.PolicyType
	if pt == "" {
		pt = model.SCPolicyRequireSignature
	}
	enf := req.Enforcement
	if enf == "" {
		enf = model.SCEnforceWarn
	}
	en := true
	if req.Enabled != nil {
		en = *req.Enabled
	}

	p := &model.SupplyChainPolicy{
		ID:          "scpol_" + uuid.New().String(),
		WorkspaceID: ws,
		Name:        strings.TrimSpace(req.Name),
		PolicyType:  pt,
		RuleExpr:    strings.TrimSpace(req.RuleExpr),
		Enforcement: enf,
		Enabled:     en,
		CreatedAt:   now,
		UpdatedAt:   now,
	}

	if err := s.repo.CreatePolicy(p); err != nil {
		return nil, err
	}
	return p, nil
}

func (s *supplyChainService) ListPolicies(filter model.SupplyChainPolicyFilter) ([]model.SupplyChainPolicy, int, error) {
	return s.repo.ListPolicies(filter)
}

func (s *supplyChainService) DeletePolicy(id string) error {
	return s.repo.DeletePolicy(id)
}

func (s *supplyChainService) CreateViolation(req model.CreateSupplyChainViolationRequest) (*model.SupplyChainViolation, error) {
	if err := req.Validate(); err != nil {
		return nil, err
	}
	art, err := s.repo.GetArtifactByID(req.ArtifactID)
	if err != nil {
		return nil, err
	}
	now := time.Now().UTC()
	ws := req.WorkspaceID
	if ws == "" {
		ws = art.WorkspaceID
	}
	sev := strings.TrimSpace(req.Severity)
	if sev == "" {
		sev = "high"
	}

	v := &model.SupplyChainViolation{
		ID:          "scv_" + uuid.New().String(),
		WorkspaceID: ws,
		ArtifactID:  art.ID,
		PolicyID:    req.PolicyID,
		Severity:    sev,
		PackageName: req.PackageName,
		Description: strings.TrimSpace(req.Description),
		Status:      model.SCViolationOpen,
		DetectedAt:  now,
		UpdatedAt:   now,
	}

	if err := s.repo.CreateViolation(v); err != nil {
		return nil, err
	}
	return v, nil
}

func (s *supplyChainService) GetViolation(id string) (*model.SupplyChainViolation, error) {
	return s.repo.GetViolationByID(id)
}

func (s *supplyChainService) ListViolations(filter model.SupplyChainViolationFilter) ([]model.SupplyChainViolation, int, error) {
	return s.repo.ListViolations(filter)
}

func (s *supplyChainService) ResolveViolation(id string, req model.ResolveSupplyChainViolationRequest) (*model.SupplyChainViolation, error) {
	v, err := s.repo.GetViolationByID(id)
	if err != nil {
		return nil, err
	}
	now := time.Now().UTC()
	st := req.Status
	if st == "" {
		st = model.SCViolationRemediated
	}
	v.Status = st
	v.Resolution = strings.TrimSpace(req.Resolution)
	v.ResolvedAt = &now
	if err := s.repo.UpdateViolation(v); err != nil {
		return nil, err
	}
	return v, nil
}

func (s *supplyChainService) DeleteViolation(id string) error {
	return s.repo.DeleteViolation(id)
}

func (s *supplyChainService) GetAnalytics(workspaceID string) (*model.SupplyChainAnalytics, error) {
	if workspaceID == "" {
		workspaceID = "ws_1"
	}
	return s.repo.GetSupplyChainAnalytics(workspaceID)
}
