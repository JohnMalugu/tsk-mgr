package model

import (
	"errors"
	"strings"
	"time"
)

// MLFramework represents the machine learning framework used to train a model
type MLFramework string

const (
	MLFrameworkPyTorch      MLFramework = "pytorch"
	MLFrameworkTensorFlow   MLFramework = "tensorflow"
	MLFrameworkJAX          MLFramework = "jax"
	MLFrameworkXGBoost      MLFramework = "xgboost"
	MLFrameworkONNX         MLFramework = "onnx"
	MLFrameworkTransformers MLFramework = "transformers"
)

// MLModelStage represents the promotion lifecycle stage of a model version
type MLModelStage string

const (
	MLModelStageDev        MLModelStage = "development"
	MLModelStageStaging    MLModelStage = "staging"
	MLModelStageProduction MLModelStage = "production"
	MLModelStageArchived   MLModelStage = "archived"
)

// MLModel represents a registered AI/ML model in the enterprise model registry
type MLModel struct {
	ID            string      `json:"id"`
	WorkspaceID   string      `json:"workspace_id"`
	Code          string      `json:"code"`
	Name          string      `json:"name"`
	Framework     MLFramework `json:"framework"`
	TaskType      string      `json:"task_type"`
	Owner         string      `json:"owner,omitempty"`
	Description   string      `json:"description,omitempty"`
	LatestVersion string      `json:"latest_version,omitempty"`
	VersionCount  int         `json:"version_count"`
	CreatedAt     time.Time   `json:"created_at"`
	UpdatedAt     time.Time   `json:"updated_at"`
}

// CreateMLModelRequest registers a new ML model
type CreateMLModelRequest struct {
	WorkspaceID string      `json:"workspace_id"`
	Name        string      `json:"name"`
	Framework   MLFramework `json:"framework"`
	TaskType    string      `json:"task_type"`
	Owner       string      `json:"owner,omitempty"`
	Description string      `json:"description,omitempty"`
}

// Validate checks CreateMLModelRequest fields
func (r *CreateMLModelRequest) Validate() error {
	if strings.TrimSpace(r.Name) == "" {
		return errors.New("model name is required")
	}
	if strings.TrimSpace(r.TaskType) == "" {
		return errors.New("task_type is required")
	}
	return nil
}

// MLModelVersion represents an immutable versioned artifact of an MLModel
type MLModelVersion struct {
	ID          string       `json:"id"`
	WorkspaceID string       `json:"workspace_id"`
	ModelID     string       `json:"model_id"`
	Version     string       `json:"version"`
	Stage       MLModelStage `json:"stage"`
	ArtifactURI string       `json:"artifact_uri"`
	ParamCountM float64      `json:"param_count_m"`
	CreatedBy   string       `json:"created_by,omitempty"`
	CreatedAt   time.Time    `json:"created_at"`
}

// CreateMLModelVersionRequest registers a new version of an MLModel
type CreateMLModelVersionRequest struct {
	WorkspaceID string       `json:"workspace_id"`
	ModelID     string       `json:"model_id"`
	Version     string       `json:"version"`
	Stage       MLModelStage `json:"stage,omitempty"`
	ArtifactURI string       `json:"artifact_uri"`
	ParamCountM float64      `json:"param_count_m"`
	CreatedBy   string       `json:"created_by,omitempty"`
}

// Validate checks CreateMLModelVersionRequest fields
func (r *CreateMLModelVersionRequest) Validate() error {
	if strings.TrimSpace(r.ModelID) == "" {
		return errors.New("model_id is required")
	}
	if strings.TrimSpace(r.Version) == "" {
		return errors.New("version is required")
	}
	if strings.TrimSpace(r.ArtifactURI) == "" {
		return errors.New("artifact_uri is required")
	}
	return nil
}

// EndpointStatus represents the live serving state of an inference endpoint
type EndpointStatus string

const (
	EndpointStatusDeploying EndpointStatus = "deploying"
	EndpointStatusHealthy   EndpointStatus = "healthy"
	EndpointStatusDegraded  EndpointStatus = "degraded"
	EndpointStatusStopped   EndpointStatus = "stopped"
)

// InferenceEndpoint represents a live GPU/CPU serving endpoint for a model version
type InferenceEndpoint struct {
	ID            string         `json:"id"`
	WorkspaceID   string         `json:"workspace_id"`
	ModelID       string         `json:"model_id"`
	Version       string         `json:"version"`
	Name          string         `json:"name"`
	Environment   string         `json:"environment"`
	Accelerator   string         `json:"accelerator"`
	Replicas      int            `json:"replicas"`
	P95LatencyMs  float64        `json:"p95_latency_ms"`
	Status        EndpointStatus `json:"status"`
	CreatedAt     time.Time      `json:"created_at"`
	UpdatedAt     time.Time      `json:"updated_at"`
}

// DeployEndpointRequest provisions a new inference endpoint
type DeployEndpointRequest struct {
	WorkspaceID  string  `json:"workspace_id"`
	ModelID      string  `json:"model_id"`
	Version      string  `json:"version"`
	Name         string  `json:"name"`
	Environment  string  `json:"environment,omitempty"`
	Accelerator  string  `json:"accelerator,omitempty"`
	Replicas     int     `json:"replicas"`
	P95LatencyMs float64 `json:"p95_latency_ms"`
}

// Validate checks DeployEndpointRequest fields
func (r *DeployEndpointRequest) Validate() error {
	if strings.TrimSpace(r.ModelID) == "" {
		return errors.New("model_id is required")
	}
	if strings.TrimSpace(r.Name) == "" {
		return errors.New("endpoint name is required")
	}
	return nil
}

// UpdateEndpointRequest scales or updates status of an inference endpoint
type UpdateEndpointRequest struct {
	Replicas     *int            `json:"replicas,omitempty"`
	P95LatencyMs *float64        `json:"p95_latency_ms,omitempty"`
	Status       *EndpointStatus `json:"status,omitempty"`
}

// EvalBenchmark records an automated evaluation benchmark score for a model version
type EvalBenchmark struct {
	ID          string    `json:"id"`
	WorkspaceID string    `json:"workspace_id"`
	ModelID     string    `json:"model_id"`
	Version     string    `json:"version"`
	SuiteName   string    `json:"suite_name"`
	MetricName  string    `json:"metric_name"`
	Score       float64   `json:"score"`
	Threshold   float64   `json:"threshold"`
	Passed      bool      `json:"passed"`
	EvaluatedAt time.Time `json:"evaluated_at"`
}

// RecordBenchmarkRequest logs an evaluation benchmark result
type RecordBenchmarkRequest struct {
	WorkspaceID string  `json:"workspace_id"`
	ModelID     string  `json:"model_id"`
	Version     string  `json:"version"`
	SuiteName   string  `json:"suite_name"`
	MetricName  string  `json:"metric_name"`
	Score       float64 `json:"score"`
	Threshold   float64 `json:"threshold"`
}

// Validate checks RecordBenchmarkRequest fields
func (r *RecordBenchmarkRequest) Validate() error {
	if strings.TrimSpace(r.ModelID) == "" {
		return errors.New("model_id is required")
	}
	if strings.TrimSpace(r.SuiteName) == "" {
		return errors.New("suite_name is required")
	}
	if strings.TrimSpace(r.MetricName) == "" {
		return errors.New("metric_name is required")
	}
	return nil
}

// MLModelFilter filters ML model registry queries
type MLModelFilter struct {
	WorkspaceID string
	Framework   string
	TaskType    string
	Search      string
	Limit       int
	Offset      int
}

// InferenceEndpointFilter filters live inference endpoint queries
type InferenceEndpointFilter struct {
	WorkspaceID string
	ModelID     string
	Environment string
	Status      string
	Limit       int
	Offset      int
}

// EvalBenchmarkFilter filters evaluation benchmark queries
type EvalBenchmarkFilter struct {
	WorkspaceID string
	ModelID     string
	SuiteName   string
	Passed      *bool
	Limit       int
	Offset      int
}

// MLOpsAnalytics summarizes workspace AI/ML model registry, serving health, and eval quality
type MLOpsAnalytics struct {
	WorkspaceID           string         `json:"workspace_id"`
	TotalModels           int            `json:"total_models"`
	TotalVersions         int            `json:"total_versions"`
	ProductionVersions    int            `json:"production_versions"`
	TotalEndpoints        int            `json:"total_endpoints"`
	HealthyEndpoints      int            `json:"healthy_endpoints"`
	AvgEndpointP95Ms      float64        `json:"avg_endpoint_p95_ms"`
	TotalBenchmarks       int            `json:"total_benchmarks"`
	PassedBenchmarks      int            `json:"passed_benchmarks"`
	BenchmarkPassRatePct  float64        `json:"benchmark_pass_rate_pct"`
	FrameworkBreakdown    map[string]int `json:"framework_breakdown"`
	MLOpsReadinessScore   float64        `json:"mlops_readiness_score"`
	EvaluatedAt           time.Time      `json:"evaluated_at"`
}
