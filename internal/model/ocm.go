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

// OCM program type constants (ITIL 4 Organizational Change Management)
const (
	OCMTypeDigitalWorkplace      = "digital_workplace"
	OCMTypeERPRollout            = "erp_rollout"
	OCMTypeOrgRestructure        = "org_restructure"
	OCMTypeProcessTransformation = "process_transformation"
	OCMTypeSecurityCulture       = "security_culture"
)

// OCM program lifecycle statuses
const (
	OCMStatusPlanning    = "planning"
	OCMStatusActive      = "active"
	OCMStatusStabilizing = "stabilizing"
	OCMStatusCompleted   = "completed"
	OCMStatusPaused      = "paused"
)

// OCM communication channel constants
const (
	OCMChannelTownHall         = "town_hall"
	OCMChannelEmailDigest      = "email_digest"
	OCMChannelTrainingWorkshop = "training_workshop"
	OCMChannelChampionBriefing = "champion_briefing"
	OCMChannelExecMemo         = "exec_memo"
)

// OCM communication status constants
const (
	OCMCommDraft     = "draft"
	OCMCommScheduled = "scheduled"
	OCMCommSent      = "sent"
	OCMCommCancelled = "cancelled"
)

// IsValidOCMProgramType validates an OCM program type
func IsValidOCMProgramType(pt string) bool {
	switch pt {
	case OCMTypeDigitalWorkplace, OCMTypeERPRollout, OCMTypeOrgRestructure,
		OCMTypeProcessTransformation, OCMTypeSecurityCulture:
		return true
	default:
		return false
	}
}

// IsValidOCMProgramStatus validates an OCM program status
func IsValidOCMProgramStatus(st string) bool {
	switch st {
	case OCMStatusPlanning, OCMStatusActive, OCMStatusStabilizing, OCMStatusCompleted, OCMStatusPaused:
		return true
	default:
		return false
	}
}

// IsValidOCMChannel validates an OCM communication channel
func IsValidOCMChannel(ch string) bool {
	switch ch {
	case OCMChannelTownHall, OCMChannelEmailDigest, OCMChannelTrainingWorkshop,
		OCMChannelChampionBriefing, OCMChannelExecMemo:
		return true
	default:
		return false
	}
}

// IsValidOCMCommStatus validates an OCM communication status
func IsValidOCMCommStatus(st string) bool {
	switch st {
	case OCMCommDraft, OCMCommScheduled, OCMCommSent, OCMCommCancelled:
		return true
	default:
		return false
	}
}

// OCMProgram represents an organizational change adoption and readiness program
type OCMProgram struct {
	ID                string    `json:"id"`
	WorkspaceID       string    `json:"workspace_id"`
	Code              string    `json:"code"`
	Name              string    `json:"name"`
	Description       string    `json:"description,omitempty"`
	ProgramType       string    `json:"program_type"`
	Sponsor           string    `json:"sponsor,omitempty"`
	ChangeLeadID      string    `json:"change_lead_id,omitempty"`
	ImpactedHeadcount int       `json:"impacted_headcount"`
	ReadinessScore    float64   `json:"readiness_score"`
	Status            string    `json:"status"`
	CreatedAt         time.Time `json:"created_at"`
	UpdatedAt         time.Time `json:"updated_at"`
}

// OCMAssessment records an ADKAR-aligned readiness pulse for a stakeholder group
type OCMAssessment struct {
	ID            string    `json:"id"`
	WorkspaceID   string    `json:"workspace_id"`
	ProgramID     string    `json:"program_id"`
	AudienceGroup string    `json:"audience_group"`
	Awareness     int       `json:"awareness"`
	Desire        int       `json:"desire"`
	Knowledge     int       `json:"knowledge"`
	Ability       int       `json:"ability"`
	Reinforcement int       `json:"reinforcement"`
	OverallScore  float64   `json:"overall_score"`
	Notes         string    `json:"notes,omitempty"`
	AssessedBy    string    `json:"assessed_by,omitempty"`
	AssessedAt    time.Time `json:"assessed_at"`
	CreatedAt     time.Time `json:"created_at"`
}

// OCMCommunication tracks targeted change enablement communications and campaigns
type OCMCommunication struct {
	ID            string     `json:"id"`
	WorkspaceID   string     `json:"workspace_id"`
	ProgramID     string     `json:"program_id"`
	Channel       string     `json:"channel"`
	Title         string     `json:"title"`
	AudienceGroup string     `json:"audience_group"`
	Message       string     `json:"message,omitempty"`
	OwnerID       string     `json:"owner_id,omitempty"`
	Status        string     `json:"status"`
	ScheduledAt   *time.Time `json:"scheduled_at,omitempty"`
	SentAt        *time.Time `json:"sent_at,omitempty"`
	CreatedAt     time.Time  `json:"created_at"`
	UpdatedAt     time.Time  `json:"updated_at"`
}
