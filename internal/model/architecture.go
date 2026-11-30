package model

import (
	"errors"
	"strings"
	"time"
)

var (
	_ = errors.New
	_ = strings.TrimSpace
)

// Architecture domain constants (TOGAF / ITIL 4 Architecture Management)
const (
	ArchDomainBusiness    = "business"
	ArchDomainApplication = "application"
	ArchDomainData        = "data"
	ArchDomainTechnology  = "technology"
	ArchDomainSecurity    = "security"
	ArchDomainIntegration = "integration"
)

// Architecture blueprint lifecycle statuses
const (
	ArchBlueprintDraft      = "draft"
	ArchBlueprintInReview   = "in_review"
	ArchBlueprintApproved   = "approved"
	ArchBlueprintDeprecated = "deprecated"
	ArchBlueprintRetired    = "retired"
)

// IsValidArchDomain validates an architecture domain
func IsValidArchDomain(d string) bool {
	switch d {
	case ArchDomainBusiness, ArchDomainApplication, ArchDomainData,
		ArchDomainTechnology, ArchDomainSecurity, ArchDomainIntegration:
		return true
	default:
		return false
	}
}

// IsValidArchBlueprintStatus validates a blueprint lifecycle status
func IsValidArchBlueprintStatus(st string) bool {
	switch st {
	case ArchBlueprintDraft, ArchBlueprintInReview, ArchBlueprintApproved,
		ArchBlueprintDeprecated, ArchBlueprintRetired:
		return true
	default:
		return false
	}
}

// ArchitectureBlueprint represents an enterprise reference architecture or domain blueprint
type ArchitectureBlueprint struct {
	ID           string     `json:"id"`
	WorkspaceID  string     `json:"workspace_id"`
	Code         string     `json:"code"`
	Name         string     `json:"name"`
	Domain       string     `json:"domain"`
	Version      string     `json:"version"`
	Description  string     `json:"description,omitempty"`
	OwnerID      string     `json:"owner_id,omitempty"`
	Status       string     `json:"status"`
	NextReviewAt *time.Time `json:"next_review_at,omitempty"`
	CreatedAt    time.Time  `json:"created_at"`
	UpdatedAt    time.Time  `json:"updated_at"`
}
