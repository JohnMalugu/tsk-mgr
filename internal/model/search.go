package model

import (
	"errors"
	"strings"
	"time"
)

// SearchEngineType identifies the underlying distributed search engine
type SearchEngineType string

const (
	SearchEngineOpenSearch    SearchEngineType = "opensearch"
	SearchEngineElasticsearch SearchEngineType = "elasticsearch"
	SearchEngineTypesense     SearchEngineType = "typesense"
	SearchEngineMeilisearch   SearchEngineType = "meilisearch"
	SearchEngineQdrant        SearchEngineType = "qdrant"
)

// SearchIndexStatus represents the cluster health state of a search index
type SearchIndexStatus string

const (
	SearchIndexGreen    SearchIndexStatus = "green"
	SearchIndexYellow   SearchIndexStatus = "yellow"
	SearchIndexRed      SearchIndexStatus = "red"
	SearchIndexReadOnly SearchIndexStatus = "read_only"
)

// SearchIndex represents a sharded full-text or vector search index
type SearchIndex struct {
	ID            string            `json:"id"`
	WorkspaceID   string            `json:"workspace_id"`
	Code          string            `json:"code"`
	Name          string            `json:"name"`
	Engine        SearchEngineType  `json:"engine"`
	PrimaryShards int               `json:"primary_shards"`
	Replicas      int               `json:"replicas"`
	DocCount      int64             `json:"doc_count"`
	SizeMB        float64           `json:"size_mb"`
	Status        SearchIndexStatus `json:"status"`
	Owner         string            `json:"owner,omitempty"`
	CreatedAt     time.Time         `json:"created_at"`
	UpdatedAt     time.Time         `json:"updated_at"`
}

// CreateSearchIndexRequest provisions a new sharded search index
type CreateSearchIndexRequest struct {
	WorkspaceID   string            `json:"workspace_id"`
	Name          string            `json:"name"`
	Engine        SearchEngineType  `json:"engine,omitempty"`
	PrimaryShards int               `json:"primary_shards"`
	Replicas      int               `json:"replicas"`
	DocCount      int64             `json:"doc_count"`
	SizeMB        float64           `json:"size_mb"`
	Status        SearchIndexStatus `json:"status,omitempty"`
	Owner         string            `json:"owner,omitempty"`
}

// Validate checks CreateSearchIndexRequest fields
func (r *CreateSearchIndexRequest) Validate() error {
	if strings.TrimSpace(r.Name) == "" {
		return errors.New("index name is required")
	}
	return nil
}

// UpdateSearchIndexRequest updates a search index's replica count, doc count, size, or status
type UpdateSearchIndexRequest struct {
	Replicas *int               `json:"replicas,omitempty"`
	DocCount *int64             `json:"doc_count,omitempty"`
	SizeMB   *float64           `json:"size_mb,omitempty"`
	Status   *SearchIndexStatus `json:"status,omitempty"`
}
