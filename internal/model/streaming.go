package model

import (
	"errors"
	"strings"
	"time"
)

// StreamBrokerType represents the underlying distributed event streaming broker
type StreamBrokerType string

const (
	StreamBrokerKafka    StreamBrokerType = "kafka"
	StreamBrokerPulsar   StreamBrokerType = "pulsar"
	StreamBrokerPubSub   StreamBrokerType = "pubsub"
	StreamBrokerRedpanda StreamBrokerType = "redpanda"
	StreamBrokerNATS     StreamBrokerType = "nats"
)

// StreamCleanupPolicy represents the retention/compaction policy of a topic
type StreamCleanupPolicy string

const (
	StreamCleanupDelete  StreamCleanupPolicy = "delete"
	StreamCleanupCompact StreamCleanupPolicy = "compact"
)

// StreamTopic represents a partitioned event streaming topic
type StreamTopic struct {
	ID                string              `json:"id"`
	WorkspaceID       string              `json:"workspace_id"`
	Code              string              `json:"code"`
	Name              string              `json:"name"`
	Broker            StreamBrokerType    `json:"broker"`
	Partitions        int                 `json:"partitions"`
	ReplicationFactor int                 `json:"replication_factor"`
	RetentionHours    int                 `json:"retention_hours"`
	CleanupPolicy     StreamCleanupPolicy `json:"cleanup_policy"`
	MessagesPublished int64               `json:"messages_published"`
	Owner             string              `json:"owner,omitempty"`
	CreatedAt         time.Time           `json:"created_at"`
	UpdatedAt         time.Time           `json:"updated_at"`
}

// CreateStreamTopicRequest creates a new partitioned event streaming topic
type CreateStreamTopicRequest struct {
	WorkspaceID       string              `json:"workspace_id"`
	Name              string              `json:"name"`
	Broker            StreamBrokerType    `json:"broker,omitempty"`
	Partitions        int                 `json:"partitions"`
	ReplicationFactor int                 `json:"replication_factor"`
	RetentionHours    int                 `json:"retention_hours"`
	CleanupPolicy     StreamCleanupPolicy `json:"cleanup_policy,omitempty"`
	Owner             string              `json:"owner,omitempty"`
}

// Validate checks CreateStreamTopicRequest fields
func (r *CreateStreamTopicRequest) Validate() error {
	if strings.TrimSpace(r.Name) == "" {
		return errors.New("topic name is required")
	}
	return nil
}

// UpdateStreamTopicRequest updates a topic's partition count, retention, or cleanup policy
type UpdateStreamTopicRequest struct {
	Partitions     *int                 `json:"partitions,omitempty"`
	RetentionHours *int                 `json:"retention_hours,omitempty"`
	CleanupPolicy  *StreamCleanupPolicy `json:"cleanup_policy,omitempty"`
}
