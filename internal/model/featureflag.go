package model

import (
	"errors"
	"strings"
	"time"
)

// FeatureFlagType represents the value type returned by a feature flag
type FeatureFlagType string

const (
	FlagTypeBoolean FeatureFlagType = "boolean"
	FlagTypeString  FeatureFlagType = "string"
	FlagTypeNumber  FeatureFlagType = "number"
	FlagTypeJSON    FeatureFlagType = "json"
)

// FeatureFlagStatus represents the lifecycle state of a feature flag
type FeatureFlagStatus string

const (
	FlagStatusActive   FeatureFlagStatus = "active"
	FlagStatusStale    FeatureFlagStatus = "stale"
	FlagStatusArchived FeatureFlagStatus = "archived"
)

// TargetingOperator represents the comparison operator for a targeting rule
type TargetingOperator string

const (
	FlagOpEquals      TargetingOperator = "eq"
	FlagOpNotEquals   TargetingOperator = "neq"
	FlagOpIn          TargetingOperator = "in"
	FlagOpContains    TargetingOperator = "contains"
	FlagOpGreaterThan TargetingOperator = "gt"
	FlagOpLessThan    TargetingOperator = "lt"
)

// EvaluationReason explains why a feature flag evaluation returned a particular value
type EvaluationReason string

const (
	EvalReasonDisabled          EvaluationReason = "disabled"
	EvalReasonRuleMatch         EvaluationReason = "rule_match"
	EvalReasonPercentageRollout EvaluationReason = "percentage_rollout"
	EvalReasonDefault           EvaluationReason = "default"
)

// ExperimentStatus represents the lifecycle state of an A/B experiment linked to a flag
type ExperimentStatus string

const (
	ExperimentStatusDraft     ExperimentStatus = "draft"
	ExperimentStatusRunning   ExperimentStatus = "running"
	ExperimentStatusConcluded ExperimentStatus = "concluded"
	ExperimentStatusAborted   ExperimentStatus = "aborted"
)

// FeatureFlag represents a managed feature toggle for progressive delivery
type FeatureFlag struct {
	ID                string            `json:"id"`
	WorkspaceID       string            `json:"workspace_id"`
	Key               string            `json:"key"`
	Name              string            `json:"name"`
	Description       string            `json:"description,omitempty"`
	FlagType          FeatureFlagType   `json:"flag_type"`
	DefaultValue      string            `json:"default_value"`
	Enabled           bool              `json:"enabled"`
	Environment       string            `json:"environment"`
	RolloutPercentage float64           `json:"rollout_percentage"`
	Owner             string            `json:"owner"`
	Tags              string            `json:"tags,omitempty"`
	Status            FeatureFlagStatus `json:"status"`
	CreatedAt         time.Time         `json:"created_at"`
	UpdatedAt         time.Time         `json:"updated_at"`
}

// TargetingRule represents a prioritized audience targeting rule on a feature flag
type TargetingRule struct {
	ID                string            `json:"id"`
	WorkspaceID       string            `json:"workspace_id"`
	FlagID            string            `json:"flag_id"`
	Priority          int               `json:"priority"`
	Attribute         string            `json:"attribute"`
	Operator          TargetingOperator `json:"operator"`
	TargetValues      string            `json:"target_values"`
	ServeValue        string            `json:"serve_value"`
	RolloutPercentage float64           `json:"rollout_percentage"`
	Enabled           bool              `json:"enabled"`
	CreatedAt         time.Time         `json:"created_at"`
	UpdatedAt         time.Time         `json:"updated_at"`
}

// FlagEvaluation records an audit log entry of a flag evaluation for a subject
type FlagEvaluation struct {
	ID            string           `json:"id"`
	WorkspaceID   string           `json:"workspace_id"`
	FlagID        string           `json:"flag_id"`
	SubjectKey    string           `json:"subject_key"`
	Environment   string           `json:"environment"`
	ServedValue   string           `json:"served_value"`
	MatchedRuleID string           `json:"matched_rule_id,omitempty"`
	Reason        EvaluationReason `json:"reason"`
	EvaluatedAt   time.Time        `json:"evaluated_at"`
}

// FlagExperiment represents a controlled A/B or multivariate experiment backed by a flag
type FlagExperiment struct {
	ID               string           `json:"id"`
	WorkspaceID      string           `json:"workspace_id"`
	FlagID           string           `json:"flag_id"`
	Name             string           `json:"name"`
	Hypothesis       string           `json:"hypothesis"`
	ControlVariant   string           `json:"control_variant"`
	TreatmentVariant string           `json:"treatment_variant"`
	MetricName       string           `json:"metric_name"`
	SampleSize       int              `json:"sample_size"`
	Status           ExperimentStatus `json:"status"`
	WinningVariant   string           `json:"winning_variant,omitempty"`
	ConfidenceLevel  float64          `json:"confidence_level"`
	StartedAt        *time.Time       `json:"started_at,omitempty"`
	ConcludedAt      *time.Time       `json:"concluded_at,omitempty"`
	CreatedAt        time.Time        `json:"created_at"`
	UpdatedAt        time.Time        `json:"updated_at"`
}

// CreateFeatureFlagRequest is the payload to create a new feature flag
type CreateFeatureFlagRequest struct {
	WorkspaceID       string          `json:"workspace_id"`
	Key               string          `json:"key"`
	Name              string          `json:"name"`
	Description       string          `json:"description,omitempty"`
	FlagType          FeatureFlagType `json:"flag_type"`
	DefaultValue      string          `json:"default_value"`
	Enabled           bool            `json:"enabled"`
	Environment       string          `json:"environment"`
	RolloutPercentage float64         `json:"rollout_percentage"`
	Owner             string          `json:"owner"`
	Tags              string          `json:"tags,omitempty"`
}

// Validate checks CreateFeatureFlagRequest fields
func (r *CreateFeatureFlagRequest) Validate() error {
	if strings.TrimSpace(r.Name) == "" {
		return errors.New("flag name is required")
	}
	if r.RolloutPercentage < 0 || r.RolloutPercentage > 100 {
		return errors.New("rollout_percentage must be between 0 and 100")
	}
	return nil
}

// UpdateFeatureFlagRequest is the payload to update a feature flag
type UpdateFeatureFlagRequest struct {
	Name              *string            `json:"name,omitempty"`
	Description       *string            `json:"description,omitempty"`
	DefaultValue      *string            `json:"default_value,omitempty"`
	Enabled           *bool              `json:"enabled,omitempty"`
	Environment       *string            `json:"environment,omitempty"`
	RolloutPercentage *float64           `json:"rollout_percentage,omitempty"`
	Owner             *string            `json:"owner,omitempty"`
	Tags              *string            `json:"tags,omitempty"`
	Status            *FeatureFlagStatus `json:"status,omitempty"`
}

// CreateTargetingRuleRequest is the payload to attach a targeting rule to a flag
type CreateTargetingRuleRequest struct {
	WorkspaceID       string            `json:"workspace_id"`
	FlagID            string            `json:"flag_id"`
	Priority          int               `json:"priority"`
	Attribute         string            `json:"attribute"`
	Operator          TargetingOperator `json:"operator"`
	TargetValues      string            `json:"target_values"`
	ServeValue        string            `json:"serve_value"`
	RolloutPercentage float64           `json:"rollout_percentage"`
	Enabled           *bool             `json:"enabled,omitempty"`
}

// Validate checks CreateTargetingRuleRequest fields
func (r *CreateTargetingRuleRequest) Validate() error {
	if strings.TrimSpace(r.FlagID) == "" {
		return errors.New("flag_id is required")
	}
	if strings.TrimSpace(r.Attribute) == "" {
		return errors.New("attribute is required")
	}
	if strings.TrimSpace(r.ServeValue) == "" {
		return errors.New("serve_value is required")
	}
	if r.RolloutPercentage < 0 || r.RolloutPercentage > 100 {
		return errors.New("rollout_percentage must be between 0 and 100")
	}
	return nil
}

// EvaluateFlagRequest is the payload to evaluate a feature flag for a subject
type EvaluateFlagRequest struct {
	SubjectKey  string            `json:"subject_key"`
	Environment string            `json:"environment,omitempty"`
	Attributes  map[string]string `json:"attributes,omitempty"`
}

// Validate checks EvaluateFlagRequest fields
func (r *EvaluateFlagRequest) Validate() error {
	if strings.TrimSpace(r.SubjectKey) == "" {
		return errors.New("subject_key is required")
	}
	return nil
}

// CreateFlagExperimentRequest is the payload to create a feature flag experiment
type CreateFlagExperimentRequest struct {
	WorkspaceID      string `json:"workspace_id"`
	FlagID           string `json:"flag_id"`
	Name             string `json:"name"`
	Hypothesis       string `json:"hypothesis"`
	ControlVariant   string `json:"control_variant"`
	TreatmentVariant string `json:"treatment_variant"`
	MetricName       string `json:"metric_name"`
	SampleSize       int    `json:"sample_size"`
}

// Validate checks CreateFlagExperimentRequest fields
func (r *CreateFlagExperimentRequest) Validate() error {
	if strings.TrimSpace(r.FlagID) == "" {
		return errors.New("flag_id is required")
	}
	if strings.TrimSpace(r.Name) == "" {
		return errors.New("experiment name is required")
	}
	if strings.TrimSpace(r.MetricName) == "" {
		return errors.New("metric_name is required")
	}
	return nil
}

// ConcludeExperimentRequest is the payload to conclude a running experiment
type ConcludeExperimentRequest struct {
	Status          ExperimentStatus `json:"status,omitempty"`
	WinningVariant  string           `json:"winning_variant"`
	ConfidenceLevel float64          `json:"confidence_level"`
	SampleSize      int              `json:"sample_size,omitempty"`
}

// FeatureFlagFilter filters feature flag queries
type FeatureFlagFilter struct {
	WorkspaceID string
	Environment string
	Status      string
	Enabled     *bool
	Search      string
	Limit       int
	Offset      int
}

// FlagEvaluationFilter filters flag evaluation log queries
type FlagEvaluationFilter struct {
	WorkspaceID string
	FlagID      string
	SubjectKey  string
	Reason      string
	Limit       int
	Offset      int
}

// FlagExperimentFilter filters experiment queries
type FlagExperimentFilter struct {
	WorkspaceID string
	FlagID      string
	Status      string
	Limit       int
	Offset      int
}

// FeatureFlagAnalytics summarizes workspace feature flagging & experimentation health
type FeatureFlagAnalytics struct {
	WorkspaceID          string         `json:"workspace_id"`
	TotalFlags           int            `json:"total_flags"`
	EnabledFlags         int            `json:"enabled_flags"`
	StaleFlags           int            `json:"stale_flags"`
	ArchivedFlags        int            `json:"archived_flags"`
	ActiveTargetingRules int            `json:"active_targeting_rules"`
	TotalEvaluations     int            `json:"total_evaluations"`
	RunningExperiments   int            `json:"running_experiments"`
	ConcludedExperiments int            `json:"concluded_experiments"`
	EnvironmentBreakdown map[string]int `json:"environment_breakdown"`
	FlagHygieneScore     float64        `json:"flag_hygiene_score"`
	EvaluatedAt          time.Time      `json:"evaluated_at"`
}
