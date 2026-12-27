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

// SearchAlias maps a logical alias name to a backing search index for zero-downtime swaps
type SearchAlias struct {
	ID          string    `json:"id"`
	WorkspaceID string    `json:"workspace_id"`
	IndexID     string    `json:"index_id"`
	AliasName   string    `json:"alias_name"`
	IsWriteIdx  bool      `json:"is_write_index"`
	FilterJSON  string    `json:"filter_json,omitempty"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

// CreateSearchAliasRequest binds a logical alias to a search index
type CreateSearchAliasRequest struct {
	WorkspaceID string `json:"workspace_id"`
	IndexID     string `json:"index_id"`
	AliasName   string `json:"alias_name"`
	IsWriteIdx  bool   `json:"is_write_index"`
	FilterJSON  string `json:"filter_json,omitempty"`
}

// Validate checks CreateSearchAliasRequest fields
func (r *CreateSearchAliasRequest) Validate() error {
	if strings.TrimSpace(r.IndexID) == "" {
		return errors.New("index_id is required")
	}
	if strings.TrimSpace(r.AliasName) == "" {
		return errors.New("alias_name is required")
	}
	return nil
}

// SwapSearchAliasRequest atomically repoints an alias to a new backing index
type SwapSearchAliasRequest struct {
	TargetIndexID string `json:"target_index_id"`
}

// SearchSynonym represents a query expansion or equivalency synonym rule for an index
type SearchSynonym struct {
	ID          string    `json:"id"`
	WorkspaceID string    `json:"workspace_id"`
	IndexID     string    `json:"index_id"`
	SourceTerm  string    `json:"source_term"`
	Synonyms    string    `json:"synonyms"`
	RuleType    string    `json:"rule_type"`
	Enabled     bool      `json:"enabled"`
	CreatedAt   time.Time `json:"created_at"`
}

// CreateSearchSynonymRequest registers a synonym rule on a search index
type CreateSearchSynonymRequest struct {
	WorkspaceID string `json:"workspace_id"`
	IndexID     string `json:"index_id"`
	SourceTerm  string `json:"source_term"`
	Synonyms    string `json:"synonyms"`
	RuleType    string `json:"rule_type,omitempty"`
}

// Validate checks CreateSearchSynonymRequest fields
func (r *CreateSearchSynonymRequest) Validate() error {
	if strings.TrimSpace(r.IndexID) == "" {
		return errors.New("index_id is required")
	}
	if strings.TrimSpace(r.SourceTerm) == "" || strings.TrimSpace(r.Synonyms) == "" {
		return errors.New("source_term and synonyms are required")
	}
	return nil
}

// ReindexJobStatus represents the execution state of a reindex migration job
type ReindexJobStatus string

const (
	ReindexStatusRunning   ReindexJobStatus = "running"
	ReindexStatusCompleted ReindexJobStatus = "completed"
	ReindexStatusFailed    ReindexJobStatus = "failed"
)

// SearchReindexJob tracks an asynchronous reindex operation between source and target indices
type SearchReindexJob struct {
	ID              string           `json:"id"`
	WorkspaceID     string           `json:"workspace_id"`
	SourceIndexID   string           `json:"source_index_id"`
	TargetIndexID   string           `json:"target_index_id"`
	DocsMigrated    int64            `json:"docs_migrated"`
	DurationSeconds int              `json:"duration_seconds"`
	Status          ReindexJobStatus `json:"status"`
	ErrorMessage    string           `json:"error_message,omitempty"`
	RequestedBy     string           `json:"requested_by,omitempty"`
	StartedAt       time.Time        `json:"started_at"`
	CompletedAt     *time.Time       `json:"completed_at,omitempty"`
}

// StartReindexJobRequest initiates a reindex job between two search indices
type StartReindexJobRequest struct {
	WorkspaceID   string `json:"workspace_id"`
	SourceIndexID string `json:"source_index_id"`
	TargetIndexID string `json:"target_index_id"`
	RequestedBy   string `json:"requested_by,omitempty"`
}

// Validate checks StartReindexJobRequest fields
func (r *StartReindexJobRequest) Validate() error {
	if strings.TrimSpace(r.SourceIndexID) == "" || strings.TrimSpace(r.TargetIndexID) == "" {
		return errors.New("source_index_id and target_index_id are required")
	}
	if strings.TrimSpace(r.SourceIndexID) == strings.TrimSpace(r.TargetIndexID) {
		return errors.New("source and target indices must differ")
	}
	return nil
}

// CompleteReindexJobRequest finalizes a running reindex job
type CompleteReindexJobRequest struct {
	Status          ReindexJobStatus `json:"status"`
	DocsMigrated    int64            `json:"docs_migrated"`
	DurationSeconds int              `json:"duration_seconds"`
	ErrorMessage    string           `json:"error_message,omitempty"`
}

// SearchQueryProfile records latency and relevance metrics for a search query workload
type SearchQueryProfile struct {
	ID             string    `json:"id"`
	WorkspaceID    string    `json:"workspace_id"`
	IndexID        string    `json:"index_id"`
	QueryPattern   string    `json:"query_pattern"`
	AvgLatencyMs   float64   `json:"avg_latency_ms"`
	P95LatencyMs   float64   `json:"p95_latency_ms"`
	ZeroResultRate float64   `json:"zero_result_rate"`
	ClickThruRate  float64   `json:"click_through_rate"`
	SampleCount    int64     `json:"sample_count"`
	RecordedAt     time.Time `json:"recorded_at"`
}

// RecordQueryProfileRequest logs search latency and relevance telemetry
type RecordQueryProfileRequest struct {
	WorkspaceID    string  `json:"workspace_id"`
	IndexID        string  `json:"index_id"`
	QueryPattern   string  `json:"query_pattern"`
	AvgLatencyMs   float64 `json:"avg_latency_ms"`
	P95LatencyMs   float64 `json:"p95_latency_ms"`
	ZeroResultRate float64 `json:"zero_result_rate"`
	ClickThruRate  float64 `json:"click_through_rate"`
	SampleCount    int64   `json:"sample_count"`
}

// Validate checks RecordQueryProfileRequest fields
func (r *RecordQueryProfileRequest) Validate() error {
	if strings.TrimSpace(r.IndexID) == "" {
		return errors.New("index_id is required")
	}
	if strings.TrimSpace(r.QueryPattern) == "" {
		return errors.New("query_pattern is required")
	}
	return nil
}

// SearchIndexFilter filters search index listing queries
type SearchIndexFilter struct {
	WorkspaceID string
	Engine      string
	Status      string
	Search      string
	Limit       int
	Offset      int
}

// SearchReindexFilter filters reindex migration job queries
type SearchReindexFilter struct {
	WorkspaceID   string
	SourceIndexID string
	Status        string
	Limit         int
	Offset        int
}

// SearchQueryProfileFilter filters query performance profile queries
type SearchQueryProfileFilter struct {
	WorkspaceID string
	IndexID     string
	Limit       int
	Offset      int
}

// SearchAnalytics summarizes workspace search cluster health, reindex operations, and relevance KPIs
type SearchAnalytics struct {
	WorkspaceID         string         `json:"workspace_id"`
	TotalIndices        int            `json:"total_indices"`
	GreenIndices        int            `json:"green_indices"`
	YellowIndices       int            `json:"yellow_indices"`
	RedIndices          int            `json:"red_indices"`
	TotalDocs           int64          `json:"total_docs"`
	TotalSizeMB         float64        `json:"total_size_mb"`
	TotalAliases        int            `json:"total_aliases"`
	TotalSynonyms       int            `json:"total_synonyms"`
	TotalReindexJobs    int            `json:"total_reindex_jobs"`
	CompletedReindexes  int            `json:"completed_reindexes"`
	AvgQueryP95Ms       float64        `json:"avg_query_p95_ms"`
	AvgZeroResultRate   float64        `json:"avg_zero_result_rate"`
	AvgClickThruRate    float64        `json:"avg_click_through_rate"`
	EngineBreakdown     map[string]int `json:"engine_breakdown"`
	SearchHealthScore   float64        `json:"search_health_score"`
	EvaluatedAt         time.Time      `json:"evaluated_at"`
}
