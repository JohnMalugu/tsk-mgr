package service

import (
	"strings"
	"time"

	"github.com/JohnMalugu/tsk-mgr-api/internal/model"
	"github.com/JohnMalugu/tsk-mgr-api/internal/repository"
	"github.com/google/uuid"
)

// StreamingService defines business logic for event streaming topics, consumer groups, and dead-letter queues
type StreamingService interface {
	CreateTopic(req model.CreateStreamTopicRequest) (*model.StreamTopic, error)
	GetTopic(id string) (*model.StreamTopic, error)
	ListTopics(filter model.StreamTopicFilter) ([]model.StreamTopic, int, error)
	UpdateTopic(id string, req model.UpdateStreamTopicRequest) (*model.StreamTopic, error)
	RecordPublishedMessages(id string, count int64) (*model.StreamTopic, error)
	DeleteTopic(id string) error

	RegisterConsumerGroup(req model.CreateConsumerGroupRequest) (*model.StreamConsumerGroup, error)
	GetConsumerGroup(id string) (*model.StreamConsumerGroup, error)
	ListConsumerGroups(filter model.StreamConsumerFilter) ([]model.StreamConsumerGroup, int, error)
	UpdateConsumerLag(id string, req model.UpdateConsumerLagRequest) (*model.StreamConsumerGroup, error)
	DeleteConsumerGroup(id string) error

	EnqueueDLQ(req model.EnqueueDLQRequest) (*model.StreamDLQMessage, error)
	GetDLQMessage(id string) (*model.StreamDLQMessage, error)
	ListDLQMessages(filter model.StreamDLQFilter) ([]model.StreamDLQMessage, int, error)
	ReplayDLQMessage(id string) (*model.StreamDLQMessage, error)
	DeleteDLQMessage(id string) error

	GetAnalytics(workspaceID string) (*model.StreamingAnalytics, error)
}

type streamingService struct {
	repo repository.StreamingRepository
}

// NewStreamingService creates a new StreamingService
func NewStreamingService(repo repository.StreamingRepository) StreamingService {
	return &streamingService{repo: repo}
}

func (s *streamingService) CreateTopic(req model.CreateStreamTopicRequest) (*model.StreamTopic, error) {
	if err := req.Validate(); err != nil {
		return nil, err
	}
	now := time.Now().UTC()
	ws := req.WorkspaceID
	if ws == "" {
		ws = "ws_1"
	}
	broker := req.Broker
	if broker == "" {
		broker = model.StreamBrokerKafka
	}
	parts := req.Partitions
	if parts <= 0 {
		parts = 6
	}
	repl := req.ReplicationFactor
	if repl <= 0 {
		repl = 3
	}
	ret := req.RetentionHours
	if ret <= 0 {
		ret = 168
	}
	policy := req.CleanupPolicy
	if policy == "" {
		policy = model.StreamCleanupDelete
	}

	t := &model.StreamTopic{
		ID:                "stpt_" + uuid.New().String(),
		WorkspaceID:       ws,
		Code:              "STR-" + strings.ToUpper(uuid.New().String()[:6]),
		Name:              strings.TrimSpace(req.Name),
		Broker:            broker,
		Partitions:        parts,
		ReplicationFactor: repl,
		RetentionHours:    ret,
		CleanupPolicy:     policy,
		MessagesPublished: 0,
		Owner:             strings.TrimSpace(req.Owner),
		CreatedAt:         now,
		UpdatedAt:         now,
	}
	if err := s.repo.CreateTopic(t); err != nil {
		return nil, err
	}
	return t, nil
}

func (s *streamingService) GetTopic(id string) (*model.StreamTopic, error) {
	return s.repo.GetTopicByID(id)
}

func (s *streamingService) ListTopics(filter model.StreamTopicFilter) ([]model.StreamTopic, int, error) {
	return s.repo.ListTopics(filter)
}

func (s *streamingService) UpdateTopic(id string, req model.UpdateStreamTopicRequest) (*model.StreamTopic, error) {
	t, err := s.repo.GetTopicByID(id)
	if err != nil {
		return nil, err
	}
	if req.Partitions != nil && *req.Partitions > 0 {
		t.Partitions = *req.Partitions
	}
	if req.RetentionHours != nil && *req.RetentionHours > 0 {
		t.RetentionHours = *req.RetentionHours
	}
	if req.CleanupPolicy != nil {
		t.CleanupPolicy = *req.CleanupPolicy
	}
	if err := s.repo.UpdateTopic(t); err != nil {
		return nil, err
	}
	return t, nil
}

func (s *streamingService) RecordPublishedMessages(id string, count int64) (*model.StreamTopic, error) {
	if count <= 0 {
		count = 1
	}
	if err := s.repo.IncrementTopicMessages(id, count); err != nil {
		return nil, err
	}
	return s.repo.GetTopicByID(id)
}

func (s *streamingService) DeleteTopic(id string) error {
	return s.repo.DeleteTopic(id)
}

func (s *streamingService) RegisterConsumerGroup(req model.CreateConsumerGroupRequest) (*model.StreamConsumerGroup, error) {
	if err := req.Validate(); err != nil {
		return nil, err
	}
	t, err := s.repo.GetTopicByID(req.TopicID)
	if err != nil {
		return nil, err
	}
	ws := req.WorkspaceID
	if ws == "" {
		ws = t.WorkspaceID
	}
	members := req.ActiveMembers
	if members <= 0 {
		members = 1
	}
	st := model.ConsumerStatusStable
	if req.CurrentLag > 1000 {
		st = model.ConsumerStatusLagging
	}
	now := time.Now().UTC()

	cg := &model.StreamConsumerGroup{
		ID:              "stcg_" + uuid.New().String(),
		WorkspaceID:     ws,
		TopicID:         t.ID,
		GroupName:       strings.TrimSpace(req.GroupName),
		ActiveMembers:   members,
		CommittedOffset: req.CommittedOffset,
		CurrentLag:      req.CurrentLag,
		Status:          st,
		CreatedAt:       now,
		UpdatedAt:       now,
	}
	if err := s.repo.CreateConsumerGroup(cg); err != nil {
		return nil, err
	}
	return cg, nil
}

func (s *streamingService) GetConsumerGroup(id string) (*model.StreamConsumerGroup, error) {
	return s.repo.GetConsumerGroupByID(id)
}

func (s *streamingService) ListConsumerGroups(filter model.StreamConsumerFilter) ([]model.StreamConsumerGroup, int, error) {
	return s.repo.ListConsumerGroups(filter)
}

func (s *streamingService) UpdateConsumerLag(id string, req model.UpdateConsumerLagRequest) (*model.StreamConsumerGroup, error) {
	cg, err := s.repo.GetConsumerGroupByID(id)
	if err != nil {
		return nil, err
	}
	if req.ActiveMembers != nil && *req.ActiveMembers >= 0 {
		cg.ActiveMembers = *req.ActiveMembers
	}
	if req.CommittedOffset != nil && *req.CommittedOffset >= 0 {
		cg.CommittedOffset = *req.CommittedOffset
	}
	if req.CurrentLag != nil && *req.CurrentLag >= 0 {
		cg.CurrentLag = *req.CurrentLag
		if cg.CurrentLag > 1000 {
			cg.Status = model.ConsumerStatusLagging
		} else {
			cg.Status = model.ConsumerStatusStable
		}
	}
	if req.Status != nil {
		cg.Status = *req.Status
	}
	if err := s.repo.UpdateConsumerGroup(cg); err != nil {
		return nil, err
	}
	return cg, nil
}

func (s *streamingService) DeleteConsumerGroup(id string) error {
	return s.repo.DeleteConsumerGroup(id)
}

func (s *streamingService) EnqueueDLQ(req model.EnqueueDLQRequest) (*model.StreamDLQMessage, error) {
	if err := req.Validate(); err != nil {
		return nil, err
	}
	t, err := s.repo.GetTopicByID(req.TopicID)
	if err != nil {
		return nil, err
	}
	ws := req.WorkspaceID
	if ws == "" {
		ws = t.WorkspaceID
	}

	m := &model.StreamDLQMessage{
		ID:            "stq_" + uuid.New().String(),
		WorkspaceID:   ws,
		TopicID:       t.ID,
		ConsumerGroup: strings.TrimSpace(req.ConsumerGroup),
		PartitionKey:  strings.TrimSpace(req.PartitionKey),
		ErrorReason:   strings.TrimSpace(req.ErrorReason),
		RetryCount:    0,
		Status:        model.DLQStatusPending,
		CreatedAt:     time.Now().UTC(),
	}
	if err := s.repo.CreateDLQMessage(m); err != nil {
		return nil, err
	}
	return m, nil
}

func (s *streamingService) GetDLQMessage(id string) (*model.StreamDLQMessage, error) {
	return s.repo.GetDLQMessageByID(id)
}

func (s *streamingService) ListDLQMessages(filter model.StreamDLQFilter) ([]model.StreamDLQMessage, int, error) {
	return s.repo.ListDLQMessages(filter)
}

func (s *streamingService) ReplayDLQMessage(id string) (*model.StreamDLQMessage, error) {
	if err := s.repo.ReplayDLQMessage(id, time.Now().UTC()); err != nil {
		return nil, err
	}
	return s.repo.GetDLQMessageByID(id)
}

func (s *streamingService) DeleteDLQMessage(id string) error {
	return s.repo.DeleteDLQMessage(id)
}

func (s *streamingService) GetAnalytics(workspaceID string) (*model.StreamingAnalytics, error) {
	if strings.TrimSpace(workspaceID) == "" {
		workspaceID = "ws_1"
	}
	return s.repo.GetStreamingAnalytics(workspaceID)
}
