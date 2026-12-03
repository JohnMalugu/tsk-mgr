package model

import (
	"errors"
	"strings"
	"time"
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

// Request DTOs & Validation Rules

// CreateOCMProgramRequest payload for creating an OCM adoption program
type CreateOCMProgramRequest struct {
	WorkspaceID       string `json:"workspace_id"`
	Code              string `json:"code"`
	Name              string `json:"name"`
	Description       string `json:"description,omitempty"`
	ProgramType       string `json:"program_type"`
	Sponsor           string `json:"sponsor,omitempty"`
	ChangeLeadID      string `json:"change_lead_id,omitempty"`
	ImpactedHeadcount int    `json:"impacted_headcount"`
	Status            string `json:"status"`
}

func (r *CreateOCMProgramRequest) Validate() error {
	if strings.TrimSpace(r.Name) == "" {
		return errors.New("name is required")
	}
	if r.ProgramType != "" && !IsValidOCMProgramType(r.ProgramType) {
		return errors.New("invalid program_type")
	}
	if r.Status != "" && !IsValidOCMProgramStatus(r.Status) {
		return errors.New("invalid status")
	}
	if r.ImpactedHeadcount < 0 {
		return errors.New("impacted_headcount cannot be negative")
	}
	return nil
}

// UpdateOCMProgramRequest payload for updating an OCM program
type UpdateOCMProgramRequest struct {
	Name              *string `json:"name,omitempty"`
	Description       *string `json:"description,omitempty"`
	Sponsor           *string `json:"sponsor,omitempty"`
	ChangeLeadID      *string `json:"change_lead_id,omitempty"`
	ImpactedHeadcount *int    `json:"impacted_headcount,omitempty"`
	Status            *string `json:"status,omitempty"`
}

func (r *UpdateOCMProgramRequest) Validate() error {
	if r.Name != nil && strings.TrimSpace(*r.Name) == "" {
		return errors.New("name cannot be empty")
	}
	if r.Status != nil && !IsValidOCMProgramStatus(*r.Status) {
		return errors.New("invalid status")
	}
	if r.ImpactedHeadcount != nil && *r.ImpactedHeadcount < 0 {
		return errors.New("impacted_headcount cannot be negative")
	}
	return nil
}

// RecordOCMAssessmentRequest payload for logging an ADKAR readiness pulse assessment (scores 1-5)
type RecordOCMAssessmentRequest struct {
	WorkspaceID   string `json:"workspace_id"`
	ProgramID     string `json:"program_id"`
	AudienceGroup string `json:"audience_group"`
	Awareness     int    `json:"awareness"`
	Desire        int    `json:"desire"`
	Knowledge     int    `json:"knowledge"`
	Ability       int    `json:"ability"`
	Reinforcement int    `json:"reinforcement"`
	Notes         string `json:"notes,omitempty"`
	AssessedBy    string `json:"assessed_by,omitempty"`
}

func (r *RecordOCMAssessmentRequest) Validate() error {
	if strings.TrimSpace(r.ProgramID) == "" {
		return errors.New("program_id is required")
	}
	if strings.TrimSpace(r.AudienceGroup) == "" {
		return errors.New("audience_group is required")
	}
	for _, score := range []int{r.Awareness, r.Desire, r.Knowledge, r.Ability, r.Reinforcement} {
		if score < 1 || score > 5 {
			return errors.New("ADKAR dimension scores must each be between 1 and 5")
		}
	}
	return nil
}

// CreateOCMCommunicationRequest payload for scheduling or drafting a change communication
type CreateOCMCommunicationRequest struct {
	WorkspaceID   string     `json:"workspace_id"`
	ProgramID     string     `json:"program_id"`
	Channel       string     `json:"channel"`
	Title         string     `json:"title"`
	AudienceGroup string     `json:"audience_group"`
	Message       string     `json:"message,omitempty"`
	OwnerID       string     `json:"owner_id,omitempty"`
	Status        string     `json:"status"`
	ScheduledAt   *time.Time `json:"scheduled_at,omitempty"`
}

func (r *CreateOCMCommunicationRequest) Validate() error {
	if strings.TrimSpace(r.ProgramID) == "" {
		return errors.New("program_id is required")
	}
	if strings.TrimSpace(r.Title) == "" {
		return errors.New("title is required")
	}
	if strings.TrimSpace(r.AudienceGroup) == "" {
		return errors.New("audience_group is required")
	}
	if r.Channel != "" && !IsValidOCMChannel(r.Channel) {
		return errors.New("invalid channel")
	}
	if r.Status != "" && !IsValidOCMCommStatus(r.Status) {
		return errors.New("invalid status")
	}
	return nil
}

// Query Filters

// OCMProgramFilter defines query criteria for OCM programs
type OCMProgramFilter struct {
	WorkspaceID string
	ProgramType string
	Status      string
	Search      string
	Limit       int
	Offset      int
}

// OCMAssessmentFilter defines query criteria for ADKAR assessments
type OCMAssessmentFilter struct {
	WorkspaceID   string
	ProgramID     string
	AudienceGroup string
	Limit         int
	Offset        int
}

// OCMCommunicationFilter defines query criteria for change communications
type OCMCommunicationFilter struct {
	WorkspaceID string
	ProgramID   string
	Channel     string
	Status      string
	Limit       int
	Offset      int
}

// OCMAnalytics represents executive Organizational Change Management readiness KPIs
type OCMAnalytics struct {
	TotalPrograms        int            `json:"total_programs"`
	ActivePrograms       int            `json:"active_programs"`
	TotalImpactedPeople  int            `json:"total_impacted_people"`
	AvgReadinessScore    float64        `json:"avg_readiness_score"`
	TotalAssessments     int            `json:"total_assessments"`
	AvgAwareness         float64        `json:"avg_awareness"`
	AvgDesire            float64        `json:"avg_desire"`
	AvgKnowledge         float64        `json:"avg_knowledge"`
	AvgAbility           float64        `json:"avg_ability"`
	AvgReinforcement     float64        `json:"avg_reinforcement"`
	TotalCommunications  int            `json:"total_communications"`
	SentCommunications   int            `json:"sent_communications"`
	StatusDistribution   map[string]int `json:"status_distribution"`
	OCMReadinessIndex    float64        `json:"ocm_readiness_index"`
}
