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
