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

// StreamDLQStatus represents the handling state of a dead-letter message
type StreamDLQStatus string

const (
	DLQStatusPending   StreamDLQStatus = "pending"
	DLQStatusReplayed  StreamDLQStatus = "replayed"
	DLQStatusDiscarded StreamDLQStatus = "discarded"
)

// StreamDLQMessage records a poison/failed event routed to a topic's dead-letter queue
type StreamDLQMessage struct {
	ID            string          `json:"id"`
	WorkspaceID   string          `json:"workspace_id"`
	TopicID       string          `json:"topic_id"`
	ConsumerGroup string          `json:"consumer_group"`
	PartitionKey  string          `json:"partition_key,omitempty"`
	ErrorReason   string          `json:"error_reason"`
	RetryCount    int             `json:"retry_count"`
	Status        StreamDLQStatus `json:"status"`
	CreatedAt     time.Time       `json:"created_at"`
	ReplayedAt    *time.Time      `json:"replayed_at,omitempty"`
}

// EnqueueDLQRequest inserts a failed event into the dead-letter queue
type EnqueueDLQRequest struct {
	WorkspaceID   string `json:"workspace_id"`
	TopicID       string `json:"topic_id"`
	ConsumerGroup string `json:"consumer_group"`
	PartitionKey  string `json:"partition_key,omitempty"`
	ErrorReason   string `json:"error_reason"`
}

// Validate checks EnqueueDLQRequest fields
func (r *EnqueueDLQRequest) Validate() error {
	if strings.TrimSpace(r.TopicID) == "" {
		return errors.New("topic_id is required")
	}
	if strings.TrimSpace(r.ConsumerGroup) == "" {
		return errors.New("consumer_group is required")
	}
	if strings.TrimSpace(r.ErrorReason) == "" {
		return errors.New("error_reason is required")
	}
	return nil
}

// StreamTopicFilter filters event streaming topic queries
type StreamTopicFilter struct {
	WorkspaceID string
	Broker      string
	Search      string
	Limit       int
	Offset      int
}

// StreamConsumerFilter filters consumer group queries
type StreamConsumerFilter struct {
	WorkspaceID string
	TopicID     string
	Status      string
	Limit       int
	Offset      int
}

// StreamDLQFilter filters dead-letter queue message queries
type StreamDLQFilter struct {
	WorkspaceID   string
	TopicID       string
	ConsumerGroup string
	Status        string
	Limit         int
	Offset        int
}

// StreamingAnalytics summarizes workspace event streaming throughput, consumer lag, and DLQ health
type StreamingAnalytics struct {
	WorkspaceID          string         `json:"workspace_id"`
	TotalTopics          int            `json:"total_topics"`
	TotalPartitions      int            `json:"total_partitions"`
	TotalMessagesPub     int64          `json:"total_messages_published"`
	TotalConsumerGroups  int            `json:"total_consumer_groups"`
	LaggingGroups        int            `json:"lagging_groups"`
	TotalConsumerLag     int64          `json:"total_consumer_lag"`
	PendingDLQMessages   int            `json:"pending_dlq_messages"`
	ReplayedDLQMessages  int            `json:"replayed_dlq_messages"`
	BrokerBreakdown      map[string]int `json:"broker_breakdown"`
	StreamingHealthScore float64        `json:"streaming_health_score"`
	EvaluatedAt          time.Time      `json:"evaluated_at"`
}
