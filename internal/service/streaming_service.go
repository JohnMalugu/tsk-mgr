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
	DeleteTopic(id string) error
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

func (s *streamingService) DeleteTopic(id string) error {
	return s.repo.DeleteTopic(id)
}
