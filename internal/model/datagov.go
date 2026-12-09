package model

import (
	"errors"
	"strings"
	"time"
)

// Data asset type constants (Enterprise Data Governance & Privacy)
const (
	DataAssetDatabaseTable = "database_table"
	DataAssetDataLake      = "data_lake"
	DataAssetEventStream   = "event_stream"
	DataAssetMLDataset     = "ml_dataset"
	DataAssetAPIPayload    = "api_payload"
	DataAssetDocumentStore = "document_store"
)

// Data classification sensitivity constants
const (
	DataClassPublic        = "public"
	DataClassInternal      = "internal"
	DataClassConfidential  = "confidential"
	DataClassRestrictedPII = "restricted_pii"
	DataClassRegulatedPHI  = "regulated_phi"
)

// Data asset lifecycle statuses
const (
	DataAssetActive         = "active"
	DataAssetUnderReview    = "under_review"
	DataAssetDeprecated     = "deprecated"
	DataAssetDecommissioned = "decommissioned"
)

func IsValidDataAssetType(at string) bool {
	switch at {
	case DataAssetDatabaseTable, DataAssetDataLake, DataAssetEventStream,
		DataAssetMLDataset, DataAssetAPIPayload, DataAssetDocumentStore:
		return true
	default:
		return false
	}
}

func IsValidDataClassification(c string) bool {
	switch c {
	case DataClassPublic, DataClassInternal, DataClassConfidential, DataClassRestrictedPII, DataClassRegulatedPHI:
		return true
	default:
		return false
	}
}

func IsValidDataAssetStatus(st string) bool {
	switch st {
	case DataAssetActive, DataAssetUnderReview, DataAssetDeprecated, DataAssetDecommissioned:
		return true
	default:
		return false
	}
}

// DataAsset represents a cataloged enterprise dataset, table, stream, or ML feature store
type DataAsset struct {
	ID                string    `json:"id"`
	WorkspaceID       string    `json:"workspace_id"`
	Code              string    `json:"code"`
	Name              string    `json:"name"`
	Description       string    `json:"description,omitempty"`
	AssetType         string    `json:"asset_type"`
	Classification    string    `json:"classification"`
	StewardID         string    `json:"steward_id,omitempty"`
	RetentionDays     int       `json:"retention_days"`
	EncryptionEnabled bool      `json:"encryption_enabled"`
	Status            string    `json:"status"`
	CreatedAt         time.Time `json:"created_at"`
	UpdatedAt         time.Time `json:"updated_at"`
}

// Data policy type constants
const (
	DataPolicyRetention           = "retention"
	DataPolicyAnonymization       = "anonymization"
	DataPolicyAccessControl       = "access_control"
	DataPolicyCrossBorderTransfer = "cross_border_transfer"
	DataPolicyAITrainingConsent   = "ai_training_consent"
)

// Privacy & AI regulation constants
const (
	DataRegGDPR     = "gdpr"
	DataRegCCPA     = "ccpa"
	DataRegHIPAA    = "hipaa"
	DataRegEUAIAct  = "eu_ai_act"
	DataRegISO27701 = "iso27701"
	DataRegInternal = "internal"
)

// Policy enforcement mode constants
const (
	PolicyEnforceAdvisory       = "advisory"
	PolicyEnforceAutomatedBlock = "automated_block"
	PolicyEnforceAuditLog       = "audit_log"
)

// Policy lifecycle status constants
const (
	DataPolicyDraft   = "draft"
	DataPolicyActive  = "active"
	DataPolicyRetired = "retired"
)

func IsValidDataPolicyType(pt string) bool {
	switch pt {
	case DataPolicyRetention, DataPolicyAnonymization, DataPolicyAccessControl,
		DataPolicyCrossBorderTransfer, DataPolicyAITrainingConsent:
		return true
	default:
		return false
	}
}

func IsValidDataRegulation(reg string) bool {
	switch reg {
	case DataRegGDPR, DataRegCCPA, DataRegHIPAA, DataRegEUAIAct, DataRegISO27701, DataRegInternal:
		return true
	default:
		return false
	}
}

func IsValidPolicyEnforcement(em string) bool {
	return em == PolicyEnforceAdvisory || em == PolicyEnforceAutomatedBlock || em == PolicyEnforceAuditLog
}

func IsValidDataPolicyStatus(st string) bool {
	return st == DataPolicyDraft || st == DataPolicyActive || st == DataPolicyRetired
}

// DataPolicy represents a governed data retention, privacy, or AI consent rule
type DataPolicy struct {
	ID              string    `json:"id"`
	WorkspaceID     string    `json:"workspace_id"`
	Code            string    `json:"code"`
	Name            string    `json:"name"`
	Description     string    `json:"description,omitempty"`
	PolicyType      string    `json:"policy_type"`
	Regulation      string    `json:"regulation"`
	RetentionDays   int       `json:"retention_days"`
	EnforcementMode string    `json:"enforcement_mode"`
	OwnerID         string    `json:"owner_id,omitempty"`
	Status          string    `json:"status"`
	CreatedAt       time.Time `json:"created_at"`
	UpdatedAt       time.Time `json:"updated_at"`
}

// DSAR request type constants
const (
	DSARTypeAccess        = "access"
	DSARTypeErasure       = "erasure"
	DSARTypeRectification = "rectification"
	DSARTypePortability   = "portability"
	DSARTypeOptOut        = "opt_out"
)

// DSAR lifecycle status constants
const (
	DSARStatusReceived   = "received"
	DSARStatusVerifying  = "verifying"
	DSARStatusInProgress = "in_progress"
	DSARStatusCompleted  = "completed"
	DSARStatusRejected   = "rejected"
)

func IsValidDSARType(rt string) bool {
	switch rt {
	case DSARTypeAccess, DSARTypeErasure, DSARTypeRectification, DSARTypePortability, DSARTypeOptOut:
		return true
	default:
		return false
	}
}

func IsValidDSARStatus(st string) bool {
	switch st {
	case DSARStatusReceived, DSARStatusVerifying, DSARStatusInProgress, DSARStatusCompleted, DSARStatusRejected:
		return true
	default:
		return false
	}
}

// DataSubjectRequest represents a GDPR/CCPA Data Subject Access Request (DSAR)
type DataSubjectRequest struct {
	ID             string     `json:"id"`
	WorkspaceID    string     `json:"workspace_id"`
	RequestType    string     `json:"request_type"`
	RequesterEmail string     `json:"requester_email"`
	Regulation     string     `json:"regulation"`
	Status         string     `json:"status"`
	AssignedTo     string     `json:"assigned_to,omitempty"`
	Notes          string     `json:"notes,omitempty"`
	DueDate        time.Time  `json:"due_date"`
	CompletedAt    *time.Time `json:"completed_at,omitempty"`
	CreatedAt      time.Time  `json:"created_at"`
	UpdatedAt      time.Time  `json:"updated_at"`
}

// AI model type constants (EU AI Act / Enterprise AI Governance)
const (
	AIModelLLM              = "llm"
	AIModelPredictiveML     = "predictive_ml"
	AIModelRecommendation   = "recommendation"
	AIModelComputerVision   = "computer_vision"
	AIModelAnomalyDetection = "anomaly_detection"
)

// AI risk tier constants (EU AI Act classification)
const (
	AIRiskMinimal      = "minimal"
	AIRiskLimited      = "limited"
	AIRiskHighRisk     = "high_risk"
	AIRiskUnacceptable = "unacceptable"
)

// AI bias & fairness audit status constants
const (
	AIBiasNotAudited = "not_audited"
	AIBiasPassed     = "passed"
	AIBiasFlagged    = "flagged"
	AIBiasMitigated  = "mitigated"
)

// AI model deployment status constants
const (
	AIModelDevelopment = "development"
	AIModelStaging     = "staging"
	AIModelProduction  = "production"
	AIModelSuspended   = "suspended"
	AIModelRetired     = "retired"
)

func IsValidAIModelType(mt string) bool {
	switch mt {
	case AIModelLLM, AIModelPredictiveML, AIModelRecommendation, AIModelComputerVision, AIModelAnomalyDetection:
		return true
	default:
		return false
	}
}

func IsValidAIRiskTier(rt string) bool {
	switch rt {
	case AIRiskMinimal, AIRiskLimited, AIRiskHighRisk, AIRiskUnacceptable:
		return true
	default:
		return false
	}
}

func IsValidAIBiasStatus(bs string) bool {
	switch bs {
	case AIBiasNotAudited, AIBiasPassed, AIBiasFlagged, AIBiasMitigated:
		return true
	default:
		return false
	}
}

func IsValidAIModelStatus(st string) bool {
	switch st {
	case AIModelDevelopment, AIModelStaging, AIModelProduction, AIModelSuspended, AIModelRetired:
		return true
	default:
		return false
	}
}

// AIModelRecord represents a governed enterprise AI/ML model registered for compliance & bias tracking
type AIModelRecord struct {
	ID              string     `json:"id"`
	WorkspaceID     string     `json:"workspace_id"`
	Code            string     `json:"code"`
	Name            string     `json:"name"`
	ModelType       string     `json:"model_type"`
	Version         string     `json:"version"`
	RiskTier        string     `json:"risk_tier"`
	TrainingAssetID string     `json:"training_asset_id,omitempty"`
	BiasAuditStatus string     `json:"bias_audit_status"`
	OwnerID         string     `json:"owner_id,omitempty"`
	Status          string     `json:"status"`
	LastAuditedAt   *time.Time `json:"last_audited_at,omitempty"`
	CreatedAt       time.Time  `json:"created_at"`
	UpdatedAt       time.Time  `json:"updated_at"`
}

// Data quality incident type constants
const (
	DQIncidentSchemaBreak      = "schema_break"
	DQIncidentFreshnessMiss    = "freshness_miss"
	DQIncidentCompletenessDrop = "completeness_drop"
	DQIncidentPIIExposure      = "pii_exposure"
	DQIncidentBiasDrift        = "bias_drift"
)

// Data quality incident severity constants
const (
	DQSeverityCritical = "critical"
	DQSeverityHigh     = "high"
	DQSeverityMedium   = "medium"
	DQSeverityLow      = "low"
)

// Data quality incident status constants
const (
	DQStatusOpen          = "open"
	DQStatusInvestigating = "investigating"
	DQStatusResolved      = "resolved"
)

func IsValidDQIncidentType(it string) bool {
	switch it {
	case DQIncidentSchemaBreak, DQIncidentFreshnessMiss, DQIncidentCompletenessDrop,
		DQIncidentPIIExposure, DQIncidentBiasDrift:
		return true
	default:
		return false
	}
}

func IsValidDQSeverity(sev string) bool {
	switch sev {
	case DQSeverityCritical, DQSeverityHigh, DQSeverityMedium, DQSeverityLow:
		return true
	default:
		return false
	}
}

func IsValidDQStatus(st string) bool {
	return st == DQStatusOpen || st == DQStatusInvestigating || st == DQStatusResolved
}

// DataQualityIncident tracks data freshness, schema, completeness, PII leak, or AI bias incidents
type DataQualityIncident struct {
	ID           string     `json:"id"`
	WorkspaceID  string     `json:"workspace_id"`
	AssetID      string     `json:"asset_id"`
	IncidentType string     `json:"incident_type"`
	Severity     string     `json:"severity"`
	Title        string     `json:"title"`
	Description  string     `json:"description,omitempty"`
	Status       string     `json:"status"`
	ReportedBy   string     `json:"reported_by,omitempty"`
	ResolvedBy   string     `json:"resolved_by,omitempty"`
	ResolvedAt   *time.Time `json:"resolved_at,omitempty"`
	CreatedAt    time.Time  `json:"created_at"`
	UpdatedAt    time.Time  `json:"updated_at"`
}

// Request DTOs & Validation Rules

type CreateDataAssetRequest struct {
	WorkspaceID       string `json:"workspace_id"`
	Code              string `json:"code"`
	Name              string `json:"name"`
	Description       string `json:"description,omitempty"`
	AssetType         string `json:"asset_type"`
	Classification    string `json:"classification"`
	StewardID         string `json:"steward_id,omitempty"`
	RetentionDays     int    `json:"retention_days"`
	EncryptionEnabled bool   `json:"encryption_enabled"`
	Status            string `json:"status"`
}

func (r *CreateDataAssetRequest) Validate() error {
	if strings.TrimSpace(r.Name) == "" {
		return errors.New("name is required")
	}
	if r.AssetType != "" && !IsValidDataAssetType(r.AssetType) {
		return errors.New("invalid asset_type")
	}
	if r.Classification != "" && !IsValidDataClassification(r.Classification) {
		return errors.New("invalid classification")
	}
	if r.Status != "" && !IsValidDataAssetStatus(r.Status) {
		return errors.New("invalid status")
	}
	if r.RetentionDays < 0 {
		return errors.New("retention_days cannot be negative")
	}
	return nil
}

type UpdateDataAssetRequest struct {
	Name              *string `json:"name,omitempty"`
	Description       *string `json:"description,omitempty"`
	Classification    *string `json:"classification,omitempty"`
	StewardID         *string `json:"steward_id,omitempty"`
	RetentionDays     *int    `json:"retention_days,omitempty"`
	EncryptionEnabled *bool   `json:"encryption_enabled,omitempty"`
	Status            *string `json:"status,omitempty"`
}

func (r *UpdateDataAssetRequest) Validate() error {
	if r.Name != nil && strings.TrimSpace(*r.Name) == "" {
		return errors.New("name cannot be empty")
	}
	if r.Classification != nil && !IsValidDataClassification(*r.Classification) {
		return errors.New("invalid classification")
	}
	if r.Status != nil && !IsValidDataAssetStatus(*r.Status) {
		return errors.New("invalid status")
	}
	if r.RetentionDays != nil && *r.RetentionDays < 0 {
		return errors.New("retention_days cannot be negative")
	}
	return nil
}

type CreateDataPolicyRequest struct {
	WorkspaceID     string `json:"workspace_id"`
	Code            string `json:"code"`
	Name            string `json:"name"`
	Description     string `json:"description,omitempty"`
	PolicyType      string `json:"policy_type"`
	Regulation      string `json:"regulation"`
	RetentionDays   int    `json:"retention_days"`
	EnforcementMode string `json:"enforcement_mode"`
	OwnerID         string `json:"owner_id,omitempty"`
	Status          string `json:"status"`
}

func (r *CreateDataPolicyRequest) Validate() error {
	if strings.TrimSpace(r.Name) == "" {
		return errors.New("name is required")
	}
	if r.PolicyType != "" && !IsValidDataPolicyType(r.PolicyType) {
		return errors.New("invalid policy_type")
	}
	if r.Regulation != "" && !IsValidDataRegulation(r.Regulation) {
		return errors.New("invalid regulation")
	}
	if r.EnforcementMode != "" && !IsValidPolicyEnforcement(r.EnforcementMode) {
		return errors.New("invalid enforcement_mode")
	}
	if r.Status != "" && !IsValidDataPolicyStatus(r.Status) {
		return errors.New("invalid status")
	}
	if r.RetentionDays < 0 {
		return errors.New("retention_days cannot be negative")
	}
	return nil
}

type UpdateDataPolicyRequest struct {
	Name            *string `json:"name,omitempty"`
	Description     *string `json:"description,omitempty"`
	RetentionDays   *int    `json:"retention_days,omitempty"`
	EnforcementMode *string `json:"enforcement_mode,omitempty"`
	Status          *string `json:"status,omitempty"`
}

func (r *UpdateDataPolicyRequest) Validate() error {
	if r.Name != nil && strings.TrimSpace(*r.Name) == "" {
		return errors.New("name cannot be empty")
	}
	if r.EnforcementMode != nil && !IsValidPolicyEnforcement(*r.EnforcementMode) {
		return errors.New("invalid enforcement_mode")
	}
	if r.Status != nil && !IsValidDataPolicyStatus(*r.Status) {
		return errors.New("invalid status")
	}
	if r.RetentionDays != nil && *r.RetentionDays < 0 {
		return errors.New("retention_days cannot be negative")
	}
	return nil
}

type CreateDSARRequest struct {
	WorkspaceID    string     `json:"workspace_id"`
	RequestType    string     `json:"request_type"`
	RequesterEmail string     `json:"requester_email"`
	Regulation     string     `json:"regulation"`
	AssignedTo     string     `json:"assigned_to,omitempty"`
	Notes          string     `json:"notes,omitempty"`
	DueDate        *time.Time `json:"due_date,omitempty"`
}

func (r *CreateDSARRequest) Validate() error {
	if strings.TrimSpace(r.RequesterEmail) == "" {
		return errors.New("requester_email is required")
	}
	if r.RequestType != "" && !IsValidDSARType(r.RequestType) {
		return errors.New("invalid request_type")
	}
	if r.Regulation != "" && !IsValidDataRegulation(r.Regulation) {
		return errors.New("invalid regulation")
	}
	return nil
}

type CreateAIModelRequest struct {
	WorkspaceID     string `json:"workspace_id"`
	Code            string `json:"code"`
	Name            string `json:"name"`
	ModelType       string `json:"model_type"`
	Version         string `json:"version"`
	RiskTier        string `json:"risk_tier"`
	TrainingAssetID string `json:"training_asset_id,omitempty"`
	BiasAuditStatus string `json:"bias_audit_status"`
	OwnerID         string `json:"owner_id,omitempty"`
	Status          string `json:"status"`
}

func (r *CreateAIModelRequest) Validate() error {
	if strings.TrimSpace(r.Name) == "" {
		return errors.New("name is required")
	}
	if r.ModelType != "" && !IsValidAIModelType(r.ModelType) {
		return errors.New("invalid model_type")
	}
	if r.RiskTier != "" && !IsValidAIRiskTier(r.RiskTier) {
		return errors.New("invalid risk_tier")
	}
	if r.BiasAuditStatus != "" && !IsValidAIBiasStatus(r.BiasAuditStatus) {
		return errors.New("invalid bias_audit_status")
	}
	if r.Status != "" && !IsValidAIModelStatus(r.Status) {
		return errors.New("invalid status")
	}
	return nil
}

type UpdateAIModelRequest struct {
	Version         *string `json:"version,omitempty"`
	RiskTier        *string `json:"risk_tier,omitempty"`
	BiasAuditStatus *string `json:"bias_audit_status,omitempty"`
	Status          *string `json:"status,omitempty"`
}

func (r *UpdateAIModelRequest) Validate() error {
	if r.RiskTier != nil && !IsValidAIRiskTier(*r.RiskTier) {
		return errors.New("invalid risk_tier")
	}
	if r.BiasAuditStatus != nil && !IsValidAIBiasStatus(*r.BiasAuditStatus) {
		return errors.New("invalid bias_audit_status")
	}
	if r.Status != nil && !IsValidAIModelStatus(*r.Status) {
		return errors.New("invalid status")
	}
	return nil
}

type CreateDQIncidentRequest struct {
	WorkspaceID  string `json:"workspace_id"`
	AssetID      string `json:"asset_id"`
	IncidentType string `json:"incident_type"`
	Severity     string `json:"severity"`
	Title        string `json:"title"`
	Description  string `json:"description,omitempty"`
	ReportedBy   string `json:"reported_by,omitempty"`
}

func (r *CreateDQIncidentRequest) Validate() error {
	if strings.TrimSpace(r.AssetID) == "" {
		return errors.New("asset_id is required")
	}
	if strings.TrimSpace(r.Title) == "" {
		return errors.New("title is required")
	}
	if r.IncidentType != "" && !IsValidDQIncidentType(r.IncidentType) {
		return errors.New("invalid incident_type")
	}
	if r.Severity != "" && !IsValidDQSeverity(r.Severity) {
		return errors.New("invalid severity")
	}
	return nil
}

type ResolveDQIncidentRequest struct {
	ResolvedBy string `json:"resolved_by,omitempty"`
}

// Query Filters & Executive Data/AI Governance Analytics

type DataAssetFilter struct {
	WorkspaceID    string
	AssetType      string
	Classification string
	Status         string
	Search         string
	Limit          int
	Offset         int
}

type DataPolicyFilter struct {
	WorkspaceID string
	PolicyType  string
	Regulation  string
	Status      string
	Search      string
	Limit       int
	Offset      int
}

type DSARFilter struct {
	WorkspaceID string
	RequestType string
	Regulation  string
	Status      string
	Limit       int
	Offset      int
}

type AIModelFilter struct {
	WorkspaceID     string
	ModelType       string
	RiskTier        string
	BiasAuditStatus string
	Status          string
	Search          string
	Limit           int
	Offset          int
}

type DQIncidentFilter struct {
	WorkspaceID  string
	AssetID      string
	IncidentType string
	Severity     string
	Status       string
	Limit        int
	Offset       int
}

// DataGovAnalytics represents executive Data Governance, Privacy & AI Compliance KPIs
type DataGovAnalytics struct {
	TotalAssets                int            `json:"total_assets"`
	SensitivePIIAssets         int            `json:"sensitive_pii_assets"`
	EncryptedAssets            int            `json:"encrypted_assets"`
	EncryptionCoveragePct      float64        `json:"encryption_coverage_pct"`
	ActivePolicies             int            `json:"active_policies"`
	TotalDSARs                 int            `json:"total_dsars"`
	OpenDSARs                  int            `json:"open_dsars"`
	CompletedDSARs             int            `json:"completed_dsars"`
	TotalAIModels              int            `json:"total_ai_models"`
	HighRiskAIModels           int            `json:"high_risk_ai_models"`
	AuditedAIModels            int            `json:"audited_ai_models"`
	OpenDQIncidents            int            `json:"open_dq_incidents"`
	ResolvedDQIncidents        int            `json:"resolved_dq_incidents"`
	ClassificationDistribution map[string]int `json:"classification_distribution"`
	AIRiskDistribution         map[string]int `json:"ai_risk_distribution"`
	DataGovHealthIndex         float64        `json:"datagov_health_index"`
}
