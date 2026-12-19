package model

import (
	"errors"
	"strings"
	"time"
)

// PostmortemStatus represents the publication lifecycle of an incident postmortem
type PostmortemStatus string

const (
	PMStatusDraft     PostmortemStatus = "draft"
	PMStatusInReview  PostmortemStatus = "in_review"
	PMStatusPublished PostmortemStatus = "published"
)

// PostmortemActionCategory categorizes follow-up remediation work from a postmortem
type PostmortemActionCategory string

const (
	PMActionDetection     PostmortemActionCategory = "detection"
	PMActionMitigation    PostmortemActionCategory = "mitigation"
	PMActionPrevention    PostmortemActionCategory = "prevention"
	PMActionProcess       PostmortemActionCategory = "process"
	PMActionDocumentation PostmortemActionCategory = "documentation"
)

// Postmortem represents a blameless incident retrospective report
type Postmortem struct {
	ID                    string           `json:"id"`
	WorkspaceID           string           `json:"workspace_id"`
	Code                  string           `json:"code"`
	IncidentRef           string           `json:"incident_ref"`
	Title                 string           `json:"title"`
	Severity              string           `json:"severity"`
	ImpactSummary         string           `json:"impact_summary"`
	RootCause             string           `json:"root_cause"`
	ContributingFactors   string           `json:"contributing_factors,omitempty"`
	DetectionMinutes      float64          `json:"detection_minutes"`
	MitigationMinutes     float64          `json:"mitigation_minutes"`
	CustomerImpactMinutes float64          `json:"customer_impact_minutes"`
	Status                PostmortemStatus `json:"status"`
	Author                string           `json:"author"`
	PublishedAt           *time.Time       `json:"published_at,omitempty"`
	CreatedAt             time.Time        `json:"created_at"`
	UpdatedAt             time.Time        `json:"updated_at"`
}

// PostmortemActionItem represents a tracked follow-up remediation task from a postmortem
type PostmortemActionItem struct {
	ID           string                   `json:"id"`
	WorkspaceID  string                   `json:"workspace_id"`
	PostmortemID string                   `json:"postmortem_id"`
	Title        string                   `json:"title"`
	Category     PostmortemActionCategory `json:"category"`
	Priority     string                   `json:"priority"`
	Owner        string                   `json:"owner"`
	Status       string                   `json:"status"`
	DueDate      *time.Time               `json:"due_date,omitempty"`
	CompletedAt  *time.Time               `json:"completed_at,omitempty"`
	CreatedAt    time.Time                `json:"created_at"`
	UpdatedAt    time.Time                `json:"updated_at"`
}

// CreatePostmortemRequest is the payload to author a new blameless postmortem
type CreatePostmortemRequest struct {
	WorkspaceID           string  `json:"workspace_id"`
	IncidentRef           string  `json:"incident_ref"`
	Title                 string  `json:"title"`
	Severity              string  `json:"severity"`
	ImpactSummary         string  `json:"impact_summary"`
	RootCause             string  `json:"root_cause"`
	ContributingFactors   string  `json:"contributing_factors,omitempty"`
	DetectionMinutes      float64 `json:"detection_minutes"`
	MitigationMinutes     float64 `json:"mitigation_minutes"`
	CustomerImpactMinutes float64 `json:"customer_impact_minutes"`
	Author                string  `json:"author"`
}

// Validate checks CreatePostmortemRequest fields
func (r *CreatePostmortemRequest) Validate() error {
	if strings.TrimSpace(r.Title) == "" {
		return errors.New("postmortem title is required")
	}
	if strings.TrimSpace(r.RootCause) == "" {
		return errors.New("root_cause is required")
	}
	return nil
}

// CreatePostmortemActionRequest attaches a follow-up action item to a postmortem
type CreatePostmortemActionRequest struct {
	WorkspaceID  string                   `json:"workspace_id"`
	PostmortemID string                   `json:"postmortem_id"`
	Title        string                   `json:"title"`
	Category     PostmortemActionCategory `json:"category"`
	Priority     string                   `json:"priority"`
	Owner        string                   `json:"owner"`
	DueInDays    int                      `json:"due_in_days,omitempty"`
}

// Validate checks CreatePostmortemActionRequest fields
func (r *CreatePostmortemActionRequest) Validate() error {
	if strings.TrimSpace(r.PostmortemID) == "" {
		return errors.New("postmortem_id is required")
	}
	if strings.TrimSpace(r.Title) == "" {
		return errors.New("action item title is required")
	}
	return nil
}

// PostmortemFilter filters postmortem listing queries
type PostmortemFilter struct {
	WorkspaceID string
	Severity    string
	Status      string
	Search      string
	Limit       int
	Offset      int
}

// PostmortemActionFilter filters postmortem action item queries
type PostmortemActionFilter struct {
	WorkspaceID  string
	PostmortemID string
	Status       string
	Priority     string
	Limit        int
	Offset       int
}

// PostmortemAnalytics summarizes workspace incident learning and remediation velocity
type PostmortemAnalytics struct {
	WorkspaceID            string         `json:"workspace_id"`
	TotalPostmortems       int            `json:"total_postmortems"`
	PublishedPostmortems   int            `json:"published_postmortems"`
	AvgDetectionMinutes    float64        `json:"avg_detection_minutes"`
	AvgMitigationMinutes   float64        `json:"avg_mitigation_minutes"`
	TotalActionItems       int            `json:"total_action_items"`
	OpenActionItems        int            `json:"open_action_items"`
	CompletedActionItems   int            `json:"completed_action_items"`
	ActionCompletionPct    float64        `json:"action_completion_pct"`
	SeverityBreakdown      map[string]int `json:"severity_breakdown"`
	LearningCultureScore   float64        `json:"learning_culture_score"`
	EvaluatedAt            time.Time      `json:"evaluated_at"`
}
