package model

import (
	"errors"
	"strings"
	"time"
)

// IDPComponentType categorizes a registered software entity in the developer portal
type IDPComponentType string

const (
	IDPCompMicroservice   IDPComponentType = "microservice"
	IDPCompFrontendApp    IDPComponentType = "frontend_app"
	IDPCompLibrary        IDPComponentType = "library"
	IDPCompDataPipeline   IDPComponentType = "data_pipeline"
	IDPCompMLService      IDPComponentType = "ml_service"
	IDPCompInfrastructure IDPComponentType = "infrastructure"
)

// IDPComponentLifecycle represents the lifecycle stage of a software component
type IDPComponentLifecycle string

const (
	IDPLifecycleExperimental IDPComponentLifecycle = "experimental"
	IDPLifecycleProduction   IDPComponentLifecycle = "production"
	IDPLifecycleDeprecated   IDPComponentLifecycle = "deprecated"
	IDPLifecycleRetired      IDPComponentLifecycle = "retired"
)

// SoftwareComponent represents a cataloged engineering asset in the Internal Developer Portal
type SoftwareComponent struct {
	ID            string                `json:"id"`
	WorkspaceID   string                `json:"workspace_id"`
	Code          string                `json:"code"`
	Name          string                `json:"name"`
	Description   string                `json:"description,omitempty"`
	ComponentType IDPComponentType      `json:"component_type"`
	Lifecycle     IDPComponentLifecycle `json:"lifecycle"`
	Tier          string                `json:"tier"`
	OwnerTeam     string                `json:"owner_team"`
	RepoURL       string                `json:"repo_url,omitempty"`
	Language      string                `json:"language,omitempty"`
	MaturityScore float64               `json:"maturity_score"`
	CreatedAt     time.Time             `json:"created_at"`
	UpdatedAt     time.Time             `json:"updated_at"`
}

// CreateSoftwareComponentRequest is the payload to register a software component
type CreateSoftwareComponentRequest struct {
	WorkspaceID   string                `json:"workspace_id"`
	Name          string                `json:"name"`
	Description   string                `json:"description,omitempty"`
	ComponentType IDPComponentType      `json:"component_type"`
	Lifecycle     IDPComponentLifecycle `json:"lifecycle"`
	Tier          string                `json:"tier,omitempty"`
	OwnerTeam     string                `json:"owner_team"`
	RepoURL       string                `json:"repo_url,omitempty"`
	Language      string                `json:"language,omitempty"`
}

// Validate checks CreateSoftwareComponentRequest fields
func (r *CreateSoftwareComponentRequest) Validate() error {
	if strings.TrimSpace(r.Name) == "" {
		return errors.New("component name is required")
	}
	if strings.TrimSpace(r.OwnerTeam) == "" {
		return errors.New("owner_team is required")
	}
	return nil
}

// UpdateSoftwareComponentRequest updates component metadata or lifecycle
type UpdateSoftwareComponentRequest struct {
	Description *string                `json:"description,omitempty"`
	Lifecycle   *IDPComponentLifecycle `json:"lifecycle,omitempty"`
	Tier        *string                `json:"tier,omitempty"`
	OwnerTeam   *string                `json:"owner_team,omitempty"`
	RepoURL     *string                `json:"repo_url,omitempty"`
}

// GoldenTemplateStatus represents the publication state of a Golden Path template
type GoldenTemplateStatus string

const (
	TemplateStatusPublished  GoldenTemplateStatus = "published"
	TemplateStatusDraft      GoldenTemplateStatus = "draft"
	TemplateStatusDeprecated GoldenTemplateStatus = "deprecated"
)

// GoldenTemplate represents a vetted self-service scaffolding template
type GoldenTemplate struct {
	ID             string               `json:"id"`
	WorkspaceID    string               `json:"workspace_id"`
	Code           string               `json:"code"`
	Name           string               `json:"name"`
	Category       string               `json:"category"`
	TechStack      string               `json:"tech_stack"`
	Version        string               `json:"version"`
	UsageCount     int                  `json:"usage_count"`
	Status         GoldenTemplateStatus `json:"status"`
	MaintainerTeam string               `json:"maintainer_team"`
	CreatedAt      time.Time            `json:"created_at"`
	UpdatedAt      time.Time            `json:"updated_at"`
}

// CreateGoldenTemplateRequest is the payload to publish a Golden Path template
type CreateGoldenTemplateRequest struct {
	WorkspaceID    string               `json:"workspace_id"`
	Name           string               `json:"name"`
	Category       string               `json:"category"`
	TechStack      string               `json:"tech_stack"`
	Version        string               `json:"version,omitempty"`
	Status         GoldenTemplateStatus `json:"status,omitempty"`
	MaintainerTeam string               `json:"maintainer_team"`
}

// Validate checks CreateGoldenTemplateRequest fields
func (r *CreateGoldenTemplateRequest) Validate() error {
	if strings.TrimSpace(r.Name) == "" {
		return errors.New("template name is required")
	}
	if strings.TrimSpace(r.TechStack) == "" {
		return errors.New("tech_stack is required")
	}
	return nil
}

// ScaffoldRunStatus represents the execution state of a template scaffolding job
type ScaffoldRunStatus string

const (
	ScaffoldQueued    ScaffoldRunStatus = "queued"
	ScaffoldRunning   ScaffoldRunStatus = "running"
	ScaffoldSucceeded ScaffoldRunStatus = "succeeded"
	ScaffoldFailed    ScaffoldRunStatus = "failed"
)

// ScaffoldRun records a self-service repository/service generation run from a Golden Template
type ScaffoldRun struct {
	ID              string            `json:"id"`
	WorkspaceID     string            `json:"workspace_id"`
	TemplateID      string            `json:"template_id"`
	ComponentName   string            `json:"component_name"`
	RequestedBy     string            `json:"requested_by"`
	TargetRepo      string            `json:"target_repo"`
	Status          ScaffoldRunStatus `json:"status"`
	DurationSeconds int               `json:"duration_seconds"`
	CompletedAt     *time.Time        `json:"completed_at,omitempty"`
	CreatedAt       time.Time         `json:"created_at"`
	UpdatedAt       time.Time         `json:"updated_at"`
}

// CreateScaffoldRunRequest is the payload to trigger a scaffolding job
type CreateScaffoldRunRequest struct {
	WorkspaceID   string `json:"workspace_id"`
	TemplateID    string `json:"template_id"`
	ComponentName string `json:"component_name"`
	RequestedBy   string `json:"requested_by"`
	TargetRepo    string `json:"target_repo"`
}

// Validate checks CreateScaffoldRunRequest fields
func (r *CreateScaffoldRunRequest) Validate() error {
	if strings.TrimSpace(r.TemplateID) == "" {
		return errors.New("template_id is required")
	}
	if strings.TrimSpace(r.ComponentName) == "" {
		return errors.New("component_name is required")
	}
	return nil
}

// CompleteScaffoldRunRequest records completion of a scaffolding job
type CompleteScaffoldRunRequest struct {
	Status          ScaffoldRunStatus `json:"status"`
	DurationSeconds int               `json:"duration_seconds"`
	TargetRepo      string            `json:"target_repo,omitempty"`
}

// TechDocStatus represents documentation freshness in the developer portal
type TechDocStatus string

const (
	TechDocFresh   TechDocStatus = "fresh"
	TechDocStale   TechDocStatus = "stale"
	TechDocMissing TechDocStatus = "missing"
)

// TechDocSite represents a component's Docs-as-Code documentation portal entry
type TechDocSite struct {
	ID              string        `json:"id"`
	WorkspaceID     string        `json:"workspace_id"`
	ComponentID     string        `json:"component_id"`
	Title           string        `json:"title"`
	RepoPath        string        `json:"repo_path"`
	CoveragePct     float64       `json:"coverage_pct"`
	Status          TechDocStatus `json:"status"`
	LastPublishedAt *time.Time    `json:"last_published_at,omitempty"`
	CreatedAt       time.Time     `json:"created_at"`
	UpdatedAt       time.Time     `json:"updated_at"`
}

// CreateTechDocSiteRequest registers a TechDocs site for a software component
type CreateTechDocSiteRequest struct {
	WorkspaceID string  `json:"workspace_id"`
	ComponentID string  `json:"component_id"`
	Title       string  `json:"title"`
	RepoPath    string  `json:"repo_path,omitempty"`
	CoveragePct float64 `json:"coverage_pct"`
}

// Validate checks CreateTechDocSiteRequest fields
func (r *CreateTechDocSiteRequest) Validate() error {
	if strings.TrimSpace(r.ComponentID) == "" {
		return errors.New("component_id is required")
	}
	if strings.TrimSpace(r.Title) == "" {
		return errors.New("techdoc title is required")
	}
	return nil
}

// PublishTechDocRequest updates TechDocs coverage and stamps last_published_at
type PublishTechDocRequest struct {
	CoveragePct float64 `json:"coverage_pct"`
}

// ScorecardCategory represents an engineering excellence rubric dimension
type ScorecardCategory string

const (
	ScorecardSecurity       ScorecardCategory = "security"
	ScorecardReliability    ScorecardCategory = "reliability"
	ScorecardObservability  ScorecardCategory = "observability"
	ScorecardDocumentation  ScorecardCategory = "documentation"
	ScorecardCostEfficiency ScorecardCategory = "cost_efficiency"
)

// ScorecardCheckStatus represents the pass/warn/fail outcome of a scorecard check
type ScorecardCheckStatus string

const (
	ScorecardPass ScorecardCheckStatus = "pass"
	ScorecardWarn ScorecardCheckStatus = "warn"
	ScorecardFail ScorecardCheckStatus = "fail"
)

// ScorecardCheck represents a production readiness evaluation on a component
type ScorecardCheck struct {
	ID          string               `json:"id"`
	WorkspaceID string               `json:"workspace_id"`
	ComponentID string               `json:"component_id"`
	Category    ScorecardCategory    `json:"category"`
	CheckName   string               `json:"check_name"`
	Score       float64              `json:"score"`
	Status      ScorecardCheckStatus `json:"status"`
	Details     string               `json:"details,omitempty"`
	EvaluatedAt time.Time            `json:"evaluated_at"`
}

// CreateScorecardCheckRequest records a production readiness scorecard check
type CreateScorecardCheckRequest struct {
	WorkspaceID string            `json:"workspace_id"`
	ComponentID string            `json:"component_id"`
	Category    ScorecardCategory `json:"category"`
	CheckName   string            `json:"check_name"`
	Score       float64           `json:"score"`
	Details     string            `json:"details,omitempty"`
}

// Validate checks CreateScorecardCheckRequest fields
func (r *CreateScorecardCheckRequest) Validate() error {
	if strings.TrimSpace(r.ComponentID) == "" {
		return errors.New("component_id is required")
	}
	if strings.TrimSpace(r.CheckName) == "" {
		return errors.New("check_name is required")
	}
	if r.Score < 0 || r.Score > 100 {
		return errors.New("score must be between 0 and 100")
	}
	return nil
}

// SoftwareComponentFilter filters software component queries
type SoftwareComponentFilter struct {
	WorkspaceID   string
	ComponentType string
	Lifecycle     string
	Tier          string
	OwnerTeam     string
	Search        string
	Limit         int
	Offset        int
}

// GoldenTemplateFilter filters Golden Path template queries
type GoldenTemplateFilter struct {
	WorkspaceID string
	Category    string
	Status      string
	Limit       int
	Offset      int
}

// ScaffoldRunFilter filters scaffolding run queries
type ScaffoldRunFilter struct {
	WorkspaceID string
	TemplateID  string
	Status      string
	Limit       int
	Offset      int
}

// TechDocSiteFilter filters TechDocs site queries
type TechDocSiteFilter struct {
	WorkspaceID string
	ComponentID string
	Status      string
	Limit       int
	Offset      int
}

// ScorecardCheckFilter filters production readiness scorecard check queries
type ScorecardCheckFilter struct {
	WorkspaceID string
	ComponentID string
	Category    string
	Status      string
	Limit       int
	Offset      int
}

// IDPAnalytics summarizes Internal Developer Portal adoption, maturity, and platform health
type IDPAnalytics struct {
	WorkspaceID            string         `json:"workspace_id"`
	TotalComponents        int            `json:"total_components"`
	ProductionComponents   int            `json:"production_components"`
	Tier1Components        int            `json:"tier1_components"`
	AvgMaturityScore       float64        `json:"avg_maturity_score"`
	PublishedTemplates     int            `json:"published_templates"`
	TotalScaffoldRuns      int            `json:"total_scaffold_runs"`
	ScaffoldSuccessRatePct float64        `json:"scaffold_success_rate_pct"`
	FreshTechDocs          int            `json:"fresh_techdocs"`
	StaleTechDocs          int            `json:"stale_techdocs"`
	AvgDocCoveragePct      float64        `json:"avg_doc_coverage_pct"`
	PassingScorecardChecks int            `json:"passing_scorecard_checks"`
	FailingScorecardChecks int            `json:"failing_scorecard_checks"`
	ComponentTypeBreakdown map[string]int `json:"component_type_breakdown"`
	LifecycleBreakdown     map[string]int `json:"lifecycle_breakdown"`
	DeveloperPlatformIndex float64        `json:"developer_platform_index"`
	EvaluatedAt            time.Time      `json:"evaluated_at"`
}
