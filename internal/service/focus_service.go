package service

import (
	"errors"
	"strings"
	"sync"
	"time"

	"github.com/JohnMalugu/tsk-mgr-api/internal/model"
	"github.com/JohnMalugu/tsk-mgr-api/internal/repository"
)

// FocusService defines business logic for Pomodoro focus sessions, interruptions, and focus stats
type FocusService interface {
	GetSettings(workspaceID, user string) (*model.FocusSettings, error)
	UpdateSettings(workspaceID, user string, req model.UpdateFocusSettingsRequest) (*model.FocusSettings, error)
}

type focusService struct {
	repo repository.FocusRepository
	now  func() time.Time
	// mu serializes read-modify-write changes to a session (pause, resume, end) so elapsed time stays exact
	mu sync.Mutex
}

// NewFocusService creates a new FocusService
func NewFocusService(repo repository.FocusRepository) FocusService {
	return newFocusServiceWithClock(repo, time.Now)
}

// newFocusServiceWithClock lets tests drive time, which every timer depends on
func newFocusServiceWithClock(repo repository.FocusRepository, now func() time.Time) *focusService {
	return &focusService{repo: repo, now: now}
}

func focusWorkspace(ws string) string {
	if ws == "" {
		return "ws_1"
	}
	return ws
}

// GetSettings returns the user's settings, falling back to the classic Pomodoro defaults
func (s *focusService) GetSettings(workspaceID, user string) (*model.FocusSettings, error) {
	user = strings.TrimSpace(user)
	if user == "" {
		return nil, errors.New("user is required")
	}
	ws := focusWorkspace(workspaceID)
	saved, err := s.repo.GetSettings(ws, user)
	if err != nil {
		return nil, err
	}
	if saved != nil {
		return saved, nil
	}
	def := model.DefaultFocusSettings(ws, user)
	return &def, nil
}

func (s *focusService) UpdateSettings(workspaceID, user string, req model.UpdateFocusSettingsRequest) (*model.FocusSettings, error) {
	cur, err := s.GetSettings(workspaceID, user)
	if err != nil {
		return nil, err
	}
	apply := func(dst *int, v *int) {
		if v != nil {
			*dst = *v
		}
	}
	apply(&cur.FocusMinutes, req.FocusMinutes)
	apply(&cur.ShortBreakMinutes, req.ShortBreakMinutes)
	apply(&cur.LongBreakMinutes, req.LongBreakMinutes)
	apply(&cur.LongBreakEvery, req.LongBreakEvery)
	apply(&cur.DailyGoalMinutes, req.DailyGoalMinutes)
	if err := cur.Validate(); err != nil {
		return nil, err
	}
	cur.UpdatedAt = s.now().UTC()
	if err := s.repo.SaveSettings(cur); err != nil {
		return nil, err
	}
	return cur, nil
}
