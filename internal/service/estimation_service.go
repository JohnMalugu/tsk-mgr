package service

import (
	"errors"
	"strings"
	"sync"
	"time"

	"github.com/JohnMalugu/tsk-mgr-api/internal/model"
	"github.com/JohnMalugu/tsk-mgr-api/internal/repository"
	"github.com/google/uuid"
)

// EstimationService defines business logic for planning poker sessions, rounds, and votes
type EstimationService interface {
	CreateSession(req model.CreateEstimationSessionRequest) (*model.EstimationSession, error)
	GetSession(id string) (*model.EstimationSession, error)
	ListSessions(filter model.EstimationSessionFilter) ([]model.EstimationSession, int, error)
	UpdateSession(id string, req model.UpdateEstimationSessionRequest) (*model.EstimationSession, error)
	CloseSession(id string) (*model.EstimationSession, error)
	DeleteSession(id string) error
}

type estimationService struct {
	repo repository.EstimationRepository
	// mu serializes multi-step round changes (start, reveal, decide) so their checks and writes stay consistent
	mu sync.Mutex
}

// NewEstimationService creates a new EstimationService
func NewEstimationService(repo repository.EstimationRepository) EstimationService {
	return &estimationService{repo: repo}
}

func (s *estimationService) CreateSession(req model.CreateEstimationSessionRequest) (*model.EstimationSession, error) {
	if err := req.Validate(); err != nil {
		return nil, err
	}
	ws := req.WorkspaceID
	if ws == "" {
		ws = "ws_1"
	}
	scale := req.Scale
	if scale == "" {
		scale = model.EstimationScaleFibonacci
	}
	now := time.Now().UTC()
	sess := &model.EstimationSession{
		ID:          "est_" + uuid.New().String(),
		WorkspaceID: ws,
		Name:        strings.TrimSpace(req.Name),
		Description: strings.TrimSpace(req.Description),
		Scale:       scale,
		Cards:       scale.Cards(),
		Facilitator: strings.TrimSpace(req.Facilitator),
		Status:      model.EstimationSessionOpen,
		CreatedAt:   now,
		UpdatedAt:   now,
	}
	if err := s.repo.CreateSession(sess); err != nil {
		return nil, err
	}
	return sess, nil
}

func (s *estimationService) GetSession(id string) (*model.EstimationSession, error) {
	return s.repo.GetSessionByID(id)
}

func (s *estimationService) ListSessions(filter model.EstimationSessionFilter) ([]model.EstimationSession, int, error) {
	return s.repo.ListSessions(filter)
}

func (s *estimationService) UpdateSession(id string, req model.UpdateEstimationSessionRequest) (*model.EstimationSession, error) {
	sess, err := s.repo.GetSessionByID(id)
	if err != nil {
		return nil, err
	}
	if sess.Status == model.EstimationSessionClosed {
		return nil, model.ErrEstimationSessionClosed
	}
	if req.Name != nil {
		name := strings.TrimSpace(*req.Name)
		if name == "" {
			return nil, errors.New("name cannot be empty")
		}
		sess.Name = name
	}
	if req.Description != nil {
		sess.Description = strings.TrimSpace(*req.Description)
	}
	sess.UpdatedAt = time.Now().UTC()
	if err := s.repo.UpdateSession(sess); err != nil {
		return nil, err
	}
	return sess, nil
}

// CloseSession ends a session; closing an already closed session is a no-op
func (s *estimationService) CloseSession(id string) (*model.EstimationSession, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	sess, err := s.repo.GetSessionByID(id)
	if err != nil {
		return nil, err
	}
	if sess.Status == model.EstimationSessionClosed {
		return sess, nil
	}
	now := time.Now().UTC()
	sess.Status = model.EstimationSessionClosed
	sess.ClosedAt = &now
	sess.UpdatedAt = now
	if err := s.repo.UpdateSession(sess); err != nil {
		return nil, err
	}
	return sess, nil
}

func (s *estimationService) DeleteSession(id string) error {
	return s.repo.DeleteSession(id)
}
