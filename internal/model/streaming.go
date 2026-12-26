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

// StreamConsumerStatus represents the operational state of a consumer group
type StreamConsumerStatus string

const (
	ConsumerStatusStable      StreamConsumerStatus = "stable"
	ConsumerStatusRebalancing StreamConsumerStatus = "rebalancing"
	ConsumerStatusLagging     StreamConsumerStatus = "lagging"
	ConsumerStatusInactive    StreamConsumerStatus = "inactive"
)

// StreamConsumerGroup tracks a consumer group subscribed to a topic
type StreamConsumerGroup struct {
	ID              string               `json:"id"`
	WorkspaceID     string               `json:"workspace_id"`
	TopicID         string               `json:"topic_id"`
	GroupName       string               `json:"group_name"`
	ActiveMembers   int                  `json:"active_members"`
	CommittedOffset int64                `json:"committed_offset"`
	CurrentLag      int64                `json:"current_lag"`
	Status          StreamConsumerStatus `json:"status"`
	CreatedAt       time.Time            `json:"created_at"`
	UpdatedAt       time.Time            `json:"updated_at"`
}

// CreateConsumerGroupRequest registers a consumer group for a topic
type CreateConsumerGroupRequest struct {
	WorkspaceID     string `json:"workspace_id"`
	TopicID         string `json:"topic_id"`
	GroupName       string `json:"group_name"`
	ActiveMembers   int    `json:"active_members"`
	CommittedOffset int64  `json:"committed_offset"`
	CurrentLag      int64  `json:"current_lag"`
}

// Validate checks CreateConsumerGroupRequest fields
func (r *CreateConsumerGroupRequest) Validate() error {
	if strings.TrimSpace(r.TopicID) == "" {
		return errors.New("topic_id is required")
	}
	if strings.TrimSpace(r.GroupName) == "" {
		return errors.New("group_name is required")
	}
	return nil
}

// UpdateConsumerLagRequest updates committed offset, lag, and member count for a consumer group
type UpdateConsumerLagRequest struct {
	ActiveMembers   *int                  `json:"active_members,omitempty"`
	CommittedOffset *int64                `json:"committed_offset,omitempty"`
	CurrentLag      *int64                `json:"current_lag,omitempty"`
	Status          *StreamConsumerStatus `json:"status,omitempty"`
}
