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

// Service Design Package (SDP) type constants (ITIL 4 Service Design)
const (
	DesignTypeNewService          = "new_service"
	DesignTypeMajorUpgrade        = "major_upgrade"
	DesignTypeCloudMigration      = "cloud_migration"
	DesignTypeRetirement          = "retirement"
	DesignTypePlatformIntegration = "platform_integration"
)

// Service tier criticality constants
const (
	DesignTier0MissionCritical  = "tier_0_mission_critical"
	DesignTier1BusinessCritical = "tier_1_business_critical"
	DesignTier2Important        = "tier_2_important"
	DesignTier3Standard         = "tier_3_standard"
)

// Service Design Package lifecycle statuses
const (
	DesignStatusDraft      = "draft"
	DesignStatusInDesign   = "in_design"
	DesignStatusPeerReview = "peer_review"
	DesignStatusApproved   = "approved"
	DesignStatusHandedOver = "handed_over"
	DesignStatusArchived   = "archived"
)

// IsValidDesignType validates an SDP type
func IsValidDesignType(dt string) bool {
	switch dt {
	case DesignTypeNewService, DesignTypeMajorUpgrade, DesignTypeCloudMigration,
		DesignTypeRetirement, DesignTypePlatformIntegration:
		return true
	default:
		return false
	}
}

// IsValidDesignTier validates a service tier
func IsValidDesignTier(t string) bool {
	switch t {
	case DesignTier0MissionCritical, DesignTier1BusinessCritical, DesignTier2Important, DesignTier3Standard:
		return true
	default:
		return false
	}
}

// IsValidDesignStatus validates an SDP lifecycle status
func IsValidDesignStatus(st string) bool {
	switch st {
	case DesignStatusDraft, DesignStatusInDesign, DesignStatusPeerReview,
		DesignStatusApproved, DesignStatusHandedOver, DesignStatusArchived:
		return true
	default:
		return false
	}
}

// ServiceDesignPackage represents an ITIL 4 Service Design Package (SDP)
type ServiceDesignPackage struct {
	ID            string     `json:"id"`
	WorkspaceID   string     `json:"workspace_id"`
	Code          string     `json:"code"`
	Name          string     `json:"name"`
	Description   string     `json:"description,omitempty"`
	PackageType   string     `json:"package_type"`
	ServiceTier   string     `json:"service_tier"`
	OwnerID       string     `json:"owner_id,omitempty"`
	Status        string     `json:"status"`
	TargetGoLive  *time.Time `json:"target_go_live,omitempty"`
	CreatedAt     time.Time  `json:"created_at"`
	UpdatedAt     time.Time  `json:"updated_at"`
}
