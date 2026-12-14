package model

import (
	"errors"
	"strings"
	"time"
)

// SLIType represents the Service Level Indicator category measured by an SLO
type SLIType string

const (
	SLIAvailability SLIType = "availability"
	SLILatency      SLIType = "latency"
	SLIThroughput   SLIType = "throughput"
	SLIErrorRate    SLIType = "error_rate"
	SLISaturation   SLIType = "saturation"
)

// SLOStatus represents the current error-budget posture of an SLO
type SLOStatus string

const (
	SLOStatusHealthy  SLOStatus = "healthy"
	SLOStatusWarning  SLOStatus = "warning"
	SLOStatusBreached SLOStatus = "breached"
	SLOStatusPaused   SLOStatus = "paused"
)

// SLO represents a managed Service Level Objective with error budget tracking
type SLO struct {
	ID                      string    `json:"id"`
	WorkspaceID             string    `json:"workspace_id"`
	Code                    string    `json:"code"`
	Name                    string    `json:"name"`
	ServiceName             string    `json:"service_name"`
	SLIType                 SLIType   `json:"sli_type"`
	TargetPct               float64   `json:"target_pct"`
	WindowDays              int       `json:"window_days"`
	ErrorBudgetTotalMinutes float64   `json:"error_budget_total_minutes"`
	ErrorBudgetRemainingPct float64   `json:"error_budget_remaining_pct"`
	BurnRate                float64   `json:"burn_rate"`
	Status                  SLOStatus `json:"status"`
	Owner                   string    `json:"owner,omitempty"`
	CreatedAt               time.Time `json:"created_at"`
	UpdatedAt               time.Time `json:"updated_at"`
}

// CreateSLORequest is the payload to register a new SLO
type CreateSLORequest struct {
	WorkspaceID string  `json:"workspace_id"`
	Name        string  `json:"name"`
	ServiceName string  `json:"service_name"`
	SLIType     SLIType `json:"sli_type"`
	TargetPct   float64 `json:"target_pct"`
	WindowDays  int     `json:"window_days"`
	Owner       string  `json:"owner,omitempty"`
}

// Validate checks CreateSLORequest fields
func (r *CreateSLORequest) Validate() error {
	if strings.TrimSpace(r.Name) == "" {
		return errors.New("slo name is required")
	}
	if strings.TrimSpace(r.ServiceName) == "" {
		return errors.New("service_name is required")
	}
	if r.TargetPct <= 0 || r.TargetPct >= 100 {
		return errors.New("target_pct must be between 0 and 100 (exclusive)")
	}
	return nil
}

// RecordSLOBurnRequest records downtime/error consumption against an SLO error budget
type RecordSLOBurnRequest struct {
	BurnedMinutes float64 `json:"burned_minutes"`
	BurnRate      float64 `json:"burn_rate"`
}

// TelemetrySignalType represents the OpenTelemetry signal processed by a pipeline
type TelemetrySignalType string

const (
	SignalMetrics  TelemetrySignalType = "metrics"
	SignalLogs     TelemetrySignalType = "logs"
	SignalTraces   TelemetrySignalType = "traces"
	SignalProfiles TelemetrySignalType = "profiles"
)

// TelemetryPipelineStatus represents the operational status of a telemetry pipeline
type TelemetryPipelineStatus string

const (
	TelemetryPipelineActive   TelemetryPipelineStatus = "active"
	TelemetryPipelineDegraded TelemetryPipelineStatus = "degraded"
	TelemetryPipelinePaused   TelemetryPipelineStatus = "paused"
)

// TelemetryPipeline represents an observability data ingestion & routing pipeline
type TelemetryPipeline struct {
	ID              string                  `json:"id"`
	WorkspaceID     string                  `json:"workspace_id"`
	Code            string                  `json:"code"`
	Name            string                  `json:"name"`
	SignalType      TelemetrySignalType     `json:"signal_type"`
	Source          string                  `json:"source"`
	Destination     string                  `json:"destination"`
	SamplingRatePct float64                 `json:"sampling_rate_pct"`
	RetentionDays   int                     `json:"retention_days"`
	IngestGBPerDay  float64                 `json:"ingest_gb_per_day"`
	Status          TelemetryPipelineStatus `json:"status"`
	Owner           string                  `json:"owner,omitempty"`
	CreatedAt       time.Time               `json:"created_at"`
	UpdatedAt       time.Time               `json:"updated_at"`
}

// CreateTelemetryPipelineRequest is the payload to register a telemetry pipeline
type CreateTelemetryPipelineRequest struct {
	WorkspaceID     string              `json:"workspace_id"`
	Name            string              `json:"name"`
	SignalType      TelemetrySignalType `json:"signal_type"`
	Source          string              `json:"source"`
	Destination     string              `json:"destination"`
	SamplingRatePct float64             `json:"sampling_rate_pct"`
	RetentionDays   int                 `json:"retention_days"`
	IngestGBPerDay  float64             `json:"ingest_gb_per_day"`
	Owner           string              `json:"owner,omitempty"`
}

// Validate checks CreateTelemetryPipelineRequest fields
func (r *CreateTelemetryPipelineRequest) Validate() error {
	if strings.TrimSpace(r.Name) == "" {
		return errors.New("pipeline name is required")
	}
	if strings.TrimSpace(r.Source) == "" || strings.TrimSpace(r.Destination) == "" {
		return errors.New("source and destination are required")
	}
	if r.SamplingRatePct < 0 || r.SamplingRatePct > 100 {
		return errors.New("sampling_rate_pct must be between 0 and 100")
	}
	return nil
}

// UpdateTelemetryPipelineRequest updates pipeline sampling, retention, ingest, or status
type UpdateTelemetryPipelineRequest struct {
	SamplingRatePct *float64                 `json:"sampling_rate_pct,omitempty"`
	RetentionDays   *int                     `json:"retention_days,omitempty"`
	IngestGBPerDay  *float64                 `json:"ingest_gb_per_day,omitempty"`
	Status          *TelemetryPipelineStatus `json:"status,omitempty"`
}

// ObsAlertSeverity represents the urgency tier of an observability alert rule
type ObsAlertSeverity string

const (
	ObsSeverityInfo     ObsAlertSeverity = "info"
	ObsSeverityWarning  ObsAlertSeverity = "warning"
	ObsSeverityCritical ObsAlertSeverity = "critical"
	ObsSeverityPage     ObsAlertSeverity = "page"
)

// ObservabilityAlertRule represents a burn-rate or metric threshold alert rule
type ObservabilityAlertRule struct {
	ID                 string           `json:"id"`
	WorkspaceID        string           `json:"workspace_id"`
	SLOID              string           `json:"slo_id,omitempty"`
	Name               string           `json:"name"`
	Severity           ObsAlertSeverity `json:"severity"`
	ConditionExpr      string           `json:"condition_expr"`
	ForDurationSeconds int              `json:"for_duration_seconds"`
	BurnRateThreshold  float64          `json:"burn_rate_threshold"`
	RoutingChannel     string           `json:"routing_channel"`
	Enabled            bool             `json:"enabled"`
	FiringCount        int              `json:"firing_count"`
	LastFiredAt        *time.Time       `json:"last_fired_at,omitempty"`
	CreatedAt          time.Time        `json:"created_at"`
	UpdatedAt          time.Time        `json:"updated_at"`
}

// CreateObsAlertRuleRequest is the payload to create a new alert rule
type CreateObsAlertRuleRequest struct {
	WorkspaceID        string           `json:"workspace_id"`
	SLOID              string           `json:"slo_id,omitempty"`
	Name               string           `json:"name"`
	Severity           ObsAlertSeverity `json:"severity"`
	ConditionExpr      string           `json:"condition_expr"`
	ForDurationSeconds int              `json:"for_duration_seconds"`
	BurnRateThreshold  float64          `json:"burn_rate_threshold"`
	RoutingChannel     string           `json:"routing_channel"`
	Enabled            *bool            `json:"enabled,omitempty"`
}

// Validate checks CreateObsAlertRuleRequest fields
func (r *CreateObsAlertRuleRequest) Validate() error {
	if strings.TrimSpace(r.Name) == "" {
		return errors.New("alert rule name is required")
	}
	if strings.TrimSpace(r.ConditionExpr) == "" {
		return errors.New("condition_expr is required")
	}
	return nil
}

// SyntheticProbeType represents the protocol/type of a synthetic availability probe
type SyntheticProbeType string

const (
	ProbeTypeHTTP           SyntheticProbeType = "http"
	ProbeTypeDNS            SyntheticProbeType = "dns"
	ProbeTypeTCP            SyntheticProbeType = "tcp"
	ProbeTypeTLS            SyntheticProbeType = "tls"
	ProbeTypeBrowserJourney SyntheticProbeType = "browser_journey"
)

// SyntheticProbeStatus represents the current check status of a synthetic probe
type SyntheticProbeStatus string

const (
	ProbeStatusPassing  SyntheticProbeStatus = "passing"
	ProbeStatusDegraded SyntheticProbeStatus = "degraded"
	ProbeStatusFailing  SyntheticProbeStatus = "failing"
	ProbeStatusPaused   SyntheticProbeStatus = "paused"
)

// SyntheticProbe represents an active global endpoint monitoring probe
type SyntheticProbe struct {
	ID              string               `json:"id"`
	WorkspaceID     string               `json:"workspace_id"`
	Name            string               `json:"name"`
	ProbeType       SyntheticProbeType   `json:"probe_type"`
	TargetURL       string               `json:"target_url"`
	Regions         string               `json:"regions"`
	IntervalSeconds int                  `json:"interval_seconds"`
	TimeoutMS       int                  `json:"timeout_ms"`
	UptimePct       float64              `json:"uptime_pct"`
	LastLatencyMS   float64              `json:"last_latency_ms"`
	Status          SyntheticProbeStatus `json:"status"`
	LastCheckedAt   *time.Time           `json:"last_checked_at,omitempty"`
	CreatedAt       time.Time            `json:"created_at"`
	UpdatedAt       time.Time            `json:"updated_at"`
}

// CreateSyntheticProbeRequest is the payload to create a synthetic probe
type CreateSyntheticProbeRequest struct {
	WorkspaceID     string             `json:"workspace_id"`
	Name            string             `json:"name"`
	ProbeType       SyntheticProbeType `json:"probe_type"`
	TargetURL       string             `json:"target_url"`
	Regions         string             `json:"regions,omitempty"`
	IntervalSeconds int                `json:"interval_seconds"`
	TimeoutMS       int                `json:"timeout_ms"`
}

// Validate checks CreateSyntheticProbeRequest fields
func (r *CreateSyntheticProbeRequest) Validate() error {
	if strings.TrimSpace(r.Name) == "" {
		return errors.New("probe name is required")
	}
	if strings.TrimSpace(r.TargetURL) == "" {
		return errors.New("target_url is required")
	}
	return nil
}

// RecordProbeCheckRequest records the result of a synthetic probe execution
type RecordProbeCheckRequest struct {
	LatencyMS float64              `json:"latency_ms"`
	UptimePct float64              `json:"uptime_pct"`
	Status    SyntheticProbeStatus `json:"status"`
}

// TraceAnomalyType categorizes an anomalous distributed trace pattern
type TraceAnomalyType string

const (
	AnomalyLatencySpike    TraceAnomalyType = "latency_spike"
	AnomalyErrorBurst      TraceAnomalyType = "error_burst"
	AnomalyNPlusOneQuery   TraceAnomalyType = "n_plus_one_query"
	AnomalyTimeoutCascade  TraceAnomalyType = "timeout_cascade"
	AnomalyRetryStorm      TraceAnomalyType = "retry_storm"
)

// TraceAnomalyStatus represents the triage state of a trace anomaly
type TraceAnomalyStatus string

const (
	TraceAnomalyOpen          TraceAnomalyStatus = "open"
	TraceAnomalyInvestigating TraceAnomalyStatus = "investigating"
	TraceAnomalyResolved      TraceAnomalyStatus = "resolved"
)

// TraceAnomaly represents an automatically detected distributed tracing anomaly
type TraceAnomaly struct {
	ID            string             `json:"id"`
	WorkspaceID   string             `json:"workspace_id"`
	ServiceName   string             `json:"service_name"`
	OperationName string             `json:"operation_name"`
	AnomalyType   TraceAnomalyType   `json:"anomaly_type"`
	P99MS         float64            `json:"p99_ms"`
	BaselineP99MS float64            `json:"baseline_p99_ms"`
	TraceID       string             `json:"trace_id,omitempty"`
	Status        TraceAnomalyStatus `json:"status"`
	Resolution    string             `json:"resolution,omitempty"`
	DetectedAt    time.Time          `json:"detected_at"`
	ResolvedAt    *time.Time         `json:"resolved_at,omitempty"`
	UpdatedAt     time.Time          `json:"updated_at"`
}

// CreateTraceAnomalyRequest is the payload to record a trace anomaly
type CreateTraceAnomalyRequest struct {
	WorkspaceID   string           `json:"workspace_id"`
	ServiceName   string           `json:"service_name"`
	OperationName string           `json:"operation_name"`
	AnomalyType   TraceAnomalyType `json:"anomaly_type"`
	P99MS         float64          `json:"p99_ms"`
	BaselineP99MS float64          `json:"baseline_p99_ms"`
	TraceID       string           `json:"trace_id,omitempty"`
}

// Validate checks CreateTraceAnomalyRequest fields
func (r *CreateTraceAnomalyRequest) Validate() error {
	if strings.TrimSpace(r.ServiceName) == "" {
		return errors.New("service_name is required")
	}
	if strings.TrimSpace(r.OperationName) == "" {
		return errors.New("operation_name is required")
	}
	return nil
}

// ResolveTraceAnomalyRequest resolves a trace anomaly with a root-cause note
type ResolveTraceAnomalyRequest struct {
	Resolution string `json:"resolution"`
}

// SLOFilter filters SLO listing queries
type SLOFilter struct {
	WorkspaceID string
	ServiceName string
	SLIType     string
	Status      string
	Limit       int
	Offset      int
}

// TelemetryPipelineFilter filters telemetry pipeline listing queries
type TelemetryPipelineFilter struct {
	WorkspaceID string
	SignalType  string
	Status      string
	Limit       int
	Offset      int
}

// ObsAlertRuleFilter filters observability alert rule queries
type ObsAlertRuleFilter struct {
	WorkspaceID string
	SLOID       string
	Severity    string
	Enabled     *bool
	Limit       int
	Offset      int
}

// SyntheticProbeFilter filters synthetic probe queries
type SyntheticProbeFilter struct {
	WorkspaceID string
	ProbeType   string
	Status      string
	Limit       int
	Offset      int
}

// TraceAnomalyFilter filters distributed trace anomaly queries
type TraceAnomalyFilter struct {
	WorkspaceID string
	ServiceName string
	AnomalyType string
	Status      string
	Limit       int
	Offset      int
}

// ObservabilityAnalytics summarizes workspace SLOs, telemetry pipelines, synthetics, and trace anomalies
type ObservabilityAnalytics struct {
	WorkspaceID              string         `json:"workspace_id"`
	TotalSLOs                int            `json:"total_slos"`
	HealthySLOs              int            `json:"healthy_slos"`
	BreachedSLOs             int            `json:"breached_slos"`
	AvgErrorBudgetRemainPct  float64        `json:"avg_error_budget_remaining_pct"`
	ActivePipelines          int            `json:"active_pipelines"`
	TotalIngestGBPerDay      float64        `json:"total_ingest_gb_per_day"`
	EnabledAlertRules        int            `json:"enabled_alert_rules"`
	TotalAlertFirings        int            `json:"total_alert_firings"`
	PassingSyntheticProbes   int            `json:"passing_synthetic_probes"`
	FailingSyntheticProbes   int            `json:"failing_synthetic_probes"`
	AvgSyntheticUptimePct    float64        `json:"avg_synthetic_uptime_pct"`
	OpenTraceAnomalies       int            `json:"open_trace_anomalies"`
	ResolvedTraceAnomalies   int            `json:"resolved_trace_anomalies"`
	SignalBreakdown          map[string]int `json:"signal_breakdown"`
	AnomalyTypeBreakdown     map[string]int `json:"anomaly_type_breakdown"`
	ObservabilityHealthIndex float64        `json:"observability_health_index"`
	EvaluatedAt              time.Time      `json:"evaluated_at"`
}
