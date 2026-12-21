package model

import (
	"errors"
	"strings"
	"time"
)

// PipelineEngine represents the execution engine of a data pipeline
type PipelineEngine string

const (
	PipelineEngineSpark    PipelineEngine = "spark"
	PipelineEngineAirflow  PipelineEngine = "airflow"
	PipelineEngineDBT      PipelineEngine = "dbt"
	PipelineEngineFlink    PipelineEngine = "flink"
	PipelineEngineBigQuery PipelineEngine = "bigquery"
	PipelineEngineCustom   PipelineEngine = "custom"
)

// DataPipelineStatus represents the operational state of a data pipeline
type DataPipelineStatus string

const (
	DataPipelineStatusActive     DataPipelineStatus = "active"
	DataPipelineStatusPaused     DataPipelineStatus = "paused"
	DataPipelineStatusDeprecated DataPipelineStatus = "deprecated"
)

// DataPipeline represents an enterprise ETL/ELT or streaming data pipeline
type DataPipeline struct {
	ID            string         `json:"id"`
	WorkspaceID   string         `json:"workspace_id"`
	Code          string         `json:"code"`
	Name          string         `json:"name"`
	Engine        PipelineEngine `json:"engine"`
	SourceSystem  string         `json:"source_system"`
	TargetSystem  string         `json:"target_system"`
	ScheduleCron  string         `json:"schedule_cron,omitempty"`
	Owner         string         `json:"owner,omitempty"`
	SLACommitMins int                `json:"sla_commit_mins"`
	Status        DataPipelineStatus `json:"status"`
	RunCount      int                `json:"run_count"`
	CreatedAt     time.Time      `json:"created_at"`
	UpdatedAt     time.Time      `json:"updated_at"`
}

// CreateDataPipelineRequest creates a new enterprise data pipeline
type CreateDataPipelineRequest struct {
	WorkspaceID   string         `json:"workspace_id"`
	Name          string         `json:"name"`
	Engine        PipelineEngine `json:"engine"`
	SourceSystem  string         `json:"source_system"`
	TargetSystem  string         `json:"target_system"`
	ScheduleCron  string         `json:"schedule_cron,omitempty"`
	Owner         string         `json:"owner,omitempty"`
	SLACommitMins int            `json:"sla_commit_mins"`
}

// Validate checks CreateDataPipelineRequest fields
func (r *CreateDataPipelineRequest) Validate() error {
	if strings.TrimSpace(r.Name) == "" {
		return errors.New("pipeline name is required")
	}
	if strings.TrimSpace(r.SourceSystem) == "" {
		return errors.New("source_system is required")
	}
	if strings.TrimSpace(r.TargetSystem) == "" {
		return errors.New("target_system is required")
	}
	return nil
}

// UpdateDataPipelineRequest updates metadata or status of a data pipeline
type UpdateDataPipelineRequest struct {
	Name          *string         `json:"name,omitempty"`
	ScheduleCron  *string         `json:"schedule_cron,omitempty"`
	Owner         *string         `json:"owner,omitempty"`
	SLACommitMins *int                `json:"sla_commit_mins,omitempty"`
	Status        *DataPipelineStatus `json:"status,omitempty"`
}

// DataPipelineRunStatus represents the outcome of a data pipeline run
type DataPipelineRunStatus string

const (
	DataPipelineRunRunning   DataPipelineRunStatus = "running"
	DataPipelineRunSucceeded DataPipelineRunStatus = "succeeded"
	DataPipelineRunFailed    DataPipelineRunStatus = "failed"
	DataPipelineRunCancelled DataPipelineRunStatus = "cancelled"
)

// DataPipelineRun records a single execution of a data pipeline
type DataPipelineRun struct {
	ID              string                `json:"id"`
	WorkspaceID     string                `json:"workspace_id"`
	PipelineID      string                `json:"pipeline_id"`
	TriggeredBy     string                `json:"triggered_by"`
	TriggerType     string                `json:"trigger_type"`
	Status          DataPipelineRunStatus `json:"status"`
	RowsProcessed   int64                 `json:"rows_processed"`
	BytesProcessed  int64                 `json:"bytes_processed"`
	DurationSeconds int                   `json:"duration_seconds"`
	ErrorMessage    string                `json:"error_message,omitempty"`
	StartedAt       time.Time             `json:"started_at"`
	CompletedAt     *time.Time            `json:"completed_at,omitempty"`
}

// TriggerPipelineRunRequest starts a new data pipeline run
type TriggerPipelineRunRequest struct {
	WorkspaceID string `json:"workspace_id"`
	PipelineID  string `json:"pipeline_id"`
	TriggeredBy string `json:"triggered_by"`
	TriggerType string `json:"trigger_type,omitempty"`
}

// Validate checks TriggerPipelineRunRequest fields
func (r *TriggerPipelineRunRequest) Validate() error {
	if strings.TrimSpace(r.PipelineID) == "" {
		return errors.New("pipeline_id is required")
	}
	return nil
}

// CompletePipelineRunRequest finishes a running data pipeline execution
type CompletePipelineRunRequest struct {
	Status          DataPipelineRunStatus `json:"status"`
	RowsProcessed   int64                 `json:"rows_processed"`
	BytesProcessed  int64                 `json:"bytes_processed"`
	DurationSeconds int                   `json:"duration_seconds"`
	ErrorMessage    string                `json:"error_message,omitempty"`
}

// QualityCheckStatus represents the result of a data quality assertion
type QualityCheckStatus string

const (
	QualityCheckPassed QualityCheckStatus = "passed"
	QualityCheckWarned QualityCheckStatus = "warned"
	QualityCheckFailed QualityCheckStatus = "failed"
)

// PipelineQualityCheck records a data quality assertion evaluated on a pipeline run
type PipelineQualityCheck struct {
	ID          string             `json:"id"`
	WorkspaceID string             `json:"workspace_id"`
	PipelineID  string             `json:"pipeline_id"`
	RunID       string             `json:"run_id,omitempty"`
	CheckName   string             `json:"check_name"`
	Dimension   string             `json:"dimension"`
	Status      QualityCheckStatus `json:"status"`
	FailedRows  int64              `json:"failed_rows"`
	Details     string             `json:"details,omitempty"`
	EvaluatedAt time.Time          `json:"evaluated_at"`
}

// RecordQualityCheckRequest logs a data quality assertion result
type RecordQualityCheckRequest struct {
	WorkspaceID string             `json:"workspace_id"`
	PipelineID  string             `json:"pipeline_id"`
	RunID       string             `json:"run_id,omitempty"`
	CheckName   string             `json:"check_name"`
	Dimension   string             `json:"dimension,omitempty"`
	Status      QualityCheckStatus `json:"status"`
	FailedRows  int64              `json:"failed_rows"`
	Details     string             `json:"details,omitempty"`
}

// Validate checks RecordQualityCheckRequest fields
func (r *RecordQualityCheckRequest) Validate() error {
	if strings.TrimSpace(r.PipelineID) == "" {
		return errors.New("pipeline_id is required")
	}
	if strings.TrimSpace(r.CheckName) == "" {
		return errors.New("check_name is required")
	}
	return nil
}

// SchemaContract defines an enforced data schema contract for a pipeline dataset
type SchemaContract struct {
	ID               string    `json:"id"`
	WorkspaceID      string    `json:"workspace_id"`
	PipelineID       string    `json:"pipeline_id"`
	DatasetName      string    `json:"dataset_name"`
	Version          string    `json:"version"`
	Format           string    `json:"format"`
	Compatibility    string    `json:"compatibility"`
	BreakingDetected bool      `json:"breaking_detected"`
	Owner            string    `json:"owner,omitempty"`
	CreatedAt        time.Time `json:"created_at"`
	UpdatedAt        time.Time `json:"updated_at"`
}

// CreateSchemaContractRequest registers a schema contract for a pipeline
type CreateSchemaContractRequest struct {
	WorkspaceID      string `json:"workspace_id"`
	PipelineID       string `json:"pipeline_id"`
	DatasetName      string `json:"dataset_name"`
	Version          string `json:"version"`
	Format           string `json:"format,omitempty"`
	Compatibility    string `json:"compatibility,omitempty"`
	BreakingDetected bool   `json:"breaking_detected"`
	Owner            string `json:"owner,omitempty"`
}

// Validate checks CreateSchemaContractRequest fields
func (r *CreateSchemaContractRequest) Validate() error {
	if strings.TrimSpace(r.PipelineID) == "" {
		return errors.New("pipeline_id is required")
	}
	if strings.TrimSpace(r.DatasetName) == "" {
		return errors.New("dataset_name is required")
	}
	if strings.TrimSpace(r.Version) == "" {
		return errors.New("version is required")
	}
	return nil
}

// DataPipelineFilter filters data pipeline listing queries
type DataPipelineFilter struct {
	WorkspaceID string
	Engine      string
	Status      string
	Search      string
	Limit       int
	Offset      int
}

// DataPipelineRunFilter filters pipeline run queries
type DataPipelineRunFilter struct {
	WorkspaceID string
	PipelineID  string
	Status      string
	Limit       int
	Offset      int
}

// QualityCheckFilter filters data quality check queries
type QualityCheckFilter struct {
	WorkspaceID string
	PipelineID  string
	Status      string
	Limit       int
	Offset      int
}

// SchemaContractFilter filters schema contract queries
type SchemaContractFilter struct {
	WorkspaceID string
	PipelineID  string
	Limit       int
	Offset      int
}

// DataPipelineAnalytics summarizes workspace ETL pipeline health, quality, and contract integrity
type DataPipelineAnalytics struct {
	WorkspaceID          string         `json:"workspace_id"`
	TotalPipelines       int            `json:"total_pipelines"`
	ActivePipelines      int            `json:"active_pipelines"`
	TotalRuns            int            `json:"total_runs"`
	SucceededRuns        int            `json:"succeeded_runs"`
	FailedRuns           int            `json:"failed_runs"`
	RunSuccessRatePct    float64        `json:"run_success_rate_pct"`
	TotalRowsProcessed   int64          `json:"total_rows_processed"`
	AvgDurationSeconds   float64        `json:"avg_duration_seconds"`
	QualityChecksTotal   int            `json:"quality_checks_total"`
	QualityChecksPassed  int            `json:"quality_checks_passed"`
	QualityPassRatePct   float64        `json:"quality_pass_rate_pct"`
	TotalSchemaContracts int            `json:"total_schema_contracts"`
	BreakingContracts    int            `json:"breaking_contracts"`
	EngineBreakdown      map[string]int `json:"engine_breakdown"`
	DataReliabilityScore float64        `json:"data_reliability_score"`
	EvaluatedAt          time.Time      `json:"evaluated_at"`
}
