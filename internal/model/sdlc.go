package model

import (
	"errors"
	"strings"
	"time"
)

// SDLC artifact type constants (ITIL 4 Software Development & Management)
const (
	SDLCTypeMicroservice = "microservice"
	SDLCTypeLibrary      = "library"
	SDLCTypeFrontendApp  = "frontend_app"
	SDLCTypeMobileApp    = "mobile_app"
	SDLCTypeCLITool      = "cli_tool"
	SDLCTypeIaCModule    = "iac_module"
)

// CI/CD maturity constants
const (
	CICDNone         = "none"
	CICDCIOnly       = "ci_only"
	CICDCdStaging    = "cd_staging"
	CICDCdProduction = "cd_production"
)

// SDLC artifact lifecycle status constants
const (
	SDLCStatusActive      = "active"
	SDLCStatusMaintenance = "maintenance"
	SDLCStatusDeprecated  = "deprecated"
	SDLCStatusArchived    = "archived"
)

func IsValidSDLCType(t string) bool {
	switch t {
	case SDLCTypeMicroservice, SDLCTypeLibrary, SDLCTypeFrontendApp,
		SDLCTypeMobileApp, SDLCTypeCLITool, SDLCTypeIaCModule:
		return true
	default:
		return false
	}
}

func IsValidCICDMaturity(m string) bool {
	switch m {
	case CICDNone, CICDCIOnly, CICDCdStaging, CICDCdProduction:
		return true
	default:
		return false
	}
}

func IsValidSDLCStatus(st string) bool {
	switch st {
	case SDLCStatusActive, SDLCStatusMaintenance, SDLCStatusDeprecated, SDLCStatusArchived:
		return true
	default:
		return false
	}
}

// SDLCArtifact represents a governed software service, library, or IaC repository
type SDLCArtifact struct {
	ID              string    `json:"id"`
	WorkspaceID     string    `json:"workspace_id"`
	Code            string    `json:"code"`
	Name            string    `json:"name"`
	ArtifactType    string    `json:"artifact_type"`
	Language        string    `json:"language"`
	RepoURL         string    `json:"repo_url,omitempty"`
	CICDMaturity    string    `json:"cicd_maturity"`
	TestCoveragePct float64   `json:"test_coverage_pct"`
	TechDebtScore   int       `json:"tech_debt_score"`
	LeadTimeHours   float64   `json:"lead_time_hours"`
	OwnerID         string    `json:"owner_id,omitempty"`
	Status          string    `json:"status"`
	CreatedAt       time.Time `json:"created_at"`
	UpdatedAt       time.Time `json:"updated_at"`
}

// CreateSDLCArtifactRequest payload for registering a software artifact
type CreateSDLCArtifactRequest struct {
	WorkspaceID     string  `json:"workspace_id"`
	Code            string  `json:"code"`
	Name            string  `json:"name"`
	ArtifactType    string  `json:"artifact_type"`
	Language        string  `json:"language"`
	RepoURL         string  `json:"repo_url,omitempty"`
	CICDMaturity    string  `json:"cicd_maturity"`
	TestCoveragePct float64 `json:"test_coverage_pct"`
	TechDebtScore   int     `json:"tech_debt_score"`
	LeadTimeHours   float64 `json:"lead_time_hours"`
	OwnerID         string  `json:"owner_id,omitempty"`
	Status          string  `json:"status"`
}

func (r *CreateSDLCArtifactRequest) Validate() error {
	if strings.TrimSpace(r.Name) == "" {
		return errors.New("name is required")
	}
	if r.ArtifactType != "" && !IsValidSDLCType(r.ArtifactType) {
		return errors.New("invalid artifact_type")
	}
	if r.CICDMaturity != "" && !IsValidCICDMaturity(r.CICDMaturity) {
		return errors.New("invalid cicd_maturity")
	}
	if r.Status != "" && !IsValidSDLCStatus(r.Status) {
		return errors.New("invalid status")
	}
	if r.TestCoveragePct < 0 || r.TestCoveragePct > 100 {
		return errors.New("test_coverage_pct must be between 0 and 100")
	}
	if r.TechDebtScore < 0 || r.TechDebtScore > 100 {
		return errors.New("tech_debt_score must be between 0 and 100")
	}
	if r.LeadTimeHours < 0 {
		return errors.New("lead_time_hours cannot be negative")
	}
	return nil
}

// UpdateSDLCArtifactRequest payload for updating SDLC quality and DORA metrics
type UpdateSDLCArtifactRequest struct {
	Name            *string  `json:"name,omitempty"`
	CICDMaturity    *string  `json:"cicd_maturity,omitempty"`
	TestCoveragePct *float64 `json:"test_coverage_pct,omitempty"`
	TechDebtScore   *int     `json:"tech_debt_score,omitempty"`
	LeadTimeHours   *float64 `json:"lead_time_hours,omitempty"`
	OwnerID         *string  `json:"owner_id,omitempty"`
	Status          *string  `json:"status,omitempty"`
}

func (r *UpdateSDLCArtifactRequest) Validate() error {
	if r.Name != nil && strings.TrimSpace(*r.Name) == "" {
		return errors.New("name cannot be empty")
	}
	if r.CICDMaturity != nil && !IsValidCICDMaturity(*r.CICDMaturity) {
		return errors.New("invalid cicd_maturity")
	}
	if r.Status != nil && !IsValidSDLCStatus(*r.Status) {
		return errors.New("invalid status")
	}
	if r.TestCoveragePct != nil && (*r.TestCoveragePct < 0 || *r.TestCoveragePct > 100) {
		return errors.New("test_coverage_pct must be between 0 and 100")
	}
	if r.TechDebtScore != nil && (*r.TechDebtScore < 0 || *r.TechDebtScore > 100) {
		return errors.New("tech_debt_score must be between 0 and 100")
	}
	if r.LeadTimeHours != nil && *r.LeadTimeHours < 0 {
		return errors.New("lead_time_hours cannot be negative")
	}
	return nil
}

// SDLCArtifactFilter defines query criteria for software artifacts
type SDLCArtifactFilter struct {
	WorkspaceID  string
	ArtifactType string
	Language     string
	CICDMaturity string
	Status       string
	Search       string
	Limit        int
	Offset       int
}

// SDLCAnalytics represents executive Software Development & DORA maturity KPIs
type SDLCAnalytics struct {
	TotalArtifacts       int            `json:"total_artifacts"`
	ActiveArtifacts      int            `json:"active_artifacts"`
	ProdCDArtifacts      int            `json:"prod_cd_artifacts"`
	AvgTestCoveragePct   float64        `json:"avg_test_coverage_pct"`
	AvgTechDebtScore     float64        `json:"avg_tech_debt_score"`
	AvgLeadTimeHours     float64        `json:"avg_lead_time_hours"`
	MaturityDistribution map[string]int `json:"maturity_distribution"`
	LanguageDistribution map[string]int `json:"language_distribution"`
	SDLCMaturityIndex    float64        `json:"sdlc_maturity_index"`
}
