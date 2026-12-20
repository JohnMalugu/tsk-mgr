package model

import (
	"errors"
	"strings"
	"time"
)

// RunbookCategory categorizes an operational runbook or playbook
type RunbookCategory string

const (
	RunbookCatIncidentResponse RunbookCategory = "incident_response"
	RunbookCatMaintenance      RunbookCategory = "maintenance"
	RunbookCatDeployment       RunbookCategory = "deployment"
	RunbookCatRollback         RunbookCategory = "rollback"
	RunbookCatScaling          RunbookCategory = "scaling"
	RunbookCatSecurity         RunbookCategory = "security"
)

// RunbookAutomationLevel indicates how automated a runbook's execution is
type RunbookAutomationLevel string

const (
	RunbookAutoManual        RunbookAutomationLevel = "manual"
	RunbookAutoSemiAutomated RunbookAutomationLevel = "semi_automated"
	RunbookAutoFullyAuto     RunbookAutomationLevel = "fully_automated"
)

// RunbookExecStatus represents the outcome of a runbook execution
type RunbookExecStatus string

const (
	RunbookExecRunning   RunbookExecStatus = "running"
	RunbookExecSucceeded RunbookExecStatus = "succeeded"
	RunbookExecFailed    RunbookExecStatus = "failed"
	RunbookExecAborted   RunbookExecStatus = "aborted"
)

// OpsRunbook represents an operational runbook or automated playbook
type OpsRunbook struct {
	ID               string                 `json:"id"`
	WorkspaceID      string                 `json:"workspace_id"`
	Code             string                 `json:"code"`
	Title            string                 `json:"title"`
	Category         RunbookCategory        `json:"category"`
	ServiceName      string                 `json:"service_name"`
	AutomationLevel  RunbookAutomationLevel `json:"automation_level"`
	EstimatedMinutes int                    `json:"estimated_minutes"`
	StepsMarkdown    string                 `json:"steps_markdown,omitempty"`
	Status           string                 `json:"status"`
	Owner            string                 `json:"owner,omitempty"`
	ExecutionCount   int                    `json:"execution_count"`
	CreatedAt        time.Time              `json:"created_at"`
	UpdatedAt        time.Time              `json:"updated_at"`
}

// OpsRunbookExecution records an audit trail of a runbook invocation
type OpsRunbookExecution struct {
	ID              string            `json:"id"`
	WorkspaceID     string            `json:"workspace_id"`
	RunbookID       string            `json:"runbook_id"`
	TriggeredBy     string            `json:"triggered_by"`
	TriggerSource   string            `json:"trigger_source"`
	Environment     string            `json:"environment"`
	Status          RunbookExecStatus `json:"status"`
	DurationSeconds int               `json:"duration_seconds"`
	OutputSummary   string            `json:"output_summary,omitempty"`
	StartedAt       time.Time         `json:"started_at"`
	CompletedAt     *time.Time        `json:"completed_at,omitempty"`
}

// CreateOpsRunbookRequest registers a new operational runbook
type CreateOpsRunbookRequest struct {
	WorkspaceID      string                 `json:"workspace_id"`
	Title            string                 `json:"title"`
	Category         RunbookCategory        `json:"category"`
	ServiceName      string                 `json:"service_name"`
	AutomationLevel  RunbookAutomationLevel `json:"automation_level"`
	EstimatedMinutes int                    `json:"estimated_minutes"`
	StepsMarkdown    string                 `json:"steps_markdown,omitempty"`
	Owner            string                 `json:"owner,omitempty"`
}

// Validate checks CreateOpsRunbookRequest fields
func (r *CreateOpsRunbookRequest) Validate() error {
	if strings.TrimSpace(r.Title) == "" {
		return errors.New("runbook title is required")
	}
	if strings.TrimSpace(r.ServiceName) == "" {
		return errors.New("service_name is required")
	}
	return nil
}

// TriggerRunbookRequest starts a new runbook execution
type TriggerRunbookRequest struct {
	WorkspaceID   string `json:"workspace_id"`
	RunbookID     string `json:"runbook_id"`
	TriggeredBy   string `json:"triggered_by"`
	TriggerSource string `json:"trigger_source,omitempty"`
	Environment   string `json:"environment,omitempty"`
}

// Validate checks TriggerRunbookRequest fields
func (r *TriggerRunbookRequest) Validate() error {
	if strings.TrimSpace(r.RunbookID) == "" {
		return errors.New("runbook_id is required")
	}
	return nil
}

// CompleteRunbookExecutionRequest finishes a running runbook execution
type CompleteRunbookExecutionRequest struct {
	Status          RunbookExecStatus `json:"status"`
	DurationSeconds int               `json:"duration_seconds"`
	OutputSummary   string            `json:"output_summary,omitempty"`
}

// RunbookFilter filters runbook listing queries
type RunbookFilter struct {
	WorkspaceID     string
	Category        string
	ServiceName     string
	AutomationLevel string
	Search          string
	Limit           int
	Offset          int
}

// RunbookExecutionFilter filters runbook execution audit queries
type RunbookExecutionFilter struct {
	WorkspaceID string
	RunbookID   string
	Status      string
	Limit       int
	Offset      int
}

// RunbookAnalytics summarizes workspace operational automation and playbook execution health
type RunbookAnalytics struct {
	WorkspaceID                string         `json:"workspace_id"`
	TotalRunbooks              int            `json:"total_runbooks"`
	AutomatedRunbooks          int            `json:"automated_runbooks"`
	AutomationCoveragePct      float64        `json:"automation_coverage_pct"`
	TotalExecutions            int            `json:"total_executions"`
	SucceededExecutions        int            `json:"succeeded_executions"`
	FailedExecutions           int            `json:"failed_executions"`
	ExecutionSuccessRatePct    float64        `json:"execution_success_rate_pct"`
	AvgDurationSeconds         float64        `json:"avg_duration_seconds"`
	CategoryBreakdown          map[string]int `json:"category_breakdown"`
	OperationalAutomationIndex float64        `json:"operational_automation_index"`
	EvaluatedAt                time.Time      `json:"evaluated_at"`
}

// RunbookStepType categorizes the action performed by an individual runbook step
type RunbookStepType string

const (
	RunbookStepShell       RunbookStepType = "shell"
	RunbookStepHTTPWebhook RunbookStepType = "http_webhook"
	RunbookStepManualCheck RunbookStepType = "manual_check"
	RunbookStepK8sRollout  RunbookStepType = "k8s_rollout"
	RunbookStepDBQuery     RunbookStepType = "db_query"
)

// OpsRunbookStep represents a single ordered step within an operational runbook
type OpsRunbookStep struct {
	ID              string          `json:"id"`
	WorkspaceID     string          `json:"workspace_id"`
	RunbookID       string          `json:"runbook_id"`
	StepOrder       int             `json:"step_order"`
	Title           string          `json:"title"`
	StepType        RunbookStepType `json:"step_type"`
	CommandOrURL    string          `json:"command_or_url,omitempty"`
	TimeoutSeconds  int             `json:"timeout_seconds"`
	ContinueOnError bool            `json:"continue_on_error"`
	CreatedAt       time.Time       `json:"created_at"`
}

// CreateOpsRunbookStepRequest attaches an ordered step to a runbook
type CreateOpsRunbookStepRequest struct {
	WorkspaceID     string          `json:"workspace_id"`
	RunbookID       string          `json:"runbook_id"`
	StepOrder       int             `json:"step_order"`
	Title           string          `json:"title"`
	StepType        RunbookStepType `json:"step_type"`
	CommandOrURL    string          `json:"command_or_url,omitempty"`
	TimeoutSeconds  int             `json:"timeout_seconds"`
	ContinueOnError bool            `json:"continue_on_error"`
}

// Validate checks CreateOpsRunbookStepRequest fields
func (r *CreateOpsRunbookStepRequest) Validate() error {
	if strings.TrimSpace(r.RunbookID) == "" {
		return errors.New("runbook_id is required")
	}
	if strings.TrimSpace(r.Title) == "" {
		return errors.New("step title is required")
	}
	return nil
}

// OpsRunbookSchedule represents a recurring cron schedule for an automated runbook
type OpsRunbookSchedule struct {
	ID          string     `json:"id"`
	WorkspaceID string     `json:"workspace_id"`
	RunbookID   string     `json:"runbook_id"`
	CronExpr    string     `json:"cron_expr"`
	Environment string     `json:"environment"`
	Enabled     bool       `json:"enabled"`
	LastRunAt   *time.Time `json:"last_run_at,omitempty"`
	NextRunAt   *time.Time `json:"next_run_at,omitempty"`
	CreatedBy   string     `json:"created_by,omitempty"`
	CreatedAt   time.Time  `json:"created_at"`
	UpdatedAt   time.Time  `json:"updated_at"`
}

// CreateOpsRunbookScheduleRequest configures a recurring runbook schedule
type CreateOpsRunbookScheduleRequest struct {
	WorkspaceID string `json:"workspace_id"`
	RunbookID   string `json:"runbook_id"`
	CronExpr    string `json:"cron_expr"`
	Environment string `json:"environment,omitempty"`
	Enabled     *bool  `json:"enabled,omitempty"`
	CreatedBy   string `json:"created_by,omitempty"`
}

// Validate checks CreateOpsRunbookScheduleRequest fields
func (r *CreateOpsRunbookScheduleRequest) Validate() error {
	if strings.TrimSpace(r.RunbookID) == "" {
		return errors.New("runbook_id is required")
	}
	if strings.TrimSpace(r.CronExpr) == "" {
		return errors.New("cron_expr is required")
	}
	return nil
}

// OpsRunbookApprovalStatus represents the decision state of an execution approval gate
type OpsRunbookApprovalStatus string

const (
	RunbookApprovalPending  OpsRunbookApprovalStatus = "pending"
	RunbookApprovalApproved OpsRunbookApprovalStatus = "approved"
	RunbookApprovalRejected OpsRunbookApprovalStatus = "rejected"
)

// OpsRunbookApproval records a peer-approval gate for a high-risk runbook execution
type OpsRunbookApproval struct {
	ID          string                   `json:"id"`
	WorkspaceID string                   `json:"workspace_id"`
	ExecutionID string                   `json:"execution_id"`
	RequestedBy string                   `json:"requested_by"`
	Approver    string                   `json:"approver,omitempty"`
	Status      OpsRunbookApprovalStatus `json:"status"`
	Comment     string                   `json:"comment,omitempty"`
	DecidedAt   *time.Time               `json:"decided_at,omitempty"`
	CreatedAt   time.Time                `json:"created_at"`
}

// RequestRunbookApprovalRequest creates a pending approval gate for an execution
type RequestRunbookApprovalRequest struct {
	WorkspaceID string `json:"workspace_id"`
	ExecutionID string `json:"execution_id"`
	RequestedBy string `json:"requested_by"`
	Comment     string `json:"comment,omitempty"`
}

// Validate checks RequestRunbookApprovalRequest fields
func (r *RequestRunbookApprovalRequest) Validate() error {
	if strings.TrimSpace(r.ExecutionID) == "" {
		return errors.New("execution_id is required")
	}
	return nil
}

// DecideRunbookApprovalRequest approves or rejects a pending execution gate
type DecideRunbookApprovalRequest struct {
	Approver string                   `json:"approver"`
	Status   OpsRunbookApprovalStatus `json:"status"`
	Comment  string                   `json:"comment,omitempty"`
}

// UpdateOpsRunbookRequest updates an operational runbook's metadata or automation level
type UpdateOpsRunbookRequest struct {
	Title            *string                 `json:"title,omitempty"`
	AutomationLevel  *RunbookAutomationLevel `json:"automation_level,omitempty"`
	EstimatedMinutes *int                    `json:"estimated_minutes,omitempty"`
	StepsMarkdown    *string                 `json:"steps_markdown,omitempty"`
	Status           *string                 `json:"status,omitempty"`
}

// OpsRunbookScheduleFilter filters runbook schedule queries
type OpsRunbookScheduleFilter struct {
	WorkspaceID string
	RunbookID   string
	Enabled     *bool
	Limit       int
	Offset      int
}

// OpsRunbookApprovalFilter filters runbook approval gate queries
type OpsRunbookApprovalFilter struct {
	WorkspaceID string
	ExecutionID string
	Status      string
	Limit       int
	Offset      int
}
