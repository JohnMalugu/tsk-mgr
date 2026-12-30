package service

import (
	"errors"
	"strings"
	"time"

	"github.com/JohnMalugu/tsk-mgr-api/internal/model"
	"github.com/JohnMalugu/tsk-mgr-api/internal/repository"
	"github.com/google/uuid"
)

// HabitService defines business logic for habits, daily check-ins, streaks, and the year in review
type HabitService interface {
	CreateHabit(req model.CreateHabitRequest) (*model.Habit, error)
	GetHabit(id string) (*model.Habit, error)
	ListHabits(filter model.HabitFilter) ([]model.Habit, error)
	UpdateHabit(id string, req model.UpdateHabitRequest) (*model.Habit, error)
	DeleteHabit(id string) error
}

type habitService struct {
	repo repository.HabitRepository
	now  func() time.Time
}

// NewHabitService creates a new HabitService
func NewHabitService(repo repository.HabitRepository) HabitService {
	return newHabitServiceWithClock(repo, time.Now)
}

// newHabitServiceWithClock lets tests pin "today", which streaks depend on
func newHabitServiceWithClock(repo repository.HabitRepository, now func() time.Time) *habitService {
	return &habitService{repo: repo, now: now}
}

func (s *habitService) CreateHabit(req model.CreateHabitRequest) (*model.Habit, error) {
	if err := req.Validate(); err != nil {
		return nil, err
	}
	ws := req.WorkspaceID
	if ws == "" {
		ws = "ws_1"
	}
	cadence := req.Cadence
	if cadence == "" {
		cadence = model.HabitCadenceDaily
	}
	// Only a weekly habit has a target above one: "three times a week"
	target := 1
	if cadence == model.HabitCadenceWeekly && req.TargetPerPeriod > 0 {
		target = req.TargetPerPeriod
	}
	now := s.now().UTC()
	h := &model.Habit{
		ID:              "hab_" + uuid.New().String(),
		WorkspaceID:     ws,
		Owner:           strings.TrimSpace(req.Owner),
		Name:            strings.TrimSpace(req.Name),
		Description:     strings.TrimSpace(req.Description),
		Cadence:         cadence,
		TargetPerPeriod: target,
		Color:           strings.TrimSpace(req.Color),
		CreatedAt:       now,
		UpdatedAt:       now,
	}
	if err := s.repo.CreateHabit(h); err != nil {
		return nil, err
	}
	return h, nil
}

func (s *habitService) GetHabit(id string) (*model.Habit, error) {
	return s.repo.GetHabitByID(id)
}

func (s *habitService) ListHabits(filter model.HabitFilter) ([]model.Habit, error) {
	return s.repo.ListHabits(filter)
}

// UpdateHabit edits a habit. An archived habit can only be un-archived; its other fields stay frozen.
func (s *habitService) UpdateHabit(id string, req model.UpdateHabitRequest) (*model.Habit, error) {
	h, err := s.repo.GetHabitByID(id)
	if err != nil {
		return nil, err
	}
	unarchiving := req.Archived != nil && !*req.Archived
	if h.Archived && !unarchiving {
		return nil, model.ErrHabitArchived
	}
	if req.Name != nil {
		name := strings.TrimSpace(*req.Name)
		if name == "" {
			return nil, errors.New("name cannot be empty")
		}
		h.Name = name
	}
	if req.Description != nil {
		h.Description = strings.TrimSpace(*req.Description)
	}
	if req.Color != nil {
		h.Color = strings.TrimSpace(*req.Color)
	}
	if req.TargetPerPeriod != nil {
		t := *req.TargetPerPeriod
		if h.Cadence != model.HabitCadenceWeekly {
			return nil, errors.New("target_per_period applies to weekly habits only")
		}
		if t < 1 || t > 7 {
			return nil, errors.New("target_per_period must be between 1 and 7")
		}
		h.TargetPerPeriod = t
	}
	if req.Archived != nil {
		h.Archived = *req.Archived
	}
	h.UpdatedAt = s.now().UTC()
	if err := s.repo.UpdateHabit(h); err != nil {
		return nil, err
	}
	return h, nil
}

func (s *habitService) DeleteHabit(id string) error {
	return s.repo.DeleteHabit(id)
}
