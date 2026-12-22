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
